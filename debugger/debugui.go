package debugger

import (
	"fmt"
	"image"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/seanscott00/kablaam-emu/nes"
)

// ToggleKey shows and hides the Debugger's control window.
const ToggleKey = ebiten.KeyF1

// Each panel's place when it first opens, in window pixels. They are drawn
// over the picture and can be dragged, resized and collapsed.
var (
	controlBounds = image.Rect(8, 8, 168, 136)
	cpuBounds     = image.Rect(8, 144, 208, 248)
	ppuBounds     = image.Rect(8, 256, 368, 392)
	paletteBounds = image.Rect(376, 8, 760, 104)
	oamBounds     = image.Rect(456, 112, 760, 712)
)

// Swatch grid: the background palettes on one row, the sprite palettes on
// the next, as they sit in palette RAM.
const (
	swatchSize    = 20 // each swatch's width and height, in window pixels
	swatchColumns = paletteEntries / 2
)

// Debugger is the Debugger's panels, drawn over the Frontend's window with
// debugui. ToggleKey shows a control window whose checkboxes open the
// panels; the zero Debugger shows nothing.
type Debugger struct {
	// Controls is whether the control window shows. A panel stays open
	// while the control window is hidden.
	Controls bool

	// Which panels are open.
	CPU, PPU, Palette, OAM bool

	ui debugui.DebugUI
}

// Update toggles the control window on ToggleKey, then lays out the open
// panels from console's state. It only reads console, which may be nil (no
// ROM loaded): then the panels have nothing to show and stay closed.
// Call it once per tick, from the Frontend's Update.
func (d *Debugger) Update(console *nes.Console) error {
	if inpututil.IsKeyJustPressed(ToggleKey) {
		d.Controls = !d.Controls
	}
	_, err := d.ui.Update(func(ctx *debugui.Context) error {
		d.layout(ctx, console)
		return nil
	})
	return err
}

// Draw draws what the last Update laid out. Call it from the Frontend's
// Draw, after the picture, so the panels sit on top.
func (d *Debugger) Draw(screen *ebiten.Image) {
	d.ui.Draw(screen)
}

func (d *Debugger) layout(ctx *debugui.Context, console *nes.Console) {
	if d.Controls {
		ctx.Window("Debugger", controlBounds, func(debugui.ContainerLayout) {
			ctx.Checkbox(&d.CPU, "CPU")
			ctx.Checkbox(&d.PPU, "PPU")
			ctx.Checkbox(&d.Palette, "Palette")
			ctx.Checkbox(&d.OAM, "OAM")
		})
	}
	if console == nil {
		return
	}
	if d.CPU {
		ctx.Window("CPU", cpuBounds, func(debugui.ContainerLayout) {
			for _, line := range CPULines(console.CPU, console.Cycles) {
				ctx.Text(line)
			}
		})
	}
	if d.PPU {
		ctx.Window("PPU", ppuBounds, func(debugui.ContainerLayout) {
			for _, line := range PPULines(&console.PPU) {
				ctx.Text(line)
			}
		})
	}
	if d.Palette {
		ctx.Window("Palette", paletteBounds, func(debugui.ContainerLayout) {
			swatchGrid(ctx, Swatches(&console.PPU))
		})
	}
	if d.OAM {
		ctx.Window("OAM", oamBounds, func(debugui.ContainerLayout) {
			for _, row := range OAMRows(&console.PPU) {
				ctx.Text(row)
			}
		})
	}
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
