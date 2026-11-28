package gui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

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

func TestBrowserRefreshKeepsNavigationResponsive(t *testing.T) {
	started, resume := make(chan struct{}), make(chan struct{})
	b := openBrowser(Options{
		Load: func() library.BrowserInventory {
			return library.BrowserInventory{Folders: []library.BrowserFolder{
				{System: "gb", Path: "/a/gb", Origin: "EASYROMS"},
				{System: "gb", Path: "/b/gb", Origin: "EEROMS", Snapshot: &library.Snapshot{Complete: true, Empty: true}},
			}}
		},
		Refresh: func(_ context.Context, system, folder string, emit func(library.Event)) library.Report {
			if system != "gb" || folder != "/a/gb" {
				t.Errorf("wrong refresh target: %s %s", system, folder)
			}
			emit(library.Event{Phase: "file", Path: folder, Files: 3})
			close(started)
			<-resume
			snapshot := library.Snapshot{Systems: []library.System{{
				Games:  []library.Game{{Path: "/a/gb/Atlas.gb"}},
				Counts: map[string]int{"games": 1, "saves": 1},
			}}}
			emit(library.Event{Phase: "finished", Path: "/a/gb", Files: 3, Result: &snapshot})
			return library.Report{Pending: []library.Pending{{Path: "/a/gb/private", Reason: "permission denied"}}}
		},
	})
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	pollUntil(t, b, func() bool { return !b.state.busy })
	if b.state.rows[0].state != "Sem cache valido" || !b.state.rows[1].empty {
		t.Fatalf("wrong startup states: %+v", b.state.rows)
	}
	b.refresh()
	pollUntil(t, b, func() bool { return strings.Contains(b.state.status, "gb | 3 arquivos") })
	select {
	case <-started:
	default:
		t.Fatal("refresh did not start")
	}
	b.state.move(down)
	b.refresh() // Ignored while the first scan is in progress.
	if b.state.console != 1 || !b.state.busy {
		t.Fatal("navigation was blocked or browser stopped scanning")
	}
	close(resume)
	pollUntil(t, b, func() bool { return !b.state.busy })
	first := b.state.rows[0]
	if first.state != "Sem cache valido" || len(first.games) != 0 || !strings.Contains(b.state.status, "Análise falhou") || !strings.Contains(b.state.note, "/a/gb/private") ||
		b.state.console != 1 || !b.state.rows[1].empty {
		t.Fatalf("partial results or user selection lost: %+v", b.state)
	}
}

func TestBrowserMissingLibraryAndDemo(t *testing.T) {
	b := openBrowser(Options{Load: func() library.BrowserInventory { return library.BrowserInventory{} }})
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

func TestBrowserCancelAndFilters(t *testing.T) {
	waiting := make(chan struct{})
	b := openBrowser(Options{
		Load: func() library.BrowserInventory {
			return library.BrowserInventory{Folders: []library.BrowserFolder{
				{System: "snes", Path: "/roms/snes", Console: true, State: "Pasta vazia"},
				{System: "tools", Path: "/roms/tools", Auxiliary: true},
				{System: "gb", Path: "/roms/gb", Snapshot: &library.Snapshot{
					Complete: true, Sizes: &library.Sizes{Total: 2 << 20, Games: 1 << 20, Saves: 1024},
					Systems: []library.System{{Games: []library.Game{{Path: "Mario.gb"}}, UnknownFiles: []string{"readme.dat"}}},
				}},
			}}
		},
		Refresh: func(ctx context.Context, _, _ string, _ func(library.Event)) library.Report {
			close(waiting)
			<-ctx.Done()
			return library.Report{}
		},
	})
	pollUntil(t, b, func() bool { return !b.state.busy })
	d := &b.state
	if d.console != 2 || d.rows[2].total != "2.0 MiB" || d.rows[2].gameSize != "1.0 MiB" || d.rows[2].saveSize != "1.0 KiB" {
		t.Fatalf("default filter and sizes: %+v", d)
	}
	d.showUnknown = true
	if files := d.fileItems(d.rows[2]); len(files) != 1 || files[0].title != "readme.dat" {
		t.Fatalf("unknown view: %+v", files)
	}
	for _, want := range []int{0, 1, 2} {
		d.filter = (d.filter + 1) % 3
		d.ensureVisible()
		if d.console != want {
			t.Fatalf("filter %d selected %d, want %d", d.filter, d.console, want)
		}
	}
	b.refresh()
	<-waiting
	b.refresh() // A concurrent request must do nothing.
	b.cancelRefresh()
	pollUntil(t, b, func() bool { return !d.busy })
	if !strings.Contains(d.status, "Análise cancelada") || len(d.rows[2].games) != 1 || d.rows[2].total != "2.0 MiB" {
		t.Fatalf("cancelled analysis replaced the prior view: %+v", d)
	}
}

func TestOriginSwitchRestoresSeparateSelection(t *testing.T) {
	d := demo{real: true, rows: []console{
		{system: "gb", path: "/fixtures/EASYROMS/gb", origin: "EASYROMS", total: "20 B"},
		{system: "snes", path: "/fixtures/EASYROMS/snes", origin: "EASYROMS", games: []game{{title: "1"}, {title: "2"}}},
		{system: "gb", path: "/fixtures/EEROMS/gb", origin: "EEROMS", total: "30 B"},
	}}
	d.nextOrigin()
	if d.originLabel() != "Origem 1 de 2 - EASYROMS" || d.console != 0 || d.rowVisible(d.rows[2]) {
		t.Fatalf("first origin: %+v", d)
	}
	d.console, d.game, d.focus = 1, 1, 1
	d.nextOrigin()
	if d.originLabel() != "Origem 2 de 2 - EEROMS" || d.console != 2 || d.rows[d.console].total != "30 B" || d.rowVisible(d.rows[0]) {
		t.Fatalf("second origin: %+v", d)
	}
	d.nextOrigin()
	if d.originLabel() != "Todas as origens" || d.console != 0 {
		t.Fatalf("all origins: %+v", d)
	}
	d.nextOrigin()
	if d.console != 1 || d.game != 1 || d.focus != 1 || d.rows[0].total != "20 B" {
		t.Fatalf("origin selection not restored: %+v", d)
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

func TestBackgroundMeasurementDoesNotReplaceCachedInventory(t *testing.T) {
	ready := make(chan struct{})
	release := make(chan struct{})
	b := openBrowser(Options{
		Load: func() library.BrowserInventory {
			return library.BrowserInventory{Folders: []library.BrowserFolder{
				{System: "gb", Path: "/fixtures/EASYROMS/gb", State: "Sem cache: analisar"},
				{System: "snes", Path: "/fixtures/EASYROMS/snes", Snapshot: &library.Snapshot{Complete: true,
					Sizes:   &library.Sizes{Total: 12},
					Systems: []library.System{{Games: []library.Game{{Path: "/fixtures/EASYROMS/snes/Mario.sfc"}}}},
				}},
			}}
		},
		Measure: func(ctx context.Context, paths []string, emit func(FolderMeasurement)) {
			defer close(ready)
			if len(paths) != 1 || paths[0] != "/fixtures/EASYROMS/gb" {
				t.Errorf("unnecessary measurement: %v", paths)
			}
			select {
			case <-release:
			case <-ctx.Done():
				return
			}
			emit(FolderMeasurement{Path: paths[0], Total: 7})
		},
	})
	pollUntil(t, b, func() bool { return !b.state.busy })
	if len(b.state.rows[1].games) != 1 || b.state.rows[1].total != "12 B" ||
		b.state.measurementStatus == "" || b.state.rows[0].total != "não calculado" {
		t.Fatalf("cache not ready ahead of measurement: %+v", b.state)
	}
	close(release)
	<-ready
	pollUntil(t, b, func() bool { return b.state.measurementStatus == "" })
	if b.state.rows[0].total != "7 B" || b.state.rows[0].state != "Sem cache: analisar" || len(b.state.rows[1].games) != 1 {
		t.Fatalf("measurement changed inventory state: %+v", b.state)
	}
}
