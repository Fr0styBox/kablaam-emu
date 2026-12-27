package debugger

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// ToggleKey opens and shuts the Debugger's trays.
const ToggleKey = ebiten.KeyF1

// The trays' sizes, in window pixels. A side tray has room for a
// disassembly line with its bytes; the bottom tray has room for the
// control row and, under it, the four nametables at half size.
const (
	SideTrayWidth    = 400
	BottomTrayHeight = controlRowHeight + NametablesHeight/nametablesScale + bottomPadding
)

// Trays is where the Debugger's three trays sit on the screen the Frontend
// draws: one each side of the picture and one below it. Each kind of state
// has its own: the CPU's on the left, the PPU's on the right, and below,
// the control row over views of the PPU's memory, with the picture caption
// beside them. Scale is the scale the picture between them is drawn at,
// which the caption names.
type Trays struct {
	Left, Right, Bottom image.Rectangle
	Scale               int
}

// Debugger is the Debugger's trays, laid out where the Frontend makes room
// for them, and the run control they drive. The zero Debugger is ready to
// use.
type Debugger struct {
	// Run decides how far the Console runs. The Frontend runs its Frames
	// and maps its keys; the control row's buttons drive it too.
	Run RunControl

	// Grid is the grid overlay drawn over the picture. The picture
	// caption's [#] cycles it.
	Grid Grid

	// Replay is the Replay the Input tab's row shows. The Frontend sets it
	// while a Replay plays; the trays stay shut while one records. While one
	// plays, Reset is dimmed.
	Replay ReplayStatus

	// ReplayActions is what the Input tab's Record, Play and Stop do. The
	// Frontend fills it in; without it they are dim.
	ReplayActions ReplayActions

	// Muted is the channels the Audio tab shows as muted. The Frontend, which
	// owns the mutes, sets it each tick.
	Muted [AudioChannels]bool

	// ToggleMute mutes a channel, or lets it be heard again: what a click on
	// its name in the Audio tab does. The Frontend fills it in; without it
	// the names are dim.
	ToggleMute func(AudioChannel)

	// ChooseROM opens the ROM browser: what the button beside an error's Reset
	// does. The Frontend fills it in; without it there is no button.
	ChooseROM func()

	cpu     cpuTray      // the CPU tray
	ppu     ppuTray      // the PPU tray
	bottom  bottomTray   // the control row, and the tabs under it
	focus   widget.Focus // keyboard focus, across all three trays
	trays   Trays        // where the last Update laid the trays out
	console *nes.Console // the Console the last Update laid them out for, to notice a new one
	hold    buttonHold   // the step button the mouse is holding down
	ruler   rulerView    // the raster ruler, which keeps its image from tick to tick
	grid    gridView     // the grid overlay, which keeps its shader and image from tick to tick
}

// OpenInput opens the bottom tray's Input tab, as a click on it does.
func (d *Debugger) OpenInput() { d.bottom.tab = tabInput }

// OpenAudio opens the bottom tray's Audio tab, as a click on it does.
func (d *Debugger) OpenAudio() { d.bottom.tab = tabAudio }

// AudioOpen reports whether the bottom tray's Audio tab is the one open.
func (d *Debugger) AudioOpen() bool { return d.bottom.tab == tabAudio }

// InputOpen reports whether the bottom tray's Input tab is the one open.
func (d *Debugger) InputOpen() bool { return d.bottom.tab == tabInput }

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

// DrawPictureOutline outlines the picture, at picture in screen, 1 px just
// inside its edge: in the rule colour, or in silk while paused, a steady
// mark that it is held (docs/design/ui.md, 4.9). Call it from the
// Frontend's Draw, in the Debugger view only.
func (d *Debugger) DrawPictureOutline(screen *ebiten.Image, picture image.Rectangle) {
	c := widget.Rule
	if d.Run.State() == Paused {
		c = widget.Silk
	}
	widget.Outline(screen, picture, c)
}

// Update runs a tick of the trays: the keys and mouse in in, against what
// the last Update laid out, and then this tick's layout from console's
// state. The trays only read console, which may be nil (no ROM loaded):
// then they have nothing to show. A non-nil console must have its
// cartridge connected, because the video memory views read CHR through it.
// The control row drives console through Run, and the CPU tray's
// breakpoint gutter sets Run's breakpoints. in is in the coordinates trays
// are in. Call it once per tick while the trays show, from the Frontend's
// Update.
//
// Keyboard focus runs through every control in all three trays, in reading
// order: the CPU tray, the bottom tray, then the PPU tray. Enter presses
// the focused control, or with none, Run while paused, the default button
// (docs/design/ui.md, 4.9). The Run to Frame field takes typing while it
// has focus, and Enter there is Go. When the trays move, as the window is
// resized, nothing is left focused.
//
// When console isn't the last Update's, as when the ROM changes, in is
// ignored for the tick: the controls it would reach are the old Console's.
//
// A step button held down with the mouse repeats its step (see StepHold).
// One pressed with Enter or Space steps once, however long the key is held.
func (d *Debugger) Update(console *nes.Console, trays Trays, in widget.Input) {
	if console != d.console {
		in = widget.Input{}
		d.console = console
	}
	if trays != d.trays {
		d.focus.Clear()
		d.trays = trays
	}
	order := d.focusOrder()
	if d.fieldFocused(order) {
		if d.bottom.edit(console, &d.Run, in) {
			in.Enter = false // it was Go; the field has no press of its own
		}
		in.Space = false
	} else if d.replayFileFocused(order) {
		d.bottom.editFile(in)
		in.Space = false
	}
	if !d.focus.Handle(order, in) && in.Enter && console != nil {
		d.Run.Resume()
	}

	d.bottom.held.Handle(order, in)

	// Before the trays, so they lay out what a repeated step left.
	d.hold.update(&d.Run, console, d.bottom.layout.steps, in)
	d.cpu.update(console, &d.Run, trays.Left, in, d.bottom.runRegions)
	d.ppu.update(console, &d.Run, trays.Right, in, d.bottom.videoRegions)
	d.bottom.replay, d.bottom.actions = d.Replay, d.ReplayActions
	d.bottom.muted, d.bottom.toggleMute = d.Muted, d.ToggleMute
	d.bottom.chooseROM = d.ChooseROM
	d.bottom.update(console, &d.Run, &d.Grid, trays.Bottom, trays.Scale)
	order = d.focusOrder()
	d.bottom.layout.field.focused = d.fieldFocused(order)
	d.bottom.layout.input.file.focused = d.replayFileFocused(order)
}

// focusOrder is every control keyboard focus moves through, in reading
// order, as last laid out.
func (d *Debugger) focusOrder() widget.Regions {
	return slices.Concat(d.cpu.regions, d.bottom.order, d.ppu.regions)
}

// fieldFocused reports whether the Run to Frame field has focus among
// order.
func (d *Debugger) fieldFocused(order widget.Regions) bool {
	r, ok := d.focus.Focused(order)
	return ok && r.Rect == d.bottom.layout.field.rect && !r.Rect.Empty()
}

// replayFileFocused reports whether the Input tab's Replay file field has
// focus among order.
func (d *Debugger) replayFileFocused(order widget.Regions) bool {
	r, ok := d.focus.Focused(order)
	return ok && r.Rect == d.bottom.layout.input.file.rect && !r.Rect.Empty()
}

// DrawShadows draws the shadows round the trays, as the last Update laid the
// trays out. Call it from the Frontend's Draw before the picture and the raster
// ruler, which stand against the trays in a small window: a shadow over them
// would change the picture's colours.
func (d *Debugger) DrawShadows(screen *ebiten.Image) {
	for _, body := range [...]image.Rectangle{d.cpu.layout.tray, d.ppu.layout.tray, bottomBody(d.bottom.layout.tray)} {
		widget.Shadow(screen, body)
	}
}

// Draw draws what the last Update laid out, with the focus outline round
// the focused control if the keyboard put it there. Call it from the
// Frontend's Draw.
func (d *Debugger) Draw(screen *ebiten.Image) {
	d.cpu.draw(screen)
	d.ppu.draw(screen)
	d.bottom.draw(screen)
	if r, ok := d.focus.Focused(d.focusOrder()); ok && d.focus.Visible() {
		widget.FocusRing(screen, r.Rect)
	}
}

// view is one of the trays' pictures. Update draws it into pixels on the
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
