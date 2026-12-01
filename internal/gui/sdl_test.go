//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

func TestSDLFrameAndKeyboard(t *testing.T) {
	if os.Getenv("SDL_VIDEODRIVER") != "dummy" {
		t.Skip("use SDL_VIDEODRIVER=dummy for the headless SDL smoke test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Fatal(err)
	}
	defer sdl.Quit()
	w, err := sdl.CreateWindow("test", 0, 0, 640, 480, sdl.WINDOW_HIDDEN)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Destroy()
	r, err := sdl.CreateRenderer(w, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Destroy()
	if err := r.SetLogicalSize(640, 480); err != nil {
		t.Fatal(err)
	}
	view, err := newScreen(r)
	if err != nil {
		t.Fatal(err)
	}
	defer view.font.Destroy()
	var state demo
	in := controls{log: io.Discard}
	state.move(in.action(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_RETURN}}))
	if state.focus != 1 {
		t.Fatal("Enter did not advance focus")
	}
	view.drawLibrary(state, 7*time.Second, 1)
	var pixel [4]byte
	area := sdl.Rect{X: 50, Y: 450, W: 1, H: 1}
	if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
		t.Fatal(err)
	}
	if pixel != [4]byte{104, 232, 206, 255} {
		t.Fatalf("progress bar pixel = %v", pixel)
	}
	// At mid-transition, the games highlight has emerged on the right,
	// while the departing systems panel still covers the left side.
	libraryPixels := []struct {
		focus    int
		position float64
		x, y     int32
		want     ink
	}{
		{0, 0, 610, 200, panel},
		{1, 0.5, 610, 200, panel},
		{1, 1, 610, 200, panel},
		{0, 0, 250, 132, active},
		{0, 0, 317, 140, background},
		{1, 0.5, 50, 166, active},
		{1, 0.5, 250, 132, active},
		{1, 1, 250, 132, active},
		{1, 1, 50, 166, panel},
	}
	for _, sample := range libraryPixels {
		view.drawLibrary(demo{real: true, focus: sample.focus, rows: []console{{
			name: "n64", games: []game{{title: "Atlas"}},
		}}}, 0, sample.position)
		area.X, area.Y = sample.x, sample.y
		if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
			t.Fatal(err)
		}
		want := [4]byte{sample.want[0], sample.want[1], sample.want[2], 255}
		if pixel != want {
			t.Fatalf("library position %.1f pixel (%d,%d) = %v, want %v", sample.position, sample.x, sample.y, pixel, want)
		}
	}
	r.Present()
	view.drawLibrary(demo{real: true, status: "Biblioteca nao encontrada"}, 0, 0)
	view.drawLibrary(demo{real: true, rows: []console{{name: "GB", state: "Pasta vazia"}}}, 0, 0)
	for _, sample := range []struct {
		name                                string
		index, folders, verified, fileTotal int
		x                                   int32
		color                               ink
	}{
		{"queue starts with an empty track while listing", 1, 61, 0, -1, 28, rule},
		{"queue first completed folder fills the track", 2, 61, 0, -1, 4, accent},
		{"28 completed folders stay filled while folder 29 lists", 29, 61, 0, -1, 292, accent},
		{"file progress does not fill the remainder of a queue", 29, 61, 8, 8, 293, rule},
		{"single folder listing has no determinate bar", 1, 1, 0, -1, 350, panel},
		{"single folder uses verified files for the bar", 1, 1, 3, 8, 239, accent},
		{"single folder track ends its fill after three of eight", 1, 1, 3, 8, 240, rule},
	} {
		view.box(0, 458, 640, 22, panel)
		view.drawLibraryStatus(demo{real: true, busy: true, activePath: "/roms/neogeo", catalogIndex: sample.index,
			catalogTotal: sample.folders, verified: sample.verified, fileTotal: sample.fileTotal})
		area.X, area.Y = sample.x, 478
		if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
			t.Fatal(err)
		}
		if want := [4]byte{sample.color[0], sample.color[1], sample.color[2], 255}; pixel != want {
			t.Errorf("%s: progress bar pixel = %v, want %v", sample.name, pixel, want)
		}
	}
	for _, folders := range []int{1, 12} {
		current := demo{real: true, busy: true, inspecting: true, activePath: "/roms/snes",
			catalogIndex: min(folders, 4), catalogTotal: folders, status: "Analisando pacotes · SNES"}
		for _, sample := range []struct {
			total int
			x     int32
			color ink
		}{{-1, 200, panel}, {8, 239, accent}, {8, 240, rule}} {
			current.verified, current.fileTotal = 3, sample.total
			view.box(0, 458, 640, 22, panel)
			view.drawLibraryStatus(current)
			area.X, area.Y = sample.x, 478
			if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
				t.Fatal(err)
			}
			if want := [4]byte{sample.color[0], sample.color[1], sample.color[2], 255}; pixel != want {
				t.Errorf("package progress for %d folders, total %d, x=%d: got %v, want %v", folders, sample.total, sample.x, pixel, want)
			}
		}
	}
	frame := time.Unix(200, 0)
	running := &browser{state: demo{real: true, busy: true, inspecting: true, activePath: "/roms/snes", verified: 3, fileTotal: 8}}
	for _, transition := range []navigation{
		{browser: running},
		{browser: running, inLibrary: true, started: frame.Add(-slideDuration / 2)},
		{browser: running, inLibrary: true},
		{browser: running, started: frame.Add(-slideDuration / 2)},
	} {
		view.drawNavigation(transition, frame, 0)
		area.X, area.Y = 239, 479
		if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
			t.Fatal(err)
		}
		if pixel != [4]byte{accent[0], accent[1], accent[2], 255} {
			t.Fatalf("progress moved during navigation: %v", pixel)
		}
	}
	area.Y = 450
	if got := in.action(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_r}}); got != refresh {
		t.Fatalf("R action = %v", got)
	}
	nav := navigation{options: Options{Demo: true}}
	now := time.Unix(100, 0)
	nav.handle(in.action(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_RETURN}}), now)
	mid := now.Add(slideDuration / 2)
	assertSlide := func() {
		view.drawNavigation(nav, mid, 7*time.Second)
		for _, sample := range []struct {
			x     int32
			color ink
		}{{10, panel}, {564, accent}} {
			area.X = sample.x
			if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
				t.Fatal(err)
			}
			want := [4]byte{sample.color[0], sample.color[1], sample.color[2], 255}
			if pixel != want {
				t.Fatalf("slide pixel at x=%d: got %v, want %v", sample.x, pixel, want)
			}
		}
	}
	assertSlide()
	nav.handle(in.action(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_ESCAPE}}), mid)
	assertSlide()
	library := navigation{inLibrary: true, browser: &browser{state: demo{real: true}}}
	menuKey := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_m}}
	library.handle(in.action(menuKey), now)
	if library.menu == nil {
		t.Fatal("M did not open the library panel")
	}
	view.drawNavigation(library, now, 0)
	area.X, area.Y = 20, 85
	if err := r.ReadPixels(&area, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&pixel[0]), 4); err != nil {
		t.Fatal(err)
	}
	if pixel != [4]byte{panel[0], panel[1], panel[2], 255} {
		t.Fatalf("left panel was not drawn: %v", pixel)
	}
	menuKey.Repeat = 1
	if in.action(menuKey) != 0 {
		t.Fatal("holding M should not repeatedly toggle the panel")
	}
	view.drawPicker(folderPicker{previousRoots: []string{"/old/EASYROMS", "/old/EEROMS"}}, 0)
	view.drawPicker(folderPicker{path: "/", listing: directoryListing{dirs: []string{"media", "run"}}}, 0)
	view.drawDiagnosis(diagnosis{diagnosticPage: diagnosticPage{lines: []string{"Sistema de teste"}}}, 0)
	view.drawDiagnosis(diagnosis{tab: 1, diagnosticPage: diagnosticPage{cards: []StorageCard{{
		Kind: "Partição", Title: "sdb1", Detail: "16 GiB | Removível",
	}}}}, 0)
	if got := in.action(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_o}}); got != 0 {
		t.Errorf("O should no longer switch roots: %v", got)
	}
	for _, mapping := range []struct {
		button sdl.GameControllerButton
		want   action
	}{{sdl.CONTROLLER_BUTTON_Y, pick}, {sdl.CONTROLLER_BUTTON_RIGHTSHOULDER, toggleFolderMenu}} {
		if got := in.action(&sdl.ControllerButtonEvent{Type: sdl.CONTROLLERBUTTONDOWN, Button: uint8(mapping.button)}); got != mapping.want {
			t.Errorf("button %d: got %v", mapping.button, got)
		}
	}
}

func TestControllerNavigation(t *testing.T) {
	in := controls{log: io.Discard, devices: map[sdl.JoystickID]*controller{1: {}}}
	if got := in.action(&sdl.ControllerButtonEvent{Type: sdl.CONTROLLERBUTTONDOWN, Button: sdl.CONTROLLER_BUTTON_X}); got != refresh {
		t.Fatalf("X action = %v", got)
	}
	if got := in.action(&sdl.ControllerButtonEvent{Type: sdl.CONTROLLERBUTTONDOWN, Button: sdl.CONTROLLER_BUTTON_A}); got != confirm {
		t.Fatalf("A action = %v", got)
	}
	event := &sdl.ControllerAxisEvent{Which: 1, Axis: sdl.CONTROLLER_AXIS_LEFTY, Value: 22000}
	if in.action(event) != down || in.action(event) != 0 {
		t.Fatal("axis should move once per tilt")
	}
	event.Value = 0
	in.action(event)
	event.Value = -22000
	if in.action(event) != up {
		t.Fatal("axis did not reset")
	}
}

func TestK36ButtonActionsAreScopedToFullGUID(t *testing.T) {
	if got := fullJoystickGUID(sdl.JoystickGetGUIDFromString(k36ControllerGUID)); got != k36ControllerGUID {
		t.Fatalf("GUID = %s", got)
	}
	var log bytes.Buffer
	c := controls{log: &log, debug: true, devices: map[sdl.JoystickID]*controller{
		1: {guid: k36ControllerGUID}, 2: {guid: "1900bb3e4b4800000011000000010001"},
	}}
	for _, tc := range []struct {
		id     sdl.JoystickID
		button uint8
		want   action
	}{
		{1, sdl.CONTROLLER_BUTTON_A, back}, {1, sdl.CONTROLLER_BUTTON_B, confirm},
		{1, sdl.CONTROLLER_BUTTON_X, refresh}, {1, sdl.CONTROLLER_BUTTON_Y, pick},
		{1, sdl.CONTROLLER_BUTTON_BACK, toggleLibraryMenu},
		{1, sdl.CONTROLLER_BUTTON_RIGHTSHOULDER, toggleFolderMenu},
		{2, sdl.CONTROLLER_BUTTON_A, confirm}, {2, sdl.CONTROLLER_BUTTON_B, back},
		{3, sdl.CONTROLLER_BUTTON_A, confirm},
	} {
		e := &sdl.ControllerButtonEvent{Type: sdl.CONTROLLERBUTTONDOWN, Which: tc.id, Button: tc.button}
		if got := c.action(e); got != tc.want {
			t.Errorf("device %d button %d: got %v, want %v", tc.id, tc.button, got, tc.want)
		}
	}
	if !strings.Contains(log.String(), "botão SDL=A (0) bruto=indisponível Stark=B") ||
		!strings.Contains(log.String(), "botão SDL=R1") {
		t.Fatalf("debug output: %s", log.String())
	}
}

func TestVerticalHoldPressRepeatAndRelease(t *testing.T) {
	now := time.Unix(100, 0)
	c := controls{log: io.Discard, devices: map[sdl.JoystickID]*controller{1: {}}}
	downKey := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_DOWN}}
	if c.update(downKey, now) != down || c.vertical.tick(now.Add(verticalDelay-time.Millisecond)) != 0 {
		t.Fatal("press must move once and wait")
	}
	downKey.Repeat = 1
	if c.update(downKey, now.Add(time.Millisecond)) != 0 {
		t.Fatal("SDL keyboard repeat must not duplicate the application timer")
	}
	at := now.Add(verticalDelay)
	if c.vertical.tick(at) != down || c.vertical.tick(at.Add(verticalInterval-time.Millisecond)) != 0 ||
		c.vertical.tick(at.Add(verticalInterval)) != down {
		t.Fatal("wrong repeat interval")
	}
	c.update(&sdl.KeyboardEvent{Type: sdl.KEYUP, Keysym: downKey.Keysym}, at.Add(verticalInterval))
	if c.vertical.tick(at.Add(2*verticalInterval)) != 0 {
		t.Fatal("released key still repeats")
	}
	confirmKey := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_RETURN}}
	if c.update(confirmKey, now) != confirm || c.vertical.tick(now.Add(time.Second)) != 0 {
		t.Fatal("confirm repeated")
	}
}

func TestVerticalControllerReleasesAndClearsOnFocusLoss(t *testing.T) {
	now := time.Unix(100, 0)
	c := controls{log: io.Discard, devices: map[sdl.JoystickID]*controller{1: {}}}
	dpad := &sdl.ControllerButtonEvent{Type: sdl.CONTROLLERBUTTONDOWN, Which: 1, Button: sdl.CONTROLLER_BUTTON_DPAD_UP}
	if c.update(dpad, now) != up || c.update(dpad, now) != 0 || c.vertical.tick(now.Add(verticalDelay)) != up {
		t.Fatal("D-pad hold not tracked")
	}
	dpad.Type = sdl.CONTROLLERBUTTONUP
	c.update(dpad, now)
	if c.vertical.tick(now.Add(time.Second)) != 0 {
		t.Fatal("released D-pad still repeats")
	}
	axis := &sdl.ControllerAxisEvent{Which: 1, Axis: sdl.CONTROLLER_AXIS_LEFTY, Value: 20000}
	if c.update(axis, now) != down || c.vertical.tick(now.Add(verticalDelay)) != down {
		t.Fatal("stick hold not tracked")
	}
	axis.Value = 0
	c.update(axis, now)
	if c.vertical.tick(now.Add(time.Second)) != 0 {
		t.Fatal("centered stick still repeats")
	}
	hat := &sdl.JoyHatEvent{Which: 1, Value: sdl.HAT_UP}
	if c.update(hat, now) != up || c.vertical.tick(now.Add(verticalDelay)) != up {
		t.Fatal("hat hold not tracked")
	}
	c.update(&sdl.WindowEvent{Event: sdl.WINDOWEVENT_FOCUS_LOST}, now)
	if c.vertical.tick(now.Add(time.Second)) != 0 {
		t.Fatal("focus loss did not clear held input")
	}
}

func TestDesktopWindowGeometry(t *testing.T) {
	primary := sdl.Rect{X: 0, Y: 32, W: 2560, H: 1408}
	secondary := sdl.Rect{X: -1920, W: 1920, H: 1040}
	displays := []sdl.Rect{primary, secondary}
	if got := initialWindowGeometry(displays, windowGeometry{}); got != (windowGeometry{640, 384, 1280, 704}) {
		t.Fatalf("first opening: %+v", got)
	}
	saved := windowGeometry{-1600, 200, 1250, 640}
	path := filepath.Join(t.TempDir(), "stark-manager", desktopWindowFile)
	if err := saveWindowGeometry(path, saved); err != nil {
		t.Fatal(err)
	}
	read, err := loadWindowGeometry(path)
	if err != nil || read != saved {
		t.Fatalf("saved geometry: %+v (%v)", read, err)
	}
	if got := initialWindowGeometry(displays, read); got != saved {
		t.Fatalf("window should reopen on its previous monitor: %+v", got)
	}
	if got := initialWindowGeometry(displays[:1], read); got != (windowGeometry{655, 416, 1250, 640}) {
		t.Fatalf("window should be visible after disconnecting its monitor: %+v", got)
	}
	if got := initialWindowGeometry(nil, windowGeometry{}); got.Width != 640 || got.Height != 480 {
		t.Fatalf("fallback/K36 size: %+v", got)
	}
}

func TestLogicalCanvasFitsAspect(t *testing.T) {
	for _, tc := range []struct{ width, height, wantW, wantH int32 }{
		{640, 480, 640, 480}, {1920, 1080, 853, 480},
		{2560, 1080, 1137, 480}, {720, 1080, 640, 960},
	} {
		w, h := logicalCanvas(tc.width, tc.height)
		if w != tc.wantW || h != tc.wantH {
			t.Fatalf("%dx%d canvas = %dx%d, want %dx%d", tc.width, tc.height, w, h, tc.wantW, tc.wantH)
		}
	}
}

func TestSDLFullscreenRestoresWindow(t *testing.T) {
	if os.Getenv("SDL_VIDEODRIVER") != "dummy" {
		t.Skip("use SDL_VIDEODRIVER=dummy for the headless SDL smoke test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Fatal(err)
	}
	defer sdl.Quit()
	window, err := sdl.CreateWindow("test", 95, 60, 700, 410, sdl.WINDOW_RESIZABLE)
	if err != nil {
		t.Fatal(err)
	}
	defer window.Destroy()
	before := readWindowGeometry(window)
	if err := toggleFullscreen(window, before); err != nil {
		t.Fatal(err)
	}
	if normalWindow(window) {
		t.Fatal("F11 did not enter desktop fullscreen")
	}
	if err := toggleFullscreen(window, before); err != nil {
		t.Fatal(err)
	}
	if got := readWindowGeometry(window); !normalWindow(window) || got != before {
		t.Fatalf("windowed geometry = %+v, want %+v", got, before)
	}
}
