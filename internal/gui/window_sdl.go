//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/veandco/go-sdl2/sdl"
)

type windowGeometry struct {
	X, Y, Width, Height int32
}

const desktopWindowFile = "desktop-window.json"

func desktopWindowPath() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "stark-manager", desktopWindowFile), nil
}

func loadWindowGeometry(path string) (windowGeometry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return windowGeometry{}, err
	}
	var geometry windowGeometry
	err = json.Unmarshal(data, &geometry)
	return geometry, err
}

func saveWindowGeometry(path string, geometry windowGeometry) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".desktop-window-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(geometry)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func usableDisplays() []sdl.Rect {
	count, _ := sdl.GetNumVideoDisplays()
	var displays []sdl.Rect
	for i := 0; i < count; i++ {
		if bounds, err := sdl.GetDisplayUsableBounds(i); err == nil && bounds.W > 0 && bounds.H > 0 {
			displays = append(displays, bounds)
		}
	}
	return displays
}

func initialWindowGeometry(displays []sdl.Rect, saved windowGeometry) windowGeometry {
	fallback := windowGeometry{X: sdl.WINDOWPOS_CENTERED, Y: sdl.WINDOWPOS_CENTERED, Width: 640, Height: 480}
	if len(displays) == 0 {
		return fallback
	}
	bounds := displays[0]
	if saved.Width > 0 && saved.Height > 0 {
		bestArea := int64(0)
		for _, display := range displays {
			width := min(int64(saved.X)+int64(saved.Width), int64(display.X)+int64(display.W)) - int64(max(saved.X, display.X))
			height := min(int64(saved.Y)+int64(saved.Height), int64(display.Y)+int64(display.H)) - int64(max(saved.Y, display.Y))
			if width > 0 && height > 0 && width*height > bestArea {
				bounds, bestArea = display, width*height
			}
		}
		saved.Width, saved.Height = min(saved.Width, bounds.W), min(saved.Height, bounds.H)
		if bestArea == 0 {
			saved.X = bounds.X + (bounds.W-saved.Width)/2
			saved.Y = bounds.Y + (bounds.H-saved.Height)/2
		}
		saved.X = max(bounds.X, min(saved.X, bounds.X+bounds.W-saved.Width))
		saved.Y = max(bounds.Y, min(saved.Y, bounds.Y+bounds.H-saved.Height))
		return saved
	}
	width, height := max(1, bounds.W/2), max(1, bounds.H/2)
	return windowGeometry{bounds.X + (bounds.W-width)/2, bounds.Y + (bounds.H-height)/2, width, height}
}

func readWindowGeometry(window *sdl.Window) windowGeometry {
	x, y := window.GetPosition()
	width, height := window.GetSize()
	return windowGeometry{x, y, width, height}
}

func normalWindow(window *sdl.Window) bool {
	return window.GetFlags()&(sdl.WINDOW_FULLSCREEN|sdl.WINDOW_MAXIMIZED|sdl.WINDOW_MINIMIZED) == 0
}

func toggleFullscreen(window *sdl.Window, previous windowGeometry) error {
	if window.GetFlags()&sdl.WINDOW_FULLSCREEN == 0 {
		return window.SetFullscreen(sdl.WINDOW_FULLSCREEN_DESKTOP)
	}
	if err := window.SetFullscreen(0); err != nil {
		return err
	}
	if normalWindow(window) {
		window.SetSize(previous.Width, previous.Height)
		window.SetPosition(previous.X, previous.Y)
	}
	return nil
}

func logicalCanvas(width, height int32) (int32, int32) {
	if width <= 0 || height <= 0 {
		return 640, 480
	}
	return max(640, int32(int64(width)*480/int64(height))), max(480, int32(int64(height)*640/int64(width)))
}
