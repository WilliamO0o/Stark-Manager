package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

// Options supplies inventory operations without coupling SDL to the filesystem.
type Options struct {
	Version     string
	Demo, Debug bool
	Load        func() LibraryView
	Reload      func(string) LibraryView
	ChangeRoot  func(string) (LibraryView, error)
	Diagnose    func(int) string
	Storage     func() []StorageCard
	System      func() []StorageCard
}

type scanFolder func(ctx context.Context, folder string, reclassify bool, emit func(library.CatalogProgress)) (library.Snapshot, error)

// LibraryView contains the single active root or the desktop's initial setup.
type LibraryView struct {
	Inventory     library.BrowserInventory
	Root, Note    string
	PreviousRoots []string
	Select        bool
	Scan          scanFolder
}

type browser struct {
	options         Options
	state           demo
	loaded          chan loadResult
	view            LibraryView
	loading, prompt bool
	previousRoots   []string
	task            *catalogTask
	stopping        <-chan struct{}
	queue           []library.BrowserFolder
	reclassify      bool
}

type catalogTask struct {
	folder      library.BrowserFolder
	cancel      context.CancelFunc
	finished    chan struct{}
	ticks       chan library.CatalogProgress
	checkpoints chan *library.Snapshot
	done        chan catalogResult
}

type catalogResult struct {
	snapshot library.Snapshot
	err      error
}

type loadResult struct {
	view LibraryView
	err  error
	all  bool
}

func openBrowser(options Options) *browser {
	b := &browser{options: options}
	if !options.Demo {
		b.state.real, b.state.busy, b.state.status = true, true, "Localizando bibliotecas e lendo cache"
		b.loading = true
		b.loaded = make(chan loadResult, 1)
		go func() { b.loaded <- loadResult{view: options.Load()} }()
	}
	return b
}

func (b *browser) stopQueue() {
	b.queue = nil
	if b.task != nil {
		b.task.cancel()
		b.stopping = b.task.finished
		b.task = nil
	}
	b.state.activePath = ""
	b.state.catalogIndex, b.state.catalogTotal = 0, 0
}

func (b *browser) close() {
	b.stopQueue()
	if b.stopping != nil {
		<-b.stopping
	}
}

func (b *browser) loadAfterQueue(status string, load func() loadResult) {
	b.stopQueue()
	b.loading, b.state.busy, b.state.status = true, true, status
	stopping := b.stopping
	go func() {
		if stopping != nil {
			<-stopping
		}
		b.loaded <- load()
	}()
}

func (b *browser) changeRoot(path string) {
	current := b.state.libraryRoot
	b.loadAfterQueue("Verificando pasta da biblioteca", func() loadResult {
		view, err := b.options.ChangeRoot(path)
		if err != nil && current != "" && b.options.Reload != nil {
			previous := b.options.Reload(current)
			if len(previous.Inventory.Examined) > 0 {
				previous.Note = err.Error() + " | A pasta atual foi mantida."
				return loadResult{view: previous}
			}
		}
		return loadResult{view: view, err: err}
	})
}

func (b *browser) refreshAll() {
	if b.loading || b.options.Reload == nil || b.state.libraryRoot == "" {
		return
	}
	root := b.state.libraryRoot
	b.loadAfterQueue("Listando pastas da biblioteca", func() loadResult {
		return loadResult{view: b.options.Reload(root), all: true}
	})
}

func (b *browser) refresh() {
	if !b.canRefreshFolder() {
		return
	}
	row := b.state.rows[b.state.console]
	for _, folder := range b.view.Inventory.Folders {
		if folder.Path == row.path && !folder.Offline {
			b.startQueue([]library.BrowserFolder{folder}, false)
			return
		}
	}
}

func (b *browser) canRefreshFolder() bool {
	d := &b.state
	return !b.loading && b.task == nil && b.view.Scan != nil && d.real &&
		d.selectedVisible() && !d.rows[d.console].offline && d.rows[d.console].system != ""
}

func (b *browser) cancelRefresh() {
	if b.task != nil {
		b.task.cancel()
		b.queue = nil
		b.state.cancelling = true
		b.state.status = "Salvando catálogo parcial"
	}
}

func offerLatest[T any](out chan T, value T) {
	select {
	case <-out:
	default:
	}
	out <- value
}

func (b *browser) startQueue(folders []library.BrowserFolder, reclassify bool) {
	if b.view.Scan == nil || len(folders) == 0 {
		return
	}
	b.queue = folders
	b.reclassify = reclassify
	b.state.started, b.state.catalogIndex, b.state.catalogTotal = time.Now(), 0, len(folders)
	b.nextFolder()
}

func (b *browser) nextFolder() {
	folder := b.queue[0]
	b.queue = b.queue[1:]
	ctx, cancel := context.WithCancel(context.Background())
	task := &catalogTask{folder: folder, cancel: cancel, finished: make(chan struct{}),
		ticks: make(chan library.CatalogProgress, 1), checkpoints: make(chan *library.Snapshot, 1), done: make(chan catalogResult, 1)}
	b.task = task
	d := &b.state
	d.busy, d.activePath, d.verified, d.fileTotal = true, folder.Path, 0, -1
	d.catalogIndex++
	name := filepath.Base(folder.Path)
	if folder.Identified {
		name = strings.ToUpper(name)
	}
	d.status = fmt.Sprintf("Analisando %d de %d · %s", d.catalogIndex, d.catalogTotal, name)
	scan, reclassify := b.view.Scan, b.reclassify
	go func() {
		defer close(task.finished)
		snapshot, err := scan(ctx, folder.Path, reclassify, func(event library.CatalogProgress) {
			offerLatest(task.ticks, event)
			if event.Snapshot != nil {
				offerLatest(task.checkpoints, event.Snapshot)
			}
		})
		task.done <- catalogResult{snapshot, err}
	}()
}

func (b *browser) applyView(result loadResult) {
	d := &b.state
	b.loading, d.busy, d.cancelling = false, false, false
	if result.err != nil {
		d.status, d.note = result.err.Error(), ""
		if d.libraryRoot != "" {
			d.note = "A pasta atual foi mantida."
		}
		return
	}
	view := result.view
	inventory := view.Inventory
	b.prompt, b.previousRoots = view.Select, view.PreviousRoots
	d.canChangeRoot = b.options.ChangeRoot != nil
	d.note = ""
	if len(inventory.Pending) != 0 {
		d.note = inventory.Pending[0].Reason + ": " + inventory.Pending[0].Path
	} else if len(inventory.Limitations) != 0 {
		d.note = inventory.Limitations[0]
	}
	if view.Note != "" {
		d.note = view.Note
	}
	if result.all && len(inventory.Examined) == 0 {
		d.status = "Biblioteca indisponível · catálogo preservado"
		for i := range d.rows {
			d.rows[i].pending = true
			d.rows[i].offline = true
			d.rows[i].state = "Catálogo pendente"
		}
		d.ensureVisible()
		return
	}
	b.view, d.libraryRoot = view, view.Root
	b.view.Inventory.Folders = slices.Clone(inventory.Folders)
	d.rememberSelection()
	d.rows = nil
	d.status = "Catálogo disponível"
	var recognized, auxiliary, unidentified []library.BrowserFolder
	for i, folder := range inventory.Folders {
		d.rows = append(d.rows, inventoryRow(folder))
		folder.Snapshot = nil
		b.view.Inventory.Folders[i].Snapshot = nil
		if !folder.Offline && (result.all || folder.NeedsCatalog) {
			switch {
			case folder.Auxiliary:
				auxiliary = append(auxiliary, folder)
			case folder.Identified:
				recognized = append(recognized, folder)
			default:
				unidentified = append(unidentified, folder)
			}
		}
	}
	d.restoreSelection()
	switch {
	case view.Select:
		d.status = "Escolha a pasta que contém os sistemas"
	case len(inventory.Examined) == 0 && len(inventory.Pending) > 0:
		d.status = "Biblioteca indisponível ou não encontrada"
	case len(d.rows) == 0 && len(inventory.Examined) > 0:
		d.status = "Biblioteca sem subpastas"
	case len(d.rows) == 0:
		d.status = "Biblioteca nao encontrada"
	}
	b.startQueue(append(append(recognized, auxiliary...), unidentified...), result.all)
}

func (b *browser) applySnapshot(folder library.BrowserFolder, snapshot *library.Snapshot, err error) {
	d := &b.state
	for i, row := range d.rows {
		if row.path != folder.Path {
			continue
		}
		if snapshot != nil && snapshot.Path == folder.Path {
			folder.Snapshot, folder.NeedsCatalog = snapshot, !snapshot.Complete
			d.rows[i] = inventoryRow(folder)
			if len(snapshot.Pending) > 0 {
				d.note = snapshot.Pending[0].Reason + ": " + snapshot.Pending[0].Path
			}
		} else {
			d.rows[i].pending, d.rows[i].state = true, "Catálogo pendente"
		}
		break
	}
	if err != nil {
		d.note = err.Error()
	}
	d.ensureVisible()
	if d.selectedVisible() {
		d.game = min(d.game, max(0, len(d.fileItems(d.rows[d.console]))-1))
	}
}

func (b *browser) poll() {
	select {
	case load := <-b.loaded:
		b.applyView(load)
	default:
	}
	task := b.task
	if task == nil {
		return
	}
	d := &b.state
	select {
	case progress := <-task.ticks:
		d.verified, d.fileTotal = progress.Files, progress.Total
	default:
	}
	select {
	case snapshot := <-task.checkpoints:
		b.applySnapshot(task.folder, snapshot, nil)
	default:
	}
	select {
	case result := <-task.done:
		task.cancel()
		b.applySnapshot(task.folder, &result.snapshot, result.err)
		b.task = nil
		if len(b.queue) > 0 {
			b.nextFolder()
			return
		}
		status := "Catalogação concluída"
		if d.cancelling {
			status = "Catalogação cancelada"
		} else if result.err != nil || !result.snapshot.Complete ||
			slices.ContainsFunc(d.rows, func(row console) bool { return row.pending }) {
			status = "Catalogação com pendências"
		}
		d.busy, d.cancelling, d.activePath = false, false, ""
		d.status = fmt.Sprintf("%s · %s", status, durationText(time.Since(d.started)))
	default:
	}
}

func durationText(duration time.Duration) string {
	return duration.Round(100 * time.Millisecond).String()
}

func inventoryRow(folder library.BrowserFolder) console {
	row := console{name: folder.System, system: folder.System, path: folder.Path, origin: folder.Origin, state: folder.State, auxiliary: folder.Auxiliary, console: folder.Console}
	row.pending = folder.NeedsCatalog
	row.unidentified = folder.System != "" && !folder.Identified
	if row.state == "" {
		row.state = "Sem cache valido"
	}
	if row.system == "" {
		row.name = row.origin
	} else if row.unidentified && row.path != "" {
		row.name = filepath.Base(row.path)
	}
	row.total, row.gameSize, row.saveSize = "não calculado", "não calculado", "não calculado"
	row.empty, row.offline = folder.State == "Pasta vazia", folder.Offline
	if row.empty {
		row.total = "0 B"
	}
	snapshot := folder.Snapshot
	if snapshot == nil {
		if row.pending {
			row.state = "Catálogo pendente"
		}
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
	var saves, states, media, other, launchers, packages int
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
			game := game{title: filepath.Base(item.Path), source: origin, path: item.Path, related: len(item.Related)}
			if snapshot.Files[item.Path].Category == library.PresumedGame {
				game.label = "Conteúdo não verificado"
			}
			row.games = append(row.games, game)
		}
		for _, path := range system.UninspectedPackages {
			packages++
			item := game{title: filepath.Base(path), source: folder.Origin, path: path, label: "Pacote não verificado"}
			row.files = append(row.files, item)
		}
		if row.otherFolder() {
			for _, item := range system.Files {
				if item.Category == library.UnverifiedPackage {
					continue
				}
				row.files = append(row.files, game{title: filepath.Base(item.Path), source: folder.Origin, path: item.Path})
			}
		}
		for category, count := range system.Counts {
			switch category {
			case "games", library.PresumedGame, library.UnverifiedPackage:
			case "launcher":
				launchers += count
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
	if !row.otherFolder() && len(row.files) > 0 {
		row.files = append(append([]game(nil), row.games...), row.files...)
	}
	for _, ports := range snapshot.Ports {
		launchers += ports.LauncherCount
		for _, file := range ports.Files {
			row.files = append(row.files, game{title: filepath.Base(file.Path), source: folder.Origin, path: file.Path})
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
	gameSystem := row.system != "" && !row.otherFolder()
	row.withGames = gameSystem && len(row.games) > 0
	if snapshot.CatalogRules != "" {
		row.withoutGames = gameSystem &&
			snapshot.Complete && !folder.NeedsCatalog && !folder.Offline && len(row.games) == 0 && packages == 0
	}
	if packages > 0 && len(row.games) == 0 && snapshot.Complete {
		row.state = "Pacotes não verificados"
	}
	if folder.Offline {
		row.state = "Inventário histórico"
	}
	if row.pending || !snapshot.Complete {
		row.state = "Catálogo pendente"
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
