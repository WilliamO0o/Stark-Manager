package library

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

type Comparison struct {
	SchemaVersion int                `json:"schema_version"`
	Left          string             `json:"left"`
	Right         string             `json:"right"`
	Complete      bool               `json:"complete"`
	Systems       []SystemComparison `json:"systems"`
	Inventory     Report             `json:"inventory"`
}

type ROMReference struct {
	Path string `json:"path"`
	ROMDigest
}

type ROMMatch struct {
	Key   string         `json:"key"`
	Left  []ROMReference `json:"left"`
	Right []ROMReference `json:"right"`
}

type CategoryComparison struct {
	Category string   `json:"category"`
	Shared   []string `json:"shared_paths"`
	Left     []string `json:"left_only_paths"`
	Right    []string `json:"right_only_paths"`
}

type SystemComparison struct {
	Name         string               `json:"name"`
	Shared       []ROMMatch           `json:"shared"`
	LeftOnly     []ROMMatch           `json:"left_only"`
	RightOnly    []ROMMatch           `json:"right_only"`
	TitleMatches []ROMMatch           `json:"possible_title_matches"`
	Auxiliary    []CategoryComparison `json:"auxiliary_by_path"`
	Multidisc    []string             `json:"possible_multidisc_paths"`
}

type comparisonSide struct {
	hashes map[string][]ROMReference
	titles map[string][]ROMReference
	files  map[string]map[string]bool
}

func newComparisonSide() comparisonSide {
	return comparisonSide{map[string][]ROMReference{}, map[string][]ROMReference{}, map[string]map[string]bool{}}
}

func (s comparisonSide) add(root string, entry ClassifiedFile) {
	relative, err := filepath.Rel(root, entry.Path)
	if err != nil {
		return
	}
	if entry.Category != "games" {
		if s.files[entry.Category] == nil {
			s.files[entry.Category] = map[string]bool{}
		}
		s.files[entry.Category][relative] = true
	}
	for _, sum := range entry.Digests {
		ref := ROMReference{entry.Path, sum}
		s.hashes[sum.SHA256] = append(s.hashes[sum.SHA256], ref)
		name := sum.Member
		if name == "" {
			name = entry.Path
		}
		title := probableTitle(name)
		if title != "" {
			s.titles[title] = append(s.titles[title], ref)
		}
	}
}

var editionSuffix = regexp.MustCompile(`(?i)\s*[\[(](?:usa|europe|japan|world|proto[^)\]]*|rev[ .][^)\]]*|v[0-9][^)\]]*)[\])]\s*$`)
var discName = regexp.MustCompile(`(?i)\b(?:disc|disk|cd)[ _.-]*[0-9]+\b`)

func probableTitle(name string) string {
	name = path.Base(name)
	name = strings.TrimSuffix(name, path.Ext(name))
	for {
		base := editionSuffix.ReplaceAllString(name, "")
		if base == name {
			break
		}
		name = base
	}
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

// Compare inventories both roots and hashes only recognized game candidates.
func Compare(root fs.FS, storage diagnostic.StorageReport, lstat func(string) (fs.FileInfo, error), left, right string, options UpdateOptions, catalog ...CatalogEntry) (Comparison, error) {
	if left == "" || right == "" {
		return Comparison{}, errors.New("informe --left e --right")
	}
	a, err := filepath.Abs(left)
	if err != nil {
		return Comparison{}, err
	}
	b, err := filepath.Abs(right)
	if err != nil {
		return Comparison{}, err
	}
	if a == b {
		return Comparison{}, errors.New("informe duas raízes distintas")
	}
	options.Roots, options.hashROMs = []string{left, right}, true
	report := Update(root, storage, lstat, "", options, catalog...)
	out := Comparison{SchemaVersion: 1, Left: left, Right: right, Complete: len(report.Pending) == 0 && len(report.Examined) == 2, Systems: []SystemComparison{}, Inventory: report}
	index := map[string]*[2]comparisonSide{}
	add := func(system string, source *LocalSource, files []ClassifiedFile) {
		if source == nil {
			return
		}
		if index[system] == nil {
			index[system] = &[2]comparisonSide{newComparisonSide(), newComparisonSide()}
		}
		i := 0
		if source.Path == b {
			i = 1
		}
		for _, entry := range files {
			if entry.Category == "uninspected_packages" || entry.Category == "games" && len(entry.Digests) == 0 {
				out.Complete = false
			}
			index[system][i].add(source.Path, entry)
		}
	}
	for _, system := range report.Systems {
		add(system.Name, system.LocalSource, system.Files)
	}
	for _, ports := range report.Ports {
		add("ports", ports.LocalSource, ports.Files)
	}
	for _, name := range keys(index) {
		sides := index[name]
		out.Systems = append(out.Systems, compareSystem(name, sides[0], sides[1]))
	}
	return out, nil
}

func compareSystem(name string, a, b comparisonSide) SystemComparison {
	result := SystemComparison{Name: name, Shared: []ROMMatch{}, LeftOnly: []ROMMatch{}, RightOnly: []ROMMatch{}, TitleMatches: []ROMMatch{}, Auxiliary: []CategoryComparison{}, Multidisc: []string{}}
	discs := map[string]bool{}
	for _, key := range keys(a.hashes, b.hashes) {
		match := ROMMatch{key, a.hashes[key], b.hashes[key]}
		switch {
		case len(match.Left) == 0:
			result.RightOnly = append(result.RightOnly, match)
		case len(match.Right) == 0:
			result.LeftOnly = append(result.LeftOnly, match)
		default:
			result.Shared = append(result.Shared, match)
		}
		for _, refs := range [][]ROMReference{match.Left, match.Right} {
			for _, ref := range refs {
				if discName.MatchString(path.Base(ref.Path)) || discName.MatchString(path.Base(ref.Member)) {
					discs[ref.Path] = true
				}
			}
		}
	}
	for _, title := range keys(a.titles) {
		left, right := a.titles[title], b.titles[title]
		if len(right) > 0 && !slices.Equal(digestKeys(left), digestKeys(right)) {
			result.TitleMatches = append(result.TitleMatches, ROMMatch{title, left, right})
		}
	}
	for _, category := range keys(a.files, b.files) {
		group := CategoryComparison{category, []string{}, []string{}, []string{}}
		for _, name := range keys(a.files[category], b.files[category]) {
			switch {
			case !a.files[category][name]:
				group.Right = append(group.Right, name)
			case !b.files[category][name]:
				group.Left = append(group.Left, name)
			default:
				group.Shared = append(group.Shared, name)
			}
			if strings.EqualFold(path.Ext(name), ".m3u") || discName.MatchString(path.Base(name)) {
				discs[name] = true
			}
		}
		result.Auxiliary = append(result.Auxiliary, group)
	}
	result.Multidisc = keys(discs)
	return result
}

func digestKeys(refs []ROMReference) []string {
	values := map[string]bool{}
	for _, ref := range refs {
		values[ref.SHA256] = true
	}
	return keys(values)
}

func keys[V any](maps ...map[string]V) []string {
	set := map[string]bool{}
	for _, m := range maps {
		for key := range m {
			set[key] = true
		}
	}
	result := make([]string, 0, len(set))
	for key := range set {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}
