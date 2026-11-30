package main

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/gui"
	"github.com/WilliamO0o/Stark-Manager/internal/systems"
)

type guiFixtureFS struct {
	local  string
	system fstest.MapFS
}

func (f guiFixtureFS) Open(name string) (fs.File, error) {
	if local := "/" + name; local == f.local || strings.HasPrefix(local, f.local+"/") {
		return os.Open(local)
	}
	return f.system.Open(name)
}

func TestGUILibraryMigrationAndRemovalPreserveFiles(t *testing.T) {
	base := t.TempDir()
	a, b := filepath.Join(base, "EASY ROMS"), filepath.Join(base, "EEROMS")
	invalid := filepath.Join(base, "Only support")
	config, cache := filepath.Join(base, "config"), filepath.Join(base, "cache")
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CACHE_HOME", cache)
	root := guiFixtureFS{base, fstest.MapFS{
		"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")},
		"etc/fstab":           {},
	}}
	loadOptions := func() gui.Options {
		var options gui.Options
		configureGUI(&options, root, "", false)
		return options
	}
	for _, dir := range []string{filepath.Join(a, "snes"), filepath.Join(b, "gba"),
		filepath.Join(invalid, "tools"), filepath.Join(invalid, "custom"), filepath.Join(cache, "stark-manager"),
		filepath.Join(config, "stark-manager")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if view := loadOptions().Load(); !view.Select || view.Root != "" || len(view.Inventory.Folders) != 0 {
		t.Fatalf("first run should request a folder: %+v", view)
	}
	legacy, err := guiRootsFile()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	one, _ := json.Marshal([]string{a})
	write(legacy, one)
	view := loadOptions().Load()
	if view.Root != a || view.Select || len(view.Inventory.Folders) != 1 || view.Inventory.Folders[0].System != "snes" {
		t.Fatalf("single legacy root was not reused: %+v", view)
	}
	roots, _ := json.Marshal([]string{a, b})
	write(legacy, roots)
	options := loadOptions()
	if view := options.Load(); !view.Select || view.Root != "" || !reflect.DeepEqual(view.PreviousRoots, []string{a, b}) || len(view.Inventory.Folders) != 0 {
		t.Fatalf("multiple legacy roots should require a choice: %+v", view)
	}
	rom := filepath.Join(b, "gba", "game.gba")
	marker := filepath.Join(cache, "stark-manager", "existing-inventory")
	write(rom, []byte("fictional rom"))
	write(marker, []byte("existing cache"))
	view, err = options.ChangeRoot(b)
	if err != nil || view.Root != b || len(view.Inventory.Folders) != 1 || view.Inventory.Folders[0].System != "gba" {
		t.Fatalf("selected legacy root: %+v (%v)", view, err)
	}
	if _, err = options.ChangeRoot(invalid); err == nil || !strings.Contains(err.Error(), "sem sistemas conhecidos") {
		t.Fatalf("accepted a folder without known systems: %v", err)
	}
	if _, err = options.ChangeRoot(filepath.Join(base, "missing")); err == nil || !strings.Contains(err.Error(), "não foi possível ler") {
		t.Fatalf("accepted an unreadable folder: %v", err)
	}
	if view = loadOptions().Load(); view.Root != b || view.Select {
		t.Fatalf("invalid replacements should preserve the saved root: %+v", view)
	}
	var temporary gui.Options
	configureGUI(&temporary, root, a, false)
	if view = temporary.Load(); view.Root != a || temporary.ChangeRoot != nil || len(view.Inventory.Folders) != 1 {
		t.Fatalf("development root did not stay separate: %+v", view)
	}
	if view = loadOptions().Load(); view.Root != b {
		t.Fatalf("development root replaced saved root: %+v", view)
	}
	if view, err = options.ChangeRoot(a); err != nil || view.Root != a || len(view.Inventory.Folders) != 1 || view.Inventory.Folders[0].System != "snes" {
		t.Fatalf("replacement did not switch to just the new system list: %+v (%v)", view, err)
	}
	if view, err = options.ChangeRoot(""); err != nil || !view.Select || view.Root != "" {
		t.Fatalf("removing the selected path: %+v (%v)", view, err)
	}
	if view = loadOptions().Load(); !view.Select || view.Root != "" || len(view.PreviousRoots) != 0 {
		t.Fatalf("removal should not reactivate legacy roots: %+v", view)
	}
	for name, want := range map[string][]byte{legacy: roots, rom: []byte("fictional rom"), marker: []byte("existing cache")} {
		if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s changed: %q (%v)", name, got, err)
		}
	}
}

func TestPersistGUIPrimaryOutsideLibrary(t *testing.T) {
	folder := t.TempDir()
	config := filepath.Join(folder, "config")
	t.Setenv("XDG_CONFIG_HOME", config)
	if err := saveGUIPrimary(fstest.MapFS{}, folder, ""); err == nil {
		t.Fatal("allowed configuration inside the selected library")
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Fatalf("configuration directory should not exist: %v", err)
	}
}

func TestGUIModesDoNotCombineLibraryRoots(t *testing.T) {
	for _, args := range [][]string{
		{"--root", "a", "--root", "b"},
		{"--k36", "--root", "a"},
		{"--demo", "--k36"},
	} {
		if result := runGUI(args, io.Discard, io.Discard); result != 2 {
			t.Errorf("%v returned %d, want usage error", args, result)
		}
	}
}

func TestGUICatalogDistinguishesMissingAndConfigured(t *testing.T) {
	var out strings.Builder
	writeGUICatalog(&out, systems.Report{CatalogStatus: "missing"})
	if !strings.Contains(out.String(), "es_systems.cfg não foi encontrado neste sistema") ||
		!strings.Contains(out.String(), "Comparação indeterminada") || strings.Contains(out.String(), "0 entradas") || strings.Contains(out.String(), "Pastas observadas: 0") {
		t.Fatal(out.String())
	}
	out.Reset()
	writeGUICatalog(&out, systems.Report{CatalogStatus: "ok", Catalogs: []systems.Catalog{{
		Path: "/etc/emulationstation/es_systems.cfg", Status: "ok",
		Systems: []systems.System{{Name: "gb", FullName: "Game Boy", Path: "/roms/gb", Extension: ".gb .zip"}},
	}}})
	for _, want := range []string{"distinta do inventário", "Game Boy (gb)", "Caminho: /roms/gb", "Extensões: .gb .zip"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in %s", want, out.String())
		}
	}
}
