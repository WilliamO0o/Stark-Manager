package library

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const hashBudget = 64 << 20
const hashVersion = 1

type ROMDigest struct {
	Member string `json:"member,omitempty"`
	SHA256 string `json:"sha256"`
}

func hashROMs(root fs.FS, name, platform string) ([]ROMDigest, error) {
	file, err := root.Open(strings.TrimPrefix(name, "/"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("arquivo deixou de ser regular")
	}
	ext := strings.ToLower(path.Ext(name))
	if ext != ".zip" && ext != ".7z" {
		sum, err := digest(file, info.Size(), hashBudget)
		if err != nil {
			return nil, err
		}
		return []ROMDigest{{SHA256: sum}}, nil
	}
	reader, ok := file.(io.ReaderAt)
	if !ok {
		return nil, errors.New("leitura aleatória indisponível")
	}
	budget := uint64(hashBudget)
	if ext == ".zip" {
		return hashZIP(reader, info.Size(), "", platform, &budget)
	}
	catalog, offset, err := read7zCatalog(reader, info.Size())
	if err != nil {
		return nil, err
	}
	decoder := nestedDecoder{folder: -1, packedLeft: hashBudget, decodedLeft: hashBudget}
	type entry struct {
		nestedZIP
		zip bool
	}
	var entries []entry
	for _, e := range catalog.roms {
		if hashableROM(e.name, platform) {
			entries = append(entries, entry{e, false})
		}
	}
	for _, e := range catalog.zips {
		entries = append(entries, entry{e, true})
	}
	slices.SortStableFunc(entries, func(a, b entry) int {
		if a.folder != b.folder {
			return a.folder - b.folder
		}
		if a.offset < b.offset {
			return -1
		}
		if a.offset > b.offset {
			return 1
		}
		return 0
	})
	var results []ROMDigest
	var issues []error
	nested := 0
	for _, e := range entries {
		if e.zip {
			nested++
		}
		if e.zip && nested > maxNestedZIPs {
			issues = append(issues, errors.New("limite de ZIPs internos excedido"))
			break
		}
		var data []byte
		var err error
		if e.zip {
			data, err = decoder.read(reader, offset, catalog.streams, e.nestedZIP)
		} else {
			data, err = decoder.readEntry(reader, offset, catalog.streams, e.nestedZIP)
		}
		if err == nil {
			if e.zip {
				var members []ROMDigest
				members, err = hashZIP(bytes.NewReader(data), int64(len(data)), e.name+"!", platform, &budget)
				results = append(results, members...)
			} else {
				results = append(results, ROMDigest{e.name, fmt.Sprintf("%x", sha256.Sum256(data))})
			}
		}
		if err != nil {
			issues = append(issues, fmt.Errorf("%q: %w", e.name, err))
		}
	}
	return results, errors.Join(issues...)
}

func hashZIP(reader io.ReaderAt, size int64, prefix, platform string, budget *uint64) ([]ROMDigest, error) {
	archive, err := zip.NewReader(reader, size)
	if err != nil {
		return nil, err
	}
	if len(archive.File) > maxNestedZIPEntries {
		return nil, errors.New("limite de entradas ZIP excedido")
	}
	var results []ROMDigest
	var issues []error
	for _, e := range archive.File {
		if !e.Mode().IsRegular() || !hashableROM(e.Name, platform) {
			continue
		}
		switch {
		case e.Flags&1 != 0:
			err = errors.New("ROM criptografada")
		case e.UncompressedSize64 > *budget:
			err = errors.New("limite de leitura de ROM excedido")
		default:
			*budget -= e.UncompressedSize64
			err = nil
			stream, openErr := e.Open()
			if openErr != nil {
				err = openErr
			} else {
				var sum string
				sum, err = digest(stream, int64(e.UncompressedSize64), e.UncompressedSize64)
				stream.Close()
				if err == nil {
					results = append(results, ROMDigest{prefix + e.Name, sum})
				}
			}
		}
		if err != nil {
			issues = append(issues, fmt.Errorf("%q: %w", e.Name, err))
		}
	}
	return results, errors.Join(issues...)
}

func digest(reader io.Reader, size int64, limit uint64) (string, error) {
	if size < 0 || uint64(size) > limit {
		return "", errors.New("limite de leitura de ROM excedido")
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(reader, size+1))
	if err != nil {
		return "", err
	}
	if n != size {
		return "", errors.New("tamanho de ROM divergente")
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func hashableROM(name, platform string) bool {
	ext := strings.ToLower(path.Ext(name))
	return !auxiliaryROMPath(name) && (romSystemByExtension[ext] != "" || contextualROM(ext, platform))
}
