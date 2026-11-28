package library_test

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestCompareLocalBackups(t *testing.T) {
	base := t.TempDir()
	left, right := filepath.Join(base, "EASY ROMS"), filepath.Join(base, "EEROMS")
	var packed bytes.Buffer
	w := zip.NewWriter(&packed)
	member, err := w.Create("Renamed.sfc")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = member.Write([]byte("zip ROM")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		filepath.Join(left, "snes", "Original.sfc"):       []byte("zip ROM"),
		filepath.Join(right, "snes", "Compressed.zip"):    packed.Bytes(),
		filepath.Join(left, "snes", "Unpacked.sfc"):       []byte("fictional ROM payload\n"),
		filepath.Join(right, "snes", "Collection.7z"):     read7zFixture(t, "snes-index.7z"),
		filepath.Join(left, "snes", "Game (USA).sfc"):     []byte("version 1"),
		filepath.Join(right, "snes", "Game (Europe).sfc"): []byte("version 2"),
		filepath.Join(left, "snes", "Left.sfc"):           []byte("left only"),
		filepath.Join(right, "snes", "Right.sfc"):         []byte("right only"),
		filepath.Join(left, "snes", "Game.srm"):           []byte("save"),
		filepath.Join(right, "snes", "Game.srm"):          []byte("different save"),
		filepath.Join(right, "snes", "Game.m3u"):          []byte("Game (Disc 1).cue"),
		filepath.Join(right, "ports", "Launch.sh"):        []byte("#!/bin/sh\nexit 1"),
	}
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	storage := diagnostic.CollectStorage(fstest.MapFS{"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")}}, nil)
	cache := library.Cache{Dir: filepath.Join(base, "cache")}
	options := library.UpdateOptions{Cache: &cache, VolumeID: func(*diagnostic.Mount) string { return "fixture-volume" }}
	source := &comparisonFS{FS: os.DirFS("/")}
	run := func() library.Comparison {
		report, err := library.Compare(source, storage, os.Lstat, left, right, options)
		if err != nil {
			t.Fatal(err)
		}
		return report
	}
	report := run()
	if !report.Complete || len(report.Systems) != 2 {
		t.Fatalf("comparison: %+v", report)
	}
	s := report.Systems[1]
	if s.Name != "snes" || len(s.Shared) != 2 || len(s.LeftOnly) != 2 || len(s.RightOnly) != 3 || len(s.TitleMatches) != 1 || len(s.Multidisc) != 1 {
		t.Fatalf("ROM comparison: %+v", s)
	}
	if len(s.Auxiliary) != 2 || len(s.Auxiliary[0].Shared) != 1 || s.Auxiliary[0].Category != "saves" ||
		report.Systems[0].Auxiliary[0].Category != "launcher" {
		t.Fatalf("auxiliary comparisons: %+v", report.Systems)
	}
	source.opens = nil
	second := run()
	if len(second.Systems[1].Shared) != 2 {
		t.Fatal("cached hashes missing")
	}
	for _, opened := range source.opens {
		if strings.HasPrefix("/"+opened, left+"/") || strings.HasPrefix("/"+opened, right+"/") {
			t.Fatalf("cached comparison reopened %s", opened)
		}
	}
	for name, expected := range files {
		got, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(got, expected) {
			t.Fatalf("source changed: %s (%v)", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(right, "snes", "Broken.zip"), []byte("invalid zip"), 0600); err != nil {
		t.Fatal(err)
	}
	incomplete := run()
	if incomplete.Complete || len(incomplete.Inventory.Pending) == 0 || len(incomplete.Systems[1].Shared) != 2 {
		t.Fatalf("incomplete comparison lost verified results: %+v", incomplete)
	}
	added := filepath.Join(right, "snes", "New.sfc")
	if err := os.WriteFile(added, []byte("new bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	run()
	source.opens = nil
	run()
	for _, opened := range source.opens {
		if "/"+opened == added {
			t.Fatal("valid hashes not reused while another package remained invalid")
		}
	}
	if err := os.WriteFile(added, []byte("changed ROM bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	source.opens = nil
	run()
	found := false
	for _, opened := range source.opens {
		found = found || "/"+opened == added
	}
	if !found {
		t.Fatal("size change failed to invalidate the cached hash")
	}

}

type comparisonFS struct {
	fs.FS
	opens []string
}

func (f *comparisonFS) Open(name string) (fs.File, error) {
	f.opens = append(f.opens, name)
	return f.FS.Open(name)
}
func (f *comparisonFS) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(f.FS, name) }
