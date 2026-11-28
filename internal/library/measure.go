package library

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

// MeasureFolder reads only directory entries and file metadata. It never
// updates the inventory, reads archives, follows symlinks or computes hashes.
func MeasureFolder(ctx context.Context, root fs.FS, folder string, lstat func(string) (fs.FileInfo, error), storage diagnostic.StorageReport) (total uint64, empty bool, err error) {
	if err := ctx.Err(); err != nil {
		return 0, false, err
	}
	if !path.IsAbs(folder) || path.Clean(folder) != folder {
		return 0, false, fmt.Errorf("caminho de medição inválido: %s", folder)
	}
	mountAt := storage.MountLookup()
	if info, err := diagnostic.CheckMountedPath(mountAt, folder, lstat); err != nil {
		return 0, false, err
	} else if !info.IsDir() {
		return 0, false, fmt.Errorf("%s não é uma pasta", folder)
	}
	seen := make(map[location]bool)
	var walk func(string) error
	walk = func(dir string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		mount := mountAt(dir)
		if mount == nil || mount.Filesystem == "autofs" {
			return fmt.Errorf("montagem indisponível: %s", dir)
		}
		loc := fileLocation(mount, dir)
		if seen[loc] {
			return nil
		}
		seen[loc] = true
		entries, err := fs.ReadDir(root, strings.TrimPrefix(dir, "/"))
		if err != nil {
			return err
		}
		if dir == folder {
			empty = len(entries) == 0
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := path.Join(dir, entry.Name())
			if entry.IsDir() {
				if err := walk(name); err != nil {
					return err
				}
			} else if entry.Type().IsRegular() {
				mount := mountAt(name)
				if mount == nil || mount.Filesystem == "autofs" {
					return fmt.Errorf("montagem indisponível: %s", name)
				}
				loc := fileLocation(mount, name)
				if seen[loc] {
					continue
				}
				info, err := lstat(name)
				if err != nil {
					return err
				}
				if !info.Mode().IsRegular() {
					return fmt.Errorf("arquivo mudou: %s", name)
				}
				seen[loc] = true
				total += uint64(info.Size())
			}
		}
		return nil
	}
	err = walk(folder)
	return total, empty, err
}
