package gui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type pickerPage uint8

const (
	pickerMenu pickerPage = iota
	pickerDevices
	pickerDirectory
)

var pickerPlaces = [...]string{"Início", "Dispositivos"}
var errHomeUnavailable = errors.New("pasta pessoal indisponível")

type pickerVolume struct {
	name, path  string
	detail      string
	unavailable bool
}

type directoryListing struct {
	dirs    []string
	volumes []pickerVolume
	err     error
}

type folderPicker struct {
	page       pickerPage
	returnPage pickerPage
	path, base string
	selected   int
	showHidden bool
	listing    directoryListing
	loading    chan directoryListing
}

func (p *folderPicker) show(page pickerPage) {
	*p = folderPicker{page: page, showHidden: p.showHidden}
	if page == pickerDevices {
		result := make(chan directoryListing, 1)
		p.loading = result
		go func() {
			volumes, err := pickerVolumes()
			result <- directoryListing{volumes: volumes, err: err}
		}()
	}
}

func (p *folderPicker) enter(path string) {
	p.returnPage, p.base = p.page, path
	p.open(path)
}

func (p *folderPicker) open(path string) {
	p.page, p.path, p.selected = pickerDirectory, path, 0
	p.listing = directoryListing{}
	result := make(chan directoryListing, 1)
	p.loading = result
	go func() {
		entries, err := os.ReadDir(path)
		listing := directoryListing{err: err}
		for _, entry := range entries {
			if entry.IsDir() {
				listing.dirs = append(listing.dirs, entry.Name())
			}
		}
		result <- listing
	}()
}

func (p *folderPicker) poll() {
	select {
	case p.listing = <-p.loading:
		p.loading = nil
	default:
	}
}

func (p folderPicker) visibleDirs() []string {
	if p.showHidden {
		return p.listing.dirs
	}
	var visible []string
	for _, dir := range p.listing.dirs {
		if !strings.HasPrefix(dir, ".") {
			visible = append(visible, dir)
		}
	}
	return visible
}

func (p folderPicker) count() int {
	switch p.page {
	case pickerMenu:
		return len(pickerPlaces)
	case pickerDevices:
		return len(p.listing.volumes)
	default:
		return len(p.visibleDirs())
	}
}

func (p folderPicker) canAdd() bool {
	return p.page == pickerDirectory && p.loading == nil && p.listing.err == nil
}

func (p *folderPicker) handle(a action) {
	switch {
	case a == hiddenFolders && p.page == pickerDirectory:
		p.showHidden = !p.showHidden
		p.selected = 0
	case a == left:
		switch p.page {
		case pickerDevices:
			p.show(pickerMenu)
		case pickerDirectory:
			parent := filepath.Dir(p.path)
			if p.path == p.base || parent == p.path {
				p.show(p.returnPage)
			} else {
				p.open(parent)
			}
		}
	case a == up && p.selected > 0:
		p.selected--
	case a == down && p.selected+1 < p.count():
		p.selected++
	case (a == confirm || a == right) && p.count() > 0:
		switch p.page {
		case pickerMenu:
			if p.selected == 1 {
				p.show(pickerDevices)
			} else if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
				p.enter(home)
			} else {
				p.listing.err = errHomeUnavailable
			}
		case pickerDevices:
			volume := p.listing.volumes[p.selected]
			if !volume.unavailable {
				p.enter(volume.path)
			}
		case pickerDirectory:
			p.open(filepath.Join(p.path, p.visibleDirs()[p.selected]))
		}
	}
}
