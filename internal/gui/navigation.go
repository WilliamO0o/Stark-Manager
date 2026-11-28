package gui

import "time"

const slideDuration = 300 * time.Millisecond
const carouselDuration = 220 * time.Millisecond

var homeItems = [...]string{"Bibliotecas", "Diagnóstico", "Demonstração", "Comparação"}

type navigation struct {
	options         Options
	browser         *browser
	demoBrowser     *browser
	picker          *folderPicker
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
		if n.picker != nil {
			switch a {
			case back:
				n.picker = nil
			case pick:
				n.picker.handle(hiddenFolders)
			case refresh:
				if n.picker.canAdd() {
					n.browser.addRoot(n.picker.path)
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
			if b.state.expanded && a != left && a != cancelAnalysis {
				return false
			}
			switch a {
			case refresh:
				b.refresh()
			case cancelAnalysis:
				b.cancelRefresh()
			case filter:
				if b.state.real {
					b.state.rememberSelection()
					b.state.filter = (b.state.filter + 1) % 3
					b.state.restoreSelection()
				}
			case unknownFiles:
				if b.state.real {
					b.state.showUnknown = !b.state.showUnknown
					b.state.game = 0
					if b.state.selectedVisible() && len(b.state.fileItems(b.state.rows[b.state.console])) == 0 {
						b.state.focus = 0
					}
				}
			case pick:
				if !b.state.busy && n.options.AddRoot != nil && b.state.real {
					n.picker = &folderPicker{}
				}
			case origin:
				b.state.nextOrigin()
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
	if n.page == 1 {
		_, _, total := n.diagnosis.window()
		return total > 0
	}
	d := n.currentBrowser().state
	return !d.expanded && d.selectedVisible()
}
