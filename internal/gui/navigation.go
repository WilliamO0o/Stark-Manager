package gui

import "time"

const slideDuration = 300 * time.Millisecond
const carouselDuration = 220 * time.Millisecond

var homeItems = [...]string{"Bibliotecas", "Diagnóstico", "Demonstração", "Comparação"}

var systemViews = [...]string{"Sistemas", "Pastas sem jogos", "Auxiliares"}

type libraryMenu struct {
	selected int
	folder   bool
}

func (m *libraryMenu) handle(a action, b *browser) (close bool) {
	if m.folder {
		switch a {
		case confirm:
			b.refresh()
			return true
		case back, toggleFolderMenu:
			return true
		}
		return false
	}
	switch a {
	case up:
		m.selected = max(0, m.selected-1)
	case down:
		m.selected = min(len(systemViews)+1, m.selected+1)
	case confirm:
		switch m.selected {
		case len(systemViews):
			b.state.toggleUnknownFiles()
		case len(systemViews) + 1:
			b.refreshAll()
			return true
		default:
			b.state.setFilter(m.selected)
		}
	case back, toggleLibraryMenu:
		return true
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
	started         time.Time
	carouselStarted time.Time
	carouselFrom    float64
	carouselTo      int
}

func (n *navigation) handle(a action, now time.Time) (quit bool) {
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
						n.picker = homeFolderPicker()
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
			if n.page != 1 && n.currentBrowser().state.expanded {
				n.currentBrowser().state.expanded = false
				return false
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
				if b.canRefreshFolder() {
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
				if n.page == 0 && !b.loading && b.state.canChangeRoot {
					n.pickLibraryFolder()
				}
			default:
				b.state.move(a)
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
			} else if n.browser.state.canChangeRoot && n.browser.state.libraryRoot == "" {
				n.browser.prompt = true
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
		n.page = n.selected
		n.slide(true, now)
	case back:
		return now.Sub(n.started) >= slideDuration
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
		return !n.menu.folder
	}
	if n.page == 1 {
		_, _, total := n.diagnosis.window()
		return total > 0
	}
	d := n.currentBrowser().state
	return !d.expanded && d.selectedVisible()
}
