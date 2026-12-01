package gui

import "time"

const slideDuration = 300 * time.Millisecond
const carouselDuration = 220 * time.Millisecond

var homeItems = [...]string{"Bibliotecas", "Diagnóstico", "Demonstração", "Comparação"}

var systemViews = [...]string{"Sistemas", "Pastas sem jogos", "Outras pastas"}

type libraryMenu struct {
	selected int
	folder   bool
	stage    int
	path     string
	note     string
}

const (
	menuOptions = iota
	menuScope
	menuConfirm
)

func checkbox(marked bool, label string) string {
	if marked {
		return "[x] " + label
	}
	return "[ ] " + label
}

func (m libraryMenu) entries(d demo) []string {
	switch m.stage {
	case menuScope:
		selected := "Pasta selecionada"
		if !d.selectedVisible() || d.rows[d.console].offline {
			selected += " (indisponível)"
		}
		return []string{selected, "Biblioteca inteira"}
	case menuConfirm:
		return []string{"Iniciar análise", "Cancelar"}
	}
	if m.folder {
		return []string{"Analisar pacotes compactados"}
	}
	items := make([]string, 0, menuAnalyze+1)
	for i, label := range systemViews {
		items = append(items, checkbox(d.categories()&(1<<i) != 0, label))
	}
	return append(items,
		checkbox(!d.hideGames, "Jogos"),
		"  "+checkbox(d.gamesWithSaves, "Somente jogos com saves"),
		checkbox(d.showSaves, "Mostrar saves"),
		checkbox(d.showUnknown, "Mostrar arquivos desconhecidos"),
		"  "+checkbox(d.onlyUnknown, "Somente arquivos desconhecidos"),
		"Analisar pacotes compactados")
}

const (
	menuGames = len(systemViews) + iota
	menuGamesWithSaves
	menuSaves
	menuUnknown
	menuOnlyUnknown
	menuAnalyze
)

func (m libraryMenu) disabled(index int, d demo) bool {
	if m.stage != menuOptions || m.folder {
		return false
	}
	switch index {
	case menuGames, menuSaves:
		return d.onlyUnknown
	case menuGamesWithSaves:
		return d.hideGames || d.onlyUnknown
	case menuOnlyUnknown:
		return !d.showUnknown
	default:
		return false
	}
}

func (m *libraryMenu) handle(a action, b *browser) (close bool) {
	d := &b.state
	items := m.entries(*d)
	if a == up || a == down || a == confirm {
		m.note = ""
	}
	switch a {
	case up:
		m.selected = max(0, m.selected-1)
	case down:
		m.selected = min(len(items)-1, m.selected+1)
	case back, toggleLibraryMenu, toggleFolderMenu:
		return true
	case confirm:
		switch m.stage {
		case menuScope:
			if m.selected == 0 {
				if !d.selectedVisible() || d.rows[d.console].offline {
					return false
				}
				m.path = d.rows[d.console].path
			}
			m.stage, m.selected = menuConfirm, 1
		case menuConfirm:
			if m.selected == 0 {
				b.inspectPackages(m.path)
			}
			return true
		default:
			if m.selected == len(items)-1 {
				if b.inspectUnavailable() {
					return true
				}
				if m.folder {
					m.path = d.rows[d.console].path
					m.stage, m.selected = menuConfirm, 1
				} else {
					m.stage, m.selected = menuScope, 0
				}
			} else if m.selected < len(systemViews) {
				if !d.toggleCategory(m.selected) {
					m.note = "Mantenha pelo menos uma categoria de pasta."
				}
			} else if !m.disabled(m.selected, *d) {
				switch m.selected {
				case menuGames:
					d.changeFileFilters(func() {
						d.hideGames = !d.hideGames
						if d.hideGames {
							d.gamesWithSaves = false
						}
					})
				case menuGamesWithSaves:
					d.changeFileFilters(func() { d.gamesWithSaves = !d.gamesWithSaves })
				case menuSaves:
					d.changeFileFilters(func() { d.showSaves = !d.showSaves })
				case menuUnknown:
					d.toggleUnknownFiles()
				case menuOnlyUnknown:
					d.toggleOnlyUnknown()
				}
			}
		}
	}
	return false
}

type navigation struct {
	options         Options
	browser         *browser
	demoBrowser     *browser
	picker          *folderPicker
	menu            *libraryMenu
	diagnosis       *diagnosis
	page            int
	selected        int
	inLibrary       bool
	confirmExit     bool
	exitYes         bool
	started         time.Time
	carouselStarted time.Time
	carouselFrom    float64
	contextStarted  time.Time
	contextFrom     float64
	carouselTo      int
}

func (n *navigation) handle(a action, now time.Time) (quit bool) {
	if n.confirmExit {
		switch a {
		case left:
			n.exitYes = false
		case right:
			n.exitYes = true
		case confirm:
			n.confirmExit = false
			return n.exitYes
		case back:
			n.confirmExit = false
		}
		return false
	}
	if a == cancelAnalysis && n.browser != nil && (n.browser.autoCatalog || n.browser.state.inspecting || n.browser.task != nil) {
		n.browser.cancelRefresh()
		return false
	}
	if n.inLibrary {
		if n.menu != nil {
			if n.menu.handle(a, n.browser) {
				n.menu = nil
			}
		} else if n.picker != nil {
			if a == confirm {
				switch n.picker.page {
				case pickerPrimarySettings:
					if n.picker.selected == 0 {
						n.picker.show(pickerMenu)
					} else {
						n.browser.changeRoot("")
						n.picker = nil
					}
					return false
				case pickerPreviousRoots:
					n.browser.changeRoot(n.picker.previousRoots[n.picker.selected])
					n.picker = nil
					return false
				}
			}
			switch a {
			case back:
				if n.picker.page == pickerPreviousRoots {
					n.picker.show(pickerMenu)
				} else {
					n.picker = nil
				}
			case pick:
				n.picker.handle(hiddenFolders)
			case refresh:
				if n.picker.canSelect() {
					n.browser.changeRoot(n.picker.path)
					n.picker = nil
				}
			default:
				n.picker.handle(a)
			}
		} else if a == back {
			if n.page == 1 && n.diagnosis.back() {
				return false
			}
			if n.page != 1 {
				d := &n.currentBrowser().state
				if d.expanded || d.focus == 1 {
					n.moveLibrary(d, back, now)
					return false
				}
			}
			if n.page == 0 && n.browser != nil {
				n.browser.clearSuccess()
			}
			n.slide(false, now)
		} else if n.page == 1 {
			n.diagnosis.handle(a, n.options.Diagnose, n.options.Storage, n.options.System)
		} else {
			b := n.currentBrowser()
			if a == toggleLibraryMenu && b.state.real {
				n.menu = &libraryMenu{selected: b.state.filter}
				return false
			}
			if b.state.expanded && a != left && a != cancelAnalysis {
				return false
			}
			switch a {
			case refresh:
				b.refresh()
			case toggleFolderMenu:
				if b.state.real && b.state.selectedVisible() && !b.state.rows[b.state.console].offline {
					n.menu = &libraryMenu{folder: true}
				}
			case cancelAnalysis:
				b.cancelRefresh()
			case filter:
				if b.state.real {
					b.state.setFilter((b.state.filter + 1) % len(systemViews))
				}
			case unknownFiles:
				if b.state.real {
					b.state.toggleUnknownFiles()
				}
			case pick:
				if n.page == 0 && !b.loading && !b.state.inspecting && b.state.canChangeRoot {
					n.pickLibraryFolder()
				}
			default:
				n.moveLibrary(&b.state, a, now)
			}
		}
		return false
	}
	switch a {
	case left, right:
		step := 1
		if a == left {
			step = -1
		}
		n.carouselFrom = n.carouselPosition(now)
		n.carouselTo += step
		n.carouselStarted = now
		n.selected = (n.carouselTo%len(homeItems) + len(homeItems)) % len(homeItems)
	case confirm:
		if now.Sub(n.started) < slideDuration {
			return false
		}
		switch n.selected {
		case 0:
			if n.browser == nil {
				n.browser = openBrowser(n.options)
			} else {
				n.browser.clearSuccess()
				if n.browser.state.canChangeRoot && n.browser.state.libraryRoot == "" {
					n.browser.prompt = true
				}
			}
		case 1:
			if n.options.Diagnose == nil {
				return false
			}
			if n.diagnosis == nil {
				n.diagnosis = &diagnosis{}
				n.diagnosis.load(n.options.Diagnose, n.options.Storage, n.options.System)
			}
		case 2:
			if n.demoBrowser == nil {
				n.demoBrowser = openBrowser(Options{Demo: true})
			}
		default:
			return false
		}
		n.contextStarted = time.Time{}
		n.page = n.selected
		n.slide(true, now)
	case back:
		if now.Sub(n.started) >= slideDuration {
			n.confirmExit, n.exitYes = true, false
		}
	}
	return false
}

func (n *navigation) pickLibraryFolder() {
	b := n.browser
	if b.state.libraryRoot != "" {
		n.picker = &folderPicker{page: pickerPrimarySettings}
	} else {
		n.picker = &folderPicker{previousRoots: b.previousRoots}
	}
}

func (n *navigation) promptLibraryFolder() {
	if n.inLibrary && n.page == 0 && n.picker == nil && n.menu == nil && n.browser != nil && n.browser.prompt {
		n.browser.prompt = false
		n.pickLibraryFolder()
	}
}

func (n *navigation) slide(toLibrary bool, now time.Time) {
	elapsed := now.Sub(n.started)
	n.started = now
	if elapsed < slideDuration {
		// Reverse from the current position instead of jumping to an edge.
		n.started = now.Add(elapsed - slideDuration)
	}
	n.inLibrary = toLibrary
}

// progress is zero at home and one at the library.
func (n navigation) progress(now time.Time) float64 {
	t := min(1, max(0, float64(now.Sub(n.started))/float64(slideDuration)))
	if !n.inLibrary {
		t = 1 - t
	}
	return t * t * (3 - 2*t)
}

func (n navigation) carouselPosition(now time.Time) float64 {
	if n.carouselStarted.IsZero() {
		return float64(n.carouselTo)
	}
	t := min(1, max(0, float64(now.Sub(n.carouselStarted))/float64(carouselDuration)))
	return n.carouselFrom + (float64(n.carouselTo)-n.carouselFrom)*t*t*(3-2*t)
}

const libraryContextDuration = 160 * time.Millisecond

func (n *navigation) moveLibrary(d *demo, a action, now time.Time) {
	before := d.focus
	position := n.libraryContextPosition(now, before)
	d.move(a)
	if before != d.focus {
		n.contextStarted, n.contextFrom = now, position
	}
}

func (n navigation) libraryContextPosition(now time.Time, focus int) float64 {
	target := float64(focus)
	if n.contextStarted.IsZero() {
		return target
	}
	t := min(1, max(0, float64(now.Sub(n.contextStarted))/float64(libraryContextDuration)))
	return n.contextFrom + (target-n.contextFrom)*t*t*(3-2*t)
}

func (n navigation) currentBrowser() *browser {
	if n.page == 2 {
		return n.demoBrowser
	}
	return n.browser
}

func (n navigation) hasVerticalList() bool {
	if !n.inLibrary {
		return false
	}
	if n.picker != nil {
		return n.picker.count() > 0
	}
	if n.menu != nil {
		return len(n.menu.entries(n.browser.state)) > 1
	}
	if n.page == 1 {
		_, _, total := n.diagnosis.window()
		return total > 0
	}
	d := n.currentBrowser().state
	return !d.expanded && d.selectedVisible()
}
