package library

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func IsCatalogPackage(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".zip", ".7z", ".rar":
		return true
	}
	return false
}

func (q *QuickCatalog) packageCache() *Cache {
	if q.cache == nil {
		return nil
	}
	return &Cache{Dir: filepath.Join(q.cache.Dir, "packages")}
}

func (q *QuickCatalog) attachPackages(job folderJob, snapshot *Snapshot) {
	if cache := q.packageCache(); cache != nil && snapshot != nil {
		cached, _ := cache.load(job.cacheKey(snapshot.VolumeID))
		if cached != nil && cached.RulesVersion == RulesVersion && cached.CatalogRules == q.rules {
			snapshot.PackageChecks = make(map[string]*ROMCheck)
			for name, previous := range cached.Files {
				if current, ok := snapshot.Files[name]; ok && samePackage(current, previous) {
					snapshot.PackageChecks[name] = previous.Check
				}
			}
		}
	}
}

func samePackage(a, b FileRecord) bool {
	return a.VolumeID == b.VolumeID && a.VolumePath == b.VolumePath &&
		a.Size == b.Size && a.Modified.Equal(b.Modified)
}

// InspectPackages refreshes file metadata first, then uses the same archive
// inspection as Compare. The archive results have their own checkpoints.
func (q *QuickCatalog) InspectPackages(ctx context.Context, folder string, _ bool, emit func(CatalogProgress)) (Snapshot, error) {
	if emit == nil {
		emit = func(CatalogProgress) {}
	}
	emit(CatalogProgress{Total: -1})
	snapshot, err := q.Scan(ctx, folder, false, nil)
	if ctx.Err() != nil || snapshot.Path == "" {
		return snapshot, err
	}
	job := q.jobs[folder]
	key := job.cacheKey(snapshot.VolumeID)
	cache := q.packageCache()
	records := make(map[string]FileRecord)
	if cache != nil {
		previous, readErr := cache.load(key)
		err = errors.Join(err, readErr)
		if previous != nil && previous.RulesVersion == RulesVersion && previous.CatalogRules == q.rules {
			records = previous.Files
			if records == nil {
				records = make(map[string]FileRecord)
			}
		}
	}
	if snapshot.Complete {
		for name := range records {
			if _, exists := snapshot.Files[name]; !exists {
				delete(records, name)
			}
		}
	}
	var names []string
	for name := range snapshot.Files {
		if IsCatalogPackage(name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	emit(CatalogProgress{Total: len(names)})
	lastSave := time.Now()
	save := func() error {
		if cache == nil {
			return nil
		}
		return cache.saveContext(nil, key, Snapshot{Path: folder, ExaminedAt: time.Now().UTC(),
			Complete: true, CatalogRules: q.rules, RulesVersion: RulesVersion, Files: records})
	}
	for i, name := range names {
		if ctx.Err() != nil {
			break
		}
		record := snapshot.Files[name]
		if previous, ok := records[name]; !ok || !samePackage(record, previous) || previous.Check == nil {
			check, checkErr := q.inspectCatalogPackage(ctx, name, job, record)
			if check == nil && ctx.Err() != nil {
				break
			}
			err = errors.Join(err, checkErr)
			if check != nil {
				record.Check = check
				records[name] = record
			}
		}
		emit(CatalogProgress{Files: i + 1, Total: len(names)})
		if time.Since(lastSave) >= 2*time.Second {
			err = errors.Join(err, save())
			lastSave = time.Now()
		}
	}
	err = errors.Join(err, save())
	snapshot.PackageChecks = make(map[string]*ROMCheck)
	for name, record := range records {
		if current, ok := snapshot.Files[name]; ok && samePackage(current, record) {
			snapshot.PackageChecks[name] = record.Check
		}
	}
	return snapshot, err
}

func (q *QuickCatalog) inspectCatalogPackage(ctx context.Context, name string, job folderJob, record FileRecord) (*ROMCheck, error) {
	s := &q.scanner
	if err := directCatalogPath(s.lstat, path.Dir(name)); err != nil {
		return nil, err
	}
	before, err := s.lstat(name)
	if err != nil {
		return nil, err
	}
	mount := s.scanMount(name, job.source)
	if mount == nil || mount.Filesystem == "autofs" || q.mountIdentity(mount) != record.VolumeID ||
		fileLocation(mount, name).root != record.VolumePath || !matchesFileRecord(before, record) {
		return nil, errors.New("pacote ou montagem mudou durante a análise")
	}
	ext := strings.ToLower(path.Ext(name))
	check := &ROMCheck{Format: strings.TrimPrefix(ext, ".")}
	reader := packageReadFS{FS: s.root, ctx: ctx}
	var formats romFormats
	switch ext {
	case ".zip":
		formats, err = zipROMFormats(reader, name)
	case ".7z":
		formats, err = sevenZipROMFormats(reader, name)
	default:
		check.Issue = "unsupported_package"
	}
	if ctx.Err() != nil || errors.Is(err, fs.ErrPermission) || errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	after, statErr := s.lstat(name)
	if statErr != nil {
		return nil, statErr
	}
	if !matchesFileRecord(after, record) || (before.Sys() != nil && !os.SameFile(before, after)) {
		return nil, errors.New("pacote mudou durante a análise")
	}
	slices.Sort(formats)
	check.ROMExtensions = formats
	if err != nil {
		check.Issue = inspectionIssue(err)
		check.Limitations = []string{err.Error()}
	}
	return check, nil
}

type packageReadFS struct {
	fs.FS
	ctx context.Context
}

func (r packageReadFS) Open(name string) (fs.File, error) {
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	file, err := r.FS.Open(name)
	if err != nil {
		return nil, err
	}
	if random, ok := file.(io.ReaderAt); ok {
		return packageReadFile{file, random, r.ctx}, nil
	}
	return file, nil
}

type packageReadFile struct {
	fs.File
	random io.ReaderAt
	ctx    context.Context
}

func (r packageReadFile) ReadAt(p []byte, offset int64) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.random.ReadAt(p, offset)
}

func matchesFileRecord(info fs.FileInfo, record FileRecord) bool {
	return info.Mode().IsRegular() && info.Size() == record.Size && info.ModTime().Equal(record.Modified)
}
