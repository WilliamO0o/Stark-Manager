//go:build sdl2 && cgo && (linux || windows)

package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type screen struct {
	r       *sdl.Renderer
	font    *sdl.Texture
	x       int32
	version string
}

type ink [3]uint8

var (
	background = ink{12, 18, 31}
	panel      = ink{20, 29, 46}
	rule       = ink{44, 60, 83}
	white      = ink{232, 240, 251}
	muted      = ink{157, 176, 200}
	accent     = ink{104, 232, 206}
	active     = ink{31, 65, 74}
	completed  = ink{76, 175, 80}
)

var markPixels = map[rune][]image.Point{
	'\u0301': {{X: 4, Y: 0}, {X: 3, Y: 1}},
	'\u0300': {{X: 2, Y: 0}, {X: 3, Y: 1}},
	'\u0302': {{X: 3, Y: 0}, {X: 2, Y: 1}, {X: 4, Y: 1}},
	'\u0303': {{X: 2, Y: 1}, {X: 3, Y: 0}, {X: 4, Y: 1}, {X: 5, Y: 0}},
	'\u0308': {{X: 2, Y: 1}, {X: 4, Y: 1}},
	'\u0327': {{X: 3, Y: 11}, {X: 3, Y: 12}, {X: 2, Y: 12}},
}

func newScreen(r *sdl.Renderer) (screen, error) {
	const cellW, cellH = 7, 13
	atlasRows := (asciiGlyphs + len(accentedGlyphs) + 16) / 16
	atlas := image.NewRGBA(image.Rect(0, 0, 16*cellW, atlasRows*cellH))
	drawer := font.Drawer{Dst: atlas, Src: image.NewUniform(color.White), Face: basicfont.Face7x13}
	for i := range asciiGlyphs {
		drawer.Dot = fixed.P(i%16*cellW, i/16*cellH+11)
		drawer.DrawString(string(rune(i + 32)))
	}
	for i, glyph := range accentedGlyphs {
		index := asciiGlyphs + i
		x, y := index%16*cellW, index/16*cellH
		drawer.Dot = fixed.P(x, y+11)
		drawer.DrawString(string(glyph.base))
		// Clear the dot of lowercase i before adding the acute accent.
		if glyph.base == 'i' {
			for row := 0; row < 5; row++ {
				for col := range cellW {
					atlas.Set(x+col, y+row, color.Transparent)
				}
			}
		}
		yOffset := 0
		if glyph.base >= 'a' && glyph.base <= 'z' && glyph.mark != '\u0327' {
			yOffset = 2
		}
		for _, pixel := range markPixels[glyph.mark] {
			atlas.Set(x+pixel.X, y+pixel.Y+yOffset, color.White)
		}
	}
	missing := asciiGlyphs + len(accentedGlyphs)
	x, y := missing%16*cellW, missing/16*cellH
	for col := 1; col <= 5; col++ {
		atlas.Set(x+col, y+4, color.White)
		atlas.Set(x+col, y+9, color.White)
	}
	for row := 5; row < 9; row++ {
		atlas.Set(x+1, y+row, color.White)
		atlas.Set(x+5, y+row, color.White)
	}
	texture, err := r.CreateTexture(uint32(sdl.PIXELFORMAT_RGBA32), sdl.TEXTUREACCESS_STATIC, int32(atlas.Rect.Dx()), int32(atlas.Rect.Dy()))
	if err != nil {
		return screen{}, err
	}
	if err = texture.Update(nil, unsafe.Pointer(&atlas.Pix[0]), atlas.Stride); err == nil {
		err = texture.SetBlendMode(sdl.BLENDMODE_BLEND)
	}
	if err != nil {
		texture.Destroy()
		return screen{}, err
	}
	return screen{r: r, font: texture}, nil
}

func (s screen) color(c ink) { s.r.SetDrawColor(c[0], c[1], c[2], 255) }
func (s screen) box(x, y, w, h int32, c ink) {
	s.color(c)
	s.r.FillRect(&sdl.Rect{X: x + s.x, Y: y, W: w, H: h})
}
func (s screen) border(x, y, w, h int32, c ink) {
	s.color(c)
	s.r.DrawRect(&sdl.Rect{X: x + s.x, Y: y, W: w, H: h})
}
func (s screen) text(x, y, scale int32, c ink, text string) {
	s.font.SetColorMod(c[0], c[1], c[2])
	for _, char := range displayRunes(text) {
		i := bitmapIndex(char)
		if char == '›' {
			s.color(c)
			s.r.DrawLine(x+s.x+2*scale, y+3*scale, x+s.x+4*scale, y+6*scale)
			s.r.DrawLine(x+s.x+4*scale, y+6*scale, x+s.x+2*scale, y+9*scale)
		} else if char != ' ' {
			src := sdl.Rect{X: i % 16 * 7, Y: i / 16 * 13, W: 7, H: 13}
			dst := sdl.Rect{X: x + s.x, Y: y, W: 7 * scale, H: 13 * scale}
			s.r.Copy(s.font, &src, &dst)
		}
		x += 7 * scale
	}
}

func (s screen) backdrop(elapsed time.Duration) {
	s.box(0, 0, 640, 480, background)
	for i := 0; i < 4; i++ {
		s.color(ink{19 + uint8(i)*2, 46 + uint8(i)*3, 57 + uint8(i)*4})
		points := make([]sdl.Point, 81)
		for j := range points {
			x := float64(j * 8)
			y := 334 + 14*float64(i) + 18*math.Sin(x/77+elapsed.Seconds()*0.85+float64(i)*0.64)
			points[j] = sdl.Point{X: int32(x) + s.x, Y: int32(y)}
		}
		s.r.DrawLines(points)
	}

	s.box(24, 27, 4, 30, accent)
	s.text(39, 25, 2, white, "STARK MANAGER")
}

func (s screen) drawNavigation(n navigation, now time.Time, elapsed time.Duration) {
	s.color(background)
	s.r.Clear()
	shift := int32(math.Round(640 * n.progress(now)))
	if shift < 640 {
		s.x = -shift
		s.r.SetClipRect(&sdl.Rect{X: s.x, W: 640, H: 480})
		s.drawHome(n.carouselPosition(now), n.options.Demo, elapsed)
	}
	if shift > 0 {
		s.x = 640 - shift
		s.r.SetClipRect(&sdl.Rect{X: s.x, W: 640, H: 480})
		switch {
		case n.picker != nil:
			s.drawPicker(*n.picker, elapsed)
		case n.page == 1:
			s.drawDiagnosis(*n.diagnosis, elapsed)
		default:
			s.draw(n.currentBrowser().state, elapsed)
			if n.menu != nil {
				s.drawLibraryMenu(*n.menu, n.browser)
			}
		}
	}
	s.r.SetClipRect(nil)
	if n.browser != nil && n.browser.state.inspecting && (!n.inLibrary || n.page != 0 || n.menu != nil || n.picker != nil ||
		n.browser.state.expanded && (n.browser.state.activePath == "" || n.browser.state.cancelling)) {
		s.x = 0
		d := n.browser.state
		s.box(0, 430, 640, 50, panel)
		s.text(24, 434, 1, accent, fit(d.status, 84))
		if d.activePath != "" && !d.cancelling {
			s.drawCatalogProgress(d, 449)
		}
		s.text(24, 464, 1, muted, "C/Start: cancelar análise")
	}
}

func (s screen) drawHome(position float64, demoOnly bool, elapsed time.Duration) {
	s.backdrop(elapsed)
	s.text(41, 53, 1, muted, "Início")
	center := int(math.Floor(position + 0.5))
	for index := center - 1; index <= center+1; index++ {
		item := (index%len(homeItems) + len(homeItems)) % len(homeItems)
		offset := float64(index) - position
		weight := 1 - min(1, math.Abs(offset))
		w, h := int32(296+32*weight), int32(116+38*weight)
		x := int32(320+330*offset) - w/2
		y := int32(229) - h/2
		fill, edge, label := panel, rule, muted
		if index == center {
			fill, edge, label = active, accent, white
		}
		s.rounded(x, y, w, h, edge)
		s.rounded(x+1, y+1, w-2, h-2, fill)
		title := homeItems[item]
		scale := int32(1)
		if index == center {
			scale = 2
		}
		titleX := x + (w-int32(len(displayRunes(title)))*7*scale)/2
		if offset < -0.65 {
			titleX = x + w - 116
		}
		if offset > 0.65 {
			titleX = x + 14
		}
		s.text(titleX, y+44, scale, label, title)
		if index == center {
			hint := [...]string{"Abrir inventário", "Ver relatórios", "Dados fictícios", "Em desenvolvimento"}[item]
			if demoOnly && item == 1 {
				hint = "Indisponível no modo demo"
			}
			s.text(x+(w-int32(len(displayRunes(hint)))*7)/2, y+83, 1, edge, hint)
		}
	}
	s.box(0, 402, 640, 78, panel)
	s.box(0, 402, 640, 1, rule)
	s.text(24, 418, 1, white, "Esquerda / direita: navegar")
	s.text(24, 444, 1, muted, "A / Enter: abrir    B / Esc: sair")
	if s.version != "" {
		label := "v" + s.version
		s.text(616-int32(len(label))*7, 458, 1, muted, label)
	}
}

func (s screen) draw(d demo, elapsed time.Duration) {
	d.normalizeDemoSelection()
	s.backdrop(elapsed)
	if d.real {
		s.text(40, 25, 2, white, "STARK MANAGER")
	}
	if d.expanded && d.selectedVisible() {
		row := d.items()[d.console]
		files := d.fileItems(row)
		if d.game < len(files) {
			s.drawGameDetails(d, row, files[d.game])
			return
		}
	}
	if d.real {
		s.text(41, 53, 1, accent, "Biblioteca")
		s.text(520, 36, 1, accent, "SOMENTE LEITURA")
	} else {
		s.text(41, 53, 1, muted, "Biblioteca de demonstracao")
		s.text(520, 36, 1, accent, "DADOS FICTICIOS")
	}

	systemsTitle := strings.ToUpper(systemViews[d.filter])
	filesTitle := "JOGOS"
	if d.selectedVisible() && d.items()[d.console].otherFolder() {
		filesTitle = "ARQUIVOS"
	} else if d.selectedVisible() && len(d.items()[d.console].files) > 0 {
		filesTitle = "JOGOS E PACOTES"
	}
	switch {
	case d.showUnknown && !d.mixUnknown:
		filesTitle = "ARQUIVOS DESCONHECIDOS"
	case d.showUnknown:
		filesTitle = "ARQUIVOS"
	case d.showSaves && d.gamesWithSaves:
		filesTitle = "JOGOS E SAVES"
	case d.showSaves:
		filesTitle = "SAVES"
	case d.gamesWithSaves:
		filesTitle = "JOGOS COM SAVES"
	}
	if d.categories() != 1<<d.filter {
		systemsTitle = "PASTAS"
	}
	s.column(24, 92, 163, systemsTitle, d.focus == 0)
	s.column(199, 92, 191, filesTitle, d.focus == 1)
	s.column(402, 92, 214, "RESUMO", false)

	rows := d.items()
	if d.selectedVisible() {
		selected := rows[d.console]
		var visible []int
		cursor := 0
		for i, row := range rows {
			if d.rowVisible(row) {
				if i == d.console {
					cursor = len(visible)
				}
				visible = append(visible, i)
			}
		}
		start := max(0, cursor-4)
		for j := start; j < min(start+5, len(visible)); j++ {
			i := visible[j]
			y := 132 + int32(j-start)*39
			title := fit(rows[i].name, 19)
			if d.real {
				s.systemRow(y, rows[i], i == d.console, d.focus == 0)
			} else {
				s.row(33, y, 145, title, i == d.console, d.focus == 0)
			}
		}
		files := d.fileItems(selected)
		start = max(0, d.game-4)
		for i := start; i < min(start+5, len(files)); i++ {
			file := files[i]
			y := 132 + int32(i-start)*39
			if i == d.game && d.focus == 1 {
				runes := displayRunes(file.title)
				distance := int32(len(runes)*7 - 23*7)
				if offset := d.nameScroll.offset(distance, time.Since(d.nameScroll.started)); offset > 0 {
					s.drawScrollingName(y, file, offset)
					continue
				}
			}
			s.rowLabel(208, y, 173, fit(file.title, 23), file.label, i == d.game, d.focus == 1)
		}
		if d.real && len(files) == 0 {
			hint := "Sem jogos listados"
			if d.showUnknown {
				hint = "Sem desconhecidos listados"
			} else if selected.otherFolder() {
				hint = "Sem arquivos listados"
			}
			s.text(210, 140, 1, muted, hint)
		}
		if d.real {
			s.inventoryDetails(d, selected)
		} else if len(selected.games) > 0 {
			g := selected.games[d.game]
			s.box(414, 132, 190, 131, ink{23, 46, 61})
			s.border(423, 141, 172, 113, rule)
			s.text(487, 165, 3, accent, g.code)
			s.text(449, 218, 1, muted, "CAPA ILUSTRATIVA")
			s.text(414, 279, 2, white, g.title)
			s.text(414, 314, 1, muted, "ORIGEM")
			s.text(414, 333, 1, white, g.source)
		}
	} else if d.real {
		s.text(34, 140, 1, muted, "Nenhuma pasta")
	}

	if d.real {
		controls := "F/LB: filtro | U/L3: desconhecidos"
		if d.canChangeRoot && (!d.busy || d.activePath != "") {
			action := "P/Y: escolher pasta"
			if d.libraryRoot != "" {
				action = "P/Y: trocar ou remover pasta"
			}
			controls = action + " | " + controls
		}
		if !d.busy && d.selectedVisible() && !d.rows[d.console].offline && d.rows[d.console].system != "" {
			controls += " | I/RB: pasta"
		}
		if d.busy && d.note == "Já existe uma análise em andamento." {
			controls = d.note
		}
		s.text(24, 364, 1, muted, controls)
		s.text(24, 383, 1, muted, fit(d.actionHint(), 84))
	} else {
		s.text(24, 373, 1, muted, "Setas / direcional: navegar")
		s.text(325, 373, 1, muted, d.actionHint())
	}
	s.box(0, 402, 640, 78, panel)
	s.box(0, 402, 640, 1, rule)
	if d.real {
		c := white
		if d.busy {
			c = accent
		}
		status := d.status
		duration, success := strings.CutPrefix(status, "Catalogação concluída · ")
		withGames, withoutGames, other, total := d.folderCounts()
		s.text(24, 461, 1, muted, fmt.Sprintf("%d com jogos | %d sem jogos | %d outras | %d total", withGames, withoutGames, other, total))
		if d.activePath != "" && !d.cancelling && d.catalogTotal > 1 && !d.inspecting {
			s.drawQueueProgress(d, 413)
		} else if success {
			s.drawCatalogSuccess(duration)
			s.text(24, 429, 1, muted, fit(d.note, 84))
		} else {
			s.text(24, 413, 1, c, fit(status, 84))
			if d.activePath != "" && !d.cancelling {
				s.drawCatalogProgress(d, 429)
			} else {
				s.text(24, 429, 1, muted, fit(d.note, 84))
			}
		}
		if d.libraryLocation != "" {
			location := displayRunes("Local da biblioteca: " + d.libraryLocation)
			if len(location) > 84 {
				location = append(append(location[:59:59], []rune("…")...), location[len(location)-22:]...)
			}
			s.text(24, 445, 1, white, string(location))
		}
		s.text(518, 461, 1, accent, "M/Select: menu")
		return
	}
	stage, progress := simulation(elapsed)
	s.text(24, 418, 1, accent, "ANALISE SIMULADA")
	s.text(177, 418, 1, white, stage)
	s.text(577, 418, 1, white, fmt.Sprintf("%3d%%", progress))
	s.box(24, 448, 592, 8, rule)
	if progress > 0 {
		s.box(24, 448, int32(592*progress/100), 8, accent)
	}
}

func (s screen) drawGameDetails(d demo, row console, item game) {
	section := "Detalhes do jogo"
	if d.showUnknown || item.label == "Pacote não verificado" || row.otherFolder() {
		section = "Detalhes do arquivo"
	}
	if !d.real {
		section += " | Demonstração"
	}
	s.text(41, 53, 1, accent, section)
	s.rounded(24, 89, 592, 283, panel)
	for i, line := range textLines(item.title, 38) {
		s.text(42, 108+int32(i)*26, 2, white, line)
		if i == 1 {
			break
		}
	}
	s.text(42, 174, 1, muted, fit("Sistema: "+row.name, 79))
	s.text(42, 196, 1, white, fit("Origem: "+item.source, 79))
	if item.path != "" {
		s.text(42, 228, 1, accent, "Caminho")
		for i, line := range textLines(item.path, 78) {
			s.text(42, 247+int32(i)*15, 1, white, line)
			if i == 3 {
				break
			}
		}
	}
	if d.real && item.isGame {
		s.text(42, 320, 1, muted, fmt.Sprintf("%d saves", item.saves))
	} else if !d.real {
		s.text(42, 320, 1, accent, "DADOS FICTÍCIOS")
	}
	if item.content != "" {
		s.text(42, 341, 1, accent, fit(fileFormat(item), 79))
	} else if item.label != "" {
		s.text(42, 341, 1, accent, item.label)
	}
	if item.packagePending {
		s.text(42, 355, 1, muted, "Use Analisar pacotes compactados")
	}
	hint := "B/Esc ou Esquerda: voltar à lista"
	if d.real {
		hint += " | M/Select: menu"
	}
	s.text(24, 420, 1, white, hint)
	if d.activePath != "" && !d.cancelling {
		if d.catalogTotal > 1 && !d.inspecting {
			s.drawQueueProgress(d, 437)
		} else {
			s.text(24, 437, 1, accent, fit(d.status, 84))
			s.drawCatalogProgress(d, 451)
		}
		s.text(24, 465, 1, muted, "C/Start: cancelar análise")
	}
}

var catalogDurationFormat = strings.NewReplacer(".", ",", "ms", " ms", "s", " s", "m", " min ", "h", " h ")

func (s screen) drawCatalogSuccess(duration string) {
	const label = "Catalogação concluída"
	s.text(24, 413, 1, completed, label)
	const y = 419
	x := 24 + int32(len([]rune(label)))*7 + 10
	s.color(completed)
	for dy := int32(-5); dy <= 5; dy++ {
		dx := int32(math.Sqrt(float64(25 - dy*dy)))
		s.r.DrawLine(s.x+x-dx, y+dy, s.x+x+dx, y+dy)
	}
	s.color(panel)
	for dy := int32(-4); dy <= 4; dy++ {
		dx := int32(math.Sqrt(float64(16 - dy*dy)))
		s.r.DrawLine(s.x+x-dx, y+dy, s.x+x+dx, y+dy)
	}
	s.color(completed)
	s.r.DrawLine(s.x+x-2, y, s.x+x-1, y+2)
	s.r.DrawLine(s.x+x-1, y+2, s.x+x+3, y-2)
	s.text(x+12, 413, 1, completed, "| "+catalogDurationFormat.Replace(duration))
}

func (s screen) drawQueueProgress(d demo, y int32) {
	done, total := d.catalogIndex-1, d.catalogTotal
	percent := fmt.Sprintf("%d%%", (100*done+total/2)/total)
	status := strings.Replace(d.status, "Analisando ", "Analisando pasta ", 1)
	s.text(24, y, 1, accent, fit(status, 78))
	s.font.SetColorMod(255, 255, 255)
	x := 616 - int32(len(percent))*9
	for _, char := range percent {
		i := bitmapIndex(char)
		src := sdl.Rect{X: i % 16 * 7, Y: i / 16 * 13, W: 7, H: 13}
		dst := sdl.Rect{X: s.x + x, Y: y - 1, W: 8, H: 15}
		s.r.Copy(s.font, &src, &dst)
		dst.X++
		s.r.Copy(s.font, &src, &dst)
		x += 9
	}
	const barWidth = 592
	s.rounded(24, y+17, barWidth, 7, rule)
	if width := int32(barWidth * done / total); width > 4 {
		s.rounded(24, y+17, width, 7, accent)
	} else if width > 0 {
		s.box(24, y+19, width, 3, accent)
	}
}

func (s screen) drawCatalogProgress(d demo, y int32) {
	done, total := d.verified, d.fileTotal
	if total < 0 {
		label := "Listando arquivos…"
		if d.inspecting {
			label = "Localizando pacotes…"
		}
		if done > 0 {
			label = fmt.Sprintf("%d arquivos verificados · total indisponível", done)
		}
		s.text(24, y, 1, muted, label)
		return
	} else {
		kind := "arquivos"
		if d.inspecting {
			kind = "pacotes"
		}
		s.text(24, y, 1, muted, fmt.Sprintf("%d de %d %s verificados", done, total, kind))
	}
	s.rounded(340, y+2, 276, 7, rule)
	if total > 0 {
		width := int32(276 * min(done, total) / total)
		if width > 4 {
			s.rounded(340, y+2, width, 7, accent)
		} else if width > 0 {
			s.box(340, y+4, width, 3, accent)
		}
	}
}

func (s screen) drawLibraryMenu(menu libraryMenu, b *browser) {
	s.rounded(12, 74, 360, 326, rule)
	s.rounded(13, 75, 357, 324, panel)
	title, y := "Opções da Biblioteca", int32(139)
	switch menu.stage {
	case menuScope, menuConfirm:
		title = "Analisar pacotes compactados"
		if menu.stage == menuConfirm {
			count := "Total de pacotes a verificar: desconhecido"
			if n, known := b.packageEstimate(menu.path); known {
				count = fmt.Sprintf("Pacotes a verificar: %d", n)
			}
			s.text(25, 139, 1, white, count)
			s.text(25, 160, 1, muted, "A análise pode demorar.")
			y = 185
		}
	default:
		if menu.folder {
			title = "Opções da pasta"
		}
	}
	s.text(25, 103, 1, white, title)
	for i, item := range menu.entries(b.state) {
		s.row(24, y+int32(i)*28, 334, item, menu.selected == i, true)
	}
	s.text(25, 371, 1, muted, "A/Enter: confirmar | B/Esc: voltar")
}

func (s screen) drawPicker(p folderPicker, elapsed time.Duration) {
	s.backdrop(elapsed)
	s.text(41, 53, 1, muted, "Pasta principal da biblioteca")
	var title string
	switch p.page {
	case pickerMenu:
		s.text(24, 87, 2, white, "Escolha a pasta das ROMs")
		s.text(24, 117, 1, muted, "Selecione a pasta que contém os sistemas, como snes e gba.")
	case pickerPrimarySettings:
		title = "Gerenciar pasta principal"
	case pickerPreviousRoots:
		title = "Há pastas salvas. Escolha uma para usar como principal."
	case pickerDevices:
		title = "Discos e partições"
	case pickerDirectory:
		where := displayRunes(p.path)
		if len(where) > 84 {
			where = append([]rune("..."), where[len(where)-81:]...)
		}
		title = string(where)
	}
	s.text(24, 91, 1, white, title)
	dirs := p.visibleDirs()
	count := p.count()
	start, end := listWindow(p.selected, count, 7)
	for i := start; i < end; i++ {
		y := 117 + int32(i-start)*38
		switch p.page {
		case pickerMenu:
			s.row(24, y+24, 592, pickerPlaces[i], i == p.selected, true)
		case pickerPrimarySettings:
			s.row(24, y, 592, primaryActions[i], i == p.selected, true)
		case pickerPreviousRoots:
			s.row(24, y, 592, fit(p.previousRoots[i], 81), i == p.selected, true)
		case pickerDevices:
			volume := p.listing.volumes[i]
			kind := volume.name
			if volume.unavailable {
				kind = "Partição desmontada | " + volume.name
			} else if strings.HasPrefix(volume.detail, "Bind vinculado:") {
				kind = "Caminho vinculado | " + volume.name
			}
			s.card(y, 36, kind, volume.path, volume.detail, i == p.selected)
		case pickerDirectory:
			s.row(24, y, 592, fit(dirs[i], 81), i == p.selected, true)
		}
	}
	if end > start && p.page != pickerMenu {
		s.text(24, 385, 1, muted, listPosition(start, end, count))
	}
	switch {
	case p.loading != nil:
		s.text(24, 117, 1, accent, "Lendo locais")
	case p.listing.err != nil:
		s.text(24, 384, 1, white, fit(p.listing.err.Error(), 84))
	case count == 0:
		hint := "Sem subpastas"
		if p.page == pickerDevices {
			hint = "Nenhum volume de dados acessível"
		}
		s.text(24, 117, 1, muted, hint)
	}
	s.box(0, 402, 640, 78, panel)
	controls := "Cima/baixo: selecionar | A/Enter: abrir | Esquerda: voltar"
	if p.page == pickerDevices && p.selected < len(p.listing.volumes) && p.listing.volumes[p.selected].unavailable {
		controls = "Cima/baixo: selecionar | Partição indisponível | Esquerda: voltar"
	}
	if p.page == pickerPrimarySettings || p.page == pickerPreviousRoots {
		controls = "Cima/baixo: selecionar | A/Enter: confirmar"
	}
	s.text(24, 418, 1, muted, controls)
	hint := "B/Esc: cancelar"
	if p.page == pickerPreviousRoots {
		hint = "B/Esc ou Esquerda: voltar à lista de locais"
	}
	if p.canSelect() {
		hint = "R/X: usar esta pasta (ex.: EASYROMS) | B/Esc: cancelar"
	}
	s.text(24, 437, 1, white, hint)
	if p.page == pickerDirectory {
		hidden := "Mostrar ocultos"
		if p.showHidden {
			hidden = "Ocultar pastas ocultas"
		}
		s.text(24, 456, 1, accent, "H/Y: "+hidden)
	}
}

func (s screen) drawDiagnosis(d diagnosis, elapsed time.Duration) {
	s.backdrop(elapsed)
	section := "Diagnóstico"
	if d.title != "" {
		section += " / " + d.title
	}
	s.text(41, 53, 1, muted, fit(section, 80))
	for i, tab := range diagnosticTabs {
		s.row(24+int32(i)*194, 89, 184, tab, i == d.tab, true)
	}
	start, end, total := d.window()
	switch {
	case d.loading != nil:
		s.text(34, 139, 1, accent, "Coletando dados")
	case d.cards != nil:
		for i := start; i < end; i++ {
			card := d.cards[i]
			y := 126 + int32(i-start)*67
			kind := card.Kind
			if len(card.Children) > 0 {
				kind += "  >"
			}
			s.card(y, 64, kind, card.Title, card.Detail, i == d.cursor)
			if card.Usage != nil {
				u := card.Usage
				s.text(34, y+35, 1, muted, "Usado: "+displaySize(u.Used)+" | Livre: "+displaySize(u.Free))
				s.meter(y, u.ratio())
			} else if card.Percent != nil {
				s.meter(y, float64(*card.Percent)/100)
			}
		}
		if total == 0 {
			s.text(34, 139, 1, muted, "Nenhum dado disponível")
		}
	default:
		s.box(24, 129, 592, 260, panel)
		for i := start; i < end; i++ {
			s.text(34, 139+int32(i-start)*15, 1, white, fit(d.lines[i], 81))
		}
	}
	s.box(0, 402, 640, 78, panel)
	hint := "Esquerda/direita: relatório | Cima/baixo: rolar | B/Esc: Início"
	if len(d.parents) > 0 {
		hint = "Cima/baixo: navegar | B/Esc: voltar"
	}
	if d.tab == 1 && d.cursor < len(d.cards) && len(d.cards[d.cursor].Children) > 0 {
		hint = "A/Enter: abrir | " + hint
	}
	s.text(24, 418, 1, muted, fit(hint, 84))
	if total > 0 {
		s.text(24, 445, 1, accent, listPosition(start, end, total))
	}
}

func (s screen) drawScrollingName(y int32, file game, offset int32) {
	s.rowLabel(208, y, 173, "", file.label, true, true)
	if file.label == "" {
		y += 9
	} else {
		y += 2
	}
	clip := sdl.Rect{X: s.x + 217, Y: y, W: 23 * 7, H: 13}
	previous := s.r.GetClipRect()
	if !previous.Empty() {
		var visible bool
		clip, visible = previous.Intersect(&clip)
		if !visible {
			return
		}
	}
	s.r.SetClipRect(&clip)
	s.text(217-offset, y, 1, white, file.title)
	if previous.Empty() {
		s.r.SetClipRect(nil)
	} else {
		s.r.SetClipRect(&previous)
	}
}

func fileFormat(g game) string {
	format := strings.ToUpper(strings.TrimPrefix(filepath.Ext(g.path), "."))
	if format == "" {
		format = "sem extensão"
	}
	if g.content != "" {
		return format + " · Conteúdo: " + g.content
	}
	return "Formato: " + format
}

func (s screen) inventoryDetails(d demo, row console) {
	origin := row.origin
	files := d.fileItems(row)
	if d.game < len(files) {
		g := files[d.game]
		if g.source != "" {
			origin = g.source
		}
		if d.focus == 1 {
			s.text(414, 122, 1, white, fit(fileFormat(g), 27))
			size := g.size
			if size == "" {
				size = "indisponível"
			}
			s.text(414, 136, 1, white, fit("Tamanho: "+size, 27))
			if g.packagePending {
				s.text(414, 177, 1, muted, "M/Select: analisar pacotes")
			}
			if g.label != "" {
				s.text(414, 149, 1, accent, fit(g.label, 27))
			}
		}
	}
	state := row.state
	if row.unidentified && !row.pending {
		state = "Sistema não identificado"
	}
	if d.activePath == row.path && d.activePath != "" {
		state = "Em análise"
	}
	s.text(414, 164, 1, accent, fit(state, 27))
	s.text(414, 190, 1, muted, "ORIGEM")
	s.text(414, 211, 1, white, fit(origin, 27))
	// The last part of the path helps distinguish backups with the same name.
	path := displayRunes(row.path)
	if len(path) > 27 {
		path = append([]rune("..."), path[len(path)-24:]...)
	}
	s.text(414, 233, 1, muted, string(path))
	s.inventoryTotal(252, row.hasInventory, row.saveCount, "Saves", row.saveSize)
	s.inventoryTotal(278, row.hasInventory, len(row.games), "Jogos", row.gameSize)
	s.inventoryTotal(304, row.hasInventory, row.fileCount, "Total", row.total)
	if row.cachedAt != "" {
		s.text(414, 337, 1, muted, "Cache: "+row.cachedAt)
	}
}

func (s screen) inventoryTotal(y int32, known bool, count int, category, size string) {
	quantity := "-"
	if known {
		quantity = fmt.Sprint(count)
	}
	s.text(448-int32(len(quantity))*7, y, 1, white, quantity)
	s.text(478-int32(len(category))*7/2, y, 1, muted, category)
	value, unit, _ := strings.Cut(size, " ")
	if size == "não calculado" {
		s.text(515, y, 1, muted, size)
		return
	}
	value = strings.ReplaceAll(value, ".", ",")
	s.text(566-int32(len(value))*7, y, 1, white, value)
	s.text(573, y, 1, white, unit)
}

func (s screen) meter(y int32, fraction float64) {
	s.rounded(34, y+52, 570, 7, rule)
	if bar := int32(570 * fraction); bar > 4 {
		s.rounded(34, y+52, bar, 7, accent)
	}
}

func (s screen) rounded(x, y, w, h int32, fill ink) {
	s.box(x+2, y, w-4, h, fill)
	s.box(x+1, y+1, w-2, h-2, fill)
	s.box(x, y+2, w, h-4, fill)
}

func (s screen) card(y, height int32, kind, title, detail string, selected bool) {
	fill, label := panel, accent
	if selected {
		fill, label = active, white
	}
	s.rounded(24, y, 592, height, fill)
	s.text(34, y, 1, label, fit(kind, 82))
	s.text(34, y+11, 1, white, fit(title, 82))
	s.text(34, y+22, 1, muted, fit(detail, 82))
}

func (s screen) systemRow(y int32, row console, selected, focused bool) {
	if selected {
		s.box(33, y, 145, 38, active)
		if focused {
			s.box(33, y, 3, 38, accent)
		}
	}
	total := row.total
	if total == "" {
		total = "não calculado"
	}
	s.text(42, y, 1, white, fit(row.name, 19))
	label := row.origin
	if row.unidentified {
		label = "Não identificado"
	}
	s.text(42, y+12, 1, muted, fit(label, 19))
	if row.empty {
		total += " | Vazia"
	}
	s.text(42, y+24, 1, muted, fit(total, 19))
}

func (s screen) column(x, y, w int32, title string, focused bool) {
	edge := rule
	if focused {
		edge = accent
	}
	s.rounded(x, y, w, 268, edge)
	s.rounded(x+1, y+1, w-2, 266, panel)
	s.text(x+11, y+12, 1, muted, title)
	s.box(x+10, y+32, w-20, 1, rule)
}

func (s screen) row(x, y, w int32, title string, selected, focused bool) {
	s.rowLabel(x, y, w, title, "", selected, focused)
}

func (s screen) rowLabel(x, y, w int32, title, subtitle string, selected, focused bool) {
	c := muted
	if selected {
		s.box(x, y, w, 31, active)
		c = white
		if focused {
			s.box(x, y, 3, 31, accent)
		}
	}
	if subtitle == "" {
		s.text(x+9, y+9, 1, c, title)
		return
	}
	s.text(x+9, y+2, 1, c, title)
	s.text(x+9, y+16, 1, muted, subtitle)
}
