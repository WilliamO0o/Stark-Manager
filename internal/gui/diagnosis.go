package gui

import (
	"fmt"
	"strings"
)

var diagnosticTabs = [...]string{"Sistema", "Armazenamento", "Catálogo"}

const storagePageSize = 4
const diagnosticPageSize = 16

type diagnosticPage struct {
	lines []string
	cards []StorageCard
}

type diagnosticLevel struct {
	cards  []StorageCard
	cursor int
	title  string
}

type diagnosis struct {
	tab, scroll, cursor int
	diagnosticPage
	loading chan diagnosticPage
	parents []diagnosticLevel
	title   string
}

func (d *diagnosis) load(read func(int) string, storage, system func() []StorageCard) {
	tab := d.tab
	d.scroll, d.cursor, d.diagnosticPage, d.parents, d.title = 0, 0, diagnosticPage{}, nil, ""
	result := make(chan diagnosticPage, 1)
	d.loading = result
	go func() {
		switch {
		case tab == 0 && system != nil:
			result <- diagnosticPage{cards: system()}
		case tab == 1 && storage != nil:
			result <- diagnosticPage{cards: storage()}
		default:
			var lines []string
			for _, line := range strings.Split(strings.TrimRight(read(tab), "\n"), "\n") {
				lines = append(lines, textLines(line, 81)...)
			}
			result <- diagnosticPage{lines: lines}
		}
	}()
}

func (d *diagnosis) poll() {
	select {
	case d.diagnosticPage = <-d.loading:
		d.loading = nil
	default:
	}
}

func (d diagnosis) window() (start, end, total int) {
	if d.cards != nil {
		start, end = listWindow(d.cursor, len(d.cards), storagePageSize)
		return start, end, len(d.cards)
	}
	return d.scroll, min(d.scroll+diagnosticPageSize, len(d.lines)), len(d.lines)
}

func (d *diagnosis) back() bool {
	if len(d.parents) == 0 {
		return false
	}
	last := len(d.parents) - 1
	parent := d.parents[last]
	d.cards, d.cursor, d.title = parent.cards, parent.cursor, parent.title
	d.parents = d.parents[:last]
	return true
}

func (d *diagnosis) handle(a action, read func(int) string, storage, system func() []StorageCard) {
	switch a {
	case confirm:
		if d.tab == 1 && d.cursor < len(d.cards) {
			card := d.cards[d.cursor]
			if len(card.Children) > 0 {
				d.parents = append(d.parents, diagnosticLevel{d.cards, d.cursor, d.title})
				d.cards, d.cursor, d.title = card.Children, 0, card.Title
			}
		}
	case left, right:
		if len(d.parents) > 0 {
			if a == left {
				d.back()
			}
			return
		}
		delta := 1
		if a == left {
			delta = -1
		}
		d.tab = wrap(d.tab+delta, len(diagnosticTabs))
		d.load(read, storage, system)
	case up, down:
		delta := 1
		if a == up {
			delta = -1
		}
		if d.cards != nil {
			d.cursor = min(max(0, d.cursor+delta), max(0, len(d.cards)-1))
		} else {
			d.scroll = min(max(0, d.scroll+delta), max(0, len(d.lines)-diagnosticPageSize))
		}
	}
}

func listWindow(selected, total, pageSize int) (int, int) {
	start := max(0, selected-pageSize+1)
	return start, min(total, start+pageSize)
}

func listPosition(start, end, total int) string {
	return fmt.Sprintf("Itens %d-%d de %d", start+1, end, total)
}
