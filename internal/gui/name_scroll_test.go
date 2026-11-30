package gui

import (
	"testing"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestLibraryFiniteNameScroll(t *testing.T) {
	now := time.Unix(100, 0)
	d := demo{real: true, focus: 1, rows: []console{{games: []game{{path: "a"}, {path: "b"}}}}}
	var scroll nameScroll
	scroll.selectFile(d, true, now)
	for _, sample := range []struct {
		at   time.Duration
		want int32
	}{
		{700 * time.Millisecond, 0},
		{time.Second, 5},
		{1400 * time.Millisecond, 10},
		{2200 * time.Millisecond, 5},
		{10 * time.Second, 0},
	} {
		if got := scroll.offset(10, sample.at); got != sample.want {
			t.Errorf("offset at %s = %d, want %d", sample.at, got, sample.want)
		}
	}
	d.game = 1
	scroll.selectFile(d, true, now.Add(time.Second))
	if scroll.path != "b" || !scroll.started.Equal(now.Add(time.Second)) {
		t.Fatalf("scroll did not restart on selection: %+v", scroll)
	}
}

func TestLibrarySuccessExpiresAndIsClearedOnReturn(t *testing.T) {
	now := time.Unix(100, 0)
	b := &browser{state: demo{status: "Catalogação concluída · 2.4s"}, successUntil: now.Add(3 * time.Second)}
	b.expireSuccess(now.Add(2 * time.Second))
	if b.state.status == "Biblioteca pronta" {
		t.Fatal("success disappeared before three seconds")
	}
	b.expireSuccess(now.Add(3 * time.Second))
	if b.state.status != "Biblioteca pronta" {
		t.Fatal("success did not expire")
	}
	b.state.status, b.successUntil = "Catalogação concluída · 2.4s", now.Add(3*time.Second)
	n := navigation{browser: b}
	n.handle(confirm, now)
	if b.state.status != "Biblioteca pronta" {
		t.Fatal("reopening showed old success")
	}
}

func TestLibrarySummaryUsesCatalogedFilesAndCachedSize(t *testing.T) {
	snapshot := &library.Snapshot{
		Complete: true,
		Files: map[string]library.FileRecord{
			"game.zip": {Size: 1024, Category: library.PresumedGame},
		},
		Systems: []library.System{{
			Games: []library.Game{{Path: "game.zip"}}, UnknownFiles: []string{"readme.txt"},
			Files:  []library.ClassifiedFile{{Path: "game.zip"}, {Path: "game.zip"}, {Path: "save.srm"}, {Path: "readme.txt"}, {Path: "maybe.rar"}},
			Counts: map[string]int{"saves": 1},
		}},
	}
	row := inventoryRow(library.BrowserFolder{System: "snes", Identified: true, Snapshot: snapshot})
	if row.fileCount != 4 || row.saveCount != 1 || row.games[0].size != "1.0 KiB" || row.unknown[0].size != "indisponível" {
		t.Fatalf("summary did not use distinct files and cache sizes: %+v", row)
	}
}
