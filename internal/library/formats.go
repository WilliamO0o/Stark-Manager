package library

import "strings"

// Contextual formats are accepted only for a verified platform. Shared disc
// formats carry no platform identity by themselves.
var contextualFormats = map[string]string{
	// PX68k documents these disk images; .cmd and .m3u are descriptors.
	"x68000": ".2hd .dim .hdf .hdm .xdf",
	"psp":    ".cso .iso .chd", "pspminis": ".cso .iso .chd",
	"psx": ".chd", "segacd": ".chd .iso", "saturn": ".chd .iso",
	"dreamcast": ".chd .cdi", "3do": ".chd .iso", "amigacd32": ".chd .iso",
	"pcenginecd": ".chd .iso", "turbografxcd": ".chd .iso",
	"pcfx": ".chd", "neogeocd": ".chd",
	"wonderswan": ".ws .wsc", "wonderswancolor": ".ws .wsc",
	"ngp": ".ngp .ngc", "ngpc": ".ngp .ngc",
	"genesis": ".md .mdx .smd .gen", "megadrive": ".md .mdx .smd .gen",
	"pcengine": ".pce", "turbografx": ".pce", "supergrafx": ".pce .sgx",
	"atari800": ".atr .atx .xex", "atarixegs": ".atr .atx .xex",
	"amiga": ".adf .ipf", "atarist": ".st .stx .msa .ipf",
	"c64": ".d64 .g64 .t64 .crt", "c128": ".d64 .g64 .t64 .crt",
}

func contextualROM(ext, platform string) bool {
	return strings.Contains(" "+contextualFormats[platform]+" ", " "+ext+" ")
}

func possibleROM(ext string) bool {
	if romSystemByExtension[ext] != "" {
		return true
	}
	for platform := range contextualFormats {
		if contextualROM(ext, platform) {
			return true
		}
	}
	return false
}

func auxiliaryROMPath(name string) bool {
	for _, part := range strings.Split(strings.ToLower(name), "/") {
		switch part {
		case "bios", "firmware", "system", "saves", "savedata", "states", "savestates", "save_states", "ppsspp_state", "cheats", "flash0", "textures", "media", "images", "downloaded_images", "videos", "downloaded_videos", "covers":
			return true
		}
	}
	base := strings.ToLower(name[strings.LastIndex(name, "/")+1:])
	return strings.HasPrefix(base, "bios") || strings.HasPrefix(base, "[bios]") ||
		strings.HasPrefix(base, "scph") || strings.HasPrefix(base, "kickstart")
}

// FormatCoverage preserves catalog order and entries even when IDs or paths repeat.
type FormatCoverage struct {
	CatalogEntry
	Declared   []string `json:"declared"`
	Recognized []string `json:"recognized"`
	Uncovered  []string `json:"uncovered"`
}

func Coverage(entries []CatalogEntry) []FormatCoverage {
	out := make([]FormatCoverage, 0, len(entries))
	for _, entry := range entries {
		row := FormatCoverage{CatalogEntry: entry, Declared: []string{}, Recognized: []string{}, Uncovered: []string{}}
		seen := map[string]bool{}
		platform := catalogROMPlatform(entry)
		for _, ext := range catalogExtensions(entry) {
			if seen[ext] {
				continue
			}
			seen[ext] = true
			row.Declared = append(row.Declared, ext)
			if (platform != "" && romSystemByExtension[ext] == platform) || contextualROM(ext, platform) {
				row.Recognized = append(row.Recognized, ext)
			} else {
				row.Uncovered = append(row.Uncovered, ext)
			}
		}
		out = append(out, row)
	}
	return out
}
