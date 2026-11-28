package gui

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

// StorageCard keeps block devices, mounts and configured links distinct.
type StorageCard struct {
	Kind, Title, Detail string
	Usage               *Usage
	Percent             *uint64
	Children            []StorageCard
}

func deviceSize(device diagnostic.StorageDevice) string {
	if device.SizeBytes == nil {
		return "Tamanho indisponível"
	}
	return displaySize(*device.SizeBytes)
}

func deviceIndex(report diagnostic.StorageReport) map[string]diagnostic.StorageDevice {
	index := make(map[string]diagnostic.StorageDevice)
	if report.Devices.Data != nil {
		for _, device := range *report.Devices.Data {
			index[device.Name] = device
		}
	}
	return index
}

func removableLabel(root fs.FS, device diagnostic.StorageDevice) string {
	name := device.Name
	if device.ParentDisk != nil {
		name = *device.ParentDisk
	}
	if name == "" || root == nil {
		return "Remoção desconhecida"
	}
	data, err := fs.ReadFile(root, path.Join("sys/class/block", name, "removable"))
	if err == nil {
		switch strings.TrimSpace(string(data)) {
		case "1":
			return "Removível"
		case "0":
			return "Não removível"
		}
	}
	return "Remoção desconhecida"
}

func mountBlock(m diagnostic.Mount) string {
	if m.Partition != nil {
		return *m.Partition
	}
	if m.Device != nil {
		return *m.Device
	}
	return ""
}

func observedBinds(report diagnostic.StorageReport) map[uint64]diagnostic.ConfiguredBind {
	binds := make(map[uint64]diagnostic.ConfiguredBind)
	if report.Configured.Data != nil {
		for _, bind := range *report.Configured.Data {
			if bind.Status == diagnostic.BindCompatible && bind.ActiveMountID != nil {
				binds[*bind.ActiveMountID] = bind
			}
		}
	}
	return binds
}

type Usage struct{ Used, Free uint64 }

func (u Usage) ratio() float64 {
	total := float64(u.Used) + float64(u.Free)
	if total == 0 {
		return 0
	}
	return float64(u.Used) / total
}

func hiddenStorageDevice(name string) bool {
	return strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "zram") || strings.HasPrefix(name, "ram")
}

func hiddenStorageMount(m diagnostic.Mount) bool {
	return m.Filesystem == "squashfs" || m.Target == "/snap" || strings.HasPrefix(m.Target, "/snap/") ||
		strings.HasPrefix(m.Target, "/var/lib/snapd/snap/") || hiddenStorageDevice(mountBlock(m)) ||
		strings.HasPrefix(m.MountSource, "/dev/loop")
}

func StorageCards(root fs.FS, report diagnostic.StorageReport, usage func(string) *Usage) []StorageCard {
	var cards, linked []StorageCard
	devices := deviceIndex(report)
	children := make(map[string][]diagnostic.StorageDevice)
	mounts := make(map[string][]diagnostic.Mount)
	boundMounts := make(map[string]diagnostic.Mount)
	binds := observedBinds(report)
	visible := report.MountLookup()
	hiddenIDs := make(map[uint64]bool)
	if report.Mounts.Data != nil {
		for _, mount := range *report.Mounts.Data {
			if hiddenStorageMount(mount) {
				hiddenIDs[mount.ID] = true
				continue
			}
			if active := visible(mount.Target); active == nil || active.ID != mount.ID {
				continue
			}
			if _, bind := binds[mount.ID]; bind {
				boundMounts[mountBlock(mount)] = mount
				continue
			}
			if key := mountBlock(mount); key != "" && devices[key].Name != "" {
				mounts[key] = append(mounts[key], mount)
			} else if dataMount(mount) {
				mounts[""] = append(mounts[""], mount)
			}
		}
	}
	mountCards := func(key string) []StorageCard {
		var result []StorageCard
		for _, mount := range mounts[key] {
			card := StorageCard{Kind: "Montagem", Title: mount.Target, Detail: mount.Filesystem}
			if mount.Subtree {
				card.Detail += " | subárvore " + mount.Root
			}
			if usage != nil {
				card.Usage = usage(mount.Target)
			}
			result = append(result, card)
		}
		return result
	}
	makeDevice := func(device diagnostic.StorageDevice) StorageCard {
		card := StorageCard{Kind: "Disco", Title: device.Name, Detail: deviceSize(device), Children: mountCards(device.Name)}
		switch {
		case device.Kind == "partition":
			card.Kind = "Partição"
			switch len(card.Children) {
			case 0:
				if bind, exists := boundMounts[device.Name]; exists {
					card.Detail += " | " + bind.Filesystem + " | vínculo em " + bind.Target
					if usage != nil {
						card.Usage = usage(bind.Target)
					}
				} else if report.Mounts.Status == "ok" {
					card.Detail += " | Desmontada"
				} else {
					card.Detail += " | Montagem não confirmada"
				}
			case 1:
				mount := card.Children[0]
				card.Detail += " | " + mount.Detail + " | " + mount.Title
				card.Usage = mount.Usage
			default:
				mount := card.Children[0]
				card.Detail += " | " + mount.Detail + " | " + fmt.Sprintf("%d montagens", len(card.Children))
			}
		case strings.HasPrefix(device.Name, "dm-"), strings.HasPrefix(device.Name, "md"):
			card.Kind = "Dispositivo lógico"
		default:
			card.Detail += " | " + removableLabel(root, device)
		}
		if device.Slot != nil && device.Slot.Evidence != "" {
			card.Detail += " | " + device.Slot.Name
		}
		return card
	}
	if report.Devices.Data != nil {
		for _, device := range *report.Devices.Data {
			if !hiddenStorageDevice(device.Name) && device.Kind == "partition" && device.ParentDisk != nil &&
				!hiddenStorageDevice(*device.ParentDisk) && devices[*device.ParentDisk].Kind == "device" {
				children[*device.ParentDisk] = append(children[*device.ParentDisk], device)
			}
		}
		for _, device := range *report.Devices.Data {
			if hiddenStorageDevice(device.Name) || (device.ParentDisk != nil && hiddenStorageDevice(*device.ParentDisk)) {
				continue
			}
			if device.Kind == "partition" && device.ParentDisk != nil && devices[*device.ParentDisk].Kind == "device" {
				continue
			}
			card := makeDevice(device)
			for _, part := range children[device.Name] {
				card.Children = append(card.Children, makeDevice(part))
			}
			if card.Kind == "Disco" && len(children[device.Name]) > 0 {
				card.Detail += fmt.Sprintf(" | %d partições", len(children[device.Name]))
			}
			if card.Kind == "Disco" && len(card.Children) == 0 {
				card.Children = []StorageCard{{Kind: "Partições", Title: "Nenhuma partição observada"}}
			}
			cards = append(cards, card)
		}
	}
	cards = append(cards, mountCards("")...)
	activeCount := 0
	if report.Configured.Data != nil {
		for _, bind := range *report.Configured.Data {
			if bind.ActiveMountID != nil && hiddenIDs[*bind.ActiveMountID] {
				continue
			}
			status := "comparação indeterminada"
			switch bind.Status {
			case diagnostic.BindCompatible:
				status = "ativo"
				activeCount++
			case diagnostic.BindNotObserved:
				status = "sem montagem observada"
			case diagnostic.BindDifferent:
				status = "destino ocupado por outra origem"
			}
			linked = append(linked, StorageCard{Kind: "Bind | " + status, Title: "Origem: " + bind.Source, Detail: "Destino: " + bind.Target})
		}
	}
	bindTitle := fmt.Sprintf("Montagens vinculadas: %d", activeCount)
	if report.Configured.Data == nil {
		bindTitle = "Montagens vinculadas: indeterminado"
	}
	cards = append(cards, StorageCard{Kind: "Binds", Title: bindTitle,
		Detail: fmt.Sprintf("%d configurações conhecidas", len(linked)), Children: linked})
	for _, issues := range [][]string{report.Devices.Issues, report.Mounts.Issues, report.Configured.Issues} {
		for _, issue := range issues {
			cards = append(cards, StorageCard{Kind: "Limitação", Title: issue})
		}
	}
	return cards
}

func SystemCards(report diagnostic.Report, storage *Usage, externalPower bool) []StorageCard {
	var cards []StorageCard
	if sys := report.System.Data; sys != nil {
		cards = append(cards, StorageCard{Kind: "Sistema", Title: sys.Hostname, Detail: strings.TrimSpace(sys.OSName + " | " + sys.Architecture + " | " + sys.KernelRelease)})
	}
	ram := StorageCard{Kind: "RAM", Title: "Uso indisponível"}
	if m := report.Memory.Data; m != nil && m.TotalBytes != nil && m.AvailableBytes != nil && *m.AvailableBytes <= *m.TotalBytes {
		ram.Title = displaySize(*m.TotalBytes) + " no total"
		ram.Usage = &Usage{*m.TotalBytes - *m.AvailableBytes, *m.AvailableBytes}
	}
	disk := StorageCard{Kind: "Armazenamento do sistema", Title: "Uso indisponível"}
	if storage != nil {
		disk.Title, disk.Usage = "Sistema de arquivos em /", storage
	}
	cards = append(cards, ram, disk)
	if report.Batteries.Data != nil {
		for _, battery := range *report.Batteries.Data {
			if battery.Present != nil && !*battery.Present {
				continue
			}
			card := StorageCard{Kind: "Bateria", Title: battery.Name, Detail: batteryState(battery.Status, externalPower)}
			if percent := battery.CapacityPercent; percent != nil && *percent <= 100 {
				card.Percent = percent
				card.Title += fmt.Sprintf(" | %d%%", *percent)
			} else {
				card.Title += " | Carga indisponível"
			}
			cards = append(cards, card)
		}
	}
	return cards
}

func dataMount(m diagnostic.Mount) bool {
	if hiddenStorageMount(m) {
		return false
	}
	for _, system := range []string{"/boot", "/dev", "/etc", "/proc", "/sys", "/snap", "/usr", "/var", "/tmp", "/run/credentials", "/run/user"} {
		if m.Target == system || strings.HasPrefix(m.Target, system+"/") {
			return false
		}
	}
	if !path.IsAbs(m.Target) || m.Target == "/" || m.Target == "/run" {
		return false
	}
	switch m.Filesystem {
	case "autofs", "tmpfs", "devtmpfs", "overlay", "squashfs", "nsfs", "proc", "sysfs", "cgroup", "cgroup2", "ramfs", "debugfs", "tracefs":
		return false
	case "nfs", "nfs4", "cifs", "smb3", "fuse.sshfs", "zfs":
		return true
	}
	if m.Device != nil || m.Partition != nil || strings.HasPrefix(m.MountSource, "/dev/") {
		return true
	}
	for _, data := range []string{"/media", "/run/media", "/mnt", "/roms", "/roms2"} {
		if m.Target == data || strings.HasPrefix(m.Target, data+"/") {
			return true
		}
	}
	return false
}

// ExternalPower uses only online power supplies reported by the kernel.
func ExternalPower(root fs.FS) bool {
	const base = "sys/class/power_supply"
	entries, _ := fs.ReadDir(root, base)
	for _, entry := range entries {
		dir := path.Join(base, entry.Name())
		typ, _ := fs.ReadFile(root, path.Join(dir, "type"))
		supply := strings.TrimSpace(string(typ))
		if supply != "Mains" && supply != "Wireless" && !strings.HasPrefix(supply, "USB") {
			continue
		}
		online, _ := fs.ReadFile(root, path.Join(dir, "online"))
		if strings.TrimSpace(string(online)) == "1" {
			return true
		}
	}
	return false
}

func batteryState(status string, externalPower bool) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "charging":
		return "Carregando"
	case "discharging":
		return "Descarregando"
	}
	if externalPower {
		return "Conectada à energia"
	}
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "full":
		return "Carga completa"
	case "not charging":
		return "Sem carregar"
	default:
		return "Estado indisponível"
	}
}
