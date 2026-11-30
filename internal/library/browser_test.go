package library_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

type discoveryFS struct {
	fs.FS
	allowed map[string]bool
	t       *testing.T
}

func (f discoveryFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if !f.allowed["/"+name] {
		f.t.Fatalf("abertura entrou em pasta de sistema: %s", name)
	}
	return fs.ReadDir(f.FS, name)
}

func (f discoveryFS) Open(name string) (fs.File, error) {
	f.t.Fatalf("abertura tentou ler um arquivo da biblioteca: %s", name)
	return nil, fs.ErrPermission
}

func TestBrowseLocalInventory(t *testing.T) {
	base := t.TempDir()
	a, b := filepath.Join(base, "Backup com espaços", "EASYROMS"), filepath.Join(base, "EEROMS")
	missing := filepath.Join(base, "missing")
	for _, name := range []string{filepath.Join(a, "gb"), filepath.Join(a, "snes"), filepath.Join(b, "gb"), filepath.Join(b, "tools"), filepath.Join(b, "bgmusic"), filepath.Join(b, "pessoal")} {
		if err := os.MkdirAll(name, 0700); err != nil {
			t.Fatal(err)
		}
	}
	game := filepath.Join(a, "gb", "only.gb")
	if err := os.WriteFile(game, []byte("fictional"), 0600); err != nil {
		t.Fatal(err)
	}
	storage := diagnostic.CollectStorage(fstest.MapFS{
		"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")},
		"etc/fstab":           {},
	}, nil)
	cache := library.Cache{Dir: filepath.Join(base, "cache")}
	options := library.UpdateOptions{
		Roots: []string{b, a, missing}, Cache: &cache,
		VolumeID: func(*diagnostic.Mount) string { return "fixture" },
	}
	root := os.DirFS("/")
	guard := discoveryFS{root, map[string]bool{
		a: true, b: true, filepath.Join(a, "gb"): true, filepath.Join(a, "snes"): true, filepath.Join(b, "gb"): true, filepath.Join(b, "tools"): true, filepath.Join(b, "bgmusic"): true,
	}, t}
	browse := func() library.BrowserInventory {
		return library.Browse(guard, storage, os.Lstat, options)
	}
	first := browse()
	if len(first.Folders) != 6 || len(first.Pending) != 1 || first.Pending[0].Path != missing {
		t.Fatalf("discovery: %+v", first)
	}
	if first.Folders[0].State != "Sem cache: analisar" {
		t.Fatalf("missing shallow state: %+v", first.Folders[0])
	}
	for _, folder := range first.Folders {
		if folder.Snapshot != nil {
			t.Fatalf("unexpected snapshot: %+v", folder)
		}
	}
	if _, err := os.Stat(cache.Dir); !os.IsNotExist(err) {
		t.Fatalf("startup wrote cache: %v", err)
	}

	var paths []string
	options.Progress = func(event library.Event) {
		if event.Phase == "finished" {
			paths = append(paths, event.Path)
		}
	}
	options.Folder = filepath.Join(a, "gb")
	targetGuard := discoveryFS{root, map[string]bool{a: true, options.Folder: true}, t}
	library.Update(targetGuard, storage, os.Lstat, "gb", options)
	if !reflect.DeepEqual(paths, []string{options.Folder}) {
		t.Fatalf("update was not limited to GB: %v", paths)
	}
	options.Folder = ""
	delete(guard.allowed, filepath.Join(a, "gb"))
	folders := browse().Folders
	if folders[0].Origin != "EASYROMS" || folders[0].Snapshot == nil ||
		len(folders[0].Snapshot.Systems) != 1 || len(folders[0].Snapshot.Systems[0].Games) != 1 ||
		folders[1].System != "snes" || folders[1].State != "Pasta vazia" || !folders[1].Console ||
		folders[2].Origin != "EEROMS" || folders[2].Snapshot != nil || folders[2].State != "Pasta vazia" ||
		folders[3].System != "bgmusic" || !folders[3].Auxiliary || folders[4].System != "tools" || !folders[4].Auxiliary {
		t.Fatalf("unexpected cache discovery: %+v", folders)
	}

	guard.allowed[filepath.Join(a, "gb")] = true
	options.VolumeID = func(*diagnostic.Mount) string { return "replacement" }
	if browse().Folders[0].Snapshot != nil {
		t.Fatal("cache from another volume was shown")
	}
	options.VolumeID = nil
	if browse().Folders[0].Snapshot != nil {
		t.Fatal("cache without confirmed volume was shown")
	}
	options.Roots = []string{missing}
	if result := browse(); len(result.Folders) != 1 || result.Folders[0].State != "Origem indisponivel" || len(result.Examined) != 0 || len(result.Pending) != 1 {
		t.Fatalf("missing library: %+v", result)
	}
	options.Roots = []string{a}
	unavailable := func(string) (fs.FileInfo, error) { return nil, fs.ErrNotExist }
	offline := library.Browse(guard, storage, unavailable, options)
	if len(offline.Folders) != 1 || !offline.Folders[0].Offline || offline.Folders[0].Snapshot == nil {
		t.Fatalf("offline persisted inventory missing: %+v", offline)
	}

}

func TestBrowseOnlyPrimaryAutomaticRoot(t *testing.T) {
	root := fstest.MapFS{
		"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n" +
			"2 1 8:2 / /roms rw - ext4 /dev/sda2 rw\n" +
			"3 1 8:3 / /roms2 rw - ext4 /dev/sda3 rw\n" +
			"4 1 8:4 / /media/extra/roms rw - ext4 /dev/sda4 rw\n")},
		"etc/fstab":            {},
		"roms/snes/game.sfc":   {Data: []byte("a")},
		"roms2/gba/game.gba":   {Data: []byte("b")},
		"media/extra/roms/nes": {Mode: fs.ModeDir},
	}
	storage := diagnostic.CollectStorage(root, nil)
	var checked []string
	lstat := func(name string) (fs.FileInfo, error) {
		checked = append(checked, name)
		return fs.Stat(root, name[1:])
	}
	cache := library.Cache{Dir: t.TempDir()}
	options := library.UpdateOptions{Cache: &cache, VolumeID: func(*diagnostic.Mount) string { return "fixture" }}
	// Write a cache using the existing automatic inventory mode.
	library.Update(root, storage, lstat, "snes", options)
	checked = nil
	options.PrimaryOnly = true
	result := library.Browse(root, storage, lstat, options)
	if !reflect.DeepEqual(result.Examined, []string{"/roms"}) || len(result.Folders) != 1 ||
		result.Folders[0].Path != "/roms/snes" || result.Folders[0].Snapshot == nil ||
		!reflect.DeepEqual(checked, []string{"/roms"}) {
		t.Fatalf("primary-only discovery and existing cache: %+v, checked %v", result, checked)
	}
	delete(root, "roms/snes/game.sfc")
	result = library.Browse(root, storage, lstat, options)
	if !reflect.DeepEqual(result.Examined, []string{"/roms2"}) || len(result.Folders) != 1 || result.Folders[0].Path != "/roms2/gba" {
		t.Fatalf("automatic fallback: %+v", result)
	}
	options.PrimaryOnly = false
	result = library.Browse(root, storage, lstat, options)
	if !reflect.DeepEqual(result.Examined, []string{"/media/extra/roms", "/roms2"}) {
		t.Fatalf("regular discovery no longer includes all roots: %+v", result)
	}
}
