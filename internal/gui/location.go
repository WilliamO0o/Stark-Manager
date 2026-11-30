package gui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

func volumeLabelLookup() func(string) string {
	labels := make(map[string]string)
	entries, _ := os.ReadDir("/dev/disk/by-label")
	for _, entry := range entries {
		path, err := filepath.EvalSymlinks(filepath.Join("/dev/disk/by-label", entry.Name()))
		if err == nil && labels[path] == "" {
			labels[path] = entry.Name()
		}
	}
	return func(source string) string {
		resolved, err := filepath.EvalSymlinks(source)
		if err != nil {
			return ""
		}
		return labels[resolved]
	}
}

// LibraryLocation formats the display path without changing the selected root.
func LibraryLocation(root string, mount *diagnostic.Mount) string {
	name := ""
	if mount != nil && mount.Target != "" && mount.Target != string(filepath.Separator) {
		if strings.HasPrefix(mount.MountSource, "/dev/") {
			name = volumeLabelLookup()(mount.MountSource)
		}
		if name == "" {
			name = filepath.Base(mount.Target)
		}
		// udev uses a hexadecimal escape for spaces in /dev/disk/by-label.
		name = strings.ReplaceAll(name, `\x20`, " ")
		if relative, err := filepath.Rel(mount.Target, root); err == nil && relative != "." {
			name += " › " + strings.ReplaceAll(relative, string(filepath.Separator), " › ")
		}
		return name
	}
	if root == "" {
		return ""
	}
	home, _ := os.UserHomeDir()
	if relative, err := filepath.Rel(home, root); home != "" && err == nil {
		if relative == "." {
			return "Pasta pessoal"
		}
		if relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return "Pasta pessoal › " + strings.ReplaceAll(relative, string(filepath.Separator), " › ")
		}
	}
	parent := filepath.Dir(root)
	if parent == root || parent == string(filepath.Separator) {
		return root
	}
	return filepath.Base(parent) + " › " + filepath.Base(root)
}
