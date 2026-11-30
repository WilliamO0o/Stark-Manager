package gui

import (
	"testing"
	"time"
)

func TestDemoNavigation(t *testing.T) {
	var d demo
	d.move(up)
	if d.console != len(consoles)-1 {
		t.Fatal("console navigation should wrap")
	}
	d.move(confirm)
	d.move(down)
	if d.focus != 1 || d.game != 1 {
		t.Fatal("confirm should select the game list")
	}
	d.move(confirm)
	if !d.expanded || d.move(back) || d.expanded || d.focus != 1 {
		t.Fatal("detail should go back to games")
	}
	if d.move(back) || !d.move(back) {
		t.Fatal("back should exit only at the console list")
	}
}

func TestSimulation(t *testing.T) {
	for _, test := range []struct {
		at    time.Duration
		label string
		pct   int
	}{
		{0, "Catalogando consoles", 0},
		{7 * time.Second, "Indexando jogos ficticios", 50},
		{12 * time.Second, "Montando resumo", 85},
		{14 * time.Second, "Concluida", 100},
		{16100 * time.Millisecond, "Catalogando consoles", 0},
	} {
		stage, pct := simulation(test.at)
		if stage != test.label || pct != test.pct {
			t.Errorf("%s: %s %d", test.at, stage, pct)
		}
	}
}

func TestDemoSelectionDoesNotUseRealRows(t *testing.T) {
	valid := demo{console: 1, game: 1, focus: 1}
	valid.rememberSelection()
	valid.normalizeDemoSelection()
	if valid.console != 1 || valid.game != 1 || valid.focus != 1 || valid.selection != nil {
		t.Fatalf("demo selection changed: %+v", valid)
	}
	for _, state := range []demo{{console: -1, game: -1, focus: 1}, {console: 99, game: 99, expanded: true}} {
		state.normalizeDemoSelection()
		if !state.selectedVisible() || state.game != 0 || state.focus != 0 || state.expanded {
			t.Fatalf("invalid selection not normalized: %+v", state)
		}
	}
}

func TestDemoSelectionWithEmptyItems(t *testing.T) {
	old := consoles
	t.Cleanup(func() { consoles = old })
	consoles = nil
	d := demo{console: 1, game: 1, focus: 1}
	d.rememberSelection()
	d.normalizeDemoSelection()
	d.move(down)
	if d.selectedVisible() || d.console != -1 || d.focus != 0 {
		t.Fatalf("empty demo has a selected row: %+v", d)
	}
}
