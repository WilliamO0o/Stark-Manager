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
	K36         bool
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
	Inventory            library.BrowserInventory
	Root, Location, Note string
	PreviousRoots        []string
	Select               bool
	Scan, Inspect        scanFolder
}

type browser struct {
	options         Options
	state           demo
	loaded          chan loadResult
	view            LibraryView
	loading, prompt bool
	autoCatalog     bool
	previousRoots   []string
	task            *catalogTask
	stopping        <-chan struct{}
	queue           []library.BrowserFolder
	inspectionIssue bool
	successUntil    time.Time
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
	view    LibraryView
	err     error
	inspect bool
	folder  string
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

func (b *browser) inspectUnavailable() bool {
	if b.loading || b.task != nil {
		b.state.note = "Já existe uma análise em andamento."
		return true
	}
	return b.view.Inspect == nil || b.options.Reload == nil || b.state.libraryRoot == ""
}

func (b *browser) inspectPackages(folder string) {
	if b.inspectUnavailable() {
		return
	}
	root := b.state.libraryRoot
	b.loadAfterQueue("Preparando análise de pacotes", func() loadResult {
		return loadResult{view: b.options.Reload(root), inspect: true, folder: folder}
	})
	b.state.inspecting = true
}

func (b *browser) packageEstimate(path string) (int, bool) {
	var total int
	for _, row := range b.state.rows {
		if path != "" && row.path != path {
			continue
		}
		if row.pending || row.offline || !row.hasInventory {
			return 0, false
		}
		total += row.packageCount
	}
	return total, true
}

func (b *browser) refresh() {
	if !b.canRefreshFolder() {
		return
	}
	row := b.state.rows[b.state.console]
	for _, folder := range b.view.Inventory.Folders {
		if folder.Path == row.path && !folder.Offline {
			b.startQueue([]library.BrowserFolder{folder})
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
	if b.loading && (b.state.inspecting || b.autoCatalog) {
		b.state.cancelling = true
		b.state.status = "Cancelando análise"
	}
	if b.task != nil {
		b.task.cancel()
		b.queue = nil
		b.state.cancelling = true
		b.state.status = "Salvando catálogo parcial"
		if b.state.inspecting {
			b.state.status = "Salvando análise parcial de pacotes"
		}
	}
}

func offerLatest[T any](out chan T, value T) {
	select {
	case <-out:
	default:
	}
	out <- value
}

func (b *browser) startQueue(folders []library.BrowserFolder) {
	if (b.view.Scan == nil && !b.state.inspecting) || len(folders) == 0 {
		return
	}
	b.queue = folders
	b.inspectionIssue = false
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
	scan := b.view.Scan
	if d.inspecting {
		scan = b.view.Inspect
		d.status = fmt.Sprintf("Analisando pacotes %d de %d · %s", d.catalogIndex, d.catalogTotal, name)
	}
	go func() {
		defer close(task.finished)
		snapshot, err := scan(ctx, folder.Path, false, func(event library.CatalogProgress) {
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
	cancelledBeforeStart := result.inspect && d.cancelling
	autoCatalog := b.autoCatalog && !d.cancelling
	b.autoCatalog = false
	b.loading, d.busy, d.cancelling, d.inspecting = false, false, false, false
	if cancelledBeforeStart {
		d.status = "Análise de pacotes cancelada"
		return
	}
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
	if result.inspect && len(inventory.Examined) == 0 {
		d.status = "Biblioteca indisponível · catálogo preservado"
		for i := range d.rows {
			d.rows[i].pending = true
			d.rows[i].offline = true
			d.rows[i].state = "Catálogo pendente"
		}
		d.ensureVisible()
		return
	}
	b.view, d.libraryRoot, d.libraryLocation = view, view.Root, view.Location
	b.view.Inventory.Folders = slices.Clone(inventory.Folders)
	d.rememberSelection()
	d.rows = nil
	d.status = "Biblioteca pronta"
	var recognized, auxiliary, unidentified []library.BrowserFolder
	for i, folder := range inventory.Folders {
		d.rows = append(d.rows, inventoryRow(folder))
		folder.Snapshot = nil
		b.view.Inventory.Folders[i].Snapshot = nil
		inScope := result.inspect && (result.folder == "" || result.folder == folder.Path)
		if !folder.Offline && (inScope || autoCatalog && folder.NeedsCatalog) {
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
	queue := append(append(recognized, auxiliary...), unidentified...)
	d.inspecting = result.inspect && len(queue) > 0 && view.Inspect != nil
	b.startQueue(queue)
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

func (b *browser) clearSuccess() {
	if !b.successUntil.IsZero() && strings.HasPrefix(b.state.status, "Catalogação concluída · ") {
		b.state.status = "Biblioteca pronta"
	}
	b.successUntil = time.Time{}
}

func (b *browser) expireSuccess(now time.Time) {
	if !b.successUntil.IsZero() && !now.Before(b.successUntil) {
		b.clearSuccess()
	}
}

func (b *browser) poll() {
	b.expireSuccess(time.Now())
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
		if d.inspecting && (result.err != nil || !result.snapshot.Complete) {
			b.inspectionIssue = true
		}
		b.task = nil
		if len(b.queue) > 0 {
			b.nextFolder()
			return
		}
		status := "Catalogação concluída"
		if d.cancelling {
			status = "Catalogação cancelada"
		} else if result.err != nil || !result.snapshot.Complete || b.inspectionIssue ||
			(!d.inspecting && slices.ContainsFunc(d.rows, func(row console) bool { return row.pending })) {
			status = "Catalogação com pendências"
		}
		if d.inspecting && status != "Catalogação concluída" {
			status = strings.Replace(status, "Catalogação", "Análise de pacotes", 1)
		}
		d.busy, d.cancelling, d.activePath, d.inspecting = false, false, "", false
		now := time.Now()
		d.status = fmt.Sprintf("%s · %s", status, durationText(now.Sub(d.started)))
		if status == "Catalogação concluída" {
			b.successUntil = now.Add(5 * time.Second)
		}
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
	row.hasInventory = true
	for path := range snapshot.Files {
		if library.IsCatalogPackage(path) {
			row.packageCount++
		}
	}
	paths := make(map[string]struct{})
	fileSize := func(path string) string {
		if record, ok := snapshot.Files[path]; ok && record.Size >= 0 {
			return displaySize(uint64(record.Size))
		}
		return "indisponível"
	}
	packageInfo := func(item game) game {
		if check := snapshot.PackageChecks[item.path]; check != nil {
			item.content = strings.Join(check.ROMExtensions, " ")
			item.label = "Conteúdo verificado"
			if check.Issue != "" {
				item.label = "Inspeção incompleta"
			}
			if check.Issue == "unsupported_package" && check.Format == "rar" {
				item.label = "RAR sem inspeção interna"
			}
			if item.content == "" && check.Issue == "" {
				item.content = "sem formato reconhecido"
			}
		} else if library.IsCatalogPackage(item.path) {
			item.packagePending = true
		}
		return item
	}
	var saves, packages int
	for _, system := range snapshot.Systems {
		if system.DisplayName != "" {
			row.name = system.DisplayName
		}
		for _, path := range system.UnknownFiles {
			row.unknown = append(row.unknown, game{title: filepath.Base(path), source: folder.Origin, path: path, size: fileSize(path)})
		}
		for _, item := range system.Games {
			origin := folder.Origin
			if system.Partition != nil {
				origin += " / " + *system.Partition
			}
			game := game{title: filepath.Base(item.Path), source: origin, path: item.Path, isGame: true, size: fileSize(item.Path)}
			if snapshot.Files[item.Path].Category == library.PresumedGame {
				game.label = "Conteúdo não verificado"
			}
			for _, related := range item.Related {
				if related.Category == "saves" {
					game.saves++
				}
			}
			row.games = append(row.games, packageInfo(game))
		}
		for _, path := range system.UninspectedPackages {
			packages++
			item := game{title: filepath.Base(path), source: folder.Origin, path: path, label: "Pacote não verificado", size: fileSize(path)}
			row.files = append(row.files, packageInfo(item))
		}
		for _, item := range system.Files {
			paths[item.Path] = struct{}{}
			if item.Category == "saves" {
				row.saveFiles = append(row.saveFiles, game{isSave: true, title: filepath.Base(item.Path), source: folder.Origin, path: item.Path, size: fileSize(item.Path)})
				continue
			}
			if row.otherFolder() {
				if item.Category == library.UnverifiedPackage || item.Category == "unknown" {
					continue
				}
				row.files = append(row.files, packageInfo(game{title: filepath.Base(item.Path), source: folder.Origin, path: item.Path, size: fileSize(item.Path)}))
			}
		}
		saves += system.Counts["saves"]
	}
	if !row.otherFolder() && len(row.files) > 0 {
		row.files = append(append([]game(nil), row.games...), row.files...)
	}
	for _, ports := range snapshot.Ports {
		for _, file := range ports.Files {
			paths[file.Path] = struct{}{}
			item := game{title: filepath.Base(file.Path), source: folder.Origin, path: file.Path, size: fileSize(file.Path)}
			switch file.Category {
			case "unknown":
				row.unknown = append(row.unknown, item)
			case "saves":
				item.isSave = true
				row.saveFiles = append(row.saveFiles, item)
			default:
				row.files = append(row.files, item)
			}
		}
	}
	row.saveCount, row.fileCount = saves, len(paths)
	if row.system == "ports" {
		row.state = "Ports analisados"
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
