//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

type controller struct {
	pad       *sdl.GameController
	raw       *sdl.Joystick
	x, y, hat action
	guid      string
}

type controls struct {
	devices  map[sdl.JoystickID]*controller
	log      io.Writer
	debug    bool
	vertical verticalRepeat
}

func (c *controls) open(index int) {
	device := &controller{}
	mapped := sdl.IsGameController(index)
	if mapped {
		device.pad = sdl.GameControllerOpen(index)
		if device.pad != nil {
			device.raw = device.pad.Joystick()
		}
	} else {
		device.raw = sdl.JoystickOpen(index)
	}
	if device.raw == nil {
		fmt.Fprintf(c.log, "SDL controle %d indisponivel: %v\n", index, sdl.GetError())
		return
	}
	device.guid = fullJoystickGUID(device.raw.GUID())
	id := device.raw.InstanceID()
	if c.devices[id] != nil {
		device.close()
		return
	}
	c.devices[id] = device
	if c.debug || !mapped {
		fmt.Fprintf(c.log, "SDL controle id=%d nome=%q guid=%s mapeado=%t botoes=%d eixos=%d hats=%d\n",
			id, device.raw.Name(), device.guid, mapped, device.raw.NumButtons(), device.raw.NumAxes(), device.raw.NumHats())
	}
	if !mapped {
		fmt.Fprintln(c.log, "Controle sem mapa SDL. Use o teclado para confirmar/sair ou forneca SDL_GAMECONTROLLERCONFIG.")
	}
}

// go-sdl2 v0.4.40 passes a slice header's size as the GUID string
// length. SDL_JoystickGUID itself contains exactly 16 bytes.
func fullJoystickGUID(guid sdl.JoystickGUID) string {
	return hex.EncodeToString((*[16]byte)(unsafe.Pointer(&guid))[:])
}

const k36ControllerGUID = "1900bb3e4b4800000011000000010000"

func (d *controller) appButton(button sdl.GameControllerButton) sdl.GameControllerButton {
	if d == nil || d.guid != k36ControllerGUID {
		return button
	}
	switch button {
	case sdl.CONTROLLER_BUTTON_A:
		return sdl.CONTROLLER_BUTTON_B
	case sdl.CONTROLLER_BUTTON_B:
		return sdl.CONTROLLER_BUTTON_A
	default:
		return button
	}
}

func buttonName(button sdl.GameControllerButton) string {
	switch button {
	case sdl.CONTROLLER_BUTTON_RIGHTSHOULDER:
		return "R1"
	case sdl.CONTROLLER_BUTTON_LEFTSHOULDER:
		return "L1"
	case sdl.CONTROLLER_BUTTON_LEFTSTICK:
		return "L3"
	case sdl.CONTROLLER_BUTTON_BACK:
		return "Select"
	case sdl.CONTROLLER_BUTTON_RIGHTSTICK:
		return "R3"
	}
	if name := sdl.GameControllerGetStringForButton(button); name != "" {
		return strings.ToUpper(name)
	}
	return "sem nome SDL"
}

func (d *controller) rawButtonName(raw uint8) string {
	if d != nil && d.pad != nil {
		for button := sdl.GameControllerButton(0); button < sdl.CONTROLLER_BUTTON_MAX; button++ {
			binding := d.pad.BindForButton(button)
			if binding.Type() == sdl.CONTROLLER_BINDTYPE_BUTTON && binding.Button() == int(raw) {
				return buttonName(d.appButton(button))
			}
		}
	}
	return "sem nome SDL"
}

func (d *controller) close() {
	if d.pad != nil {
		d.pad.Close()
	} else {
		d.raw.Close()
	}
}

func (c *controls) close() {
	for _, d := range c.devices {
		d.close()
	}
}

func (c *controls) action(event sdl.Event) action {
	switch e := event.(type) {
	case *sdl.KeyboardEvent:
		if e.Type != sdl.KEYDOWN || e.Repeat != 0 {
			break
		}
		switch e.Keysym.Sym {
		case sdl.K_UP:
			return up
		case sdl.K_DOWN:
			return down
		case sdl.K_m:
			return toggleLibraryMenu
		case sdl.K_i:
			return toggleFolderMenu
		case sdl.K_LEFT:
			return left
		case sdl.K_RIGHT:
			return right
		case sdl.K_RETURN, sdl.K_KP_ENTER, sdl.K_a:
			if e.Repeat == 0 {
				return confirm
			}
		case sdl.K_h:
			if e.Repeat == 0 {
				return hiddenFolders
			}
		case sdl.K_f:
			if e.Repeat == 0 {
				return filter
			}
		case sdl.K_u:
			if e.Repeat == 0 {
				return unknownFiles
			}
		case sdl.K_c:
			if e.Repeat == 0 {
				return cancelAnalysis
			}
		case sdl.K_p, sdl.K_y:
			if e.Repeat == 0 {
				return pick
			}
		case sdl.K_r, sdl.K_x:
			if e.Repeat == 0 {
				return refresh
			}
		case sdl.K_ESCAPE, sdl.K_b:
			if e.Repeat == 0 {
				return back
			}
		}
	case *sdl.JoyDeviceAddedEvent:
		c.open(int(e.Which))
	case *sdl.JoyDeviceRemovedEvent:
		if d := c.devices[e.Which]; d != nil {
			d.close()
			delete(c.devices, e.Which)
		}
	case *sdl.ControllerButtonEvent:
		if e.Type != sdl.CONTROLLERBUTTONDOWN {
			break
		}
		device := c.devices[e.Which]
		mappedButton := sdl.GameControllerButton(e.Button)
		appButton := device.appButton(mappedButton)
		if c.debug {
			raw := "indisponível"
			if device != nil && device.pad != nil {
				binding := device.pad.BindForButton(mappedButton)
				if binding.Type() == sdl.CONTROLLER_BINDTYPE_BUTTON {
					raw = fmt.Sprintf("b%d", binding.Button())
				}
			}
			fmt.Fprintf(c.log, "SDL controle id=%d botão SDL=%s (%d) bruto=%s Stark=%s\n",
				e.Which, buttonName(mappedButton), e.Button, raw, buttonName(appButton))
		}
		switch appButton {
		case sdl.CONTROLLER_BUTTON_A:
			return confirm
		case sdl.CONTROLLER_BUTTON_LEFTSHOULDER:
			return filter
		case sdl.CONTROLLER_BUTTON_LEFTSTICK:
			return unknownFiles
		case sdl.CONTROLLER_BUTTON_START:
			return cancelAnalysis
		case sdl.CONTROLLER_BUTTON_BACK:
			return toggleLibraryMenu
		case sdl.CONTROLLER_BUTTON_RIGHTSHOULDER:
			return toggleFolderMenu
		case sdl.CONTROLLER_BUTTON_Y:
			return pick
		case sdl.CONTROLLER_BUTTON_X:
			return refresh
		case sdl.CONTROLLER_BUTTON_B:
			return back
		case sdl.CONTROLLER_BUTTON_DPAD_UP:
			return up
		case sdl.CONTROLLER_BUTTON_DPAD_DOWN:
			return down
		case sdl.CONTROLLER_BUTTON_DPAD_LEFT:
			return left
		case sdl.CONTROLLER_BUTTON_DPAD_RIGHT:
			return right
		}
	case *sdl.ControllerAxisEvent:
		if d := c.devices[e.Which]; d != nil {
			return axisAction(d, e.Axis, e.Value)
		}
	case *sdl.JoyButtonEvent:
		if d := c.devices[e.Which]; d != nil && (c.debug || d.pad == nil) && e.Type == sdl.JOYBUTTONDOWN {
			fmt.Fprintf(c.log, "SDL joystick id=%d botão bruto=b%d nome=%s\n", e.Which, e.Button, d.rawButtonName(e.Button))
		}
	case *sdl.JoyHatEvent:
		if d := c.devices[e.Which]; d != nil && d.pad == nil {
			if c.debug {
				fmt.Fprintf(c.log, "SDL joystick id=%d hat=h%d.%d\n", e.Which, e.Hat, e.Value)
			}
			switch e.Value {
			case sdl.HAT_UP:
				return transition(&d.hat, up)
			case sdl.HAT_DOWN:
				return transition(&d.hat, down)
			case sdl.HAT_LEFT:
				return transition(&d.hat, left)
			case sdl.HAT_RIGHT:
				return transition(&d.hat, right)
			default:
				d.hat = 0
			}
		}
	case *sdl.JoyAxisEvent:
		if d := c.devices[e.Which]; d != nil && d.pad == nil && c.debug && (e.Value < -16000 || e.Value > 16000) {
			fmt.Fprintf(c.log, "SDL joystick id=%d eixo=a%d valor=%d\n", e.Which, e.Axis, e.Value)
		}
	}
	return 0
}

func axisAction(d *controller, axis uint8, value int16) action {
	var previous *action
	var negative, positive action
	switch axis {
	case sdl.CONTROLLER_AXIS_LEFTX:
		previous, negative, positive = &d.x, left, right
	case sdl.CONTROLLER_AXIS_LEFTY:
		previous, negative, positive = &d.y, up, down
	default:
		return 0
	}
	switch {
	case value < -16000:
		return transition(previous, negative)
	case value > 16000:
		return transition(previous, positive)
	case value > -8000 && value < 8000:
		*previous = 0
	}
	return 0
}

func transition(previous *action, next action) action {
	if *previous == next {
		return 0
	}
	*previous = next
	return next
}
