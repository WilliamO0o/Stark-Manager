package library

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

const (
	PresumedGame      = "presumed_game"
	UnverifiedPackage = "unverified_package"
)

type CatalogProgress struct {
	Files, Total int // Total is negative until a reliable count is available.
	Snapshot     *Snapshot
}

// QuickCatalog describes one discovered library. Its folder scans run serially.
type QuickCatalog struct {
	scanner scanner
	rules   string
	cache   *Cache
	deep    *Cache
	jobs    map[string]folderJob
	folders map[string]fs.FileInfo
}

func BrowseQuickCatalog(root fs.FS, storage diagnostic.StorageReport, lstat func(string) (fs.FileInfo, error), options UpdateOptions, activeRoot string) (*QuickCatalog, BrowserInventory) {
	options.automaticRoot, options.directRoots = activeRoot, true
	s := scanner{
		root: root, lstat: lstat, mountAt: storage.MountLookup(), options: options, browsing: true,
		volumeIDs: make(map[string]string), identities: make(map[string]familyIdentity),
		sharedExtensions: make(map[string]bool), quickCatalog: true,
	}
	for extension := range romSystemByExtension {
		s.sharedExtensions[extension] = sharedROMExtension(extension, recognitionEntries)
	}
	digest := sha256.New() // Fingerprints classification rules, not library contents.
	fmt.Fprintf(digest, "quick:3 rules:%d\n%s", RulesVersion, recognitionData)
	s.discover(storage)
	q := &QuickCatalog{scanner: s, rules: fmt.Sprintf("%x", digest.Sum(nil)), deep: s.options.Cache,
		jobs: make(map[string]folderJob), folders: make(map[string]fs.FileInfo)}
	if q.deep != nil {
		q.cache = &Cache{Dir: filepath.Join(q.deep.Dir, "catalog")}
	}
	result := BrowserInventory{Examined: s.report.Examined, Pending: s.report.Pending, Limitations: s.report.Limitations}
	if activeRoot == "" && len(result.Examined) == 1 {
		activeRoot = result.Examined[0]
	}
	var manifest *Snapshot
	if q.cache != nil && activeRoot != "" {
		manifest, result = q.updateRootManifest(activeRoot, s.jobs, result)
	}
	slices.SortFunc(s.jobs, func(a, b folderJob) int {
		return strings.Compare(a.name, b.name)
	})
	for _, job := range s.jobs {
		if len(result.Examined) == 0 {
			break
		}
		q.jobs[job.name] = job
		folder := BrowserFolder{System: job.system, Path: job.name, Origin: path.Base(path.Dir(job.name)),
			Console:   job.identity.kind == "console" || job.identity.kind == "handheld",
			Auxiliary: job.auxiliary(), Identified: job.identity.family != "", NeedsCatalog: true}
		mount := s.scanMount(job.name, job.source)
		if job.source != nil {
			folder.Origin = job.source.Name
		}
		if mount == nil || mount.Filesystem == "autofs" {
			folder.Offline = true
		} else if info, err := lstat(job.name); err == nil && info.IsDir() {
			q.folders[job.name] = info
			key := job.cacheKey(q.mountIdentity(mount))
			snapshot, err := q.latest(key)
			if err != nil {
				result.Pending = append(result.Pending, Pending{Path: job.name, Reason: "cache: " + err.Error()})
			}
			if snapshot != nil {
				folder.Snapshot = snapshot
				folder.NeedsCatalog = !snapshot.Complete || snapshot.CatalogRules != q.rules ||
					snapshot.FolderModified == nil || !snapshot.FolderModified.Equal(info.ModTime())
			} else if q.deep != nil {
				if previous, err := q.deep.load(job.cacheKey(s.volumeID(mount))); err == nil && previous != nil &&
					previous.RulesVersion == RulesVersion && previous.Path == job.name {
					folder.Snapshot = previous
				}
			}
		}
		q.attachPackages(job, folder.Snapshot)
		result.Folders = append(result.Folders, folder)
	}
	// A failed root listing cannot confirm removal of any unobserved folder.
	if q.cache != nil && activeRoot != "" && slices.ContainsFunc(result.Pending, func(p Pending) bool { return p.Path == activeRoot }) {
		snapshots, err := q.historical(activeRoot)
		if err != nil {
			result.Limitations = append(result.Limitations, "cache: "+err.Error())
		}
		names := make([]string, 0, len(snapshots))
		for name := range snapshots {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			snapshot := snapshots[name]
			if q.jobs[snapshot.Path].name != "" || (manifest != nil && !slices.Contains(manifest.CatalogFolders, name)) {
				continue
			}
			identity := identifyQuickFolder(activeRoot, path.Base(snapshot.Path))
			result.Folders = append(result.Folders, BrowserFolder{System: snapshot.System, Path: snapshot.Path,
				Origin: path.Base(activeRoot), Snapshot: snapshot, Offline: true, NeedsCatalog: true,
				Auxiliary: folderJob{system: snapshot.System, identity: identity}.auxiliary(), Identified: identity.family != ""})
		}
	}
	return q, result
}

func (q *QuickCatalog) updateRootManifest(root string, jobs []folderJob, result BrowserInventory) (*Snapshot, BrowserInventory) {
	key := "root\x00" + root
	previous, err := q.cache.load(key)
	if err != nil {
		result.Limitations = append(result.Limitations, "cache: "+err.Error())
	}
	mount := q.scanner.mountAt(root)
	if previous != nil && previous.CatalogMount != "" && previous.CatalogMount != "/" &&
		(mount == nil || (q.mountIdentity(mount) != previous.VolumeID &&
			mount.Target != previous.CatalogMount && withinPath(previous.CatalogMount, mount.Target))) {
		result.Examined = nil
		result.Pending = append(result.Pending, Pending{Path: root, Reason: "montagem anterior indisponível"})
	}
	if len(result.Examined) == 0 || slices.ContainsFunc(result.Pending, func(p Pending) bool { return p.Path == root }) {
		return previous, result
	}
	manifest := Snapshot{Path: root, ExaminedAt: time.Now().UTC(), Complete: true}
	if mount != nil {
		manifest.CatalogMount, manifest.VolumeID = mount.Target, q.mountIdentity(mount)
	}
	for _, job := range jobs {
		manifest.CatalogFolders = append(manifest.CatalogFolders, job.name)
	}
	slices.Sort(manifest.CatalogFolders)
	if previous == nil || manifest.CatalogMount != previous.CatalogMount || manifest.VolumeID != previous.VolumeID ||
		!slices.Equal(manifest.CatalogFolders, previous.CatalogFolders) {
		if err = q.cache.saveContext(nil, key, manifest); err != nil {
			result.Limitations = append(result.Limitations, "cache: "+err.Error())
		}
	}
	return &manifest, result
}

// stat checks directories before traversal; discovered symlink entries are skipped.
func directCatalogPath(lstat func(string) (fs.FileInfo, error), name string) error {
	for current := name; current != "/"; current = path.Dir(current) {
		info, err := lstat(current)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%s: diretório direto indisponível", current)
		}
	}
	return nil
}

func (q *QuickCatalog) mountIdentity(mount *diagnostic.Mount) string {
	if id := q.scanner.volumeID(mount); id != "" {
		return id
	}
	return mount.Filesystem + ":" + mount.MajorMinor
}

func (q *QuickCatalog) historical(root string) (map[string]*Snapshot, error) {
	entries, err := os.ReadDir(q.cache.Dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	snapshots := make(map[string]*Snapshot)
	for _, entry := range entries {
		name := entry.Name()
		partial := strings.HasSuffix(name, ".json.partial")
		if !entry.Type().IsRegular() || (!partial && !strings.HasSuffix(name, ".json")) {
			continue
		}
		snapshot, err := readSnapshotFile(filepath.Join(q.cache.Dir, name), partial)
		if err == nil && snapshot.System != "" && path.Dir(snapshot.Path) == root &&
			(snapshots[snapshot.Path] == nil || snapshot.ExaminedAt.After(snapshots[snapshot.Path].ExaminedAt)) {
			snapshots[snapshot.Path] = snapshot
		}
	}
	return snapshots, nil
}

func (q *QuickCatalog) latest(key string) (*Snapshot, error) {
	if q.cache == nil {
		return nil, nil
	}
	complete, err := q.cache.load(key)
	partial, partialErr := readSnapshotFile(q.cache.partialName(key), true)
	if errors.Is(partialErr, fs.ErrNotExist) {
		partialErr = nil
	}
	if partial != nil && (complete == nil || partial.ExaminedAt.After(complete.ExaminedAt)) {
		return partial, errors.Join(err, partialErr)
	}
	return complete, errors.Join(err, partialErr)
}

type catalogFile struct {
	name  string
	mount *diagnostic.Mount
}

type catalogScan struct {
	*QuickCatalog
	job    folderJob
	files  []catalogFile
	issues []Pending
	empty  bool
	mounts map[string]fs.FileInfo
}

func (c *catalogScan) pending(name string, err error) {
	c.issues = append(c.issues, Pending{Path: name, Reason: err.Error()})
}

func (c *catalogScan) list(ctx context.Context, name string, ancestors map[location]bool) {
	if ctx.Err() != nil {
		return
	}
	info, err := c.scanner.lstat(name)
	if err != nil {
		c.pending(name, err)
		return
	}
	if !info.IsDir() {
		c.pending(name, errors.New("diretório mudou durante a leitura"))
		return
	}
	mount := c.scanner.scanMount(name, c.job.source)
	if mount == nil || mount.Filesystem == "autofs" {
		c.pending(name, errors.New("montagem indisponível ou automontagem"))
		return
	}
	if mount.Target == name {
		c.mounts[name] = info
	}
	loc := c.scanner.sourceLocation(mount, name)
	if ancestors[loc] {
		c.pending(name, errors.New("ciclo de diretórios"))
		return
	}
	ancestors[loc] = true
	defer delete(ancestors, loc)
	entries, err := fs.ReadDir(c.scanner.root, strings.TrimPrefix(name, "/"))
	if err != nil {
		c.pending(name, err)
	}
	if name == c.job.name {
		c.empty = err == nil && len(entries) == 0
	}
	for _, entry := range entries {
		child := path.Join(name, entry.Name())
		switch {
		case ctx.Err() != nil:
			return
		case entry.IsDir():
			c.list(ctx, child, ancestors)
		case entry.Type().IsRegular():
			childMount := c.scanner.scanMount(child, c.job.source)
			if childMount == nil || childMount.Filesystem == "autofs" {
				c.pending(child, errors.New("montagem do arquivo indisponível"))
				continue
			}
			c.files = append(c.files, catalogFile{child, childMount})
		}
	}
}

func (c *catalogScan) classify(file catalogFile) (string, *ROMCheck) {
	s := &c.scanner
	name := file.name
	category := classify(c.job.system, name)
	ext := strings.ToLower(path.Ext(name))
	auxiliary := c.job.auxiliary() || auxiliaryROMPath(strings.TrimPrefix(name, c.job.name+"/"))
	switch ext {
	case ".zip", ".7z", ".rar":
		if !auxiliary && c.job.system != "ports" && c.job.identity.family != "" && catalogAcceptsPackage(name, ext, c.job.identity.entries) {
			return PresumedGame, nil
		}
		return UnverifiedPackage, nil
	}
	if c.job.system == "ports" {
		return portFileCategory(name), nil
	}
	if category == "unknown" && !auxiliary {
		if check, applicable, _ := s.inspectROM(name, file.mount, nil); applicable {
			if len(check.RecognizedSystems) != 0 {
				category = "games"
			}
			return category, &check
		}
	}
	return category, nil
}

func catalogAcceptsPackage(name, extension string, entries []CatalogEntry) bool {
	name = strings.ToLower(name)
	deepest, accepted := 0, false
	for _, entry := range entries {
		resolved := strings.ToLower(entry.ResolvedPath)
		if !strings.HasPrefix(name, resolved+"/") || len(resolved) < deepest {
			continue
		}
		supported := slices.Contains(catalogExtensions(entry), extension)
		if len(resolved) > deepest {
			deepest, accepted = len(resolved), supported
		} else {
			accepted = accepted && supported
		}
	}
	return accepted
}

// Scan checks directory entries once, then classifies their metadata. A canceled or
// incomplete pass checkpoints its verified records without replacing the complete
// inventory. Reopening re-lists the folder and reuses unchanged classifications.
func (q *QuickCatalog) Scan(ctx context.Context, name string, reclassify bool, emit func(CatalogProgress)) (Snapshot, error) {
	if emit == nil {
		emit = func(CatalogProgress) {}
	}
	job, ok := q.jobs[name]
	if !ok {
		return Snapshot{}, errors.New("pasta fora da biblioteca ativa")
	}
	s := &q.scanner
	s.active = job
	mount := s.scanMount(name, job.source)
	if mount == nil || mount.Filesystem == "autofs" {
		return Snapshot{}, errors.New("montagem indisponível")
	}
	if err := directCatalogPath(s.lstat, name); err != nil {
		return Snapshot{}, err
	}
	initial, err := s.lstat(name)
	if err != nil {
		return Snapshot{}, err
	}
	if before := q.folders[name]; before != nil && before.Sys() != nil && !os.SameFile(before, initial) {
		return Snapshot{}, errors.New("a pasta ou montagem mudou; atualize o catálogo da biblioteca")
	}
	key := job.cacheKey(q.mountIdentity(mount))
	previous, cacheErr := q.latest(key)
	if previous == nil && q.deep != nil {
		old, err := q.deep.load(job.cacheKey(s.volumeID(mount)))
		if err == nil && old != nil && old.RulesVersion == RulesVersion && old.Path == name {
			previous = old
		}
	}
	records := make(map[string]FileRecord)
	if previous != nil {
		maps.Copy(records, previous.Files)
		if reclassify || previous.CatalogRules != q.rules {
			for name, file := range records {
				file.Reclassify = true
				records[name] = file
			}
		}
	}
	c := catalogScan{QuickCatalog: q, job: job, mounts: make(map[string]fs.FileInfo)}
	emit(CatalogProgress{Total: -1})
	c.list(ctx, name, make(map[location]bool))
	total := -1
	if ctx.Err() == nil {
		if len(c.issues) == 0 {
			total = len(c.files)
		}
		// Absence is evidence only where the listing succeeded. A different volume
		// at a previously cataloged path is not evidence that its old file was removed.
		seen := make(map[string]bool, len(c.files))
		for _, file := range c.files {
			seen[file.name] = true
		}
		for old, record := range records {
			oldMount := s.scanMount(old, job.source)
			if !seen[old] && !c.unconfirmed(old) {
				if oldMount != nil && q.mountIdentity(oldMount) == record.VolumeID {
					delete(records, old)
				} else {
					c.pending(old, errors.New("origem anterior indisponível"))
				}
			}
		}
	}

	checked := 0
	lastCheckpoint := time.Now()
	publish := func(complete bool) (Snapshot, error) {
		snapshot := c.snapshot(records, initial.ModTime(), complete)
		if q.cache != nil {
			// Do not pass the canceled context. This is the final partial checkpoint.
			cacheErr = errors.Join(cacheErr, q.cache.saveContext(nil, key, snapshot))
		}
		q.attachPackages(job, &snapshot)
		emit(CatalogProgress{Files: checked, Total: total, Snapshot: &snapshot})
		return snapshot, cacheErr
	}
	emit(CatalogProgress{Total: total})
	for _, file := range c.files {
		if ctx.Err() != nil {
			break
		}
		info, err := s.lstat(file.name)
		switch {
		case err != nil:
			c.pending(file.name, err)
		case !info.Mode().IsRegular():
			c.pending(file.name, errors.New("arquivo mudou durante a leitura"))
		default:
			record := records[file.name]
			id, volumePath := q.mountIdentity(file.mount), fileLocation(file.mount, file.name).root
			if record.VolumeID != "" && record.VolumeID != id {
				c.pending(file.name, errors.New("origem anterior indisponível"))
			} else if record.Category == "" || record.Reclassify || record.VolumeID != id || record.VolumePath != volumePath ||
				record.Size != info.Size() || !record.Modified.Equal(info.ModTime()) {
				category, check := c.classify(file)
				records[file.name] = FileRecord{VolumeID: id, VolumePath: volumePath, Size: info.Size(), Modified: info.ModTime(), Category: category, Check: check}
			}
		}
		checked++
		emit(CatalogProgress{Files: checked, Total: total})
		if time.Since(lastCheckpoint) >= 2*time.Second && c.mountsIntact(name, initial) {
			publish(false)
			lastCheckpoint = time.Now()
		}
	}
	if !c.mountsIntact(name, initial) {
		return Snapshot{}, errors.New("montagem mudou durante a catalogação; entradas anteriores preservadas")
	}
	return publish(ctx.Err() == nil && len(c.issues) == 0)
}

func (c *catalogScan) unconfirmed(name string) bool {
	for _, issue := range c.issues {
		if name == issue.Path || strings.HasPrefix(name, issue.Path+"/") {
			return true
		}
	}
	return false
}

func (c *catalogScan) mountsIntact(root string, initial fs.FileInfo) bool {
	same := func(name string, before fs.FileInfo) bool {
		info, err := c.scanner.lstat(name)
		return err == nil && info.IsDir() && (before.Sys() == nil || os.SameFile(before, info))
	}
	if !same(root, initial) {
		return false
	}
	for name, info := range c.mounts {
		if !same(name, info) {
			return false
		}
	}
	return true
}

func (c *catalogScan) snapshot(records map[string]FileRecord, modified time.Time, complete bool) Snapshot {
	s := &c.scanner
	mount := s.scanMount(c.job.name, c.job.source)
	snapshot := Snapshot{
		Path: c.job.name, System: c.job.system, LocalSource: c.job.source, Partition: mount.Partition, Device: mount.Device,
		VolumeID: c.mountIdentity(mount), RulesVersion: RulesVersion, CatalogRules: c.rules, FolderModified: &modified,
		ExaminedAt: time.Now().UTC(), Complete: complete, Empty: c.empty && len(records) == 0,
		Files: maps.Clone(records), Pending: slices.Clone(c.issues), Sizes: &Sizes{},
	}
	item := s.newGroup(c.job.system, mount.Partition, mount.Device)
	item.result.LocalSource = c.job.source
	item.paths[c.job.name] = true
	names := make([]string, 0, len(records))
	for name := range records {
		names = append(names, name)
	}
	slices.Sort(names)
	seen := make(map[location]bool)
	for _, name := range names {
		record := records[name]
		loc := location{volume: record.VolumeID, root: record.VolumePath}
		if seen[loc] {
			continue
		}
		seen[loc] = true
		category := record.Category
		item.result.Files = append(item.result.Files, ClassifiedFile{Path: name, Category: category, ROMCheck: record.Check})
		item.result.Counts[category]++
		sizeCategory := category
		switch category {
		case PresumedGame, "games":
			item.result.Games = append(item.result.Games, Game{Path: name, Related: []Related{}})
			sizeCategory = "games"
		case "unknown":
			item.result.UnknownFiles = append(item.result.UnknownFiles, name)
		case UnverifiedPackage:
			item.result.UninspectedPackages = append(item.result.UninspectedPackages, name)
		case "saves", "states", "images", "videos", "cheats", "audio", "replays", "possible_states":
			item.related = append(item.related, Related{Path: name, Category: category})
		}
		snapshot.Sizes.add(sizeCategory, record.Size)
	}
	item.finish()
	s.identifyGroup(&item.result)
	snapshot.Systems = []System{item.result}
	return snapshot
}
