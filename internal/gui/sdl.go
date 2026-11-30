//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

// Run owns SDL's event loop and renders the selected inventory mode.
func Run(log io.Writer, options Options) (err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_GAMECONTROLLER); err != nil {
		return fmt.Errorf("iniciar SDL2: %w", err)
	}
	normalExit := false
	exitKind := func() string {
		switch {
		case normalExit:
			return "normal"
		case err != nil:
			return "erro"
		default:
			return "interrompida"
		}
	}
	defer func() {
		if options.Debug {
			fmt.Fprintf(log, "SDL saída %s: finalizar SDL\n", exitKind())
		}
		sdl.Quit()
		if options.Debug {
			fmt.Fprintln(log, "SDL finalizada")
		}
	}()
	window, err := sdl.CreateWindow("Stark Manager", sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED, 640, 480, sdl.WINDOW_RESIZABLE)
	if err != nil {
		return err
	}
	defer func() {
		if options.Debug {
			driver, _ := sdl.GetCurrentVideoDriver()
			fmt.Fprintf(log, "SDL saída %s: fechar janela (vídeo=%s)\n", exitKind(), driver)
		}
		window.Destroy()
	}()
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_ACCELERATED)
	if err != nil {
		renderer, err = sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	}
	if err != nil {
		return err
	}
	defer renderer.Destroy()
	if err := renderer.SetLogicalSize(640, 480); err != nil {
		return err
	}
	screen, err := newScreen(renderer)
	if err != nil {
		return err
	}
	defer screen.font.Destroy()
	screen.version = options.Version

	input := controls{devices: map[sdl.JoystickID]*controller{}, log: log, debug: options.Debug}
	defer input.close()
	for i := 0; i < sdl.NumJoysticks(); i++ {
		input.open(i)
	}

	nav := navigation{options: options}
	if options.Demo {
		nav.selected, nav.page, nav.inLibrary, nav.carouselTo = 2, 2, true, 2
		nav.demoBrowser = openBrowser(options)
	} else {
		nav.browser = openBrowser(options)
		nav.browser.autoCatalog = true
	}
	start := time.Now()
	for {
		frame := time.Now()
		if nav.browser != nil {
			nav.browser.poll()
			nav.promptLibraryFolder()
		}
		if nav.picker != nil {
			nav.picker.poll()
		}
		if nav.diagnosis != nil {
			nav.diagnosis.poll()
		}
		for e := sdl.PollEvent(); e != nil; e = sdl.PollEvent() {
			if _, quit := e.(*sdl.QuitEvent); quit || nav.handle(input.update(e, frame), frame) {
				if nav.browser != nil {
					nav.browser.close()
				}
				normalExit = true
				return nil
			}
		}
		if n := input.vertical.tick(frame); n != 0 && nav.hasVerticalList() {
			nav.handle(n, frame)
		}
		if nav.browser != nil {
			nav.browser.state.nameScroll.selectFile(nav.browser.state,
				nav.inLibrary && nav.page == 0 && nav.picker == nil && nav.menu == nil, frame)
		}
		screen.drawNavigation(nav, frame, frame.Sub(start))
		renderer.Present()
		rate := 30
		if frame.Sub(nav.started) < slideDuration || frame.Sub(nav.carouselStarted) < carouselDuration {
			rate = 60
		}
		if delay := time.Second/time.Duration(rate) - time.Since(frame); delay > 0 {
			time.Sleep(delay)
		}
	}
}
