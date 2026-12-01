//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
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
	driver, _ := sdl.GetCurrentVideoDriver()
	// The K36 demo can also be launched directly through KMSDRM.
	desktop := !options.K36 && !strings.EqualFold(driver, "KMSDRM")
	geometry := initialWindowGeometry(nil, windowGeometry{})
	var configPath string
	flags := uint32(sdl.WINDOW_RESIZABLE)
	if desktop {
		var saved windowGeometry
		path, configErr := desktopWindowPath()
		if configErr == nil {
			configPath = path
			saved, configErr = loadWindowGeometry(configPath)
		}
		if configErr != nil && !os.IsNotExist(configErr) && options.Debug {
			fmt.Fprintf(log, "SDL: preferências da janela: %v\n", configErr)
		}
		geometry = initialWindowGeometry(usableDisplays(), saved)
		flags |= sdl.WINDOW_ALLOW_HIGHDPI
		// Keep the bitmap atlas unfiltered, including on fractional scales.
		sdl.SetHintWithPriority(sdl.HINT_RENDER_SCALE_QUALITY, "nearest", sdl.HINT_OVERRIDE)
	}
	window, err := sdl.CreateWindow("Stark Manager", geometry.X, geometry.Y, geometry.Width, geometry.Height, flags)
	if err != nil {
		return err
	}
	windowed := readWindowGeometry(window)
	initial := windowed
	defer func() {
		if normalExit && configPath != "" && windowed != initial {
			if err := saveWindowGeometry(configPath, windowed); err != nil {
				fmt.Fprintf(log, "SDL: salvar preferências da janela: %v\n", err)
			}
		}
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
			if desktop {
				if normalWindow(window) {
					windowed = readWindowGeometry(window)
				}
				if key, ok := e.(*sdl.KeyboardEvent); ok && key.Keysym.Sym == sdl.K_F11 {
					if key.Type == sdl.KEYDOWN && key.Repeat == 0 {
						if err := toggleFullscreen(window, windowed); err != nil {
							fmt.Fprintf(log, "SDL: alternar tela cheia: %v\n", err)
						}
					}
					continue
				}
			}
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
		if width, height, err := renderer.GetOutputSize(); err == nil && width > 0 && height > 0 {
			width, height = logicalCanvas(width, height)
			if currentW, currentH := renderer.GetLogicalSize(); width != currentW || height != currentH {
				if renderer.SetLogicalSize(width, height) == nil {
					screen.extraWidth, screen.extraHeight = width-640, height-480
				}
			}
		}
		screen.drawNavigation(nav, frame, frame.Sub(start))
		renderer.Present()
		rate := 30
		if frame.Sub(nav.started) < slideDuration || frame.Sub(nav.carouselStarted) < carouselDuration ||
			frame.Sub(nav.contextStarted) < libraryContextDuration {
			rate = 60
		}
		if delay := time.Second/time.Duration(rate) - time.Since(frame); delay > 0 {
			time.Sleep(delay)
		}
	}
}
