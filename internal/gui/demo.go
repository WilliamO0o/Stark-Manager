// Package gui contains the library browser and fictional demo and its platform renderer.
package gui

import "time"

type game struct {
	title, source, code, path, label string
	related                          int
}
type console struct {
	name                                                      string
	games, unknown, files                                     []game
	total, gameSize, saveSize                                 string
	auxiliary, console, empty, offline, pending, unidentified bool
	withGames, withoutGames                                   bool
	system, path, origin, state, counts, details, cachedAt    string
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
	filter
	unknownFiles
	cancelAnalysis
	hiddenFolders
	toggleLibraryMenu
	toggleFolderMenu
)

type demo struct {
	libraryRoot                       string
	canChangeRoot                     bool
	console, game, focus              int
	real, busy                        bool
	rows                              []console
	status, note                      string
	activePath                        string
	started                           time.Time
	cancelling, showUnknown, expanded bool
	filter                            int
	selection                         map[int]librarySelection
	catalogIndex, catalogTotal        int
	verified, fileTotal               int
}

func (d demo) items() []console {
	if d.real {
		return d.rows
	}
	return consoles
}

func (row console) otherFolder() bool {
	return row.auxiliary || row.unidentified || row.system == "ports"
}

func (d demo) rowVisible(row console) bool {
	if !d.real {
		return true
	}
	switch d.filter {
	case 1:
		return row.withoutGames
	case 2:
		return row.otherFolder()
	default:
		return !row.withoutGames && !row.otherFolder()
	}
}

func (d demo) folderCounts() (withGames, withoutGames, other, total int) {
	for _, row := range d.rows {
		if row.system == "" {
			continue
		}
		total++
		switch {
		case row.otherFolder():
			other++
		case !row.offline && row.withGames:
			withGames++
		case !row.offline && row.withoutGames:
			withoutGames++
		}
	}
	return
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
			hint += " | R/X: atualizar"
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
	if row.files != nil {
		return row.files
	}
	return row.games
}

func (d *demo) setFilter(view int) {
	if d.filter != view {
		d.rememberSelection()
		d.filter = view
		d.restoreSelection()
	}
}

func (d *demo) toggleUnknownFiles() {
	d.showUnknown = !d.showUnknown
	d.game, d.expanded = 0, false
	if d.selectedVisible() && len(d.fileItems(d.rows[d.console])) == 0 {
		d.focus = 0
	}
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

type librarySelection struct {
	path        string
	game, focus int
}

func (d demo) libraryLabel() string {
	if d.libraryRoot == "" {
		return "Biblioteca"
	}
	return "Biblioteca: " + d.libraryRoot
}

func (d *demo) rememberSelection() {
	if !d.real || !d.selectedVisible() {
		return
	}
	if d.selection == nil {
		d.selection = make(map[int]librarySelection)
	}
	d.selection[d.filter] = librarySelection{d.rows[d.console].path, d.game, d.focus}
}

func (d *demo) restoreSelection() {
	d.console, d.game, d.focus, d.expanded = -1, 0, 0, false
	saved := d.selection[d.filter]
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
