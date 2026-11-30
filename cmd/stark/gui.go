package main

import (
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
func configureGUI(options *gui.Options, root fs.FS, temporaryRoot string, k36 bool) {
	var active string
	inputs := func(folder string) (diagnostic.StorageReport, library.UpdateOptions, error) {
		var roots []string
		if !k36 && folder != "" {
			roots = []string{folder}
		}
		storage, scanOptions, err := guiInventoryInputs(root, roots)
		scanOptions.PrimaryOnly = k36
		return storage, scanOptions, err
	}
	browse := func(folder string) gui.LibraryView {
		storage, scanOptions, err := inputs(folder)
		quick, report := library.BrowseQuickCatalog(root, storage, os.Lstat, scanOptions, folder)
		if err != nil {
			report.Limitations = append(report.Limitations, "cache: "+err.Error())
		}
		if k36 && len(report.Examined) != 0 {
			folder = report.Examined[0]
		}
		view := gui.LibraryView{Inventory: report, Root: folder, Location: gui.LibraryLocation(folder, storage.MountLookup()(folder))}
		if quick != nil {
			view.Scan = quick.Scan
			view.Inspect = quick.InspectPackages
		}
		return view
	}
	options.Reload = browse
	options.Load = func() gui.LibraryView {
		if k36 {
			return browse("")
		}
		if temporaryRoot != "" {
			var err error
			active, err = filepath.Abs(temporaryRoot)
			if err != nil {
				return gui.LibraryView{Note: err.Error()}
			}
			return browse(active)
		}
		folder, saved, err := readGUIPrimary()
		if err != nil {
			return gui.LibraryView{Note: "Configuração da biblioteca: " + err.Error()}
		}
		if !saved {
			legacy, err := readGUIRoots()
			if err != nil {
				return gui.LibraryView{Select: true, Note: "Configuração anterior preservada: " + err.Error()}
			}
			switch len(legacy) {
			case 0:
				return gui.LibraryView{Select: true}
			case 1:
				folder = legacy[0]
			default:
				return gui.LibraryView{Select: true, PreviousRoots: legacy}
			}
		}
		active = folder
		if active == "" {
			return gui.LibraryView{Select: true}
		}
		return browse(active)
	}
	if !k36 && temporaryRoot == "" {
		options.ChangeRoot = func(folder string) (gui.LibraryView, error) {
			if _, _, err := readGUIPrimary(); err != nil {
				return gui.LibraryView{}, err
			}
			if folder == "" {
				if err := saveGUIPrimary(root, "", active); err != nil {
					return gui.LibraryView{}, err
				}
				active = ""
				return gui.LibraryView{Select: true}, nil
			}
			folder, err := filepath.Abs(folder)
			if err != nil {
				return gui.LibraryView{}, err
			}
			view := browse(folder)
			if !slices.Contains(view.Inventory.Examined, folder) {
				return gui.LibraryView{}, errors.New("não foi possível ler a pasta escolhida")
			}
			if !hasKnownSystems(view.Inventory) {
				return gui.LibraryView{}, errors.New("sem sistemas conhecidos. Escolha a pasta que contém snes, gba etc.")
			}
			if err := saveGUIPrimary(root, folder, active); err != nil {
				return gui.LibraryView{}, err
			}
			active = folder
			return view, nil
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

func hasKnownSystems(report library.BrowserInventory) bool {
	for _, folder := range report.Folders {
		if folder.Identified && !folder.Auxiliary && !folder.Offline {
			return true
		}
	}
	return false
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

// An empty primary is explicit so removing a choice cannot reactivate
// gui-roots.json. The legacy file is read-only during migration.
type guiPrimary struct {
	Root string `json:"root"`
}

func guiPrimaryFile() (string, error) {
	legacy, err := guiRootsFile()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(legacy), "gui-library.json"), nil
}

func readGUIPrimary() (string, bool, error) {
	name, err := guiPrimaryFile()
	if err != nil {
		return "", false, err
	}
	data, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	var record struct {
		Root *string `json:"root"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return "", false, err
	}
	if record.Root == nil || (*record.Root != "" && !filepath.IsAbs(*record.Root)) {
		return "", false, errors.New("caminho principal inválido")
	}
	return *record.Root, true, nil
}

func saveGUIPrimary(root fs.FS, folder, previous string) error {
	name, err := guiPrimaryFile()
	if err != nil {
		return err
	}
	storage := diagnostic.CollectStorage(root, os.Lstat)
	dir := filepath.Dir(name)
	for _, destination := range []string{dir, name} {
		if err := validateCachePath(destination, storage, uniqueRoots([]string{folder, previous})...); err != nil {
			return fmt.Errorf("local da configuração: %w", err)
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".gui-library-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := errors.Join(json.NewEncoder(file).Encode(guiPrimary{Root: folder}), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), name)
}
