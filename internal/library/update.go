package library

import (
	"context"
	"errors"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

type UpdateOptions struct {
	hashROMs bool
	// Roots replaces automatic discovery when the list is nonempty.
	Roots []string
	// PrimaryOnly checks only the first readable automatic root.
	PrimaryOnly   bool
	automaticRoot string
	directRoots   bool
	// Folder limits an update to one exact system directory.
	Folder string
	Cache  *Cache
	// Context and Measure are used by interactive inventory updates.
	Context  context.Context
	Measure  bool
	Force    bool
	VolumeID func(*diagnostic.Mount) string
	Progress func(Event)
}

type Event struct {
	Phase  string
	Path   string
	Files  int
	Done   int
	Total  int
	Result *Snapshot
}

type folderJob struct {
	system, name string
	identity     familyIdentity
	source       *LocalSource
}

func (job folderJob) cacheKey(volume string) string {
	key := job.name + "\x00" + volume
	if job.source != nil {
		return job.source.Path + "\x00" + key
	}
	return key
}

func (s *scanner) event(phase string, snapshot *Snapshot) {
	if s.options.Progress != nil {
		s.options.Progress(Event{phase, s.active.name, s.examinedFiles, s.done, len(s.jobs), snapshot})
	}
}

func (job folderJob) auxiliary() bool {
	return job.identity.family == "support" || job.identity.kind == "auxiliary" || (auxiliary(job.system) && job.system != "ports")
}

func (s *scanner) cancelled() bool {
	return s.options.Context != nil && s.options.Context.Err() != nil
}

func (s *scanner) updateFolders() {
	sort.Slice(s.jobs, func(i, j int) bool {
		a, b := s.jobs[i], s.jobs[j]
		if a.system != b.system {
			return a.system < b.system
		}
		if a.name != b.name {
			return a.name < b.name
		}
		return a.source != nil && b.source != nil && a.source.Path < b.source.Path
	})
	all := s.groups
	for _, job := range s.jobs {
		if s.cancelled() {
			break
		}
		s.active, s.examinedFiles, s.folderEmpty = job, 0, false
		s.sizes, s.sizeIncomplete = Sizes{}, false
		s.groups = make(map[groupKey]*group)
		s.previous, s.current = nil, make(map[string]FileRecord)
		mount := s.scanMount(job.name, job.source)
		identity := s.volumeID(mount)
		key := job.cacheKey(identity)
		if s.options.Cache != nil && (!s.options.Force || s.options.Context == nil) {
			previous, err := s.options.Cache.load(key)
			if err != nil {
				s.report.Limitations = append(s.report.Limitations, "cache: "+err.Error())
			}
			if previous != nil && previous.Path == job.name && previous.VolumeID == identity {
				s.event("cached", previous)
				if !s.options.Force && previous.RulesVersion == RulesVersion {
					s.previous = previous.Files
				}
			}
			if !s.options.Force {
				partial, err := readSnapshotFile(s.options.Cache.partialName(key), true)
				if err != nil && !errors.Is(err, fs.ErrNotExist) {
					s.report.Limitations = append(s.report.Limitations, "cache parcial: "+err.Error())
				}
				if partial != nil && partial.RulesVersion == RulesVersion && partial.Path == job.name &&
					partial.VolumeID == identity && (previous == nil || partial.ExaminedAt.After(previous.ExaminedAt)) {
					if s.previous == nil {
						s.previous = make(map[string]FileRecord)
					}
					for name, record := range partial.Files {
						s.previous[name] = record
					}
				}
			}
		}
		s.event("folder", nil)
		pendingStart, portsStart := len(s.report.Pending), len(s.report.Ports)
		complete := true
		switch {
		case job.system == "ports":
			s.scanPorts(job.name, job.identity.entries)
		case s.options.Measure && job.auxiliary():
			_, complete = s.walk(job.system, job.name, "", make(map[location]bool))
		case auxiliary(job.system):
			if mount != nil && mount.Filesystem != "autofs" {
				item := s.origin(job.system, fileLocation(mount, job.name).volume, mount)
				item.paths[job.name] = true
				item.result.CatalogOnly = true
			}
		default:
			_, complete = s.walk(job.system, job.name, "", make(map[location]bool))
		}
		result := Snapshot{
			ExaminedAt: time.Now().UTC(), RulesVersion: RulesVersion, System: job.system,
			Path: job.name, LocalSource: job.source, VolumeID: identity, Files: s.current,
			Systems: []System{}, Ports: s.report.Ports[portsStart:],
			Pending: s.report.Pending[pendingStart:], Empty: s.folderEmpty, Complete: complete && len(s.report.Pending) == pendingStart,
		}
		if mount != nil {
			result.Device, result.Partition = mount.Device, mount.Partition
		}
		for key, item := range s.groups {
			if all[key] == nil {
				all[key] = s.newGroup(key.system, item.result.Partition, item.result.Device)
			}
			mergeGroup(all[key], item)
			item.finish()
			s.identifyGroup(&item.result)
			result.Systems = append(result.Systems, item.result)
		}
		sort.Slice(result.Systems, func(i, j int) bool { return result.Systems[i].Paths[0] < result.Systems[j].Paths[0] })
		if s.cancelled() {
			return
		}
		if s.options.Measure && !s.sizeIncomplete {
			result.Sizes = &Sizes{Total: s.sizes.Total, Games: s.sizes.Games, Saves: s.sizes.Saves}
		}
		if s.options.Cache != nil && (result.Complete || (s.options.Context == nil && len(result.Files) != 0)) {
			snapshot := result
			if !snapshot.Complete {
				snapshot.Systems, snapshot.Ports = nil, nil
			}
			if s.options.Context != nil {
				s.event("saving", nil)
			}
			if err := s.options.Cache.saveContext(s.options.Context, key, snapshot); err != nil {
				if s.options.Context != nil {
					result.Complete = false
				}
				s.report.Limitations = append(s.report.Limitations, "cache: "+err.Error())
			}
		}
		if result.Empty {
			s.report.EmptySystemFolders = append(s.report.EmptySystemFolders, job.name)
		}
		s.done++
		s.event("finished", &result)
	}
	s.groups = all
}

func mergeGroup(dst, src *group) {
	for name := range src.paths {
		dst.paths[name] = true
	}
	for category, count := range src.result.Counts {
		dst.result.Counts[category] += count
	}
	dst.result.CatalogOnly = src.result.CatalogOnly
	dst.result.EmptyFolders = append(dst.result.EmptyFolders, src.result.EmptyFolders...)
	dst.result.FoldersWithoutGames = append(dst.result.FoldersWithoutGames, src.result.FoldersWithoutGames...)
	dst.result.Files = append(dst.result.Files, src.result.Files...)
	dst.result.Games = append(dst.result.Games, src.result.Games...)
	dst.result.ROMChecks = append(dst.result.ROMChecks, src.result.ROMChecks...)
	dst.result.UnknownFiles = append(dst.result.UnknownFiles, src.result.UnknownFiles...)
	dst.result.UninspectedPackages = append(dst.result.UninspectedPackages, src.result.UninspectedPackages...)
	dst.result.DuplicateFiles += src.result.DuplicateFiles
	dst.result.DuplicateGames += src.result.DuplicateGames
	dst.related = append(dst.related, src.related...)
}

func (s *scanner) volumeID(mount *diagnostic.Mount) string {
	if mount == nil || mount == &unlinkedLocalMount || s.options.VolumeID == nil {
		return ""
	}
	if id, ok := s.volumeIDs[mount.MajorMinor]; ok {
		return id
	}
	id := s.options.VolumeID(mount)
	s.volumeIDs[mount.MajorMinor] = id
	return id
}

func (s *scanner) noteFile() {
	s.examinedFiles++
	s.event("file", nil)
}

func (s *scanner) measureFile(name, category string) {
	if !s.options.Measure || s.cancelled() {
		return
	}
	if record, ok := s.current[name]; ok {
		s.sizes.add(category, record.Size)
		return
	}
	info, err := s.lstat(name)
	if err != nil {
		s.sizeIncomplete = true
		s.pending(name, err.Error())
		return
	}
	if !info.Mode().IsRegular() {
		s.sizeIncomplete = true
		s.pending(name, "arquivo mudou durante a análise")
		return
	}
	s.sizes.add(category, info.Size())
}

func (s *scanner) listFolder(name string, loc location) ([]fs.DirEntry, error) {
	if s.options.Context != nil {
		s.event("directory", nil)
	}
	if entries, ok := s.listings[loc]; ok {
		// An alias may have inaccessible ancestors even when the first
		// path to the directory was readable.
		if _, err := s.lstat(name); err != nil {
			return nil, err
		}
		return entries, nil
	}
	entries, err := fs.ReadDir(s.root, strings.TrimPrefix(name, "/"))
	if err == nil {
		s.listings[loc] = entries
	}
	return entries, err
}

func (s *scanner) cachedFile(name string, mount *diagnostic.Mount, loc location) *fileResult {
	if s.options.Cache == nil {
		return nil
	}
	id := s.volumeID(mount)
	if id == "" {
		return nil
	}
	info, err := s.lstat(name)
	if err != nil {
		s.pending(name, err.Error())
		return nil
	}
	s.current[name] = FileRecord{VolumeID: id, VolumePath: loc.root, Size: info.Size(), Modified: info.ModTime()}
	previous, ok := s.previous[name]
	if !ok || previous.VolumeID != id || previous.VolumePath != loc.root ||
		previous.Size != info.Size() || !previous.Modified.Equal(info.ModTime()) {
		return nil
	}
	return &fileResult{category: previous.Category, complete: true, check: previous.Check, digests: previous.Digests, hashVersion: previous.HashVersion, hashPlatform: previous.HashPlatform}
}

func (s *scanner) rememberFile(name string, mount *diagnostic.Mount, loc location, result fileResult) {
	if s.options.Cache == nil {
		return
	}
	if !result.complete {
		delete(s.current, name)
		return
	}
	record, ok := s.current[name]
	if !ok {
		if s.volumeID(mount) == "" {
			return
		}
		info, err := s.lstat(name)
		if err != nil {
			s.pending(name, err.Error())
			return
		}
		record = FileRecord{VolumeID: s.volumeID(mount), VolumePath: loc.root, Size: info.Size(), Modified: info.ModTime()}
	}
	record.Category, record.Check = result.category, result.check
	record.Digests, record.HashVersion, record.HashPlatform = result.digests, result.hashVersion, result.hashPlatform
	s.current[name] = record
}
