package gui

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPickerListsDirectoriesAndMovesToParent(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"EASY ROMS", "EEROMS"} {
		if err := os.Mkdir(filepath.Join(base, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "ignored.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var picker folderPicker
	picker.open(base)
	wait := func() {
		t.Helper()
		for until := time.Now().Add(time.Second); picker.loading != nil && time.Now().Before(until); {
			picker.poll()
			time.Sleep(time.Millisecond)
		}
		if picker.loading != nil || picker.listing.err != nil {
			t.Fatalf("directory could not be read: %+v", picker)
		}
	}
	wait()
	if len(picker.listing.dirs) != 2 || picker.listing.dirs[0] != "EASY ROMS" {
		t.Fatalf("unexpected list: %v", picker.listing.dirs)
	}
	picker.handle(down)
	picker.handle(confirm)
	wait()
	if picker.path != filepath.Join(base, "EEROMS") {
		t.Fatalf("entered %q", picker.path)
	}
	picker.handle(left)
	wait()
	if picker.path != base {
		t.Fatalf("parent: %q", picker.path)
	}
}

func TestPickerStartsWithPlacesAndPreservesUTF8(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	name := "Coleção — Ac\u0327a\u0303o"
	want := filepath.Join(home, name)
	if err := os.Mkdir(want, 0700); err != nil {
		t.Fatal(err)
	}
	var picker folderPicker
	wait := func() {
		t.Helper()
		for end := time.Now().Add(time.Second); picker.loading != nil && time.Now().Before(end); {
			picker.poll()
			time.Sleep(time.Millisecond)
		}
		if picker.loading != nil || picker.listing.err != nil {
			t.Fatalf("listing: %+v", picker)
		}
	}
	if picker.count() != 2 || picker.canSelect() || picker.path != "" {
		t.Fatal("picker should start in the places menu")
	}
	picker.handle(confirm)
	wait()
	if picker.path != home || len(picker.listing.dirs) != 1 {
		t.Fatalf("home listing: %+v", picker)
	}
	picker.handle(confirm)
	wait()
	if picker.path != want || !picker.canSelect() {
		t.Fatalf("path was changed before opening: %+v", picker)
	}
	picker.handle(left)
	wait()
	picker.handle(left)
	if picker.page != pickerMenu || picker.canSelect() {
		t.Fatal("left from home should return to places")
	}
	picker.page = pickerDevices
	picker.listing.volumes = []pickerVolume{{name: "Volume", path: home}}
	picker.handle(confirm)
	wait()
	picker.handle(left)
	if picker.page != pickerDevices || picker.canSelect() {
		t.Fatal("left from the volume root should return to devices")
	}
}

func TestPickerHiddenToggleKeepsRealName(t *testing.T) {
	base := t.TempDir()
	const hidden = ".Trash-1000"
	for _, name := range []string{hidden, "EASYROMS"} {
		if err := os.Mkdir(filepath.Join(base, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	var p folderPicker
	p.open(base)
	select {
	case p.listing = <-p.loading:
		p.loading = nil
	case <-time.After(time.Second):
		t.Fatal("directory listing did not complete")
	}
	if p.count() != 1 || p.visibleDirs()[0] != "EASYROMS" {
		t.Fatalf("hidden entries shown by default: %v", p.visibleDirs())
	}
	p.handle(hiddenFolders)
	if p.count() != 2 || p.visibleDirs()[0] != hidden {
		t.Fatalf("toggle did not show hidden folder: %v", p.visibleDirs())
	}
	p.handle(confirm)
	if p.path != filepath.Join(base, hidden) {
		t.Fatalf("selected path changed: %s", p.path)
	}
	p.handle(left)
	p.handle(hiddenFolders)
	if p.showHidden {
		t.Fatal("hidden folder toggle did not turn off")
	}
}
