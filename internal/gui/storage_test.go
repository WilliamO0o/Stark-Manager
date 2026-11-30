package gui

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

func TestStorageFiltersAndNavigatesDisksPartitionsAndLinks(t *testing.T) {
	disk, part, spare, loop, activeID := "sdb", "sdb1", "sdb2", "loop0", uint64(3)
	size := uint64(16 << 30)
	devices := []diagnostic.StorageDevice{
		{BlockDevice: diagnostic.BlockDevice{Name: disk, Kind: "device", SizeBytes: &size}},
		{BlockDevice: diagnostic.BlockDevice{Name: part, Kind: "partition", SizeBytes: &size}, ParentDisk: &disk},
		{BlockDevice: diagnostic.BlockDevice{Name: spare, Kind: "partition"}, ParentDisk: &disk},
		{BlockDevice: diagnostic.BlockDevice{Name: loop, Kind: "device"}},
	}
	mounts := []diagnostic.Mount{
		{ID: 1, ParentID: 1, Target: "/", Root: "/", Filesystem: "overlay"},
		{ID: 2, ParentID: 1, Target: "/media/SD", Root: "/", Filesystem: "vfat", Device: &disk, Partition: &part},
		{ID: 3, ParentID: 1, Target: "/roms", Root: "/games", Filesystem: "vfat", Device: &disk, Partition: &part, Subtree: true},
		{ID: 4, ParentID: 1, Target: "/snap/app", Root: "/", Filesystem: "squashfs", Device: &loop},
		{ID: 5, ParentID: 1, Target: "/mnt/image", Root: "/", Filesystem: "squashfs"},
	}
	binds := []diagnostic.ConfiguredBind{
		{Source: "/media/SD/games", Target: "/roms", Status: diagnostic.BindCompatible, ActiveMountID: &activeID},
		{Source: "/media/SD/saves", Target: "/saves", Status: diagnostic.BindNotObserved},
	}
	report := diagnostic.StorageReport{
		Devices:    diagnostic.Section[[]diagnostic.StorageDevice]{Data: &devices},
		Mounts:     diagnostic.Section[[]diagnostic.Mount]{Data: &mounts, Status: "ok"},
		Configured: diagnostic.Section[[]diagnostic.ConfiguredBind]{Data: &binds},
	}
	cards := StorageCards(fstest.MapFS{"sys/class/block/sdb/removable": {Data: []byte("1\n")}}, report, func(target string) *Usage {
		if target != "/media/SD" {
			t.Errorf("unexpected usage probe: %s", target)
		}
		return &Usage{Used: 8 << 30, Free: 8 << 30}
	})
	if len(cards) != 2 || cards[0].Kind != "Disco" || cards[1].Title != "Montagens vinculadas: 1" || len(cards[1].Children) != 2 {
		t.Fatalf("filters or bind section: %+v", cards)
	}
	d := diagnosis{tab: 1, diagnosticPage: diagnosticPage{cards: cards}}
	d.handle(confirm, nil, nil, nil)
	if len(d.cards) != 2 || !strings.Contains(d.cards[0].Detail, "16.0 GiB | vfat | /media/SD") ||
		d.cards[0].Usage == nil || d.cards[0].Usage.ratio() != 0.5 ||
		d.cards[1].Usage != nil || !strings.Contains(d.cards[1].Detail, "Desmontada") {
		t.Fatalf("partition view: %+v", d.cards)
	}
	if !d.back() || d.cursor != 0 {
		t.Fatal("disk selection was lost")
	}
	d.handle(down, nil, nil, nil)
	d.handle(confirm, nil, nil, nil)
	if d.cards[0].Title != "Origem: /media/SD/games" || d.cards[0].Detail != "Destino: /roms" {
		t.Fatalf("bind details: %+v", d.cards)
	}
}

func TestDiagnosticCardScrollReachesLastItem(t *testing.T) {
	d := diagnosis{tab: 1, diagnosticPage: diagnosticPage{cards: make([]StorageCard, 7)}}
	start, end, total := d.window()
	if listPosition(start, end, total) != "Itens 1-4 de 7" {
		t.Fatal(d)
	}
	for range 10 {
		d.handle(down, nil, nil, nil)
	}
	start, end, total = d.window()
	if listPosition(start, end, total) != "Itens 4-7 de 7" {
		t.Fatal(d)
	}
	d.handle(up, nil, nil, nil)
	if d.cursor != 5 {
		t.Fatal(d)
	}
}

func TestSystemCardsShowsAvailableUsageOnly(t *testing.T) {
	total, available, percent := uint64(100), uint64(37), uint64(50)
	memory := diagnostic.Memory{TotalBytes: &total, AvailableBytes: &available}
	batteries := []diagnostic.Battery{{Name: "BAT1", CapacityPercent: &percent}, {Name: "BAT2", Status: "Discharging"}}
	cards := SystemCards(diagnostic.Report{
		Memory:    diagnostic.Section[diagnostic.Memory]{Data: &memory},
		Batteries: diagnostic.Section[[]diagnostic.Battery]{Data: &batteries},
	}, nil, false)
	if len(cards) != 4 || cards[0].Usage == nil || cards[0].Usage.Used != 63 ||
		cards[1].Usage != nil || !strings.Contains(cards[2].Title, "50%") || strings.Contains(cards[3].Title, "%") {
		t.Fatalf("system cards: %+v", cards)
	}
}

func TestBatteryMeterUsesOnlyReportedPowerData(t *testing.T) {
	percent := uint64(88)
	batteries := []diagnostic.Battery{
		{Name: "battery", Status: "Discharging", CapacityPercent: &percent},
		{Name: "other", Status: "Not charging"},
	}
	root := fstest.MapFS{
		"sys/class/power_supply/AC/type":   {Data: []byte("Mains\n")},
		"sys/class/power_supply/AC/online": {Data: []byte("1\n")},
	}
	cards := SystemCards(diagnostic.Report{
		Batteries: diagnostic.Section[[]diagnostic.Battery]{Data: &batteries},
	}, nil, ExternalPower(root))
	battery, other := cards[2], cards[3]
	if battery.Percent == nil || *battery.Percent != 88 || battery.Detail != "Descarregando" ||
		other.Percent != nil || other.Detail != "Conectada à energia" || !strings.Contains(other.Title, "indisponível") {
		t.Fatalf("battery meters: %+v", cards)
	}
	if batteryState("Full", false) == "Conectada à energia" || batteryState("Charging", false) != "Carregando" {
		t.Fatal("battery power states are misleading")
	}
}
