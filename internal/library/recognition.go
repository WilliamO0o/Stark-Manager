package library

import (
	_ "embed"
	"path"
	"strings"
)

// catalog-k36-v1.tsv is extracted from the local K36 EmulationStation reference.
// Each row is a system ID, a path relative to /roms, and its declared extensions.
// Paths outside /roms (such as /opt/cmds) are outside the ROM library.
//
//go:embed catalog-k36-v1.tsv
var recognitionData string

var recognitionEntries = loadRecognitionCatalog()

func loadRecognitionCatalog() []CatalogEntry {
	var entries []CatalogEntry
	for _, row := range strings.Split(strings.TrimSpace(recognitionData), "\n") {
		fields := strings.Split(row, "\t")
		if len(fields) != 3 {
			panic("invalid embedded recognition catalog")
		}
		folder, _, _ := strings.Cut(fields[1], "/")
		entries = append(entries, CatalogEntry{
			Name: fields[0], Path: fields[1], Extension: fields[2], platform: platformForFolder(folder),
		})
	}
	return entries
}

func identifyQuickFolder(root, folder string) familyIdentity {
	var identity familyIdentity
	for _, entry := range recognitionEntries {
		top, rest, _ := strings.Cut(entry.Path, "/")
		if !strings.EqualFold(top, folder) {
			continue
		}
		entry.ResolvedPath = path.Join(root, folder, rest)
		identity.entries = append(identity.entries, entry)
	}
	if len(identity.entries) != 0 {
		identity.familyKind = standardFamilies[strings.ToLower(folder)]
		if identity.family == "" {
			identity.familyKind = familyKind{family: "other", kind: "system"}
		}
	}
	return identity
}
