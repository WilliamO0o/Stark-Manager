package library_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestInteractiveRefreshMeasuresAndProtectsCache(t *testing.T) {
	root := updateFixture(t)
	const pack = "roms/gb/deep/pack.zip"
	root.MapFS["roms/gb/deep/pack.srm"] = &fstest.MapFile{Data: []byte("save")}
	root.MapFS["roms/gb/deep/unknown.txt"] = &fstest.MapFile{Data: []byte("other")}
	cache := library.Cache{Dir: t.TempDir()}
	opt := library.UpdateOptions{
		Cache: &cache, Folder: "/roms/gb", Force: true, Measure: true,
		Context: context.Background(), VolumeID: func(*diagnostic.Mount) string { return "fixture" },
	}
	update(root, "gb", opt)
	first, issues := cache.Snapshots("gb")
	want := library.Sizes{Games: uint64(len(root.MapFS[pack].Data)), Saves: 4}
	want.Total = want.Games + want.Saves + 5
	if len(first) != 1 || len(issues) != 0 || first[0].Sizes == nil || *first[0].Sizes != want {
		t.Fatalf("physical file sizes: %+v, %v; want %+v", first, issues, want)
	}
	for _, record := range first[0].Files {
		if len(record.Digests) != 0 {
			t.Fatal("size update hashed a game")
		}
	}

	for _, phase := range []string{"file", "saving"} {
		ctx, cancel := context.WithCancel(context.Background())
		opt.Context = ctx
		opt.Progress = func(event library.Event) {
			if event.Phase == phase {
				cancel()
			}
		}
		update(root, "gb", opt)
		cancel()
		got, _ := cache.Snapshots("gb")
		if !reflect.DeepEqual(got, first) {
			t.Fatalf("cancellation during %s replaced the complete cache", phase)
		}
	}
	opt.Context, opt.Progress = context.Background(), nil
	root.fail = "roms/gb/deep"
	report := update(root, "gb", opt)
	got, _ := cache.Snapshots("gb")
	files, err := os.ReadDir(cache.Dir)
	if len(report.Pending) == 0 || !reflect.DeepEqual(got, first) || err != nil ||
		len(files) != 1 || filepath.Ext(files[0].Name()) != ".json" {
		t.Fatalf("read error changed cache or left a partial: %v, %v", files, err)
	}

	root.fail, root.opens = "", nil
	root.MapFS["roms/gb/deep/new.txt"] = &fstest.MapFile{Data: []byte("++")}
	update(root, "gb", opt)
	got, _ = cache.Snapshots("gb")
	if len(got) != 1 || got[0].Sizes == nil || got[0].Sizes.Total != want.Total+2 || !contains(root.opens, pack) {
		t.Fatalf("forced refresh failed to re-inspect and replace cache: %+v, %v", got, root.opens)
	}
}

func TestInteractiveAuxiliaryMeasuresWithoutOpeningPackages(t *testing.T) {
	root := updateFixture(t)
	root.MapFS["roms/tools/test.zip"] = &fstest.MapFile{Data: []byte("not a zip")}
	cache := library.Cache{Dir: t.TempDir()}
	update(root, "tools", library.UpdateOptions{Cache: &cache, Folder: "/roms/tools",
		Force: true, Measure: true, Context: context.Background(),
		VolumeID: func(*diagnostic.Mount) string { return "fixture" }})
	snapshots, issues := cache.Snapshots("tools")
	if len(issues) != 0 || len(snapshots) != 1 || snapshots[0].Sizes == nil ||
		snapshots[0].Sizes.Total != 9 || snapshots[0].Sizes.Games != 0 ||
		contains(root.opens, "roms/tools/test.zip") {
		t.Fatalf("auxiliary should only measure regular files: %+v, %v, %v", snapshots, issues, root.opens)
	}
}

func TestSizeSurvivesInspectionErrorAndCountsHiddenFiles(t *testing.T) {
	root := updateFixture(t)
	root.MapFS["roms/gb/deep/pack.zip"] = &fstest.MapFile{Data: []byte("invalid")}
	root.MapFS["roms/gb/.hidden"] = &fstest.MapFile{Data: []byte("12345")}
	root.MapFS["roms/gb/.private/notes"] = &fstest.MapFile{Data: []byte("123")}
	var snapshot *library.Snapshot
	report := update(root, "gb", library.UpdateOptions{
		Context: context.Background(), Force: true, Measure: true,
		Progress: func(event library.Event) {
			if event.Phase == "finished" {
				snapshot = event.Result
			}
		},
	})
	if len(report.Pending) == 0 || snapshot == nil || snapshot.Complete || snapshot.Empty ||
		snapshot.Sizes == nil || snapshot.Sizes.Total != 15 {
		t.Fatalf("size should include hidden files despite a failed package inspection: %+v", snapshot)
	}
}
