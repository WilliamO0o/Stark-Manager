package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/systems"
	"testing"
	"testing/fstest"
)

func TestPersistGUIRootsOutsideLibraries(t *testing.T) {
	base := t.TempDir()
	a, b := filepath.Join(base, "EASY ROMS"), filepath.Join(base, "EEROMS")
	roots := []string{a, b}
	root := fstest.MapFS{
		"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")},
		"etc/fstab":           {},
	}
	for _, dir := range roots {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "config"))
	if err := saveGUIRoots(root, roots, roots); err != nil {
		t.Fatal(err)
	}
	if got, err := readGUIRoots(); err != nil || !reflect.DeepEqual(got, roots) {
		t.Fatalf("saved roots: %v (%v)", got, err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(a, "config"))
	if err := saveGUIRoots(root, roots, roots); err == nil {
		t.Fatal("allowed configuration inside a selected library")
	}
	if _, err := os.Stat(filepath.Join(a, "config")); !os.IsNotExist(err) {
		t.Fatalf("configuration directory should not exist: %v", err)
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
