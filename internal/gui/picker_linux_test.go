package gui

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

func TestLinuxPickerShowsAccessibleDataVolumes(t *testing.T) {
	root := fstest.MapFS{"proc/self/mountinfo": {Data: []byte(
		"1 1 8:1 / / rw - ext4 /dev/sda1 rw\n" +
			"2 1 0:2 / /proc rw - proc proc rw\n" +
			"3 1 0:3 / /sys rw - sysfs sysfs rw\n" +
			"4 1 0:4 / /dev rw - devtmpfs udev rw\n" +
			"5 1 8:2 / /run/media/will/HD\\040Externo rw - exfat /dev/sda2 rw\n" +
			"6 1 179:2 / /roms rw - ext4 /dev/mmcblk1p2 rw\n" +
			"7 1 8:3 / /mnt/privado rw - ext4 /dev/sda3 rw\n" +
			"8 1 0:8 / /snap/app rw - squashfs /dev/loop0 ro\n" +
			"9 1 8:4 / /boot rw - ext4 /dev/sda4 rw\n" +
			"10 1 8:2 /jogos /mnt/jogos rw - exfat /dev/sda2 rw\n"),
	}}
	report := diagnostic.CollectStorage(root, nil)
	id := uint64(10)
	report.Configured.Data = &[]diagnostic.ConfiguredBind{{
		Source: "/run/media/will/HD Externo/jogos", Target: "/mnt/jogos",
		Status: diagnostic.BindCompatible, ActiveMountID: &id,
	}}
	volumes, err := linuxPickerVolumes(report, func(source string) string {
		if source == "/dev/sda2" {
			return "Coleção portátil"
		}
		return ""
	}, func(path string) bool {
		switch path {
		case "/roms", "/run/media/will/HD Externo", "/mnt/jogos":
			return true
		case "/mnt/privado":
			return false
		default:
			t.Errorf("unexpected access probe: %q", path)
			return false
		}
	}, root)
	want := []pickerVolume{
		{name: "roms", path: "/roms", detail: "Volume montado"},
		{name: "Coleção portátil", path: "/run/media/will/HD Externo", detail: "Volume montado"},
		{name: "Coleção portátil", path: "/mnt/jogos", detail: "Bind vinculado: /run/media/will/HD Externo/jogos"},
	}
	if err != nil || !reflect.DeepEqual(volumes, want) {
		t.Fatalf("volumes = %+v, err = %v", volumes, err)
	}
}

func TestPickerSeparatesUnmountedAndKeepsThemUnavailable(t *testing.T) {
	root := fstest.MapFS{"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")}}
	report := diagnostic.CollectStorage(root, nil)
	mounted, unmounted := "8:1", "8:2"
	report.Devices.Data = &[]diagnostic.StorageDevice{
		{BlockDevice: diagnostic.BlockDevice{Name: "sda1", Kind: "partition"}, MajorMinor: &mounted},
		{BlockDevice: diagnostic.BlockDevice{Name: "sda2", Kind: "partition"}, MajorMinor: &unmounted},
	}
	items, err := linuxPickerVolumes(report, func(string) string { return "" }, func(string) bool { return true }, root)
	if err != nil || len(items) != 1 || items[0].name != "sda2" || !items[0].unavailable {
		t.Fatalf("unmounted list: %+v, %v", items, err)
	}
	p := folderPicker{page: pickerDevices, listing: directoryListing{volumes: items}}
	p.handle(confirm)
	if p.page != pickerDevices || p.canSelect() {
		t.Fatal("unmounted partition was opened")
	}
}
