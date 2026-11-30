package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
	"github.com/WilliamO0o/Stark-Manager/internal/gui"
	"github.com/WilliamO0o/Stark-Manager/internal/library"
	"github.com/WilliamO0o/Stark-Manager/internal/presentation"
	"github.com/WilliamO0o/Stark-Manager/internal/systems"
)

const version = "0.5.3"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	usage := func(w io.Writer) {
		fmt.Fprintln(w, "     stark gui [--demo | --k36 | --root PATH] [--debug-input]")
		fmt.Fprintln(w, "     stark formats [--catalog PATH] [--json]")
		fmt.Fprintln(w, "Uso: stark compare --left PATH --right PATH [--json]")
		fmt.Fprintln(w, "Uso: stark {status|storage|systems} [--json]")
		fmt.Fprintln(w, "     stark library [sistema] [--root PATH]... [--json] [--refresh]\n     stark library {cache|warnings} [sistema] [--json]")
	}
	// Preserve the JSON output of the original, argument-free invocation.
	asJSON := len(args) == 0
	var filter, libraryMode string
	var force bool
	var roots []string
	var left, right, formatCatalog string
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			usage(stdout)
			return 0
		case "gui":
			return runGUI(args[1:], stdout, stderr)
		case "library":
			libraryArgs := args[1:]
			if len(libraryArgs) > 0 && (libraryArgs[0] == "cache" || libraryArgs[0] == "warnings") {
				libraryMode, libraryArgs = libraryArgs[0], libraryArgs[1:]
			}
			for i := 0; i < len(libraryArgs); i++ {
				arg := libraryArgs[i]
				if libraryMode == "" && (arg == "--root" || strings.HasPrefix(arg, "--root=")) {
					value, inline := strings.CutPrefix(arg, "--root=")
					if !inline {
						value = ""
					}
					if !inline && i+1 < len(libraryArgs) && !strings.HasPrefix(libraryArgs[i+1], "-") {
						i++
						value = libraryArgs[i]
					}
					if value == "" {
						fmt.Fprintln(stderr, "stark: --root requer um caminho")
						return 2
					}
					roots = append(roots, value)
					continue
				}
				switch {
				case arg == "--help" || arg == "-h":
					fmt.Fprintln(stdout, "Uso: stark library [sistema] [--root PATH]... [--json] [--refresh]\n     stark library {cache|warnings} [sistema] [--json]")
					return 0
				case arg == "--json":
					asJSON = true
				case arg == "--refresh" && libraryMode == "":
					force = true
				case filter == "" && arg != "" && arg[0] != '-':
					filter = arg
				default:
					fmt.Fprintf(stderr, "stark: argumento inesperado: %s\n", arg)
					return 2
				}
			}
		case "status", "storage", "systems", "compare", "formats":
			flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
			flags.SetOutput(stderr)
			flags.Usage = func() { fmt.Fprintf(stderr, "Uso: stark %s [--json]\n", args[0]) }
			if args[0] == "compare" {
				flags.Usage = func() { fmt.Fprintln(stderr, "Uso: stark compare --left PATH --right PATH [--json]") }
				flags.StringVar(&left, "left", "", "backup à esquerda")
				flags.StringVar(&right, "right", "", "backup à direita")
			}
			if args[0] == "formats" {
				flags.StringVar(&formatCatalog, "catalog", "/etc/emulationstation/es_systems.cfg", "arquivo es_systems.cfg")
			}
			flags.BoolVar(&asJSON, "json", false, "exibe o relatório JSON")
			if err := flags.Parse(args[1:]); err != nil {
				if err == flag.ErrHelp {
					return 0
				}
				return 2
			}
			if flags.NArg() != 0 {
				fmt.Fprintf(stderr, "stark: argumento inesperado: %s\n", flags.Arg(0))
				flags.Usage()
				return 2
			}
		default:
			fmt.Fprintf(stderr, "stark: comando desconhecido: %s\n", args[0])
			usage(stderr)
			return 2
		}
	}

	if runtime.GOOS != "linux" {
		fmt.Fprintln(stderr, "stark: o diagnóstico local requer Linux")
		return 1
	}
	root := os.DirFS("/")
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	var err error
	if len(args) > 0 && args[0] == "formats" {
		var entries []library.CatalogEntry
		entries, err = systems.ReadFormatCatalog(formatCatalog)
		if err == nil {
			rows := library.Coverage(entries)
			if asJSON {
				err = encoder.Encode(rows)
			} else {
				err = presentation.WriteFormatCoverage(stdout, rows)
			}
		}
	} else if len(args) > 0 && args[0] == "systems" {
		home, _ := os.UserHomeDir()
		report := systems.Collect(root, diagnostic.CollectStorage(root, os.Lstat), os.Lstat, home, os.Getenv("XDG_CONFIG_HOME"))
		if asJSON {
			err = encoder.Encode(report)
		} else {
			err = presentation.WriteSystems(stdout, report)
		}
	} else if len(args) > 0 && args[0] == "compare" {
		err = runCompare(root, stdout, encoder, left, right, asJSON)
	} else if len(args) > 0 && args[0] == "library" {
		err = runLibrary(root, stdout, stderr, encoder, filter, libraryMode, asJSON, force, roots)
	} else if len(args) > 0 && args[0] == "storage" {
		report := diagnostic.CollectStorage(root, os.Lstat)
		if asJSON {
			err = encoder.Encode(report)
		} else {
			err = presentation.WriteStorage(stdout, report)
		}
	} else {
		report := diagnostic.Collect(root, runtime.GOARCH)
		if asJSON {
			err = encoder.Encode(report)
		} else {
			err = presentation.WriteStatus(stdout, version, report)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "stark:", err)
		return 1
	}
	return 0
}

func runLibrary(root fs.FS, stdout, stderr io.Writer, encoder *json.Encoder, filter, mode string, asJSON, force bool, roots []string) error {
	base, cacheErr := os.UserCacheDir()
	cache := library.Cache{Dir: filepath.Join(base, "stark-manager")}
	if mode != "" {
		if cacheErr != nil {
			return cacheErr
		}
		report := presentation.ReadCacheReport(cache, filter, mode == "warnings")
		if asJSON {
			return encoder.Encode(report)
		}
		return presentation.WriteCacheReport(stdout, report, mode == "warnings")
	}
	var progress *presentation.LibraryProgress
	options := library.UpdateOptions{Roots: roots, Force: force, VolumeID: library.LocalVolumeID}
	if !asJSON && presentation.IsTerminal(stdout) && presentation.IsTerminal(stderr) {
		progress = presentation.NewLibraryProgress(stderr, filter)
		options.Progress = progress.Event
	} else if !asJSON {
		options.Progress = func(event library.Event) {
			if event.Phase == "cached" {
				presentation.WriteCachedFolder(stdout, *event.Result)
			}
		}
	}
	storage := diagnostic.CollectStorage(root, nil)
	if cacheErr == nil {
		cacheErr = validateCachePath(cache.Dir, storage)
		if cacheErr == nil {
			options.Cache = &cache
		}
	}
	home, _ := os.UserHomeDir()
	catalog := systems.LibraryCatalog(root, home, os.Getenv("XDG_CONFIG_HOME"))
	report := library.Update(root, storage, os.Lstat, filter, options, catalog...)
	if cacheErr != nil {
		report.Limitations = append(report.Limitations, "cache: "+cacheErr.Error())
	}
	if asJSON {
		return encoder.Encode(report)
	}
	if progress != nil {
		progress.Finish()
		return presentation.WriteLibraryNotes(stdout, report)
	}
	return presentation.WriteLibrary(stdout, report)
}

func validateCachePath(dir string, storage diagnostic.StorageReport, extraRoots ...string) error {
	resolved := resolveCachePath(dir)
	mountAt := storage.MountLookup()
	cacheMount := mountAt(resolved)
	if cacheMount != nil && cacheMount.Device != nil && strings.HasPrefix(*cacheMount.Device, "mmcblk") {
		return fmt.Errorf("diretório de cache em dispositivo MMC")
	}
	roots := library.DiscoverRoots(storage, mountAt)
	for _, name := range extraRoots {
		absolute, err := filepath.Abs(name)
		if err != nil {
			return err
		}
		roots = append(roots, library.RootCandidate{Path: resolveCachePath(absolute)})
	}
	for _, root := range roots {
		if cacheMount != nil {
			if libraryMount := mountAt(root.Path); libraryMount != nil && cacheMount.MajorMinor == libraryMount.MajorMinor {
				volumeCache := filepath.Join(cacheMount.Root, strings.TrimPrefix(resolved, cacheMount.Target))
				volumeLibrary := filepath.Join(libraryMount.Root, strings.TrimPrefix(root.Path, libraryMount.Target))
				if volumeCache == volumeLibrary || strings.HasPrefix(volumeCache, strings.TrimSuffix(volumeLibrary, "/")+"/") {
					return fmt.Errorf("diretório de cache aponta para uma biblioteca de ROMs")
				}
			}
		}
		for _, folder := range []string{root.Path, resolveCachePath(root.Path)} {
			if pathWithin(folder, resolved) || pathWithin(folder, dir) {
				return fmt.Errorf("diretório de cache dentro de uma biblioteca de ROMs")
			}
		}
	}
	return nil
}

func pathWithin(folder, name string) bool {
	relative, err := filepath.Rel(folder, name)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func resolveCachePath(name string) string {
	if resolved, err := filepath.EvalSymlinks(name); err == nil {
		return resolved
	}
	parent := filepath.Dir(name)
	if parent == name {
		return name
	}
	return filepath.Join(resolveCachePath(parent), filepath.Base(name))
}

func runCompare(root fs.FS, stdout io.Writer, encoder *json.Encoder, left, right string, asJSON bool) error {
	storage := diagnostic.CollectStorage(root, nil)
	home, _ := os.UserHomeDir()
	catalog := systems.LibraryCatalog(root, home, os.Getenv("XDG_CONFIG_HOME"))
	options := library.UpdateOptions{VolumeID: library.LocalVolumeID}
	base, cacheErr := os.UserCacheDir()
	if cacheErr == nil {
		cache := library.Cache{Dir: filepath.Join(base, "stark-manager")}
		cacheErr = validateCachePath(cache.Dir, storage)
		if cacheErr == nil {
			options.Cache = &cache
		}
	}
	report, err := library.Compare(root, storage, os.Lstat, left, right, options, catalog...)
	if err != nil {
		return err
	}
	if cacheErr != nil {
		report.Inventory.Limitations = append(report.Inventory.Limitations, "cache: "+cacheErr.Error())
	}
	if asJSON {
		return encoder.Encode(report)
	}
	return presentation.WriteComparison(stdout, report)
}

func runGUI(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gui", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(stdout, "Uso: stark gui [--demo | --k36 | --root PATH] [--debug-input]") }
	demo := flags.Bool("demo", false, "abre a interface com dados ficticios")
	k36 := flags.Bool("k36", false, "descobre a biblioteca principal do K36")
	debug := flags.Bool("debug-input", false, "registra eventos de controle no stderr")
	var folder string
	flags.Func("root", "biblioteca temporária de desenvolvimento", func(value string) error {
		if value == "" {
			return fmt.Errorf("caminho de biblioteca vazio")
		}
		if folder != "" {
			return fmt.Errorf("a GUI aceita apenas uma biblioteca temporária")
		}
		folder = value
		return nil
	})
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if (*demo && *k36) || (folder != "" && (*demo || *k36)) || flags.NArg() != 0 {
		flags.Usage()
		return 2
	}
	options := gui.Options{Version: version, Demo: *demo, Debug: *debug}
	if !*demo {
		configureGUI(&options, os.DirFS("/"), folder, *k36)
	}
	if err := gui.Run(stderr, options); err != nil {
		fmt.Fprintln(stderr, "stark:", err)
		return 1
	}
	return 0
}

// guiInventoryInputs is called on the inventory worker so discovery never blocks SDL.
func guiInventoryInputs(root fs.FS, roots []string) (diagnostic.StorageReport, library.UpdateOptions, []library.CatalogEntry, error) {
	storage := diagnostic.CollectStorage(root, nil)
	options := library.UpdateOptions{Roots: roots, VolumeID: library.LocalVolumeID}
	base, err := os.UserCacheDir()
	if err == nil {
		cache := library.Cache{Dir: filepath.Join(base, "stark-manager")}
		err = validateCachePath(cache.Dir, storage, roots...)
		if err == nil {
			err = validateCachePath(filepath.Join(cache.Dir, "catalog"), storage, roots...)
		}
		if err == nil {
			options.Cache = &cache
		}
	}
	home, _ := os.UserHomeDir()
	catalog := systems.LibraryCatalog(root, home, os.Getenv("XDG_CONFIG_HOME"))
	return storage, options, catalog, err
}
