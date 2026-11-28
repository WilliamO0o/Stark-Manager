package gui

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

func pickerVolumes() ([]pickerVolume, error) {
	report := diagnostic.CollectStorage(os.DirFS("/"), os.Lstat)
	labels := make(map[string]string)
	entries, _ := os.ReadDir("/dev/disk/by-label")
	for _, entry := range entries {
		path, err := filepath.EvalSymlinks(filepath.Join("/dev/disk/by-label", entry.Name()))
		if err == nil && labels[path] == "" {
			labels[path] = entry.Name()
		}
	}
	return linuxPickerVolumes(report, func(source string) string {
		resolved, err := filepath.EvalSymlinks(source)
		if err != nil {
			return ""
		}
		return labels[resolved]
	}, readablePickerDirectory, os.DirFS("/"))
}

func linuxPickerVolumes(report diagnostic.StorageReport, label func(string) string, readable func(string) bool, root fs.FS) ([]pickerVolume, error) {
	if report.Mounts.Data == nil {
		return nil, errors.New("montagens indisponíveis")
	}
	visible := report.MountLookup()
	devices, binds := deviceIndex(report), observedBinds(report)
	primary := make(map[[3]string]string)
	for _, mount := range *report.Mounts.Data {
		active := visible(mount.Target)
		key := [3]string{mount.MajorMinor, mount.Filesystem, mount.MountSource}
		if primary[key] == "" && mount.Root == "/" && mount.MajorMinor != "" && dataMount(mount) &&
			active != nil && active.ID == mount.ID && binds[mount.ID].Target == "" {
			primary[key] = mount.Target
		}
	}
	var volumes []pickerVolume
	groups := make(map[string]int)
	for _, mount := range *report.Mounts.Data {
		target := mount.Target
		if !dataMount(mount) {
			continue
		}
		if active := visible(target); active == nil || active.ID != mount.ID || !readable(target) {
			continue
		}
		name := ""
		if strings.HasPrefix(mount.MountSource, "/dev/") {
			name = label(mount.MountSource)
		}
		if name == "" {
			name = filepath.Base(target)
		}
		detail := "Volume montado"
		groups[target] = 1
		if device := devices[mountBlock(mount)]; device.Name != "" {
			removability := removableLabel(root, device)
			detail = device.Name + " | " + deviceSize(device) + " | " + removability
			if removability == "Removível" {
				groups[target] = 0
			}
		}
		key := [3]string{mount.MajorMinor, mount.Filesystem, mount.MountSource}
		switch {
		case binds[mount.ID].Target != "":
			groups[target] = 2
			detail = "Bind vinculado: " + binds[mount.ID].Source
		case mount.Subtree:
			groups[target] = 2
			detail = "Subárvore montada: " + mount.Root + " | " + detail
		case primary[key] != "" && primary[key] != target:
			groups[target] = 2
			detail = "Mesmo volume de " + primary[key]
		}
		volumes = append(volumes, pickerVolume{name: name, path: target, detail: detail})
	}
	sort.Slice(volumes, func(i, j int) bool {
		a, b := volumes[i].path, volumes[j].path
		if groups[a] != groups[b] {
			return groups[a] < groups[b]
		}
		return a < b
	})
	if report.Mounts.Status == "ok" && report.Devices.Data != nil {
		mounted := make(map[string]bool)
		mountedID := make(map[string]bool)
		for _, mount := range *report.Mounts.Data {
			mounted[mountBlock(mount)] = true
			mountedID[mount.MajorMinor] = true
		}
		for _, device := range *report.Devices.Data {
			if device.Kind != "partition" || device.MajorMinor == nil || mountedID[*device.MajorMinor] ||
				mounted[device.Name] || hiddenStorageDevice(device.Name) ||
				(device.ParentDisk != nil && hiddenStorageDevice(*device.ParentDisk)) {
				continue
			}
			name := label("/dev/" + device.Name)
			if name == "" {
				name = device.Name
			}
			volumes = append(volumes, pickerVolume{name: name, path: device.Name, detail: deviceSize(device) + " | Indisponível para navegação", unavailable: true})
		}
	}
	return volumes, nil
}

func readablePickerDirectory(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	dir, err := os.Open(path)
	if err != nil {
		return false
	}
	defer dir.Close()
	_, err = dir.Readdirnames(1)
	return err == nil || errors.Is(err, io.EOF)
}
