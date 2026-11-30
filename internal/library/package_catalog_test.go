package library_test

import (
	"archive/zip"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

type archiveProbe struct {
	fs.FS
	opened []string
}

func (p *archiveProbe) Open(name string) (fs.File, error) {
	if library.IsCatalogPackage(name) {
		p.opened = append(p.opened, filepath.Base(name))
	}
	return p.FS.Open(name)
}

func TestPackageAnalysisCancellationReuseAndRemoval(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "snes")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	writeZip := func(name, member string) {
		t.Helper()
		out, err := os.Create(filepath.Join(folder, name))
		if err != nil {
			t.Fatal(err)
		}
		archive := zip.NewWriter(out)
		if _, err := archive.Create(member); err != nil {
			t.Fatal(err)
		}
		if err := archive.Close(); err != nil {
			t.Fatal(err)
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
	}
	writeZip("a.zip", "game.sfc")
	writeZip("b.zip", "game.sfc")
	probe := &archiveProbe{FS: os.DirFS("/")}
	cache := library.Cache{Dir: t.TempDir()}
	browse := func() (*library.QuickCatalog, library.BrowserInventory) {
		return library.BrowseQuickCatalog(probe, diagnostic.CollectStorage(fstest.MapFS{}, nil), os.Lstat,
			library.UpdateOptions{Roots: []string{root}, Cache: &cache}, root)
	}
	q, _ := browse()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	snapshot, err := q.InspectPackages(ctx, folder, false, func(p library.CatalogProgress) {
		if p.Files == 1 {
			cancel()
		}
	})
	a, b := filepath.Join(folder, "a.zip"), filepath.Join(folder, "b.zip")
	if err != nil || !reflect.DeepEqual(probe.opened, []string{"a.zip"}) || snapshot.PackageChecks[a] == nil || snapshot.PackageChecks[b] != nil {
		t.Fatalf("cancelled checkpoint: %v %v %v", err, probe.opened, snapshot.PackageChecks)
	}
	q, inv := browse()
	loaded := inv.Folders[0].Snapshot
	if loaded == nil || len(loaded.Files) != 2 || loaded.PackageChecks[a] == nil {
		t.Fatal("reopening must load both quick files and the completed inspection")
	}
	probe.opened = nil
	snapshot, err = q.InspectPackages(context.Background(), folder, false, nil)
	if err != nil || !reflect.DeepEqual(probe.opened, []string{"b.zip"}) || !reflect.DeepEqual(snapshot.PackageChecks[b].ROMExtensions, []string{".sfc"}) {
		t.Fatalf("resume: %v, %v, %v", err, probe.opened, snapshot.PackageChecks)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	writeZip("b.zip", "new-game.smc")
	writeZip("c.zip", "game.sfc")
	probe.opened = nil
	snapshot, err = q.InspectPackages(context.Background(), folder, false, nil)
	if err != nil || snapshot.PackageChecks[a] != nil || !reflect.DeepEqual(probe.opened, []string{"b.zip", "c.zip"}) ||
		!reflect.DeepEqual(snapshot.PackageChecks[b].ROMExtensions, []string{".smc"}) {
		t.Fatalf("changed archives: %v, %v, %v", err, probe.opened, snapshot.PackageChecks)
	}
}
