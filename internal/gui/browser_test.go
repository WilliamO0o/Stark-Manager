package gui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestClosingBrowserSavesCheckpointForNextOpening(t *testing.T) {
	root, cache := t.TempDir(), library.Cache{Dir: t.TempDir()}
	folder := filepath.Join(root, "gba")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"A.gba", "B.gba"} {
		if err := os.WriteFile(filepath.Join(folder, file), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	storage := diagnostic.CollectStorage(fstest.MapFS{}, nil)
	browse := func() LibraryView {
		q, report := library.BrowseQuickCatalog(os.DirFS("/"), storage, os.Lstat,
			library.UpdateOptions{Roots: []string{root}, Cache: &cache}, root)
		return LibraryView{Inventory: report, Root: root, Scan: q.Scan}
	}
	b := openBrowser(Options{Load: func() LibraryView {
		view := browse()
		scan := view.Scan
		view.Scan = func(ctx context.Context, path string, reclassify bool, emit func(library.CatalogProgress)) (library.Snapshot, error) {
			return scan(ctx, path, reclassify, func(progress library.CatalogProgress) {
				emit(progress)
				if progress.Files == 1 {
					<-ctx.Done()
				}
			})
		}
		return view
	}})
	defer b.close()
	pollUntil(t, b, func() bool { return b.state.verified == 1 })
	b.close()
	checkpoint := browse().Inventory.Folders[0]
	if !checkpoint.NeedsCatalog || checkpoint.Snapshot == nil || len(checkpoint.Snapshot.Files) != 1 {
		t.Fatalf("close did not retain partial progress: %+v", checkpoint)
	}
	reopened := openBrowser(Options{Load: browse})
	defer reopened.close()
	pollUntil(t, reopened, func() bool { return !reopened.state.busy })
	if len(reopened.state.rows[0].games) != 2 || reopened.state.rows[0].pending {
		t.Fatalf("reopening did not finish the catalog: %+v", reopened.state.rows)
	}
}

func pollUntil(t *testing.T, b *browser, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ready() && time.Now().Before(deadline) {
		b.poll()
		time.Sleep(time.Millisecond)
	}
	if !ready() {
		t.Fatalf("unexpected state: %+v", b.state)
	}
}

func TestBrowserCatalogPrioritizesSystemsAndDisplaysCachedResults(t *testing.T) {
	started, resume := make(chan string, 3), make(chan struct{})
	b := openBrowser(Options{Load: func() LibraryView {
		return LibraryView{Root: "/a", Inventory: library.BrowserInventory{Folders: []library.BrowserFolder{
			{System: "custom port", Path: "/a/custom port", NeedsCatalog: true},
			{System: "gb", Path: "/a/gb", Identified: true, NeedsCatalog: true},
			{System: "gba", Path: "/a/gba", Identified: true, Snapshot: &library.Snapshot{Complete: true, Empty: true}},
			{System: "tools", Path: "/a/tools", Auxiliary: true, NeedsCatalog: true},
		}}, Scan: func(ctx context.Context, folder string, _ bool, emit func(library.CatalogProgress)) (library.Snapshot, error) {
			started <- folder
			if folder == "/a/gb" {
				emit(library.CatalogProgress{Files: 3, Total: 8})
				select {
				case <-resume:
				case <-ctx.Done():
				}
			}
			return library.Snapshot{Complete: true, Path: folder}, nil
		}}
	}})
	defer b.close()
	pollUntil(t, b, func() bool { return b.state.verified == 3 })
	d := &b.state
	if d.status != "Analisando 1 de 3 · GB" || d.fileTotal != 8 || !d.rows[2].empty {
		t.Fatalf("catalog progress or cached result missing: %+v", d)
	}
	d.move(down)
	if d.console != 2 || !d.busy {
		t.Fatal("library navigation blocked by the queue")
	}
	close(resume)
	pollUntil(t, b, func() bool { return !d.busy })
	for _, want := range []string{"/a/gb", "/a/tools", "/a/custom port"} {
		select {
		case got := <-started:
			if got != want {
				t.Errorf("scan order: got %s, want %s", got, want)
			}
		default:
			t.Fatalf("missing scan of %s", want)
		}
	}
}

func TestBrowserMissingLibraryAndDemo(t *testing.T) {
	b := openBrowser(Options{Load: func() LibraryView { return LibraryView{} }})
	pollUntil(t, b, func() bool { return !b.state.busy })
	b.state.move(down)
	b.state.move(confirm)
	b.refresh()
	if b.state.status != "Biblioteca nao encontrada" || b.state.focus != 0 || b.state.busy {
		t.Fatalf("missing library: %+v", b.state)
	}
	b = openBrowser(Options{Demo: true})
	if b.state.real || len(b.state.items()) == 0 {
		t.Fatal("demo data unavailable")
	}
}

func TestBrowserCancelsPreviousRootAndIgnoresItsResult(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	b := openBrowser(Options{
		Load: func() LibraryView {
			return LibraryView{Root: "/a", Inventory: library.BrowserInventory{Folders: []library.BrowserFolder{
				{System: "gb", Path: "/a/gb", NeedsCatalog: true},
			}}, Scan: func(ctx context.Context, folder string, _ bool, emit func(library.CatalogProgress)) (library.Snapshot, error) {
				close(started)
				<-ctx.Done()
				close(stopped)
				emit(library.CatalogProgress{Snapshot: &library.Snapshot{Path: folder, Complete: true}})
				return library.Snapshot{Path: folder, Complete: true}, nil
			}}
		},
		ChangeRoot: func(root string) (LibraryView, error) {
			select {
			case <-stopped:
			default:
				t.Error("new root loaded before the earlier scan stopped")
			}
			return LibraryView{Root: root, Inventory: library.BrowserInventory{Folders: []library.BrowserFolder{
				{System: "gb", Path: "/b/gb", NeedsCatalog: true},
			}}}, nil
		},
	})
	defer b.close()
	pollUntil(t, b, func() bool { return b.task != nil })
	<-started
	b.changeRoot("/b")
	pollUntil(t, b, func() bool { return !b.loading })
	if b.state.libraryRoot != "/b" || len(b.state.rows) != 1 || b.state.rows[0].path != "/b/gb" || !b.state.rows[0].pending {
		t.Fatalf("old scan escaped into new view: %+v", b.state)
	}
}

func TestLibraryMenuRefreshesAllAndContextRefreshesSelected(t *testing.T) {
	folders := []library.BrowserFolder{
		{System: "gb", Path: "/roms/gb", Identified: true},
		{System: "snes", Path: "/roms/snes", Identified: true},
	}
	type scanRequest struct {
		path       string
		reclassify bool
	}
	updated := make(chan scanRequest, 4)
	browse := func() LibraryView {
		return LibraryView{Root: "/roms", Inventory: library.BrowserInventory{Examined: []string{"/roms"}, Folders: folders},
			Scan: func(_ context.Context, path string, reclassify bool, _ func(library.CatalogProgress)) (library.Snapshot, error) {
				updated <- scanRequest{path, reclassify}
				return library.Snapshot{Complete: true, Path: path}, nil
			}}
	}
	n := navigation{inLibrary: true, browser: openBrowser(Options{Load: browse, Reload: func(string) LibraryView { return browse() }})}
	b, now := n.browser, time.Unix(100, 0)
	defer b.close()
	pollUntil(t, b, func() bool { return !b.state.busy })
	n.handle(toggleLibraryMenu, now)
	for range len(systemViews) + 1 {
		n.handle(down, now)
	}
	n.handle(confirm, now)
	pollUntil(t, b, func() bool { return !b.state.busy })
	if len(updated) != 2 || <-updated != (scanRequest{folders[0].Path, true}) ||
		<-updated != (scanRequest{folders[1].Path, true}) || b.state.catalogTotal != 2 {
		t.Fatal("refresh-all should scan all known folders, including those already cached")
	}
	n.handle(down, now)
	n.handle(toggleFolderMenu, now)
	if n.menu == nil || !n.menu.folder {
		t.Fatal("folder context menu did not open")
	}
	n.handle(confirm, now)
	pollUntil(t, b, func() bool { return !b.state.busy })
	if len(updated) != 1 || <-updated != (scanRequest{folders[1].Path, false}) || b.state.catalogTotal != 1 {
		t.Fatal("folder menu should only refresh the selected folder")
	}
	n.handle(refresh, now)
	pollUntil(t, b, func() bool { return !b.state.busy })
	if len(updated) != 1 || <-updated != (scanRequest{folders[1].Path, false}) {
		t.Fatal("R/X should apply the same scoped update")
	}
}

func TestFolderSizeIsSeparateFromInventory(t *testing.T) {
	folder := library.BrowserFolder{Console: true, State: "Pasta vazia"}
	row := inventoryRow(folder)
	if row.total != "0 B" || !row.empty || row.state != "Sem cache" {
		t.Fatalf("verified empty folder: %+v", row)
	}
	folder.State = "Sem cache: analisar"
	row = inventoryRow(folder)
	if row.total != "não calculado" || row.empty {
		t.Fatalf("uncached folder with content: %+v", row)
	}
	folder.Snapshot = &library.Snapshot{Complete: true, Sizes: &library.Sizes{Total: 9},
		Systems: []library.System{{UnknownFiles: []string{".hidden"}}}}
	row = inventoryRow(folder)
	if row.total != "9 B" || row.empty || row.state != "Inventário analisado" || len(row.unknown) != 1 {
		t.Fatalf("unknown content still has a size: %+v", row)
	}
	folder.Offline = true
	if row = inventoryRow(folder); row.state != "Inventário histórico" || row.total != "9 B" {
		t.Fatalf("historical snapshot: %+v", row)
	}
}

func TestCatalogRowsDistinguishGamesPackagesAndPending(t *testing.T) {
	presumed, unverified := "/roms/snes/game.zip", "/roms/snes/other.7z"
	folder := library.BrowserFolder{Identified: true, System: "snes", Snapshot: &library.Snapshot{
		Complete: true, CatalogRules: "quick", Files: map[string]library.FileRecord{
			presumed: {Category: library.PresumedGame}, unverified: {Category: library.UnverifiedPackage},
		},
		Systems: []library.System{{Games: []library.Game{{Path: presumed}},
			UninspectedPackages: []string{unverified}, Counts: map[string]int{library.PresumedGame: 1}}},
	}}
	row := inventoryRow(folder)
	if len(row.games) != 1 || len(row.files) != 2 || row.files[0].label != "Conteúdo não verificado" ||
		row.files[1].label != "Pacote não verificado" || row.withoutGames {
		t.Fatalf("unexpected package labels and game count: %+v", row)
	}
	folder.Snapshot.Systems[0].Games = nil
	if row = inventoryRow(folder); row.withoutGames || row.state != "Pacotes não verificados" {
		t.Fatalf("unverified packages should stay out of the no-games filter: %+v", row)
	}
	folder.Snapshot.Systems[0].UninspectedPackages = nil
	if row = inventoryRow(folder); !row.withoutGames {
		t.Fatalf("complete save-only folder should enter the no-games filter: %+v", row)
	}
	folder.NeedsCatalog = true
	if row = inventoryRow(folder); row.withoutGames || !row.pending {
		t.Fatalf("pending folder should not enter the no-games filter: %+v", row)
	}
}

func TestLibraryFooterCountsAcrossFiltersAndCatalogUpdates(t *testing.T) {
	quick := func(folder, game string) *library.Snapshot {
		snapshot := &library.Snapshot{Path: folder, CatalogRules: "quick", Complete: true}
		if game != "" {
			snapshot.Systems = []library.System{{Games: []library.Game{{Path: game}}}}
		}
		return snapshot
	}
	gb := library.BrowserFolder{System: "gb", Path: "/roms/gb", Identified: true, NeedsCatalog: true}
	b := browser{state: demo{real: true, busy: true, rows: []console{
		inventoryRow(library.BrowserFolder{System: "snes", Identified: true, Snapshot: quick("/roms/snes", "/roms/snes/Game.sfc")}),
		inventoryRow(gb),
		inventoryRow(library.BrowserFolder{System: "gba", Identified: true, Snapshot: quick("/roms/gba", "")}),
		inventoryRow(library.BrowserFolder{System: "nes", Identified: true, Snapshot: &library.Snapshot{
			CatalogRules: "quick", Complete: true, Systems: []library.System{{UninspectedPackages: []string{"/roms/nes/Maybe.7z"}}},
		}}),
		inventoryRow(library.BrowserFolder{System: "tools", Auxiliary: true}),
		inventoryRow(library.BrowserFolder{System: "custom", Snapshot: quick("/roms/custom", "/roms/custom/Game.gba")}),
	}}}
	checkCounts := func(wantWithGames int) {
		t.Helper()
		for view := range systemViews {
			b.state.setFilter(view)
			if with, without, other, total := b.state.folderCounts(); with != wantWithGames || without != 1 || other != 2 || total != 6 {
				t.Errorf("filter %d: counts = %d/%d/%d/%d, want %d/1/2/6", view, with, without, other, total, wantWithGames)
			}
		}
	}
	checkCounts(1)
	presumed := "/roms/gb/Presumed.zip"
	checkpoint := quick(gb.Path, presumed)
	checkpoint.Complete = false
	checkpoint.Files = map[string]library.FileRecord{presumed: {Category: library.PresumedGame}}
	b.applySnapshot(gb, checkpoint, nil)
	checkCounts(2)
}

func TestLibraryRefreshCountsROMsAndPackagesUnderMedia(t *testing.T) {
	for _, tc := range []struct {
		name, system, file, label string
		games                     int
	}{
		{name: "loose", system: "snes", file: "Exemplo.sfc", games: 1},
		{name: "presumed", system: "cps3", file: "jojoba.zip", label: "Conteúdo não verificado", games: 1},
		{name: "unverified", system: "snes", file: "Exemplo.rar", label: "Pacote não verificado"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "run", "media", "EASYROMS")
			folder := filepath.Join(root, tc.system)
			if err := os.MkdirAll(folder, 0700); err != nil {
				t.Fatal(err)
			}
			bgm := filepath.Join(root, "BGM")
			if err := os.Mkdir(bgm, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(bgm, "Faixa.ogg"), []byte("fixture"), 0600); err != nil {
				t.Fatal(err)
			}
			cache := library.Cache{Dir: t.TempDir()}
			storage := diagnostic.CollectStorage(fstest.MapFS{}, nil)
			browse := func() LibraryView {
				q, report := library.BrowseQuickCatalog(os.DirFS("/"), storage, os.Lstat,
					library.UpdateOptions{Roots: []string{root}, Cache: &cache}, root)
				return LibraryView{Inventory: report, Root: root, Scan: q.Scan}
			}
			b := openBrowser(Options{Load: browse, Reload: func(string) LibraryView { return browse() }})
			defer b.close()
			pollUntil(t, b, func() bool { return !b.state.busy })
			if err := os.WriteFile(filepath.Join(folder, tc.file), []byte("test metadata only"), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.name == "loose" {
				aux := filepath.Join(folder, "media")
				if err := os.Mkdir(aux, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(aux, "Ignorar.sfc"), []byte("fixture"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			b.refreshAll()
			pollUntil(t, b, func() bool { return !b.state.busy })
			system := slices.IndexFunc(b.state.rows, func(row console) bool { return row.system == tc.system })
			if system < 0 || !b.state.selectedVisible() || b.state.console != system {
				t.Fatalf("system should be visible in Sistemas: %+v", b.state.rows)
			}
			row := b.state.rows[system]
			summary := []string{"0 jogos", "1 jogos"}[tc.games]
			if len(row.games) != tc.games || !strings.HasPrefix(row.counts, summary) || !b.state.rowVisible(row) {
				t.Fatalf("system summary and visibility after refresh: %+v", row)
			}
			if files := b.state.fileItems(row); len(files) != 1 || files[0].label != tc.label {
				t.Fatalf("system inventory: %+v", files)
			}
			if with, without, other, total := b.state.folderCounts(); with != tc.games || without != 0 || other != 1 || total != 2 {
				t.Fatalf("footer count = %d/%d/%d/%d", with, without, other, total)
			}
			b.state.setFilter(2)
			if !b.state.selectedVisible() || b.state.rows[b.state.console].name != "BGM" {
				t.Fatalf("BGM should be visible in Outras pastas: %+v", b.state)
			}
			if files := b.state.fileItems(b.state.rows[b.state.console]); len(files) != 1 || files[0].title != "Faixa.ogg" {
				t.Fatalf("BGM files should remain available: %+v", files)
			}
		})
	}
}
