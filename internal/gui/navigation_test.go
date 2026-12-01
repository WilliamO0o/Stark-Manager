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
	n := navigation{options: Options{Load: func() LibraryView {
		loads <- struct{}{}
		var result library.BrowserInventory
		for i := range 7 {
			result.Folders = append(result.Folders, library.BrowserFolder{
				System: "gba", Origin: "EASYROMS", Path: fmt.Sprintf("/a/system%d", i), Identified: true,
			})
		}
		var games []library.Game
		for i := range 7 {
			games = append(games, library.Game{Path: fmt.Sprintf("/a/system6/game%d.gba", i)})
		}
		result.Folders[6].Snapshot = &library.Snapshot{Complete: true, Systems: []library.System{{Games: games}}}
		return LibraryView{Inventory: result}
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
	if saved.console != 6 || saved.game != 6 || saved.focus != 1 || saved.rows[saved.console].origin != "EASYROMS" {
		t.Fatalf("fixture did not select a scrolled system: %+v", saved)
	}

	if n.handle(back, now) || !n.inLibrary || first.state.focus != 0 || first.state.console != saved.console {
		t.Fatal("back from games should restore the systems view and selection")
	}
	n.handle(confirm, now)
	if !reflect.DeepEqual(first.state, saved) {
		t.Fatal("reopening the system should restore its selected game")
	}
	n.handle(back, now)
	if n.handle(back, now) || n.inLibrary || n.selected != 0 {
		t.Fatal("back from systems should restore the home carousel")
	}
	now = now.Add(slideDuration)
	n.handle(confirm, now)
	saved.focus = 0
	if n.browser != first || !reflect.DeepEqual(n.browser.state, saved) || len(loads) != 1 {
		t.Fatal("reopening should reuse the browser and show the systems view")
	}
	// Back at home opens confirmation once the return animation is complete.
	n.handle(back, now.Add(slideDuration))
	if n.handle(back, now.Add(2*slideDuration)) || !n.confirmExit {
		t.Fatal("back at home should ask before exiting")
	}
}

func TestHomeExitConfirmation(t *testing.T) {
	var n navigation
	now := time.Unix(100, 0)
	if n.handle(back, now) || !n.confirmExit || n.exitYes {
		t.Fatal("Esc/B should open confirmation with Não selected")
	}
	if n.handle(confirm, now) || n.confirmExit {
		t.Fatal("confirming Não should keep the app open")
	}
	n.handle(back, now)
	n.handle(right, now)
	if n.handle(back, now) || n.confirmExit {
		t.Fatal("Esc/B should dismiss the dialog even after selecting Sim")
	}
	n.handle(back, now)
	if n.exitYes {
		t.Fatal("opening a new dialog should default to Não")
	}
	n.handle(right, now)
	if !n.handle(confirm, now) {
		t.Fatal("only confirming Sim should exit")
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
	empty.move(confirm)
	if empty.focus != 1 || empty.expanded {
		t.Fatal("an empty folder should open without an expandable file")
	}
	if empty.move(back) || empty.focus != 0 {
		t.Fatal("back from an empty folder should return to systems")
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

func TestLibraryPickerStartsWithPlacesAndManagesOnePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	changed := make(chan string, 2)
	options := Options{
		Load: func() LibraryView { return LibraryView{Select: true} },
		ChangeRoot: func(path string) (LibraryView, error) {
			changed <- path
			return LibraryView{Root: path, Select: path == ""}, nil
		},
	}
	now := time.Unix(100, 0)
	n := navigation{options: options}
	n.handle(confirm, now)
	pollUntil(t, n.browser, func() bool { return !n.browser.state.busy })
	n.promptLibraryFolder()
	if n.picker == nil || n.picker.page != pickerMenu || n.picker.count() != 2 {
		t.Fatalf("first run should offer the two standard places: %+v", n.picker)
	}
	n.handle(back, now)
	n.handle(back, now.Add(slideDuration))
	n.handle(confirm, now.Add(2*slideDuration))
	n.promptLibraryFolder()
	if n.picker == nil || n.picker.page != pickerMenu {
		t.Fatal("reentering without a configured folder should reopen the selector")
	}
	n.handle(back, now)
	n.handle(pick, now)
	if n.picker == nil || n.picker.page != pickerMenu {
		t.Fatal("user cannot reopen the picker after canceling")
	}
	n.handle(confirm, now)
	if n.picker.page != pickerDirectory || n.picker.path != home {
		t.Fatal("Pasta pessoal should open the user's home directory")
	}
	select {
	case n.picker.listing = <-n.picker.loading:
		n.picker.loading = nil
	case <-time.After(time.Second):
		t.Fatal("picker listing did not complete")
	}
	n.handle(refresh, now)
	pollUntil(t, n.browser, func() bool { return !n.browser.state.busy })
	if got := <-changed; got != home || n.browser.state.libraryRoot != home {
		t.Fatalf("selected %q, state: %+v", got, n.browser.state)
	}
	n.handle(pick, now)
	if n.picker == nil || n.picker.page != pickerPrimarySettings {
		t.Fatal("P/Y should open management for the configured folder")
	}
	n.handle(confirm, now)
	if n.picker == nil || n.picker.page != pickerMenu || n.picker.count() != 2 || n.picker.path != "" || n.picker.loading != nil {
		t.Fatal("changing the folder should open the places menu before reading the home directory")
	}
	n.handle(confirm, now)
	if n.picker.page != pickerDirectory || n.picker.path != home {
		t.Fatal("Pasta pessoal should open home when changing folders")
	}
	n.handle(back, now)
	if n.browser.state.libraryRoot != home {
		t.Fatal("canceling the picker lost the active folder")
	}
	n.handle(pick, now)
	n.handle(down, now)
	n.handle(confirm, now)
	pollUntil(t, n.browser, func() bool { return !n.browser.state.busy })
	if got := <-changed; got != "" || n.browser.state.libraryRoot != "" {
		t.Fatalf("remove requested %q, state: %+v", got, n.browser.state)
	}
}

func TestLibraryPromptsForOnePreviouslySavedPath(t *testing.T) {
	previous := []string{"/old/EASYROMS", "/old/EEROMS"}
	selected := make(chan string, 1)
	n := navigation{options: Options{
		Load: func() LibraryView { return LibraryView{Select: true, PreviousRoots: previous} },
		ChangeRoot: func(path string) (LibraryView, error) {
			selected <- path
			return LibraryView{Root: path}, nil
		},
	}}
	now := time.Unix(100, 0)
	n.handle(confirm, now)
	pollUntil(t, n.browser, func() bool { return !n.browser.state.busy })
	n.promptLibraryFolder()
	if n.picker == nil || n.picker.page != pickerMenu || n.picker.count() != 3 {
		t.Fatalf("expected Pastas salvas beside the standard places: %+v", n.picker)
	}
	for range 2 {
		n.handle(down, now)
	}
	n.handle(confirm, now)
	if n.picker.page != pickerPreviousRoots || !reflect.DeepEqual(n.picker.previousRoots, previous) {
		t.Fatal("the saved paths should be listed unchanged")
	}
	n.handle(back, now)
	if n.picker.page != pickerMenu || n.picker.count() != 3 || len(selected) != 0 {
		t.Fatal("going back should preserve saved paths without choosing one")
	}
	for range 2 {
		n.handle(down, now)
	}
	n.handle(confirm, now)
	n.handle(down, now)
	n.handle(confirm, now)
	pollUntil(t, n.browser, func() bool { return !n.browser.state.busy })
	if got := <-selected; got != previous[1] || n.browser.state.libraryRoot != got {
		t.Fatalf("migration selected %q, state: %+v", got, n.browser.state)
	}
}

func TestLibraryMenuAppliesExistingFiltersAndReturnsFocus(t *testing.T) {
	now := time.Unix(100, 0)
	n := navigation{inLibrary: true, browser: &browser{state: demo{real: true, focus: 1, game: 1, rows: []console{
		{console: true, path: "/roms/snes", games: []game{{title: "One", path: "/roms/snes/one.sfc"}, {title: "Two", path: "/roms/snes/two.sfc"}}, unknown: []game{{title: "notes.txt"}}},
		{console: true, path: "/roms/gba", empty: true, withoutGames: true},
		{auxiliary: true, path: "/roms/tools"},
	}}}}
	d := &n.browser.state
	n.handle(toggleLibraryMenu, now)
	if n.menu == nil || n.menu.selected != 0 || !n.hasVerticalList() {
		t.Fatal("the menu should open on the active view")
	}
	n.handle(down, now)
	if d.console != 0 || d.game != 1 || d.focus != 1 || d.filter != 0 {
		t.Fatal("browsing the menu should not move or filter the library")
	}
	n.handle(confirm, now)
	if n.menu == nil || d.categories() != 3 || d.console != 0 {
		t.Fatal("confirm should apply the empty-folder view and keep the panel open")
	}
	n.handle(down, now)
	n.handle(confirm, now)
	if d.categories() != 7 || d.console != 0 {
		t.Fatal("the auxiliary view should work from the panel")
	}
	n.handle(back, now)
	if n.menu != nil || !n.inLibrary {
		t.Fatal("back should close only the panel")
	}
	d.setFilter(0)
	if d.filter != 0 || d.console != 0 || d.focus != 1 || d.game != 1 {
		t.Fatal("the direct shortcut should restore the original browsing selection")
	}
	n.handle(toggleLibraryMenu, now)
	for range menuUnknown {
		n.handle(down, now)
	}
	n.handle(confirm, now)
	n.handle(toggleLibraryMenu, now)
	if n.menu != nil || !d.showUnknown || d.focus != 1 || d.game != 1 {
		t.Fatal("Select should return to the library with unknown files enabled")
	}
	n.handle(unknownFiles, now)
	if d.showUnknown {
		t.Fatal("the direct unknown-files shortcut should also update the shared state")
	}
}

func TestLibraryContextTransitionCanReverse(t *testing.T) {
	n := navigation{inLibrary: true, browser: &browser{state: demo{real: true, rows: []console{
		{system: "gba", path: "/fixture/gba", games: []game{{title: "Atlas"}, {title: "Signal"}}},
	}}}}
	now := time.Unix(100, 0)
	n.handle(confirm, now)
	d := &n.browser.state
	half := now.Add(libraryContextDuration / 2)
	n.handle(down, half)
	if d.game != 1 || n.libraryContextPosition(half, d.focus) != 0.5 {
		t.Fatal("navigation should work while the cards are moving")
	}
	n.handle(back, half)
	if d.focus != 0 || d.game != 1 || n.libraryContextPosition(half, d.focus) != 0.5 {
		t.Fatal("the systems card should reverse from its current position")
	}
	if n.libraryContextPosition(half.Add(libraryContextDuration), d.focus) != 0 {
		t.Fatal("transition should finish at the systems view")
	}
}

func TestLibraryFiltersKeepFoldersAndDisableIncompatibleFiles(t *testing.T) {
	b := &browser{state: demo{real: true}}
	d := &b.state
	menu := libraryMenu{}
	menu.handle(confirm, b)
	if d.categories() != 1 || menu.note == "" {
		t.Fatal("the final folder category must stay checked with feedback")
	}
	for _, category := range []int{1, 2} {
		menu.selected = category
		menu.handle(confirm, b)
	}
	for _, index := range []int{menuSaves, menuGamesWithSaves, menuUnknown, menuOnlyUnknown} {
		menu.selected = index
		menu.handle(confirm, b)
	}
	if d.categories() != 7 || !d.showUnknown || !d.onlyUnknown || !d.hideGames || d.showSaves || d.gamesWithSaves {
		t.Fatalf("unknown-only mode disturbed independent filters or left an incompatible filter checked: %+v", d)
	}
	for _, index := range []int{menuGames, menuGamesWithSaves, menuSaves} {
		if !menu.disabled(index, *d) {
			t.Fatalf("filter %d must be disabled", index)
		}
		menu.selected = index
		menu.handle(confirm, b)
	}
	menu.selected = menuOnlyUnknown
	menu.handle(confirm, b)
	if d.onlyUnknown || !d.hideGames || d.showSaves || d.gamesWithSaves || d.categories() != 7 {
		t.Fatal("leaving unknown-only must keep games and saves unchecked")
	}
	menu.selected = menuGames
	menu.handle(confirm, b)
	if d.hideGames || !d.showUnknown {
		t.Fatal("games should be re-enabled alongside unknown files")
	}
}
