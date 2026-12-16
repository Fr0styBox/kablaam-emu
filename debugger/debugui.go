package debugger

import (
	"image"
	"image/color"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// ToggleKey opens and shuts the Debugger's trays.
const ToggleKey = ebiten.KeyF1

// The trays' sizes, in window pixels. A side tray has room for a
// disassembly line with its bytes; the bottom tray has
// room for four nametables at half size, 256x240, under debugui's title bar
// and inside its padding.
const (
	SideTrayWidth    = 400
	BottomTrayHeight = uiTitleBarHeight + uiPadding + NametablesHeight/nametablesScale + uiPadding
)

// debugui's own sizes, from its default style, which it doesn't export.
const (
	uiTitleBarHeight = 24 // a window's title bar
	uiPadding        = 5  // around a window's contents
	uiCellSpacing    = 4  // between grid cells
)

// Trays is where the Debugger's three trays sit in the canvas the Frontend
// draws: one each side of the picture and one below it. Each kind of state
// has its own: the CPU's on the left, the PPU's on the right, and views of
// the PPU's memory below, with the picture caption beside them. Scale is
// the scale the picture between them is drawn at, which the caption names.
type Trays struct {
	Left, Right, Bottom image.Rectangle
	Scale               int
}

// Debugger is the Debugger's panels, laid out in the trays the Frontend
// makes room for, and the run control they drive. The zero Debugger is
// ready to use.
type Debugger struct {
	// Run decides how far the Console runs. The Frontend runs its Frames
	// and maps its keys; the Run panel's buttons drive it too.
	Run RunControl

	// Grid is the grid overlay drawn over the picture. The picture
	// caption's [#] cycles it.
	Grid Grid

	ui         debugui.DebugUI
	cpu        cpuTray     // the CPU tray, drawn with the widget kit
	ppu        ppuTray     // the PPU tray, drawn with the widget kit
	runToFrame int         // the Run panel's Frame field
	memory     memoryViews // the bottom tray, which keeps its images from tick to tick
	ruler      rulerView   // the raster ruler, which keeps its image from tick to tick
	grid       gridView    // the grid overlay, which keeps its shader and image from tick to tick
}

// DrawRuler draws the raster ruler from console's state, at the top of
// gutter, a strip RulerWidth wide beside the picture drawn at scale. It
// fills gutter with the well colour, and draws the ruler over it faded by
// alpha, from 0 (unseen) to 1. A nil console leaves the gutter empty. Call
// it from the Frontend's Draw.
func (d *Debugger) DrawRuler(screen *ebiten.Image, console *nes.Console, gutter image.Rectangle, scale int, alpha float32) {
	screen.SubImage(gutter).(*ebiten.Image).Fill(wellColour)
	if console == nil || alpha <= 0 {
		return
	}
	d.ruler.draw(screen, d.Run.Ruler(), console.PPU.Scanline, gutter.Min, scale, alpha)
}

// DrawGrid draws the grid overlay Grid names over picture, which the
// Frontend has drawn at scale with its top-left corner at at, faded by
// alpha, from 0 (unseen) to 1. With Grid off it draws nothing. The tile
// grid follows the scroll each Scanline was drawn with, as Run's Steps
// recorded it. Call it from the Frontend's Draw, in the Debugger view only.
func (d *Debugger) DrawGrid(screen, picture *ebiten.Image, at image.Point, scale int, alpha float32) {
	d.grid.draw(screen, picture, d.Run.TileGrid(), d.Grid, at, scale, alpha)
}

// Update lays out the panels from console's state in trays. The panels only
// read console, which may be nil (no ROM loaded): then the trays have
// nothing to show. A non-nil console must have its cartridge connected,
// because the PPU memory views read CHR through it. The Run panel's buttons
// drive console through Run, and the CPU tray's breakpoint gutter sets Run's
// breakpoints. in is the tick's mouse and keys for the CPU and PPU trays,
// in the coordinates trays are in; debugui reads its own from Ebitengine.
// Call it once per tick while the trays show, from the Frontend's Update.
func (d *Debugger) Update(console *nes.Console, trays Trays, in widget.Input) error {
	d.cpu.update(console, &d.Run, trays.Left, in)
	d.ppu.update(console, &d.Run, trays.Right, in)
	_, err := d.ui.Update(func(ctx *debugui.Context) error {
		// The Run panel sits in the bottom tray's free column, over the
		// picture caption, until the control row is rebuilt (#196).
		d.memory.layout(ctx, console, trays.Bottom, func() {
			d.runSection(ctx, console)
			d.captionCell(ctx, trays.Scale)
		})
		return nil
	})
	return err
}

// Draw draws what the last Update laid out. Call it from the Frontend's
// Draw.
func (d *Debugger) Draw(screen *ebiten.Image) {
	d.cpu.draw(screen)
	d.ppu.draw(screen)
	d.ui.Draw(screen)
}

// runFieldWidths is the grid for the Run panel's run-to-Frame row: a label, a
// field and a button.
var runFieldWidths = []int{-3, -2, -1}

// runSection lays out the Run panel: run control's state, a button for
// each step with its key, two to a row to fit the bottom tray's column, and
// run to Frame N. Breakpoints have no controls here: the CPU tray sets them.
// The buttons act as they are laid out, so the state line shows them from
// the next tick.
func (d *Debugger) runSection(ctx *debugui.Context, console *nes.Console) {
	run := &d.Run
	ctx.SetGridLayout(nil, nil)
	ctx.Text(run.Status(console))

	ctx.SetGridLayout([]int{-1, -1}, nil)
	pause := "Pause"
	if run.State() != Running {
		pause = "Resume"
	}
	ctx.Button(keyLabel(pause, PauseKey)).On(run.TogglePause)
	ctx.Button(keyLabel("Step", StepInstructionKey)).On(func() { run.StepInstruction(console) })
	ctx.Button(keyLabel("Scanline", StepScanlineKey)).On(func() { run.StepScanline(console) })
	ctx.Button(keyLabel("Frame", StepFrameKey)).On(func() { run.StepFrame(console) })

	ctx.SetGridLayout(runFieldWidths, nil)
	ctx.Text("Run to Frame")
	ctx.NumberField(&d.runToFrame, 1)
	ctx.Button("Run").On(func() {
		if d.runToFrame > 0 {
			run.RunToFrame(console, uint64(d.runToFrame))
		}
	})
}

// keyLabel is a button's label: what it does, then the key that does the
// same, such as "Step  F10".
func keyLabel(action string, key ebiten.Key) string {
	return action + "  " + key.String()
}

// The PPU memory tray, in window pixels: the nametables at half size on the
// left, and beside them the palette picker over both pattern tables at 1x,
// each named by its address.
const (
	nametablesScale = 2  // the nametables are drawn at 1/nametablesScale size
	pickerLabel     = 60 // the width of the picker's label
	gridButtonWidth = 32 // the width of the picture caption's [#]
)

// patternPalettes names the palettes the pattern tables can be drawn in,
// after the palette panel's rows: BG for the background's, SPR for the
// sprites'.
var patternPalettes = []string{"BG 0", "BG 1", "BG 2", "BG 3", "SPR 0", "SPR 1", "SPR 2", "SPR 3"}

// The scroll window's outline: a light line with a dark one inside it, so
// it shows over any picture.
var (
	outlineLight = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	outlineDark  = color.RGBA{0x00, 0x00, 0x00, 0xFF}
)

// memoryViews is the PPU memory tray: the nametables with the scroll window
// outlined, and the pattern tables in the palette picked for them.
type memoryViews struct {
	pal        int // the pattern tables' palette, an index into patternPalettes
	nametables view
	patterns   [2]view
	scroll     image.Rectangle // ScrollWindow, from the last layout
}

// layout draws the views from console's state, and lays them out in the
// tray at bounds for the next Draw. column lays out the tray's free column
// right of the views, under the picture's right edge.
func (m *memoryViews) layout(ctx *debugui.Context, console *nes.Console, bounds image.Rectangle, column func()) {
	ctx.Window("PPU memory", bounds, func(debugui.ContainerLayout) {
		if console == nil {
			ctx.Text("No ROM loaded.")
			return
		}
		p := &console.PPU
		DrawNametables(m.nametables.canvas(NametablesWidth, NametablesHeight), p)
		for table := range m.patterns {
			DrawPatternTable(m.patterns[table].canvas(PatternTableSize, PatternTableSize), p, table, m.pal)
		}
		m.scroll = ScrollWindow(p)

		patternsWidth := 2*PatternTableSize + uiCellSpacing
		ctx.SetGridLayout([]int{NametablesWidth / nametablesScale, patternsWidth, -1}, []int{NametablesHeight / nametablesScale})
		ctx.GridCell(func(bounds image.Rectangle) {
			ctx.DrawOnlyWidget(func(screen *ebiten.Image) {
				m.nametables.draw(screen, bounds.Min, 1.0/nametablesScale)
				m.outlineScroll(screen, bounds)
			})
		})
		ctx.GridCell(func(image.Rectangle) {
			// The picker goes above the pattern tables: debugui opens a
			// dropdown downwards, and below them it would open past the
			// window's bottom edge.
			ctx.SetGridLayout([]int{pickerLabel, -1}, nil)
			ctx.Text("Palette")
			ctx.Dropdown(&m.pal, patternPalettes)

			ctx.SetGridLayout([]int{PatternTableSize, PatternTableSize}, []int{PatternTableSize})
			for table := range m.patterns {
				ctx.GridCell(func(bounds image.Rectangle) {
					ctx.DrawOnlyWidget(func(screen *ebiten.Image) {
						m.patterns[table].draw(screen, bounds.Min, 1)
					})
				})
			}
			ctx.SetGridLayout([]int{PatternTableSize, PatternTableSize}, nil)
			ctx.Text("$0000")
			ctx.Text("$1000")
		})
		ctx.GridCell(func(image.Rectangle) { column() })
	})
}

// captionCell lays out the picture caption: the picture's size and scale,
// the grid that is on, and [#], which cycles the grid. Like the Run panel's
// buttons, [#] acts as it is laid out, so the caption names the new grid
// from the next tick.
func (d *Debugger) captionCell(ctx *debugui.Context, scale int) {
	ctx.SetGridLayout(nil, nil)
	for _, line := range PictureCaption(scale, d.Grid) {
		ctx.Text(line)
	}
	ctx.SetGridLayout([]int{gridButtonWidth}, nil)
	ctx.Button("#").On(func() { d.Grid = d.Grid.Next() })
}

// outlineScroll outlines the scroll window, and its copies where it wraps,
// on the nametables drawn at bounds; bounds clips away what lies outside.
func (m *memoryViews) outlineScroll(screen *ebiten.Image, bounds image.Rectangle) {
	for _, w := range Wraps(m.scroll) {
		w = image.Rect(w.Min.X/nametablesScale, w.Min.Y/nametablesScale,
			w.Max.X/nametablesScale, w.Max.Y/nametablesScale).Add(bounds.Min)
		strokeRect(screen, w, bounds, outlineLight)
		strokeRect(screen, w.Inset(1), bounds, outlineDark)
	}
}

// strokeRect draws r's edges, one pixel wide, in c, clipped to clip.
func strokeRect(screen *ebiten.Image, r, clip image.Rectangle, c color.RGBA) {
	edges := [...]image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), // top
		image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), // bottom
		image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), // left
		image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), // right
	}
	for _, edge := range edges {
		if edge = edge.Intersect(clip); !edge.Empty() {
			screen.SubImage(edge).(*ebiten.Image).Fill(c)
		}
	}
}

// view is one of the tray's pictures. Update draws it into pixels on the
// CPU, and the Draw after uploads pixels to texture, the GPU's copy. Both
// are made once and reused, so a tick allocates no images.
type view struct {
	pixels  *image.RGBA
	texture *ebiten.Image
	fresh   bool // pixels has changed since texture was uploaded
}

// canvas returns pixels for the caller to draw into, made width by height
// on the first call, and marks it to be uploaded by the next draw.
func (v *view) canvas(width, height int) *image.RGBA {
	if v.pixels == nil {
		v.pixels = image.NewRGBA(image.Rect(0, 0, width, height))
	}
	v.fresh = true
	return v.pixels
}

// draw draws the view onto screen at scale, its top-left corner at at.
func (v *view) draw(screen *ebiten.Image, at image.Point, scale float64) {
	if v.pixels == nil {
		return
	}
	v.drawPart(screen, v.pixels.Rect, at, scale)
}

// drawPart draws part of the view onto screen at scale, part's top-left
// corner at at.
func (v *view) drawPart(screen *ebiten.Image, part image.Rectangle, at image.Point, scale float64) {
	if v.pixels == nil {
		return
	}
	if v.texture == nil {
		v.texture = ebiten.NewImage(v.pixels.Rect.Dx(), v.pixels.Rect.Dy())
	}
	if v.fresh {
		v.texture.WritePixels(v.pixels.Pix)
		v.fresh = false
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale) // the default filter is nearest, so pixels stay sharp
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	screen.DrawImage(v.texture.SubImage(part).(*ebiten.Image), &op)
}
