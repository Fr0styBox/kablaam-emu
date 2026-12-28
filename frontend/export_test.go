package frontend

import (
	"fmt"
	"image"
	"io"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// SetWindow swaps the OS window for w, so the external tests can see what the
// Frontend does to it. It lives in a _test.go file, so it isn't part of the
// package's API. A caller outside the package can't name window, but can still
// pass any value that has its methods.
func (g *Game) SetWindow(w window) { g.window = w }

// SetScreen hands the Shot img as the screen Draw read, standing in for
// ReadPixels, which needs the GPU.
func (s *Shot) SetScreen(img *image.RGBA) { s.screen = img }

// Ready reports whether the Shot's next Draw captures the screen.
func (s *Shot) Ready() bool { return s.ready() }

// RunControl returns the run control that the Debugger's control row and keys
// drive, so the external tests can pause and step the Game.
func (g *Game) RunControl() *debugger.RunControl { return &g.debugger.Run }

// View returns where everything goes on the screen this tick.
func (g *Game) View() view { return g.view() }

// FullscreenKeys runs a tick of Alt+Enter, as Update does.
func (g *Game) FullscreenKeys(pressed, held func(ebiten.Key) bool) { g.fullscreenKeys(pressed, held) }

// EnterKey reports whether the Debugger's widgets see Enter pressed.
var EnterKey = enterKey

// RulerAlpha returns how far the raster ruler has faded in, from 0 to 1.
func (g *Game) RulerAlpha() float32 { return g.rulerAlpha() }

// SetGrid turns the Debugger's grid overlay to grid, as [#] would.
func (g *Game) SetGrid(grid debugger.Grid) { g.debugger.Grid = grid }

// GridAlpha returns how far the grid overlay has faded in, from 0 to 1.
func (g *Game) GridAlpha() float32 { return g.gridAlpha() }

// InputTabOpen reports whether the Debugger's Input tab is the open one.
func (g *Game) InputTabOpen() bool { return g.debugger.InputOpen() }

// TabsPending returns how many Tab presses the Game has still to make for
// a Shot.
func (g *Game) TabsPending() int { return g.tabs }

// ReplayStatus returns what the Debugger's Input tab shows of a Replay.
func (g *Game) ReplayStatus() debugger.ReplayStatus { return g.debugger.Replay }

// ReplayActions returns what the Debugger's Input tab's transport calls.
func (g *Game) ReplayActions() debugger.ReplayActions { return g.debugger.ReplayActions }

// SetLog sends the lines the Game prints, a recording's checkpoints, to w
// instead of stderr.
func (g *Game) SetLog(w io.Writer) { g.log = w }

// MarkCheckpoint marks a checkpoint at the Frame the recording has reached,
// as F6 does, with port 1's buttons as they were.
func (g *Game) MarkCheckpoint() { g.tickRecorder(g.recorder.held, true) }

// SetInput has the Game take its mouse and widget keys from read, not from the
// real ones.
func (g *Game) SetInput(read func() widget.Input) { g.input = read }

// ReadInput returns the real mouse and widget keys, with a Shot's Tab presses.
func (g *Game) ReadInput() widget.Input { return g.readInput() }

// StripAlpha returns how far the control strip has faded in, from 0 to 1.
func (g *Game) StripAlpha() float32 { return g.strip.alpha() }

// StripControl is one of the control strip's controls.
type StripControl struct {
	Label   string
	Rect    image.Rectangle // on the screen
	Enabled bool
}

// StripControls returns the control strip's controls, from left to right, as
// last laid out.
func (g *Game) StripControls() []StripControl {
	var cs []StripControl
	for _, c := range g.strip.layout.controls {
		cs = append(cs, StripControl{c.label, g.strip.layout.onScreen(c.rect), c.press != nil})
	}
	return cs
}

// StripReason returns the first line of the plate over the control strip, or
// "" for no plate.
func (g *Game) StripReason() string { return g.strip.note.text.First }

// StripFocus returns the label of the control strip's control with the focus
// outline round it, or "" for none.
func (g *Game) StripFocus() string {
	r, ok := g.strip.focus.Focused(g.strip.layout.regions(nil))
	if !ok || !g.strip.focus.Visible() {
		return ""
	}
	for _, c := range g.strip.layout.controls {
		if c.rect == r.Rect {
			return c.label
		}
	}
	return ""
}

// PausedOSDShows reports whether Draw writes PAUSED over the picture.
func (g *Game) PausedOSDShows() bool { return g.pausedOSDShows() }

// ConsoleShows reports whether Draw draws the Console view.
func (g *Game) ConsoleShows() bool { return g.consoleShows() }

// OSD returns what the TV writes over the picture.
func (g *Game) OSD() string { return g.osd() }

// ShimmerTick returns where the Console view's shimmer has got to.
func (g *Game) ShimmerTick() uint64 { return g.shimmerTick }

// Divide lays out a window of size window: with the trays in the view if trays
// is set, out by out, from 0 (shut) to 1 (open), and the default Display.
func Divide(window image.Point, trays bool, out float64) view {
	return divide(screenSize(window, trays), out, tv.Default())
}

// Signal is what the TV is receiving, and its values.
type Signal = signal

const (
	SignalGame  = signalGame
	SignalSnow  = signalSnow
	SignalBlack = signalBlack
)

// Signal returns what the TV is receiving.
func (g *Game) Signal() Signal { return g.signal() }

// PromptShows reports whether Draw draws the idle TV's prompt.
func (g *Game) PromptShows() bool { return g.promptShows() }

// PlaceIn returns where a plate of a size goes over a picture.
var PlaceIn = placeIn

// PromptPlate returns the prompt plate's size, on the TV or, if halts is set, in
// the Debugger.
func PromptPlate(halts bool) image.Point { return layoutPrompt(halts).size }

// PromptParts returns where the prompt's button and lines are on its plate.
func PromptParts(halts bool) map[string]image.Rectangle {
	l := layoutPrompt(halts)
	line := func(at image.Point, s string, r widget.Role) image.Rectangle {
		return image.Rectangle{Max: image.Pt(int(widget.Width(s, r)), int(r.LineHeight()))}.Add(at)
	}
	parts := map[string]image.Rectangle{
		"the way in":   line(l.lead, promptLead, widget.Label),
		"the button":   l.button,
		"the shortcut": line(l.key, promptKey, widget.Label),
	}
	for i, n := range l.note {
		parts[fmt.Sprintf("the note's line %d", i+1)] = line(n.at, n.text, n.role)
	}
	return parts
}

// PromptButton returns where the prompt's button is on the screen.
func (g *Game) PromptButton() image.Rectangle { return g.promptButton() }

// BrowseKeys is a tick's keys and gamepad for the ROM browser.
type BrowseKeys = browseKeys

// SetBrowseKeys has the Game take the ROM browser's keys as ks, not from the
// real ones.
func (g *Game) SetBrowseKeys(ks BrowseKeys) { g.browseKeys = func() browseKeys { return ks } }

// SetButtons has the Game take port 1's buttons from read, not from the real
// keyboard and gamepads.
func (g *Game) SetButtons(read func() nes.Buttons) { g.buttons = read }

// BrowserOpen reports whether the ROM browser is open.
func (g *Game) BrowserOpen() bool { return g.browser.IsOpen() }

// BrowserShowing reports whether any of the ROM browser's sheet is in sight.
func (g *Game) BrowserShowing() bool { return g.browser.Showing() }

// BrowserAtRest reports whether the ROM browser has finished moving and reading.
func (g *Game) BrowserAtRest() bool { return g.browser.AtRest() }

// BrowserSelected returns the ROM browser's selected row.
func (g *Game) BrowserSelected() string { return g.browser.Selected() }

// SetDropped has the Game take the files dropped on the window from read, not
// from Ebitengine.
func (g *Game) SetDropped(read func() fs.FS) { g.dropped = read }

// DropPending reports whether a dropped file is still being read.
func (g *Game) DropPending() bool { return g.dropping != nil }

// PlateText returns what the plate over the picture says, or "" for no plate,
// and PlateNote the line under it.
func (g *Game) PlateText() string {
	p, _ := g.plate()
	return p.text
}

func (g *Game) PlateNote() string {
	p, _ := g.plate()
	return p.note
}

// PlateRect returns where the plate is on the screen.
func (g *Game) PlateRect() image.Rectangle {
	p, _ := g.plate()
	_, at := placePlate(p, g.view().Picture)
	return at
}

// PlateControls returns the plate's buttons, from left to right.
func (g *Game) PlateControls() []StripControl {
	p, ok := g.plate()
	if !ok {
		return nil
	}
	l, at := placePlate(p, g.view().Picture)
	var cs []StripControl
	for _, c := range l.controls {
		cs = append(cs, StripControl{c.label, l.onScreen(c.rect, at), c.press != nil})
	}
	return cs
}

// DebuggerChooseROM is what Choose a ROM does in the Debugger's trays.
func (g *Game) DebuggerChooseROM() { g.debugger.ChooseROM() }

// BrowseKey reports whether Ctrl+O went down.
var BrowseKey = browseKey

// PadEdges finds the gamepad buttons that go down on a tick.
type PadEdges = padEdges

// Next returns the buttons of pad that weren't down on the last tick.
func (e *padEdges) Next(pad nes.Buttons) nes.Buttons { return e.next(pad) }

// StripLook is how the strip's button with label looks, as of the last tick.
func (g *Game) StripLook(label string) widget.ButtonState {
	for _, c := range g.strip.layout.controls {
		if c.label == label {
			return g.strip.look(c)
		}
	}
	panic("no strip control labelled " + label)
}
