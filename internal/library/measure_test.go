package library_test

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestMeasurementWithoutCacheOrOpeningFileContents(t *testing.T) {
	root := updateFixture(t)
	root.MapFS["roms/gb/deep/pack.zip"] = &fstest.MapFile{Data: []byte("not a zip")}
	root.MapFS["roms/gb/.oculto/save"] = &fstest.MapFile{Data: []byte("123")}
	root.MapFS["roms/snes"] = &fstest.MapFile{Mode: fs.ModeDir}
	storage := diagnostic.CollectStorage(root, nil)
	lstat := func(path string) (fs.FileInfo, error) { return fs.Stat(root.MapFS, strings.TrimPrefix(path, "/")) }
	root.opens = nil
	total, empty, err := library.MeasureFolder(context.Background(), root, "/roms/gb", lstat, storage)
	if err != nil || total != 12 || empty || len(root.opens) != 0 {
		t.Fatalf("measurement = %d, %t, %v; opened: %v", total, empty, err, root.opens)
	}
	total, empty, err = library.MeasureFolder(context.Background(), root, "/roms/snes", lstat, storage)
	if err != nil || total != 0 || !empty {
		t.Fatalf("empty measurement = %d, %t, %v", total, empty, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = library.MeasureFolder(ctx, root, "/roms/gb", lstat, storage)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled measurement: %v", err)
	}
}
