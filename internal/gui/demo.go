// Package gui contains the library browser and fictional demo and its platform renderer.
package gui

import (
	"fmt"
	"path/filepath"
	"time"
)

type game struct {
	title, source, code, path string
	related                   int
}
type console struct {
	name                                                   string
	games, unknown                                         []game
	total, gameSize, saveSize                              string
	auxiliary, console, empty, offline, sizeChecked        bool
	system, path, origin, state, counts, details, cachedAt string
}

var consoles = []console{
	{name: "Super Nintendo", games: []game{{title: "Lunar Relay", source: "Backup local A", code: "LR"}, {title: "Copper Valley", source: "Backup local A", code: "CV"}, {title: "Cloud Circuit", source: "Backup local B", code: "CC"}}},
	{name: "Game Boy Advance", games: []game{{title: "Pocket Atlas", source: "Backup local B", code: "PA"}, {title: "Signal Run", source: "Backup local A", code: "SR"}}},
	{name: "PlayStation", games: []game{{title: "Northbound", source: "Backup local B", code: "NB"}, {title: "Echo Station", source: "Backup local A", code: "ES"}}},
}

type action uint8

const (
	up action = iota + 1
	down
	left
	right
	confirm
	back
	refresh
	pick
	origin
	filter
	unknownFiles
	cancelAnalysis
	hiddenFolders
)

type demo struct {
	measurementStatus                 string
	console, game, focus              int
	real, busy                        bool
	rows                              []console
	status, note, origin              string
	activePath                        string
	started                           time.Time
	cancelling, showUnknown, expanded bool
	filter                            int
	selection                         map[originView]originSelection
}

func (d demo) items() []console {
	if d.real {
		return d.rows
	}
	return consoles
}

func (d demo) rowVisible(row console) bool {
	if !d.real {
		return true
	}
	if d.origin != "" && row.rootPath() != d.origin {
		return false
	}
	empty := row.console && row.empty
	switch d.filter {
	case 1:
		return empty
	case 2:
		return row.auxiliary
	default:
		return !empty && !row.auxiliary
	}
}

func (d demo) actionHint() string {
	hint := "B/Esc: Início"
	if d.selectedVisible() {
		row := d.items()[d.console]
		if len(d.fileItems(row)) != 0 {
			if d.focus == 0 {
				hint = "A/Enter: arquivos | " + hint
			} else {
				hint = "A/Enter: detalhes | " + hint
			}
		}
		if d.real && !d.busy && !row.offline && row.system != "" {
			hint += " | R/X: analisar"
		}
	}
	if d.activePath != "" && !d.cancelling {
		hint += " | C/Start: cancelar análise"
	}
	return hint
}

func (d demo) selectedVisible() bool {
	rows := d.items()
	return d.console >= 0 && d.console < len(rows) && d.rowVisible(rows[d.console])
}

func (d *demo) ensureVisible() {
	if d.selectedVisible() {
		return
	}
	d.console, d.game, d.focus, d.expanded = -1, 0, 0, false
	for i, row := range d.items() {
		if d.rowVisible(row) {
			d.console = i
			break
		}
	}
}

func (d demo) fileItems(row console) []game {
	if d.real && d.showUnknown {
		return row.unknown
	}
	return row.games
}

func (d *demo) move(a action) (quit bool) {
	d.normalizeDemoSelection()
	rows := d.items()
	if d.expanded && a != left && a != back {
		return false
	}
	switch a {
	case back, left:
		if d.expanded {
			d.expanded = false
		} else if d.focus > 0 {
			d.focus--
		} else if a == back {
			return true
		}
	case confirm, right:
		if d.selectedVisible() {
			files := d.fileItems(rows[d.console])
			switch {
			case d.focus == 0 && len(files) > 0:
				d.focus = 1
			case d.focus == 1 && a == confirm && d.game < len(files):
				d.expanded = true
			}
		}
	case up, down:
		delta := 1
		if a == up {
			delta = -1
		}
		switch d.focus {
		case 0:
			if d.selectedVisible() {
				for range len(rows) {
					d.console = wrap(d.console+delta, len(rows))
					if d.rowVisible(rows[d.console]) {
						break
					}
				}
			}
			d.game = 0
		case 1:
			if !d.selectedVisible() {
				return false
			}
			if n := len(d.fileItems(rows[d.console])); n > 0 {
				d.game = wrap(d.game+delta, n)
			}
		}
	}
	return false
}

func wrap(value, length int) int { return (value + length) % length }

func simulation(elapsed time.Duration) (string, int) {
	pct := int(elapsed/(140*time.Millisecond)) % 115
	switch {
	case pct < 25:
		return "Catalogando consoles", pct
	case pct < 75:
		return "Indexando jogos ficticios", pct
	case pct < 100:
		return "Montando resumo", pct
	default:
		return "Concluida", 100
	}
}

func (row console) rootPath() string {
	if row.system == "" {
		return row.path
	}
	return filepath.Dir(row.path)
}

type originView struct {
	path   string
	filter int
}

type originSelection struct {
	path        string
	game, focus int
}

func (d demo) originPaths() []string {
	seen := make(map[string]bool)
	var paths []string
	for _, row := range d.rows {
		path := row.rootPath()
		if path != "" && !seen[path] {
			paths = append(paths, path)
			seen[path] = true
		}
	}
	return paths
}

func (d demo) originLabel() string {
	if d.origin == "" {
		return "Todas as origens"
	}
	paths := d.originPaths()
	for i, path := range paths {
		if path == d.origin {
			return fmt.Sprintf("Origem %d de %d - %s", i+1, len(paths), filepath.Base(path))
		}
	}
	return filepath.Base(d.origin)
}

func (d *demo) rememberSelection() {
	if !d.real || !d.selectedVisible() {
		return
	}
	if d.selection == nil {
		d.selection = make(map[originView]originSelection)
	}
	d.selection[originView{d.origin, d.filter}] = originSelection{d.rows[d.console].path, d.game, d.focus}
}

func (d *demo) restoreSelection() {
	d.console, d.game, d.focus, d.expanded = -1, 0, 0, false
	saved := d.selection[originView{d.origin, d.filter}]
	for i, row := range d.rows {
		if row.path == saved.path && d.rowVisible(row) {
			d.console, d.game, d.focus = i, min(saved.game, max(0, len(d.fileItems(row))-1)), saved.focus
			break
		}
	}
	d.ensureVisible()
}

func (d *demo) normalizeDemoSelection() {
	if d.real {
		return
	}
	d.ensureVisible()
	if !d.selectedVisible() {
		return
	}
	games := d.items()[d.console].games
	d.game = min(max(0, d.game), max(0, len(games)-1))
	if len(games) == 0 || d.focus < 0 || d.focus > 1 {
		d.focus, d.expanded = 0, false
	}
}

func (d *demo) nextOrigin() {
	if !d.real {
		// Demo games have illustrative origins, not selectable library roots.
		d.origin = ""
		d.normalizeDemoSelection()
		return
	}
	d.rememberSelection()
	paths := d.originPaths()
	previous := d.origin
	d.origin = ""
	if previous == "" && len(paths) > 0 {
		d.origin = paths[0]
	} else {
		for i, path := range paths {
			if path == previous && i+1 < len(paths) {
				d.origin = paths[i+1]
				break
			}
		}
	}
	d.restoreSelection()
}
