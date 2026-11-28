package library_test

import (
	"testing"
	"testing/fstest"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func TestConfirmedFormatsAndAuxiliaryFiles(t *testing.T) {
	root := fstest.MapFS{
		"proc/self/mountinfo": {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")},
		"etc/fstab":           {},
		"roms/psp/Game.CSO":   {}, "roms/psx/Game.cso": {}, "roms/psp/Media.png": {},
		"roms/psp/Update.pbp": {}, "roms/psx/Track01.bin": {}, "roms/psx/Game.cue": {},
		"roms/psx/Game.m3u": {}, "roms/psx/Game.chd": {}, "roms/psx/BIOS/Boot.chd": {},
		"roms/atarilynx/Game.lnx": {}, "roms/n64/Game.z64": {}, "roms/mastersystem/Game.sms": {},
		"roms/snes/Broken.zip":  {Data: []byte("broken")},
		"roms/snes/Nested.zip":  {Data: zipFixture(t, "nested.zip")},
		"roms/snes/Missing.rar": {},
	}
	report := collect(root, root, "")
	want := map[string]int{"psp": 1, "psx": 1, "atarilynx": 1, "n64": 1, "mastersystem": 1, "snes": 0}
	for _, system := range report.Systems {
		if system.Counts["games"] != want[system.Name] {
			t.Errorf("%s: %v", system.Name, system.Counts)
		}
		if system.Name == "psp" && system.Counts["images"] != 1 {
			t.Errorf("image lost: %v", system.Counts)
		}
	}
	if len(report.Pending) != 2 || report.Pending[0].Kind != "invalid_package" || report.Pending[1].Kind != "nested_package" {
		t.Errorf("incorrect package diagnostics: %+v", report.Pending)
	}
	entries := library.Coverage([]library.CatalogEntry{
		{Name: "ppsspp", FullName: "PlayStation Portable", Path: "/roms/psp", Extension: ".CSO .iso .m3u"},
		{Name: "psx", FullName: "PlayStation", Path: "/roms/psx", Extension: ".cso .chd .cue"},
		{Name: "snes", FullName: "SuFami Turbo", Path: "/roms/sufami", Extension: ".st .smc"},
		{Name: "snes", FullName: "Super NES", Path: "/roms/snes", Extension: ".sfc"},
	})
	if len(entries) != 4 || len(entries[0].Recognized) != 2 || len(entries[1].Recognized) != 1 ||
		entries[1].Uncovered[0] != ".cso" || entries[2].Path == entries[3].Path {
		t.Fatalf("incorrect coverage: %+v", entries)
	}
}

func TestX68000DiskFormatsAreContextual(t *testing.T) {
	root := fstest.MapFS{
		"proc/self/mountinfo":  {Data: []byte("1 1 8:1 / / rw - ext4 /dev/sda1 rw\n")},
		"etc/fstab":            {},
		"roms/x68000/Game.DIM": {}, "roms/x68000/Game.2HD": {},
		"roms/x68000/Game.hdf": {}, "roms/x68000/Game.hdm": {}, "roms/x68000/Game.xdf": {},
		"roms/x68000/Game.hds": {}, "roms/x68000/Game.cmd": {}, "roms/x68000/Game.m3u": {},
		"roms/x68000/BIOS/Firmware.dim": {}, "roms/x68000/savedata/Backup.hdf": {},
		"roms/x68000/Cover.png": {}, "roms/psx/Game.pbp": {}, "roms/psp/Fake.dim": {},
	}
	report := collect(root, root, "")
	for _, system := range report.Systems {
		want := 0
		if system.Name == "x68000" {
			want = 5
			if system.Counts["images"] != 1 {
				t.Errorf("cover not classified: %v", system.Counts)
			}
		}
		if system.Counts["games"] != want {
			t.Errorf("%s: got %v, want %d game candidates", system.Name, system.Counts, want)
		}
	}
}
