package debugger

// This file is the PPU tray (docs/design/ui.md, 4.8), drawn with the widget
// kit: where the PPU is in its Frame, its registers with Ctrl, Mask, V and T
// decoded, and the explain line.
//
// Like the CPU tray, update lays the tray out into a ppuLayout and records a
// widget.Region for everything the mouse can point at; draw only paints the
// layout.

import (
	"fmt"
	"image"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// ppuField is a field of the Timing or Registers panel.
type ppuField int

const (
	fieldScanline ppuField = iota
	fieldDot
	fieldFrame
	fieldCtrl
	fieldMask
	fieldV
	fieldT
	fieldFineX
	fieldW
	ppuFieldCount
)

// ppuFieldInfo is each field's name as the panel labels it, the CPU address
// of a hardware register (empty for the PPU's internal state), its explain
// line, and whether it flashes when a step changes it. Timing changes on
// every step, so flashing it would say nothing, as for the CPU's PC.
var ppuFieldInfo = [ppuFieldCount]struct {
	name, address string
	explain       widget.Explanation
	flashes       bool
}{
	fieldScanline: {"Scanline", "", explainScanline, false},
	fieldDot:      {"Dot", "", explainDot, false},
	fieldFrame:    {"Frame", "", explainFrame, false},
	fieldCtrl:     {"PPUCTRL", "$2000", explainCtrl, true},
	fieldMask:     {"PPUMASK", "$2001", explainMask, true},
	fieldV:        {"V", "", explainV, true},
	fieldT:        {"T", "", explainT, true},
	fieldFineX:    {"X", "", explainFineX, true},
	fieldW:        {"W", "", explainW, true},
}

// ppuTray is the PPU tray's state from tick to tick.
type ppuTray struct {
	explain  widget.ExplainLine
	layout   ppuLayout
	regions  widget.Regions // what the mouse can point at in layout
	flash    fieldFlash     // the Timing and Registers panels' fields, in ppuField order
	selected int            // the sprite whose details show
	sheet    view           // every sprite at 1x, one to a sheet cell
}

// The PPU tray's sizes, in window pixels.
const (
	counterWidth  = 15 * widget.Unit // a Timing counter's field, right-aligned
	addressColumn = 11 * widget.Unit // a register's address, after its name
	detailIndent  = 2 * widget.Unit  // a register's decoding, under its name
	captionLine   = 2 * widget.Unit  // a Caption line's height, as widget.Caption.LineHeight has it

	// The Palette panel: a row of swatches for the background's palettes
	// and one for the sprites', each palette's four in a group.
	swatchColumn = 5 * widget.Unit // the swatches, after the row's name
	swatchStep   = 18              // from one swatch to the next
	swatchGroup  = 6               // the extra gap between palettes
	swatchInset  = 2               // above and below a swatch, and right of it

	spriteCellInset  = 2 // around a sprite's preview in its cell
	spriteDetailRows = 3 // the selected sprite's fields, from SpriteLines

	// The last two panels' heights, with the gap above each. The sprites' is
	// for 8x16 ones, so the panel doesn't come and go as a game switches size.
	palettePanelHeight = widget.PanelGap/2 + lineHeight + 2*lineHeight + rowGap
	spritesPanelHeight = widget.PanelGap/2 + lineHeight +
		spriteRows*(2*tileSize*SpritesScale+2*spriteCellInset) +
		captionLine + rowGap + spriteDetailRows*lineHeight
	noteHeight = widget.PanelGap/2 + captionLine // the note in place of a panel left out
)

// ppuLayout is where everything in the PPU tray goes this tick.
type ppuLayout struct {
	tray        image.Rectangle
	left, right int // the content's left and right edges
	noROM       bool
	timingY     int
	registersY  int
	fields      [ppuFieldCount]fieldLayout
	// details are each field's decoding, in caption lines: under PPUCTRL
	// and PPUMASK, beside V and T.
	details [ppuFieldCount][]detailLine
	// areas are what the mouse points at for each field: its name, its
	// value and its decoding.
	areas [ppuFieldCount]image.Rectangle

	// A tray too short for the last panels leaves them out, and note says so.
	showPalette, showSprites bool
	note                     detailLine

	paletteY int
	swatches [paletteEntries]Swatch
	swatchAt [paletteEntries]image.Rectangle

	spritesY       int
	spriteHeight   int // in NES pixels, from Ctrl
	selected       int
	spriteAt       [spriteCount]image.Rectangle // each sprite's cell, its preview inset in it
	spriteText     [spriteCount]widget.Explanation
	spritesCaption detailLine
	spriteDetails  []detailLine // the selected sprite's fields
}

// detailLine is one caption line of a field's decoding.
type detailLine struct {
	at   image.Point
	text string
}

// update runs a tick of the PPU tray: the mouse against the regions laid
// out last tick, the flash, then this tick's layout from console's state.
// extra is the bottom tray's video memory, which explains in this tray's
// line.
func (t *ppuTray) update(console *nes.Console, run *RunControl, tray image.Rectangle, in widget.Input, extra widget.Regions) {
	t.explain.Hint = explainHint
	t.explain.Handle(slices.Concat(t.regions, extra), in)
	t.flash.update(int(ppuFieldCount), run, func(before StepStart) []bool {
		changed := make([]bool, ppuFieldCount)
		if console == nil {
			return changed
		}
		was, now := registerValues(before.PPU), registerValues(registersOf(&console.PPU))
		for f, info := range ppuFieldInfo {
			changed[f] = info.flashes && now[f] != was[f]
		}
		return changed
	})
	t.layout = layoutPPUTray(console, tray, t.selected)
	if console != nil {
		t.drawSheet(&console.PPU)
	}
	t.regions = t.layout.regions(func(sprite int) { t.selected = sprite })
}

// registerValues is each field's value in r. The Timing fields never flash,
// so they have none and are left 0.
func registerValues(r PPURegisters) [ppuFieldCount]uint64 {
	var v [ppuFieldCount]uint64
	v[fieldCtrl], v[fieldMask] = uint64(r.Ctrl), uint64(r.Mask)
	v[fieldV], v[fieldT] = uint64(r.V), uint64(r.T)
	v[fieldFineX], v[fieldW] = uint64(r.X), uint64(latch(r.W))
	return v
}

// The Sprites (OAM) panel's previews: spritesPerRow to a row. The sheet they
// are drawn into has cells tall enough for an 8x16 sprite, so a change to
// Ctrl bit 5 never changes the sheet's size.
const (
	spritesPerRow   = 16
	spriteRows      = spriteCount / spritesPerRow
	sheetCellHeight = 2 * tileSize
)

// sheetCell is where sprite sits in the sheet.
func sheetCell(sprite int) image.Rectangle {
	at := image.Pt(sprite%spritesPerRow*SpriteWidth, sprite/spritesPerRow*sheetCellHeight)
	return image.Rectangle{at, at.Add(image.Pt(SpriteWidth, sheetCellHeight))}
}

// swatchColumns is how many swatches the Palette panel has to a row: the
// background's palettes on one row, the sprites' on the next, as they sit
// in palette RAM.
const swatchColumns = paletteEntries / 2

// drawSheet draws every sprite into the sheet, at 1x, one to a sheet cell.
func (t *ppuTray) drawSheet(p *ppu.PPU) {
	pixels := t.sheet.canvas(spritesPerRow*SpriteWidth, spriteRows*sheetCellHeight)
	clear(pixels.Pix) // an 8x8 sprite leaves the bottom of its cell as it was
	for sprite := range spriteCount {
		DrawSprite(pixels, p, sprite, sheetCell(sprite).Min)
	}
}

// layoutPPUTray lays the tray out in tray from console's state, which may be
// nil (no ROM loaded), with selected's details under the sprites.
func layoutPPUTray(console *nes.Console, tray image.Rectangle, selected int) ppuLayout {
	l := ppuLayout{
		tray:     tray,
		left:     tray.Min.X + widget.SpineWidth + trayInset,
		right:    tray.Max.X - trayRightInset,
		selected: selected,
	}
	y := tray.Min.Y + headerHeight
	if console == nil {
		l.noROM = true
		return l
	}
	p := &console.PPU

	// Timing: one counter to a row, right-aligned.
	l.timingY = y
	y += lineHeight
	counter := func(f ppuField, text string) {
		l.fields[f] = fieldLayout{
			label: image.Pt(l.left, y),
			field: image.Rect(l.right-counterWidth, y, l.right, y+lineHeight),
			text:  text,
			align: widget.AlignRight,
		}
		l.areas[f] = image.Rect(l.left, y, l.right, y+lineHeight)
		y += lineHeight + rowGap
	}
	counter(fieldScanline, strconv.Itoa(p.Scanline))
	counter(fieldDot, strconv.Itoa(p.Dot))
	counter(fieldFrame, groupDigits(p.Frame))
	y -= rowGap

	// Registers: PPUCTRL and PPUMASK with their address, value and two
	// lines of decoding; V and T with their fields beside them; X and W.
	y += widget.PanelGap / 2
	l.registersY = y
	y += lineHeight
	register := func(f ppuField, value byte, detail [2]string) {
		text := fmt.Sprintf("$%02X", value)
		w := widget.FieldWidth(text)
		l.fields[f] = fieldLayout{
			label: image.Pt(l.left, y),
			field: image.Rect(l.right-w, y, l.right, y+lineHeight),
			text:  text,
		}
		top := y
		y += lineHeight
		for _, d := range detail {
			l.details[f] = append(l.details[f], detailLine{image.Pt(l.left+detailIndent, y), d})
			y += captionLine
		}
		l.areas[f] = image.Rect(l.left, top, l.right, y)
		y += rowGap
	}
	register(fieldCtrl, p.Ctrl, ctrlDetail(p.Ctrl))
	register(fieldMask, p.Mask, maskDetail(p.Mask))

	vram := func(f ppuField, addr uint16) {
		text := fmt.Sprintf("$%04X", addr)
		field := image.Rect(l.left+labelColumn, y, l.left+labelColumn+widget.FieldWidth(text), y+lineHeight)
		l.fields[f] = fieldLayout{label: image.Pt(l.left, y), field: field, text: text}
		// The caption's shorter line sits in the middle of the field's.
		at := image.Pt(field.Max.X+widget.Unit, y+(lineHeight-captionLine)/2)
		l.details[f] = []detailLine{{at, vramDetail(addr)}}
		l.areas[f] = image.Rect(l.left, y, l.right, y+lineHeight)
		y += lineHeight + rowGap
	}
	vram(fieldV, p.V)
	vram(fieldT, p.T)

	// X and W share a row, as the CPU tray's A, X and Y do.
	x := l.left
	small := func(f ppuField, text string) {
		field := image.Rect(x+labelColumn, y, x+labelColumn+widget.FieldWidth(text), y+lineHeight)
		l.fields[f] = fieldLayout{label: image.Pt(x, y), field: field, text: text}
		l.areas[f] = image.Rectangle{image.Pt(x, y), field.Max}
		x = field.Max.X + fieldGap
	}
	small(fieldFineX, strconv.Itoa(int(p.X)))
	small(fieldW, strconv.Itoa(latch(p.W)))
	y += lineHeight

	// What is left above the explain line decides which panels follow.
	room := tray.Max.Y - widget.ExplainHeight - y
	l.showSprites = room >= palettePanelHeight+spritesPanelHeight
	l.showPalette = l.showSprites || room >= palettePanelHeight+noteHeight
	noteAt := func(text string) { l.note = detailLine{image.Pt(l.left, y+widget.PanelGap/2), text} }
	if !l.showPalette {
		noteAt("Make the window taller for the palette and sprites.")
		return l
	}

	// Palette: the background's palettes on one row, the sprites' on the
	// next, as they sit in palette RAM.
	y += widget.PanelGap / 2
	l.paletteY = y
	y += lineHeight
	l.swatches = Swatches(p)
	for i := range l.swatchAt {
		row, col := i/swatchColumns, i%swatchColumns
		sx := l.left + swatchColumn + col*swatchStep + col/colorsPerPalette*swatchGroup
		sy := y + row*(lineHeight+rowGap)
		l.swatchAt[i] = image.Rect(sx, sy+swatchInset, sx+swatchStep-swatchInset, sy+lineHeight-swatchInset)
	}
	y += 2*lineHeight + rowGap
	if !l.showSprites {
		noteAt("Make the window taller for the sprites.")
		return l
	}

	// Sprites (OAM): every sprite as the PPU draws it, in a cell a little
	// bigger, so the selected one's outline fits around it; then how they
	// are drawn, and the selected sprite's fields.
	y += widget.PanelGap / 2
	l.spritesY = y
	y += lineHeight
	l.spriteHeight = SpriteHeight(p)
	cellW, cellH := SpriteWidth*SpritesScale+2*spriteCellInset, l.spriteHeight*SpritesScale+2*spriteCellInset
	for sprite := range l.spriteAt {
		sx := l.left + sprite%spritesPerRow*cellW
		sy := y + sprite/spritesPerRow*cellH
		l.spriteAt[sprite] = image.Rect(sx, sy, sx+cellW, sy+cellH)
		l.spriteText[sprite] = spriteExplanation(p, sprite)
	}
	y += spriteRows * cellH
	lines := SpriteLines(p, selected)
	l.spritesCaption = detailLine{image.Pt(l.left, y), lines[0]}
	y += captionLine + rowGap
	for _, line := range lines[1:] {
		l.spriteDetails = append(l.spriteDetails, detailLine{image.Pt(l.left, y), line})
		y += lineHeight
	}
	return l
}

// ppuHead is the PPU tray's title, on channel 2.
var ppuHead = trayHead{name: "PPU", part: "2C02", channel: "ch2", colour: widget.Ch2}

// explainPPU is the explain line for the tray's title.
var explainPPU = widget.Explanation{
	First:  "PPU: the 2C02, which draws the picture, on channel 2.",
	Second: "Cyan marks anything that comes from the PPU.",
}

// regions is what the mouse can point at in the layout. Clicking a sprite
// calls selectSprite with it.
func (l *ppuLayout) regions(selectSprite func(int)) widget.Regions {
	var rs widget.Regions
	rs.Add(image.Rect(l.left, l.tray.Min.Y, l.right, l.tray.Min.Y+headerHeight), explainPPU, nil)
	if l.noROM {
		return rs
	}
	for f, info := range ppuFieldInfo {
		rs.Add(l.areas[f], info.explain, nil)
	}
	if l.showPalette {
		for i, r := range l.swatchAt {
			rs.Add(r, swatchExplanation(i, l.swatches[i]), nil)
		}
	}
	if !l.showSprites {
		return rs
	}
	for sprite, r := range l.spriteAt {
		e := l.spriteText[sprite]
		e.Second = "Click to show its details below."
		if sprite == l.selected {
			e.Second = "Its details are below."
		}
		rs.Add(r, e, func() { selectSprite(sprite) })
	}
	return rs
}

// draw paints the layout and the explain line onto screen.
func (t *ppuTray) draw(screen *ebiten.Image) {
	l := &t.layout
	if l.tray.Empty() {
		return
	}
	body := ppuHead.draw(screen, l.tray, l.left, l.right)
	if l.noROM {
		widget.Text(screen, "No ROM loaded.", widget.Label, float64(l.left), float64(l.tray.Min.Y+headerHeight), widget.Dim)
		widget.DrawExplain(screen, body, l.left, &t.explain)
		return
	}

	widget.PanelName(screen, l.left, l.timingY, "Timing", widget.Ch2)
	widget.HRule(screen, body.Min.X, body.Max.X, l.registersY-widget.PanelGap/2)
	widget.PanelName(screen, l.left, l.registersY, "Registers", widget.Ch2)
	for f, info := range ppuFieldInfo {
		fl := l.fields[f]
		label := widget.Dim
		if info.address != "" {
			label = widget.Silk // a hardware register's name, with its address after it
			widget.Text(screen, info.address, widget.Value, float64(fl.label.X+addressColumn), float64(fl.label.Y), widget.Dim)
		}
		widget.Text(screen, info.name, widget.Label, float64(fl.label.X), float64(fl.label.Y), label)
		widget.ValueField(screen, fl.field, fl.text, fl.align, widget.Ch2, t.flash.strengthOf(f))
		for _, d := range l.details[f] {
			widget.Text(screen, d.text, widget.Caption, float64(d.at.X), float64(d.at.Y), widget.Dim)
		}
	}

	if l.showPalette {
		l.drawPalette(screen, body)
	}
	if l.showSprites {
		t.drawSprites(screen, body)
	}
	if n := l.note; n.text != "" {
		widget.HRule(screen, body.Min.X, body.Max.X, n.at.Y-widget.PanelGap/2)
		widget.Text(screen, n.text, widget.Caption, float64(n.at.X), float64(n.at.Y), widget.Dim)
	}

	widget.DrawExplain(screen, body, l.left, &t.explain)
}

// drawPalette paints the Palette panel. body is the tray right of its spine.
func (l *ppuLayout) drawPalette(screen *ebiten.Image, body image.Rectangle) {
	widget.HRule(screen, body.Min.X, body.Max.X, l.paletteY-widget.PanelGap/2)
	widget.PanelName(screen, l.left, l.paletteY, "Palette", widget.Ch2)
	for row, name := range []string{"BG", "SPR"} {
		y := l.swatchAt[row*swatchColumns].Min.Y - swatchInset
		widget.Text(screen, name, widget.Label, float64(l.left), float64(y), widget.Dim)
	}
	// Each palette's four swatches sit in one well.
	for i := 0; i < paletteEntries; i += colorsPerPalette {
		widget.Recess(screen, l.swatchAt[i].Union(l.swatchAt[i+colorsPerPalette-1]))
	}
	for i, r := range l.swatchAt {
		widget.Fill(screen, r, l.swatches[i].RGBA)
	}
}

// drawSprites paints the Sprites (OAM) panel. body is the tray right of its
// spine.
func (t *ppuTray) drawSprites(screen *ebiten.Image, body image.Rectangle) {
	l := &t.layout
	widget.HRule(screen, body.Min.X, body.Max.X, l.spritesY-widget.PanelGap/2)
	widget.PanelName(screen, l.left, l.spritesY, "Sprites (OAM)", widget.Ch2)
	for sprite, cell := range l.spriteAt {
		preview := cell.Inset(spriteCellInset)
		widget.WellPanel(screen, preview.Inset(-1)) // colour 0 is transparent: the well shows through
		part := sheetCell(sprite)
		part.Max.Y = part.Min.Y + l.spriteHeight
		t.sheet.drawPart(screen, part, preview.Min, SpritesScale)
	}
	widget.Outline(screen, l.spriteAt[l.selected], widget.Ch2)
	c := l.spritesCaption
	widget.Text(screen, c.text, widget.Caption, float64(c.at.X), float64(c.at.Y), widget.Dim)
	for _, d := range l.spriteDetails {
		widget.Text(screen, d.text, widget.Value, float64(d.at.X), float64(d.at.Y), widget.Silk)
	}
}
