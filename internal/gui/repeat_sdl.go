//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	verticalDelay    = 330 * time.Millisecond
	verticalInterval = 85 * time.Millisecond
)

type repeatSource struct {
	kind   string
	device sdl.JoystickID
	button int
}

type verticalRepeat struct {
	source    repeatSource
	direction action
	next      time.Time
}

func (r *verticalRepeat) change(source repeatSource, direction action, now time.Time) action {
	if direction != up && direction != down {
		if r.source == source {
			*r = verticalRepeat{}
		}
		return direction
	}
	if r.source == source && r.direction == direction {
		return 0
	}
	*r = verticalRepeat{source, direction, now.Add(verticalDelay)}
	return direction
}

func (r *verticalRepeat) tick(now time.Time) action {
	if r.direction == 0 || now.Before(r.next) {
		return 0
	}
	// Do not catch up in a burst after a slow frame.
	r.next = now.Add(verticalInterval)
	return r.direction
}

func (c *controls) update(event sdl.Event, now time.Time) action {
	a := c.action(event)
	switch e := event.(type) {
	case *sdl.KeyboardEvent:
		if e.Repeat != 0 {
			return 0
		}
		if e.Keysym.Sym == sdl.K_UP || e.Keysym.Sym == sdl.K_DOWN {
			return c.vertical.change(repeatSource{kind: "keyboard", button: int(e.Keysym.Sym)}, a, now)
		}
	case *sdl.ControllerButtonEvent:
		if e.Button == sdl.CONTROLLER_BUTTON_DPAD_UP || e.Button == sdl.CONTROLLER_BUTTON_DPAD_DOWN {
			return c.vertical.change(repeatSource{"dpad", e.Which, int(e.Button)}, a, now)
		}
	case *sdl.ControllerAxisEvent:
		if d := c.devices[e.Which]; d != nil && e.Axis == sdl.CONTROLLER_AXIS_LEFTY {
			source := repeatSource{kind: "axis", device: e.Which}
			if d.y == 0 || a != 0 {
				return c.vertical.change(source, a, now)
			}
		}
	case *sdl.JoyHatEvent:
		if d := c.devices[e.Which]; d != nil && d.pad == nil {
			source := repeatSource{"hat", e.Which, int(e.Hat)}
			if d.hat == 0 || a != 0 {
				return c.vertical.change(source, a, now)
			}
		}
	case *sdl.JoyDeviceRemovedEvent:
		if c.vertical.source.kind != "keyboard" && c.vertical.source.device == e.Which {
			c.vertical = verticalRepeat{}
		}
	case *sdl.WindowEvent:
		if e.Event == sdl.WINDOWEVENT_FOCUS_LOST {
			c.vertical = verticalRepeat{}
		}
	}
	if a != 0 {
		c.vertical = verticalRepeat{}
	}
	return a
}
