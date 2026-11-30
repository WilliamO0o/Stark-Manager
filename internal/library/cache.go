package library

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

// Bump RulesVersion when file classification or archive inspection changes.
const RulesVersion = 3

type Cache struct{ Dir string }

type FileRecord struct {
	Reclassify   bool        `json:"reclassify,omitempty"`
	Digests      []ROMDigest `json:"rom_digests,omitempty"`
	HashPlatform string      `json:"hash_platform,omitempty"`
	HashVersion  int         `json:"hash_version,omitempty"`
	VolumeID     string      `json:"volume_id"`
	VolumePath   string      `json:"volume_path"`
	Size         int64       `json:"size"`
	Modified     time.Time   `json:"modified"`
	Category     string      `json:"category"`
	Check        *ROMCheck   `json:"rom_check,omitempty"`
}

type Snapshot struct {
	PackageChecks  map[string]*ROMCheck  `json:"-"`
	CatalogRules   string                `json:"catalog_rules,omitempty"`
	CatalogFolders []string              `json:"catalog_folders,omitempty"`
	CatalogMount   string                `json:"catalog_mount,omitempty"`
	FolderModified *time.Time            `json:"folder_modified,omitempty"`
	LocalSource    *LocalSource          `json:"local_source,omitempty"`
	ExaminedAt     time.Time             `json:"examined_at"`
	RulesVersion   int                   `json:"rules_version"`
	System         string                `json:"system"`
	Path           string                `json:"path"`
	VolumeID       string                `json:"volume_id"`
	Partition      *string               `json:"partition"`
	Device         *string               `json:"device"`
	Systems        []System              `json:"systems"`
	Ports          []PortInventory       `json:"ports"`
	Pending        []Pending             `json:"pending"`
	Empty          bool                  `json:"empty"`
	Complete       bool                  `json:"complete"`
	Sizes          *Sizes                `json:"sizes,omitempty"`
	Files          map[string]FileRecord `json:"files,omitempty"`
}

// Sizes counts physical regular-file bytes, with each package counted once.
type Sizes struct {
	Total uint64 `json:"total"`
	Games uint64 `json:"games"`
	Saves uint64 `json:"saves"`
}

func (s *Sizes) add(category string, size int64) {
	if size < 0 {
		return
	}
	s.Total += uint64(size)
	switch category {
	case "games":
		s.Games += uint64(size)
	case "saves":
		s.Saves += uint64(size)
	}
}

// FileSizes also supports older complete snapshots when all file sizes are known.
func (s Snapshot) FileSizes() *Sizes {
	if s.Sizes != nil {
		return s.Sizes
	}
	if !s.Complete {
		return nil
	}
	var sizes Sizes
	for _, system := range s.Systems {
		if system.CatalogOnly || (len(system.Files) == 0 && (len(system.Games) > 0 || len(system.Counts) > 0)) {
			return nil
		}
		for _, file := range system.Files {
			record, ok := s.Files[file.Path]
			if !ok {
				return nil
			}
			sizes.add(file.Category, record.Size)
		}
	}
	for _, ports := range s.Ports {
		if len(ports.Files) > 0 {
			return nil
		}
	}
	return &sizes
}

func (c Cache) filename(key string) string {
	return filepath.Join(c.Dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(key))))
}

func readSnapshot(name string) (*Snapshot, error) { return readSnapshotFile(name, false) }

func readSnapshotFile(name string, partial bool) (*Snapshot, error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var snapshot Snapshot
	if err := json.NewDecoder(file).Decode(&snapshot); err != nil {
		return nil, err
	}
	if (!partial && !snapshot.Complete) || snapshot.Path == "" || snapshot.ExaminedAt.IsZero() {
		return nil, errors.New("inventário salvo inválido")
	}
	return &snapshot, nil
}

func (c Cache) load(key string) (*Snapshot, error) {
	snapshot, err := readSnapshot(c.filename(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return snapshot, err
}

func (c Cache) partialName(key string) string { return c.filename(key) + ".partial" }

func (c Cache) saveContext(ctx context.Context, key string, snapshot Snapshot) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	name := c.filename(key)
	if !snapshot.Complete {
		name = c.partialName(key)
	}

	if err := os.MkdirAll(c.Dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(c.Dir, ".inventory-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(snapshot)
	if err == nil {
		err = file.Sync()
	}
	err = errors.Join(err, file.Close())
	if err != nil {
		return err
	}
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return os.Rename(file.Name(), name)
}

// Snapshots reads only the cache directory. It requires no mounted library.
func (c Cache) Snapshots(filter string) ([]Snapshot, []string) {
	snapshots, issues := []Snapshot{}, []string{}
	entries, err := os.ReadDir(c.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return snapshots, issues
	}
	if err != nil {
		return snapshots, []string{err.Error()}
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		snapshot, err := readSnapshot(filepath.Join(c.Dir, entry.Name()))
		if err != nil {
			issues = append(issues, entry.Name()+": "+err.Error())
			continue
		}
		if filter == "" || strings.EqualFold(filter, snapshot.System) {
			snapshots = append(snapshots, *snapshot)
		}
	}
	return snapshots, issues
}

// LocalVolumeID uses the kernel MMC card ID or the filesystem UUID exposed by
// udev. Device names and mount targets alone are never treated as identities.
func LocalVolumeID(mount *diagnostic.Mount) string {
	name := mount.Partition
	if name == nil {
		name = mount.Device
	}
	if name == nil {
		return ""
	}
	if mount.Device != nil {
		cid, err := os.ReadFile(filepath.Join("/sys/class/block", *mount.Device, "device/cid"))
		if err == nil && strings.TrimSpace(string(cid)) != "" {
			if mount.Partition == nil {
				return "mmc:" + strings.TrimSpace(string(cid))
			}
			number, err := os.ReadFile(filepath.Join("/sys/class/block", *mount.Partition, "partition"))
			if err == nil && strings.TrimSpace(string(number)) != "" {
				return "mmc:" + strings.TrimSpace(string(cid)) + ":" + strings.TrimSpace(string(number))
			}
		}
	}
	uuids, _ := os.ReadDir("/dev/disk/by-uuid")
	for _, entry := range uuids {
		link, err := os.Readlink(filepath.Join("/dev/disk/by-uuid", entry.Name()))
		if err == nil && filepath.Base(link) == *name {
			return "uuid:" + entry.Name()
		}
	}
	return ""
}
