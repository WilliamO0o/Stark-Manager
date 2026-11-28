package gui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestNavigationRestoresLibraryAndLoadsOnce(t *testing.T) {
	loads := make(chan struct{}, 2)
	n := navigation{options: Options{Load: func() library.BrowserInventory {
		loads <- struct{}{}
		var result library.BrowserInventory
		for range 7 {
			result.Folders = append(result.Folders, library.BrowserFolder{
				System: "gba", Origin: "EASYROMS", Path: "/a/gba",
			})
		}
		result.Folders[6].Origin, result.Folders[6].Path = "EEROMS", "/b/gba"
		var games []library.Game
		for i := range 7 {
			games = append(games, library.Game{Path: fmt.Sprintf("/b/gba/game%d.gba", i)})
		}
		result.Folders[6].Snapshot = &library.Snapshot{Complete: true, Systems: []library.System{{Games: games}}}
		return result
	}}}
	now := time.Unix(100, 0)

	n.handle(right, now)
	n.handle(confirm, now)
	if n.selected != 1 || n.browser != nil || n.inLibrary {
		t.Fatal("unavailable item opened a screen")
	}
	n.handle(left, now)
	n.handle(confirm, now)
	first := n.browser
	pollUntil(t, first, func() bool { return !first.state.busy })
	now = now.Add(slideDuration)
	for range 6 {
		n.handle(down, now)
	}
	n.handle(confirm, now)
	for range 6 {
		n.handle(down, now)
	}
	saved := first.state
	if saved.console != 6 || saved.game != 6 || saved.focus != 1 || saved.rows[saved.console].origin != "EEROMS" {
		t.Fatalf("fixture did not select a scrolled origin: %+v", saved)
	}

	if n.handle(back, now) || n.inLibrary || n.selected != 0 {
		t.Fatal("back should restore the home carousel")
	}
	now = now.Add(slideDuration)
	n.handle(confirm, now)
	if n.browser != first || !reflect.DeepEqual(n.browser.state, saved) || len(loads) != 1 {
		t.Fatal("reopening should reuse the browser, selection, and scroll")
	}
	// Back at home exits once the return animation is complete.
	n.handle(back, now.Add(slideDuration))
	if !n.handle(back, now.Add(2*slideDuration)) {
		t.Fatal("back at home should exit")
	}
}

func TestNavigationSlideReversesWithoutJump(t *testing.T) {
	n := navigation{options: Options{Demo: true}}
	now := time.Unix(100, 0)
	if n.progress(now) != 0 {
		t.Fatal("should start at home")
	}
	n.handle(confirm, now)
	mid := now.Add(slideDuration / 2)
	if n.progress(mid) != 0.5 {
		t.Fatal("should be halfway across")
	}
	n.handle(back, mid)
	if n.progress(mid) != 0.5 || n.progress(mid.Add(slideDuration/2)) != 0 {
		t.Fatal("the return should start from the current slide position")
	}
}

func TestHomeDemoAndDiagnosis(t *testing.T) {
	n := navigation{options: Options{Diagnose: func(tab int) string { return diagnosticTabs[tab] }}}
	now := time.Unix(100, 0)
	n.handle(left, now)
	n.handle(confirm, now)
	if n.inLibrary {
		t.Fatal("comparison opened before implementation")
	}
	n.handle(left, now)
	n.handle(confirm, now)
	if !n.inLibrary || n.currentBrowser().state.real || n.browser != nil {
		t.Fatal("demo should open independently of the real library")
	}
	now = now.Add(slideDuration)
	n.handle(back, now)
	now = now.Add(slideDuration)
	n.handle(left, now)
	n.handle(confirm, now)
	if !n.inLibrary || n.page != 1 || n.diagnosis == nil {
		t.Fatal("diagnosis did not open")
	}
	n.handle(right, now)
	if n.diagnosis.tab != 1 || n.diagnosis.loading == nil {
		t.Fatal("storage tab did not request a report")
	}
}

func TestGameDetailsKeepsBrowserSelectionAndCancelHint(t *testing.T) {
	n := navigation{options: Options{Demo: true}}
	now := time.Unix(100, 0)
	n.handle(confirm, now)
	now = now.Add(slideDuration)
	n.handle(confirm, now)
	n.handle(down, now)
	n.handle(confirm, now)
	d := &n.currentBrowser().state
	if !d.expanded || d.focus != 1 || d.game != 1 {
		t.Fatalf("details did not open: %+v", d)
	}
	n.handle(back, now)
	if d.expanded || d.game != 1 || d.focus != 1 || !n.inLibrary {
		t.Fatalf("back did not restore the list: %+v", d)
	}
	if strings.Contains(d.actionHint(), "cancelar") {
		t.Fatal("idle view advertises cancellation")
	}
	d.activePath = "/fixture/gb"
	if !strings.Contains(d.actionHint(), "C/Start") {
		t.Fatal("running analysis has no cancellation hint")
	}
	d.cancelling = true
	if strings.Contains(d.actionHint(), "cancelar") {
		t.Fatal("cancelling view advertises another cancellation")
	}
	empty := demo{real: true, rows: []console{{system: "gb", path: "/fixture/gb"}}}
	empty.move(confirm)
	if empty.focus != 0 || empty.expanded {
		t.Fatal("confirm entered an empty list")
	}
}

func TestCarouselInterpolatesAndHandlesRepeatedInput(t *testing.T) {
	var n navigation
	now := time.Unix(100, 0)
	n.handle(right, now)
	mid := now.Add(carouselDuration / 2)
	if n.carouselPosition(now) != 0 || n.carouselPosition(mid) != 0.5 {
		t.Fatal("missing intermediate carousel position")
	}
	n.handle(right, mid)
	if n.carouselPosition(mid) != 0.5 || n.carouselPosition(mid.Add(carouselDuration)) != 2 || n.selected != 2 {
		t.Fatal("repeated input jumped or lost selection")
	}
}

func TestR1IsSafeInBothDemoEntryPoints(t *testing.T) {
	now := time.Unix(100, 0)
	for _, page := range []int{0, 2} {
		demo := openBrowser(Options{Demo: true})
		demo.state.console = 1
		n := navigation{inLibrary: true, page: page, browser: demo, demoBrowser: demo, options: Options{Demo: true}}
		if n.handle(origin, now) || !n.inLibrary || demo.state.console != 1 {
			t.Fatalf("R1 closed or reset demo page %d", page)
		}
	}
}

func TestOnlyVerticalListsAdvertiseRepeat(t *testing.T) {
	n := navigation{options: Options{Demo: true}, demoBrowser: openBrowser(Options{Demo: true})}
	if n.hasVerticalList() {
		t.Fatal("home carousel is not a vertical list")
	}
	n.inLibrary, n.page = true, 2
	if !n.hasVerticalList() {
		t.Fatal("demo list cannot repeat")
	}
	n.demoBrowser.state.expanded = true
	if n.hasVerticalList() {
		t.Fatal("expanded details cannot repeat")
	}
}
