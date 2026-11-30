package library

import (
	"slices"
	"strings"
	"testing"
)

func TestEmbeddedRecognitionCatalog(t *testing.T) {
	for _, entry := range recognitionEntries {
		if entry.Name != strings.ToLower(entry.Name) || entry.Path != strings.ToLower(entry.Path) ||
			entry.Extension != strings.ToLower(entry.Extension) {
			t.Errorf("catalog entry is not normalized: %+v", entry)
		}
		exts := strings.Fields(entry.Extension)
		if !slices.IsSorted(exts) || len(slices.Compact(exts)) != len(exts) {
			t.Errorf("catalog extensions are not sorted and unique: %+v", entry)
		}
	}
	snes := identifyQuickFolder("/library", "SNES").entries
	sufami := identifyQuickFolder("/library", "sufami").entries
	if len(snes) != 1 || len(sufami) != 1 || snes[0].Name != "snes" || sufami[0].Name != "snes" ||
		snes[0].ResolvedPath != "/library/SNES" || sufami[0].ResolvedPath != "/library/sufami" ||
		!slices.Contains(catalogExtensions(snes[0]), ".sfc") || slices.Contains(catalogExtensions(sufami[0]), ".sfc") {
		t.Fatalf("SNES and SuFami entries should preserve their independent paths and extensions: %+v, %+v", snes, sufami)
	}
	pico := identifyQuickFolder("/library", "pico-8").entries
	if len(pico) != 1 || pico[0].ResolvedPath != "/library/pico-8/carts" {
		t.Fatalf("nested catalog paths should be preserved: %+v", pico)
	}
	if unknown := identifyQuickFolder("/library", "gamate"); len(unknown.entries) != 0 || unknown.family != "" {
		t.Fatalf("a standard family alias absent from the catalog should be unidentified: %+v", unknown)
	}
}
