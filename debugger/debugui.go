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
// makes room for, and the run control they drive. Each panel is a section of
// its tray, collapsed or expanded by its header. The zero Debugger is ready
// to use.
type Debugger struct {
	// Run decides how far the Console runs. The Frontend runs its Frames
	// and maps its keys; the Run panel's buttons drive it too.
	Run RunControl

	ui           debugui.DebugUI
	runToFrame   int    // the Run panel's Frame field
	breakpointPC string // the Run panel's breakpoint field, as typed
}

// Update lays out the panels from console's state in trays. The panels only
// read console, which may be nil (no ROM loaded): then the trays have
// nothing to show. The Run panel's buttons drive console through Run. Call
// it once per tick while the trays show, from the Frontend's Update.
func (d *Debugger) Update(console *nes.Console, trays Trays) error {
	_, err := d.ui.Update(func(ctx *debugui.Context) error {
		d.layoutTrays(ctx, console, trays)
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
func (d *Debugger) layoutTrays(ctx *debugui.Context, console *nes.Console, trays Trays) {
	ctx.Window("CPU", trays.Left, func(debugui.ContainerLayout) {
		if console == nil {
			ctx.Text("No ROM loaded.")
			return
		}
		d.runSection(ctx, console)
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

// runFieldWidths is the grid for the Run panel's two field rows, a label, a
// field and a button, so the two rows line up.
var runFieldWidths = []int{-2, -2, -1}

// runSection lays out the Run panel: run control's state, a button for
// each step with its key, run to Frame N, and the breakpoints. The buttons
// act as they are laid out, so the state line shows them from the next
// tick.
func (d *Debugger) runSection(ctx *debugui.Context, console *nes.Console) {
	run := &d.Run
	ctx.IDScope("Run", func() {
		ctx.Header("Run", true, func() {
			ctx.Text(run.Status(console))

			ctx.SetGridLayout([]int{-1, -1, -1, -1}, nil)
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

			ctx.Text("Breakpoint at $")
			ctx.TextField(&d.breakpointPC)
			ctx.Button("Toggle").On(func() {
				if pc, ok := ParsePC(d.breakpointPC); ok {
					run.ToggleBreakpoint(pc)
				}
			})

			ctx.SetGridLayout(nil, nil)
			ctx.Text(BreakpointsLine(run.Breakpoints()))
		})
	})
}

// keyLabel is a button's label: what it does, then the key that does the
// same, such as "Step  F10".
func keyLabel(action string, key ebiten.Key) string {
	return action + "  " + key.String()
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
