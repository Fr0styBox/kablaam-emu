package debugger

import (
	"fmt"
	"image"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/nes"
)

// ToggleKey opens and shuts the Debugger's trays.
const ToggleKey = ebiten.KeyF1

// The trays' sizes, in window pixels. A side tray has room for the widest
// panel line, with the padding and scroll bar around it; the bottom tray has
// room for four nametables at half size, 256x240.
const (
	SideTrayWidth    = 400
	BottomTrayHeight = 250
)

// Swatch grid: the background palettes on one row, the sprite palettes on
// the next, as they sit in palette RAM.
const (
	swatchSize    = 20 // each swatch's width and height, in window pixels
	swatchColumns = paletteEntries / 2
)

// Trays is where the Debugger's three trays sit in the canvas the Frontend
// draws: one each side of the picture and one below it. Each kind of state
// has its own: the CPU's on the left, the PPU's on the right, and views of
// the PPU's memory below.
type Trays struct {
	Left, Right, Bottom image.Rectangle
}

// Debugger is the Debugger's panels, laid out in the trays the Frontend
// makes room for. Each panel is a section of its tray, collapsed or expanded
// by its header. The zero Debugger is ready to use.
type Debugger struct {
	ui debugui.DebugUI
}

// Update lays out the panels from console's state in trays. It only reads
// console, which may be nil (no ROM loaded): then the trays have nothing to
// show. Call it once per tick while the trays show, from the Frontend's
// Update.
func (d *Debugger) Update(console *nes.Console, trays Trays) error {
	_, err := d.ui.Update(func(ctx *debugui.Context) error {
		layoutTrays(ctx, console, trays)
		return nil
	})
	return err
}

// Draw draws what the last Update laid out. Call it from the Frontend's
// Draw.
func (d *Debugger) Draw(screen *ebiten.Image) {
	d.ui.Draw(screen)
}

// layoutTrays lays out each tray as a debugui window, with a section per
// panel. debugui has no fixed windows, so a tray can still be dragged or
// resized; trays is only where they first open, and debugui keeps wherever
// they are moved to after that.
func layoutTrays(ctx *debugui.Context, console *nes.Console, trays Trays) {
	ctx.Window("CPU", trays.Left, func(debugui.ContainerLayout) {
		if console == nil {
			ctx.Text("No ROM loaded.")
			return
		}
		textSection(ctx, "Registers", CPULines(&console.CPU, console.Cycles))
	})
	ctx.Window("PPU", trays.Right, func(debugui.ContainerLayout) {
		if console == nil {
			ctx.Text("No ROM loaded.")
			return
		}
		textSection(ctx, "Registers", PPULines(&console.PPU))
		ctx.Header("Palette", true, func() {
			swatchGrid(ctx, Swatches(&console.PPU))
		})
		textSection(ctx, "OAM", OAMRows(&console.PPU))
	})
	ctx.Window("PPU memory", trays.Bottom, func(debugui.ContainerLayout) {
		ctx.Text("Nametables and pattern tables go here (#121).")
	})
}

// textSection lays out a panel that is only lines of text, under a header
// that starts expanded. debugui names a header by where Header is called
// from, which is the same line here for every panel, so each one gets its
// own ID scope, named by its title.
func textSection(ctx *debugui.Context, title string, lines []string) {
	ctx.IDScope(title, func() {
		ctx.Header(title, true, func() {
			for _, line := range lines {
				ctx.Text(line)
			}
		})
	})
}

// swatchGrid lays out the swatches as filled squares, swatchColumns to a row,
// then each row's colour numbers in hex, a palette of 4 to a group.
func swatchGrid(ctx *debugui.Context, swatches [paletteEntries]Swatch) {
	widths := make([]int, swatchColumns)
	for i := range widths {
		widths[i] = swatchSize
	}
	ctx.SetGridLayout(widths, []int{swatchSize})
	for _, s := range swatches {
		ctx.GridCell(func(bounds image.Rectangle) {
			ctx.DrawOnlyWidget(func(screen *ebiten.Image) {
				// screen is already clipped to the panel, so a swatch
				// scrolled out of view draws nothing.
				screen.SubImage(bounds.Inset(1)).(*ebiten.Image).Fill(s.RGBA)
			})
		})
	}

	ctx.SetGridLayout(nil, nil)
	for row, name := range []string{"BG ", "SPR"} {
		line := name
		for i, s := range swatches[row*swatchColumns:][:swatchColumns] {
			if i%colorsPerPalette == 0 {
				line += " "
			}
			line += fmt.Sprintf(" %02X", s.Value)
		}
		ctx.Text(line)
	}
}
