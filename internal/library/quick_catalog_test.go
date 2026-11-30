package library_test

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

type metadataOnlyFS struct {
	fs.FS
	listed map[string]int
	opened []string
	fail   string
}

func (f *metadataOnlyFS) Open(name string) (fs.File, error) {
	f.opened = append(f.opened, name)
	return nil, errors.New("catalog must not open files: " + name)
}

func (f *metadataOnlyFS) ReadDir(name string) ([]fs.DirEntry, error) {
	f.listed[name]++
	if name == f.fail {
		return nil, fs.ErrPermission
	}
	return fs.ReadDir(f.FS, name)
}

func catalogFixture(t *testing.T) (string, *metadataOnlyFS, func() (*library.QuickCatalog, library.BrowserInventory)) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "ROMs com espaço")
	for _, folder := range []string{"gba/save", "snes", "tools", "Novo Port"} {
		if err := os.MkdirAll(filepath.Join(root, folder), 0700); err != nil {
			t.Fatal(err)
		}
	}
	fsys := &metadataOnlyFS{FS: os.DirFS("/"), listed: make(map[string]int)}
	cache := library.Cache{Dir: filepath.Join(base, "cache")}
	storage := diagnostic.CollectStorage(fstest.MapFS{
		"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")},
		"etc/fstab":           {},
	}, nil)
	options := library.UpdateOptions{Cache: &cache, Roots: []string{root}}
	return root, fsys, func() (*library.QuickCatalog, library.BrowserInventory) {
		return library.BrowseQuickCatalog(fsys, storage, os.Lstat, options, root)
	}
}

func writeCatalogFixture(t *testing.T, root, name string) string {
	t.Helper()
	full := filepath.Join(root, name)
	if err := os.WriteFile(full, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	return full
}

func scanCatalog(t *testing.T, q *library.QuickCatalog, ctx context.Context, folder string, emit func(library.CatalogProgress)) library.Snapshot {
	t.Helper()
	snapshot, err := q.Scan(ctx, folder, false, emit)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestQuickCatalogForcedRefreshReappliesRulesToCachedCPS3(t *testing.T) {
	root, probe, browse := catalogFixture(t)
	folder := filepath.Join(root, "CpS3")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	archive := writeCatalogFixture(t, folder, "jojoba.ZIP")
	q, _ := browse()
	snapshot := scanCatalog(t, q, context.Background(), folder, nil)
	if !snapshot.Complete || snapshot.Files[archive].Category != library.PresumedGame {
		t.Fatalf("embedded catalog should classify CPS3 ZIP from metadata only: %+v", snapshot)
	}

	cache := filepath.Join(filepath.Dir(root), "cache", "catalog")
	snapshots, issues := (library.Cache{Dir: cache}).Snapshots("cps3")
	if len(issues) != 0 || len(snapshots) != 1 {
		t.Fatalf("CPS3 cache: %v (%v)", snapshots, issues)
	}
	entries, err := os.ReadDir(cache)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := filepath.Join(cache, entry.Name())
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var cached library.Snapshot
		if err := json.Unmarshal(data, &cached); err != nil {
			t.Fatal(err)
		}
		if cached.Path != folder {
			continue
		}
		record := cached.Files[archive]
		record.Category = library.UnverifiedPackage
		cached.Files[archive] = record
		data, err = json.Marshal(cached)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	q, _ = browse()
	cached := scanCatalog(t, q, context.Background(), folder, nil)
	if cached.Files[archive].Category != library.UnverifiedPackage {
		t.Fatal("incremental scan should reuse an unchanged record with a matching rules version")
	}
	refreshed, err := q.Scan(context.Background(), folder, true, nil)
	if err != nil || !refreshed.Complete || refreshed.Files[archive].Category != library.PresumedGame ||
		len(refreshed.Systems) != 1 || len(refreshed.Systems[0].Games) != 1 {
		t.Fatalf("forced refresh should reclassify unchanged CPS3 ZIP: %+v (%v)", refreshed, err)
	}
	if len(probe.opened) != 0 {
		t.Fatalf("quick catalog attempted to open files: %v", probe.opened)
	}
}

func TestQuickCatalogReopensCacheAndDoesNotOpenPackages(t *testing.T) {
	root, probe, browse := catalogFixture(t)
	loose := writeCatalogFixture(t, root, "gba/Action.gba")
	zip := writeCatalogFixture(t, root, "gba/Presumed.ZIP") // Its bytes aren't a ZIP. The index must never be opened.
	rar := writeCatalogFixture(t, root, "gba/Maybe.rar")
	save := writeCatalogFixture(t, root, "gba/save/Action.sav")
	writeCatalogFixture(t, root, "Novo Port/docs.txt")
	if err := os.Symlink(filepath.Join(root, "gba"), filepath.Join(root, "Alias")); err != nil {
		t.Fatal(err)
	}
	q, inventory := browse()
	if len(inventory.Folders) != 4 {
		t.Fatalf("every direct folder should be reported, excluding symlinks: %+v", inventory)
	}
	for _, f := range inventory.Folders {
		if !f.NeedsCatalog || f.Snapshot != nil {
			t.Fatalf("unexpected cache in the first pass: %+v", f)
		}
	}
	var totals []int
	gba := filepath.Dir(loose)
	got := scanCatalog(t, q, context.Background(), gba, func(progress library.CatalogProgress) {
		totals = append(totals, progress.Total)
	})
	if !got.Complete || got.Files[loose].Category != "games" || got.Files[zip].Category != library.PresumedGame ||
		got.Files[rar].Category != library.UnverifiedPackage || got.Files[save].Category != "saves" ||
		got.Sizes.Total != uint64(4*len("fixture")) || len(got.Systems[0].Games) != 2 {
		t.Fatalf("quick result: %+v", got)
	}
	if totals[0] != -1 || totals[len(totals)-1] != 4 || probe.listed[strings.TrimPrefix(gba, "/")] != 1 ||
		probe.listed[strings.TrimPrefix(filepath.Dir(save), "/")] != 1 {
		t.Fatalf("progress or listings: totals = %v, listings = %v", totals, probe.listed)
	}
	q, inventory = browse()
	for _, f := range inventory.Folders {
		if f.Path == gba && (f.NeedsCatalog || f.Snapshot == nil || !f.Snapshot.Complete) {
			t.Fatalf("valid cache should appear immediately: %+v", f)
		}
	}
	if probe.listed[strings.TrimPrefix(gba, "/")] != 1 {
		t.Fatal("reopening listed contents of a cached folder")
	}
	if custom := scanCatalog(t, q, context.Background(), filepath.Join(root, "Novo Port"), func(library.CatalogProgress) {}); !custom.Complete ||
		len(custom.Systems[0].UnknownFiles) != 1 || custom.Systems[0].Family != "unidentified" {
		t.Fatalf("unidentified folder contents should be inspectable: %+v", custom)
	}
}

func TestQuickCatalogIncrementalChangesAndFailure(t *testing.T) {
	root, probe, browse := catalogFixture(t)
	gba := filepath.Join(root, "gba")
	old := writeCatalogFixture(t, root, "gba/Old.gba")
	deleted := writeCatalogFixture(t, root, "gba/Delete.gba")
	nested := writeCatalogFixture(t, root, "gba/save/Save.sav")
	q, _ := browse()
	snapshot := scanCatalog(t, q, context.Background(), gba, func(library.CatalogProgress) {})
	renamed := filepath.Join(gba, "Renamed.gba")
	if err := os.Rename(old, renamed); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{deleted, nested} {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	added := writeCatalogFixture(t, root, "gba/Added.gba")
	probe.fail = strings.TrimPrefix(filepath.Dir(nested), "/")
	q, _ = browse()
	partial := scanCatalog(t, q, context.Background(), gba, func(progress library.CatalogProgress) {
		if progress.Total >= 0 {
			t.Errorf("failed directory listing has no reliable file count: %+v", progress)
		}
	})
	if partial.Complete || len(partial.Pending) != 1 || partial.Files[nested].Category != snapshot.Files[nested].Category ||
		partial.Files[added].Category != "games" || partial.Files[renamed].Category != "games" {
		t.Fatalf("failed listing lost old data or new records: %+v", partial)
	}
	for _, absent := range []string{old, deleted} {
		if _, ok := partial.Files[absent]; ok {
			t.Errorf("record whose absence was confirmed still present: %s", absent)
		}
	}
	probe.fail = ""
	q, inventory := browse()
	idx := slices.IndexFunc(inventory.Folders, func(f library.BrowserFolder) bool { return f.Path == gba })
	if idx == -1 || !inventory.Folders[idx].NeedsCatalog || inventory.Folders[idx].Snapshot.Files[added].Category != "games" {
		t.Fatal("partial catalog was not reopened")
	}
	final := scanCatalog(t, q, context.Background(), gba, func(library.CatalogProgress) {})
	if !final.Complete || len(final.Files) != 2 {
		t.Fatalf("successful listing should remove the previously unconfirmed entry: %+v", final)
	}
	if err := os.RemoveAll(gba); err != nil {
		t.Fatal(err)
	}
	if _, current := browse(); slices.ContainsFunc(current.Folders, func(folder library.BrowserFolder) bool { return folder.Path == gba }) {
		t.Fatal("successful root listing should remove the old folder from the view")
	}
	probe.fail = strings.TrimPrefix(root, "/")
	_, unavailable := browse()
	if len(unavailable.Examined) != 0 || len(unavailable.Folders) != 0 {
		t.Fatalf("a previously confirmed removal should stay removed: %+v", unavailable)
	}
}

func TestQuickCatalogRetainsHistoryWhenMountDisappears(t *testing.T) {
	root, cache := t.TempDir(), library.Cache{Dir: t.TempDir()}
	folder := filepath.Join(root, "gba")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	file := writeCatalogFixture(t, folder, "Game.gba")
	baseMount := "1 1 8:1 / / rw - ext4 /dev/sda1 rw\n"
	withCard := baseMount + "2 1 179:1 / " + root + " rw - ext4 /dev/mmcblk0p1 rw\n"
	browse := func(mountinfo string) (*library.QuickCatalog, library.BrowserInventory) {
		storage := diagnostic.CollectStorage(fstest.MapFS{
			"proc/self/mountinfo": {Data: []byte(mountinfo)},
			"etc/fstab":           {},
		}, nil)
		return library.BrowseQuickCatalog(os.DirFS("/"), storage, os.Lstat,
			library.UpdateOptions{Roots: []string{root}, Cache: &cache}, root)
	}
	q, _ := browse(withCard)
	if snapshot := scanCatalog(t, q, context.Background(), folder, func(library.CatalogProgress) {}); !snapshot.Complete {
		t.Fatal("mount fixture should produce a complete catalog")
	}
	// The underlying mount-point directory is now exposed and empty.
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	_, offline := browse(baseMount)
	if len(offline.Examined) != 0 || len(offline.Folders) != 1 || !offline.Folders[0].Offline ||
		offline.Folders[0].Snapshot.Files[file].Category != "games" {
		t.Fatalf("unmount should preserve and expose previous catalog: %+v", offline)
	}
}

func TestQuickCatalogInterruptedFilePassResumes(t *testing.T) {
	root, _, browse := catalogFixture(t)
	gba := filepath.Join(root, "gba")
	for _, name := range []string{"A.gba", "B.gba", "C.gba"} {
		writeCatalogFixture(t, gba, name)
	}
	q, _ := browse()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	partial := scanCatalog(t, q, ctx, gba, func(progress library.CatalogProgress) {
		if progress.Files == 1 {
			cancel()
		}
	})
	if partial.Complete || len(partial.Files) != 1 {
		t.Fatalf("expected partial continuation state: %+v", partial)
	}
	q, inventory := browse()
	idx := slices.IndexFunc(inventory.Folders, func(f library.BrowserFolder) bool { return f.Path == gba })
	if idx == -1 || !inventory.Folders[idx].NeedsCatalog || len(inventory.Folders[idx].Snapshot.Files) != 1 {
		t.Fatal("the next app session cannot see the saved checkpoint")
	}
	resumed := scanCatalog(t, q, context.Background(), gba, func(library.CatalogProgress) {})
	if !resumed.Complete || len(resumed.Files) != 3 {
		t.Fatalf("not resumed: %+v", resumed)
	}
}
