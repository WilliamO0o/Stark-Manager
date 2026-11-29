package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

// Options supplies inventory operations without coupling SDL to the filesystem.
type Options struct {
	Version     string
	Demo, Debug bool
	Load        func() library.BrowserInventory
	Refresh     func(context.Context, string, string, func(library.Event)) library.Report
	AddRoot     func(string) (library.BrowserInventory, error)
	Diagnose    func(int) string
	Storage     func() []StorageCard
	System      func() []StorageCard
	Measure     func(context.Context, []string, func(FolderMeasurement))
}

type browser struct {
	options                Options
	state                  demo
	loaded                 chan loadResult
	done                   chan refreshResult
	ticks                  chan library.Event
	cancel                 context.CancelFunc
	measureCancel          context.CancelFunc
	measureResults         chan FolderMeasurement
	measured, measureTotal int
}

// FolderMeasurement describes bytes on disk independently of the inventory.
type FolderMeasurement struct {
	Path  string
	Total uint64
	Empty bool
	Err   error
}

func (b *browser) stopMeasurements() {
	if b.measureCancel != nil {
		b.measureCancel()
	}
	b.measureCancel, b.measureResults = nil, nil
	b.state.measurementStatus = ""
}

func (b *browser) startMeasurements() {
	if b.options.Measure == nil {
		return
	}
	var paths []string
	for _, row := range b.state.rows {
		if !row.offline && !row.sizeChecked && row.system != "" && row.total == "não calculado" &&
			row.state != "Pasta indisponivel" && row.state != "Erro de leitura" {
			paths = append(paths, row.path)
		}
	}
	if len(paths) == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	results := make(chan FolderMeasurement, 1)
	b.measureCancel, b.measureResults = cancel, results
	b.measured, b.measureTotal = 0, len(paths)
	b.state.measurementStatus = fmt.Sprintf("Medindo %d pastas em segundo plano", len(paths))
	go func() {
		defer close(results)
		b.options.Measure(ctx, paths, func(result FolderMeasurement) {
			select {
			case results <- result:
			case <-ctx.Done():
			}
		})
	}()
}

type refreshResult struct {
	system, path string
	snapshot     *library.Snapshot
	cancelled    bool
	duration     time.Duration
	report       library.Report
}

type loadResult struct {
	inventory library.BrowserInventory
	err       error
}

func (b *browser) addRoot(path string) {
	b.stopMeasurements()
	b.state.busy, b.state.status = true, "Adicionando origem"
	go func() {
		inventory, err := b.options.AddRoot(path)
		b.loaded <- loadResult{inventory, err}
	}()
}

func openBrowser(options Options) *browser {
	b := &browser{options: options}
	if !options.Demo {
		b.state.real, b.state.busy, b.state.status = true, true, "Localizando bibliotecas e lendo cache"
		b.loaded = make(chan loadResult, 1)
		b.done = make(chan refreshResult, 1)
		b.ticks = make(chan library.Event, 1)
		go func() { b.loaded <- loadResult{inventory: options.Load()} }()
	}
	return b
}

func (b *browser) refresh() {
	d := &b.state
	if !d.real || d.busy || !d.selectedVisible() || d.rows[d.console].offline || d.rows[d.console].system == "" {
		return
	}
	b.stopMeasurements()
	row := d.rows[d.console]
	system := row.system
	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel
	start := time.Now()
	d.started, d.activePath, d.cancelling = start, row.path, false
	d.busy, d.status = true, "Preparando atualizacao: "+system
	go func() {
		result := refreshResult{system: system, path: row.path}
		result.report = b.options.Refresh(ctx, system, row.path, func(e library.Event) {
			if e.Phase == "finished" && e.Path == row.path && e.Result != nil {
				result.snapshot = e.Result
			}
			select {
			case <-b.ticks:
			default:
			}
			select {
			case b.ticks <- e:
			default:
			}
		})
		result.cancelled, result.duration = ctx.Err() != nil, time.Since(start)
		b.done <- result
	}()
}

func (b *browser) cancelRefresh() {
	if b.cancel != nil {
		b.cancel()
		b.state.cancelling = true
		b.state.status = "Cancelando análise"
	}
}

func (b *browser) poll() {
	d := &b.state
	select {
	case measurement, ok := <-b.measureResults:
		if !ok {
			b.stopMeasurements()
			break
		}
		for i, row := range d.rows {
			if row.path != measurement.Path {
				continue
			}
			d.rows[i].sizeChecked = true
			if measurement.Err == nil {
				d.rows[i].total, d.rows[i].empty = displaySize(measurement.Total), measurement.Empty
			} else {
				d.rows[i].total = "indisponível"
			}
			if !d.selectedVisible() {
				d.ensureVisible()
			}
			b.measured++
			d.measurementStatus = fmt.Sprintf("Tamanhos %d/%d | %s/%s", b.measured, b.measureTotal, row.origin, row.system)
			break
		}
	default:
	}
	select {
	case load := <-b.loaded:
		if load.err != nil {
			d.busy, d.status, d.note = false, "Origem nao adicionada", load.err.Error()
			b.startMeasurements()
			break
		}
		inventory := load.inventory
		d.rememberSelection()
		d.rows, d.note = nil, ""
		d.busy, d.status = false, "Selecione um sistema para atualizar"
		for _, folder := range inventory.Folders {
			d.rows = append(d.rows, inventoryRow(folder))
		}
		d.restoreSelection()
		b.startMeasurements()
		if len(d.rows) == 0 {
			d.status = "Biblioteca nao encontrada"
			if len(inventory.Examined) > 0 {
				d.status = "Biblioteca sem pastas de sistemas"
			}
		}
		if len(inventory.Pending) > 0 {
			if len(inventory.Examined) == 0 {
				d.status = "Biblioteca indisponivel ou nao encontrada"
			} else {
				d.status += " | Caminhos pendentes"
			}
			d.note = inventory.Pending[0].Reason + ": " + inventory.Pending[0].Path
		} else if len(inventory.Limitations) > 0 {
			d.note = inventory.Limitations[0]
		}
	default:
	}
	select {
	case e := <-b.ticks:
		if !d.cancelling {
			stage := "Classificando arquivos"
			switch e.Phase {
			case "folder", "directory":
				stage = "Listando pastas"
			case "saving":
				stage = "Salvando cache"
			case "finished":
				stage = "Finalizando"
			}
			d.status = fmt.Sprintf("%s: %s/%s | %d arquivos", stage, filepath.Base(filepath.Dir(e.Path)), filepath.Base(e.Path), e.Files)
		}
	default:
	}
	select {
	case result := <-b.done:
		// The producer has finished. A buffered progress event can no longer
		// supersede the final state.
		select {
		case <-b.ticks:
		default:
		}
		b.cancel()
		b.cancel = nil
		d.busy, d.cancelling, d.note, d.activePath = false, false, "", ""
		label := "Análise falhou"
		if result.snapshot != nil && result.snapshot.Complete {
			label = "Análise concluída"
			for i, row := range d.rows {
				if row.path == result.path {
					d.rows[i] = inventoryRow(library.BrowserFolder{System: row.system, Path: row.path, Origin: row.origin, Console: row.console, Auxiliary: row.auxiliary, Snapshot: result.snapshot})
				}
			}
		} else if result.cancelled {
			label = "Análise cancelada"
		} else if result.snapshot != nil && result.snapshot.Sizes != nil {
			for i, row := range d.rows {
				if row.path == result.path {
					// The byte count is independent of package inspection success.
					d.rows[i].total = displaySize(result.snapshot.Sizes.Total)
					d.rows[i].empty = result.snapshot.Empty
				}
			}
		}
		d.status = fmt.Sprintf("%s em %s: %s/%s", label, durationText(result.duration), filepath.Base(filepath.Dir(result.path)), result.system)
		d.ensureVisible()
		if d.selectedVisible() {
			d.game = min(d.game, max(0, len(d.fileItems(d.rows[d.console]))-1))
		}
		if len(result.report.Pending) > 0 {
			d.status += " | Pendencias"
			d.note = result.report.Pending[0].Reason + ": " + result.report.Pending[0].Path
		} else if len(result.report.Limitations) > 0 {
			d.note = result.report.Limitations[0]
		}
		b.startMeasurements()
	default:
	}
}

func durationText(duration time.Duration) string {
	return duration.Round(100 * time.Millisecond).String()
}

func inventoryRow(folder library.BrowserFolder) console {
	row := console{name: folder.System, system: folder.System, path: folder.Path, origin: folder.Origin, state: folder.State, auxiliary: folder.Auxiliary, console: folder.Console}
	if row.state == "" {
		row.state = "Sem cache valido"
	}
	if row.system == "" {
		row.name = row.origin
	}
	row.total, row.gameSize, row.saveSize = "não calculado", "não calculado", "não calculado"
	row.empty, row.offline = folder.State == "Pasta vazia", folder.Offline
	if row.empty {
		row.total = "0 B"
	}
	snapshot := folder.Snapshot
	if snapshot == nil {
		if row.empty {
			row.state = "Sem cache"
		}
		return row
	}
	row.state = "Inventário analisado"
	row.cachedAt = snapshot.ExaminedAt.Local().Format("02/01/2006 15:04")
	if sizes := snapshot.FileSizes(); sizes != nil {
		row.total = displaySize(sizes.Total)
		if !row.auxiliary {
			row.gameSize, row.saveSize = displaySize(sizes.Games), displaySize(sizes.Saves)
		}
	}
	var saves, states, media, other, launchers int
	for _, system := range snapshot.Systems {
		if system.DisplayName != "" {
			row.name = system.DisplayName
		}
		for _, path := range system.UnknownFiles {
			row.unknown = append(row.unknown, game{title: filepath.Base(path), source: folder.Origin, path: path})
		}
		for _, item := range system.Games {
			origin := folder.Origin
			if system.Partition != nil {
				origin += " / " + *system.Partition
			}
			row.games = append(row.games, game{title: filepath.Base(item.Path), source: origin, path: item.Path, related: len(item.Related)})
		}
		for category, count := range system.Counts {
			switch category {
			case "games":
			case "saves":
				saves += count
			case "states":
				states += count
			case "images", "videos":
				media += count
			default:
				other += count
			}
		}
	}
	for _, ports := range snapshot.Ports {
		launchers += ports.LauncherCount
		for _, file := range ports.Files {
			if file.Category == "unknown" {
				row.unknown = append(row.unknown, game{title: filepath.Base(file.Path), source: folder.Origin, path: file.Path})
			}
		}
	}
	row.counts = fmt.Sprintf("%d jogos | %d saves", len(row.games), saves)
	row.details = fmt.Sprintf("%d est. | %d mid. | %d outros", states, media, other)
	if row.system == "ports" {
		row.state = "Ports analisados"
		row.counts = fmt.Sprintf("%d lancadores", launchers)
		row.details = ""
	}
	if snapshot.Empty {
		row.empty, row.total = true, "0 B"
	}
	if folder.Offline {
		row.state = "Inventário histórico"
	}
	if !snapshot.Complete {
		row.state = "Leitura parcial / erro"
	}
	return row
}

func displaySize(n uint64) string {
	v := float64(n)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"} {
		if v < 1024 || unit == "PiB" {
			if unit == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.1f %s", v, unit)
		}
		v /= 1024
	}
	return ""
}
