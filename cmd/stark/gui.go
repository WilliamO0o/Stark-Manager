package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/gui"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
	"github.com/WilliamO0o/Stark-Manager/internal/presentation"
	"github.com/WilliamO0o/Stark-Manager/internal/systems"
)

// The browser serializes inventory, refresh and configuration changes.
func configureGUI(options *gui.Options, root fs.FS, cliRoots []string) {
	var roots []string
	browse := func() library.BrowserInventory {
		storage, scanOptions, catalog, err := guiInventoryInputs(root, roots)
		report := library.Browse(root, storage, os.Lstat, scanOptions, catalog...)
		if err != nil {
			report.Limitations = append(report.Limitations, "cache: "+err.Error())
		}
		return report
	}
	options.Load = func() library.BrowserInventory {
		stored, err := readGUIRoots()
		roots = uniqueRoots(append(stored, cliRoots...))
		report := browse()
		if err != nil {
			report.Limitations = append([]string{"configuracao: " + err.Error()}, report.Limitations...)
		}
		return report
	}
	options.AddRoot = func(path string) (library.BrowserInventory, error) {
		stored, err := readGUIRoots()
		if err != nil {
			return library.BrowserInventory{}, err
		}
		stored = uniqueRoots(append(stored, path))
		all := uniqueRoots(append(slices.Clone(stored), cliRoots...))
		if err := saveGUIRoots(root, stored, all); err != nil {
			return library.BrowserInventory{}, err
		}
		roots = all
		return browse(), nil
	}
	options.Refresh = func(ctx context.Context, system, folder string, progress func(library.Event)) library.Report {
		storage, scanOptions, catalog, err := guiInventoryInputs(root, roots)
		scanOptions.Folder, scanOptions.Progress = folder, progress
		scanOptions.Context, scanOptions.Force, scanOptions.Measure = ctx, true, true
		report := library.Update(root, storage, os.Lstat, system, scanOptions, catalog...)
		if err != nil {
			report.Limitations = append(report.Limitations, "cache: "+err.Error())
		}
		return report
	}
	options.Measure = func(ctx context.Context, folders []string, emit func(gui.FolderMeasurement)) {
		storage := diagnostic.CollectStorage(root, nil)
		for _, folder := range folders {
			if ctx.Err() != nil {
				return
			}
			total, empty, err := library.MeasureFolder(ctx, root, folder, os.Lstat, storage)
			emit(gui.FolderMeasurement{Path: folder, Total: total, Empty: empty, Err: err})
		}
	}
	options.Storage = func() []gui.StorageCard {
		return gui.StorageCards(root, diagnostic.CollectStorage(root, os.Lstat), gui.MountedUsage)
	}
	options.System = func() []gui.StorageCard {
		return append([]gui.StorageCard{{Kind: "Stark Manager", Title: "v" + version}}, gui.SystemCards(diagnostic.Collect(root, runtime.GOARCH), gui.MountedUsage("/"), gui.ExternalPower(root))...)
	}
	options.Diagnose = func(tab int) string {
		var out strings.Builder
		switch tab {
		case 0:
			presentation.WriteStatus(&out, version, diagnostic.Collect(root, runtime.GOARCH))
		case 2:
			home, _ := os.UserHomeDir()
			report := systems.Collect(root, diagnostic.CollectStorage(root, os.Lstat), os.Lstat, home, os.Getenv("XDG_CONFIG_HOME"))
			writeGUICatalog(&out, report)
		}
		return out.String()
	}
}

func writeGUICatalog(out *strings.Builder, report systems.Report) {
	out.WriteString("Configuração do EmulationStation, distinta do inventário do Stark.\n")
	if report.CatalogStatus == "missing" || len(report.Catalogs) == 0 {
		out.WriteString("es_systems.cfg não foi encontrado neste sistema.\nComparação indeterminada.\n")
		return
	} else if report.CatalogStatus != "ok" {
		out.WriteString("Configuração ativa não confirmada. Comparação indeterminada.\n\n")
	}
	presentation.WriteSystems(out, report)
	for _, catalog := range report.Catalogs {
		if catalog.Status != "ok" {
			continue
		}
		fmt.Fprintf(out, "\nSistemas configurados em %s\n", catalog.Path)
		for _, entry := range catalog.Systems {
			fmt.Fprintf(out, "  %s (%s)\n    Caminho: %s\n    Extensões: %s\n",
				entry.FullName, entry.Name, displayConfigValue(entry.Path), displayConfigValue(entry.Extension))
		}
	}
}

func displayConfigValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "não informado"
	}
	return value
}

func guiRootsFile() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "stark-manager", "gui-roots.json"), nil
}

func readGUIRoots() ([]string, error) {
	name, err := guiRootsFile()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var roots []string
	if err := json.Unmarshal(data, &roots); err != nil {
		return nil, err
	}
	return uniqueRoots(roots), nil
}

func uniqueRoots(paths []string) []string {
	var roots []string
	for _, path := range paths {
		absolute, err := filepath.Abs(path)
		if path != "" && err == nil && !slices.Contains(roots, absolute) {
			roots = append(roots, absolute)
		}
	}
	return roots
}

func saveGUIRoots(root fs.FS, stored, examined []string) error {
	name, err := guiRootsFile()
	if err != nil {
		return err
	}
	storage := diagnostic.CollectStorage(root, os.Lstat)
	dir := filepath.Dir(name)
	for _, destination := range []string{dir, name} {
		if err := validateCachePath(destination, storage, examined...); err != nil {
			return fmt.Errorf("configuracao fora das origens: %w", err)
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".gui-roots-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := errors.Join(json.NewEncoder(file).Encode(stored), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), name)
}
