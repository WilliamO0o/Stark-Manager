package library

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

// BrowserFolder describes one discovered system folder and its last complete inventory.
type BrowserFolder struct {
	System, Path, Origin        string
	Snapshot                    *Snapshot
	Auxiliary, Console, Offline bool
	Identified                  bool
	NeedsCatalog                bool
	State                       string
}

// BrowserInventory describes discovery even when cache entries are unavailable.
type BrowserInventory struct {
	Folders     []BrowserFolder
	Examined    []string
	Pending     []Pending
	Limitations []string
}

// Browse discovers system folders and uses complete cached inventories first.
// Only cache misses require listing immediate entries of system folders.
func Browse(root fs.FS, storage diagnostic.StorageReport, lstat func(string) (fs.FileInfo, error), options UpdateOptions, catalog ...CatalogEntry) BrowserInventory {
	s := scanner{
		root: root, lstat: lstat, mountAt: storage.MountLookup(), options: options,
		identities: make(map[string]familyIdentity), volumeIDs: make(map[string]string),
		catalog: catalog, browsing: true,
	}
	s.discover(storage)
	result := BrowserInventory{Examined: s.report.Examined, Pending: s.report.Pending, Limitations: s.report.Limitations}
	result.Limitations = append(result.Limitations, storage.Devices.Issues...)
	result.Limitations = append(result.Limitations, storage.Mounts.Issues...)
	for _, job := range s.jobs {
		if strings.HasPrefix(job.system, ".") || (job.identity.family == "" && !auxiliary(job.system)) {
			continue
		}
		folder := BrowserFolder{System: job.system, Path: job.name, Origin: filepath.Base(filepath.Dir(job.name))}
		folder.Console = job.identity.kind == "console" || job.identity.kind == "handheld"
		folder.Auxiliary = job.auxiliary()
		mount := s.scanMount(job.name, job.source)
		if job.source != nil {
			folder.Origin = job.source.Name
		} else if mount != nil && mount.Partition != nil {
			folder.Origin += " / " + *mount.Partition
		}
		if mount == nil || mount.Filesystem == "autofs" {
			folder.State = "Pasta indisponivel"
			result.Folders = append(result.Folders, folder)
			continue
		}
		volume := s.volumeID(mount)
		if s.options.Cache != nil && (volume != "" || job.source != nil) {
			snapshot, err := s.options.Cache.load(job.cacheKey(volume))
			if err != nil {
				result.Pending = append(result.Pending, Pending{Path: job.name, Reason: "cache: " + err.Error()})
			}
			if snapshot != nil && snapshot.Complete && snapshot.RulesVersion == RulesVersion &&
				snapshot.Path == job.name && snapshot.System == job.system && snapshot.VolumeID == volume {
				folder.Snapshot = snapshot
				if snapshot.Empty {
					folder.State = "Pasta vazia"
				}
				result.Folders = append(result.Folders, folder)
				continue
			}
		}
		entries, listErr := fs.ReadDir(root, strings.TrimPrefix(job.name, "/"))
		switch {
		case listErr != nil:
			folder.State = "Erro de leitura"
			result.Pending = append(result.Pending, Pending{Path: job.name, Reason: listErr.Error()})
		case len(entries) == 0:
			folder.State = "Pasta vazia"
		case folder.Auxiliary:
			folder.State = "Pasta auxiliar"
		default:
			folder.State = "Sem cache: analisar"
		}
		result.Folders = append(result.Folders, folder)
	}
	represented := make(map[string]bool)
	for _, folder := range result.Folders {
		represented[filepath.Dir(folder.Path)] = true
	}
	for _, path := range result.Examined {
		if !represented[path] {
			result.Folders = append(result.Folders, BrowserFolder{
				Path: path, Origin: filepath.Base(path), State: "Sem sistemas conhecidos",
			})
			represented[path] = true
		}
	}
	if s.options.Cache != nil {
		offline := make(map[string]*LocalSource)
		for _, source := range s.report.LocalSources {
			if !represented[source.Path] {
				offline[source.Path] = source
			}
		}
		if len(offline) != 0 {
			snapshots, issues := s.options.Cache.Snapshots("")
			result.Limitations = append(result.Limitations, issues...)
			latest := make(map[string]*Snapshot)
			for i := range snapshots {
				snapshot := &snapshots[i]
				source := offline[filepath.Dir(snapshot.Path)]
				if source == nil || snapshot.LocalSource == nil || snapshot.LocalSource.Path != source.Path || snapshot.RulesVersion != RulesVersion {
					continue
				}
				if old := latest[snapshot.Path]; old == nil || snapshot.ExaminedAt.After(old.ExaminedAt) {
					latest[snapshot.Path] = snapshot
				}
			}
			for _, snapshot := range latest {
				source := offline[filepath.Dir(snapshot.Path)]
				identity := identifyFolder(source.Path, filepath.Base(snapshot.Path), catalog)
				job := folderJob{system: snapshot.System, identity: identity}
				if identity.family == "" && !job.auxiliary() {
					continue
				}
				result.Folders = append(result.Folders, BrowserFolder{
					System: snapshot.System, Path: snapshot.Path, Origin: source.Name, Snapshot: snapshot,
					Console: identity.kind == "console" || identity.kind == "handheld", Auxiliary: job.auxiliary(), Offline: true,
				})
				represented[source.Path] = true
			}
		}
	}
	for _, source := range s.report.LocalSources {
		if !represented[source.Path] {
			result.Folders = append(result.Folders, BrowserFolder{
				Path: source.Path, Origin: source.Name, State: "Origem indisponivel",
			})
			represented[source.Path] = true
		}
	}
	sort.Slice(result.Folders, func(i, j int) bool {
		a, b := result.Folders[i], result.Folders[j]
		aRoot, bRoot := a.Path, b.Path
		if a.System != "" {
			aRoot = filepath.Dir(a.Path)
		}
		if b.System != "" {
			bRoot = filepath.Dir(b.Path)
		}
		if aRoot != bRoot {
			return aRoot < bRoot
		}
		if a.Auxiliary != b.Auxiliary {
			return !a.Auxiliary
		}
		if a.System != b.System {
			return a.System < b.System
		}
		return a.Path < b.Path
	})
	return result
}
