package frontend

import (
	"image"
	"io"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// SetWindow swaps the OS window for w, so the external tests can see how the
// Debugger's trays move and resize it. It lives in a _test.go file, so it
// isn't part of the package's API. A caller outside the package can't name
// window, but can still pass any value that has its methods.
func (g *Game) SetWindow(w window) { g.window = w }

// SetScreen hands the Shot img as the screen Draw read, standing in for
// ReadPixels, which needs the GPU.
func (s *Shot) SetScreen(img *image.RGBA) { s.screen = img }

// Ready reports whether the Shot's next Draw captures the screen.
func (s *Shot) Ready() bool { return s.ready() }

// RunControl returns the run control that the Debugger's control row and keys
// drive, so the external tests can pause and step the Game.
func (g *Game) RunControl() *debugger.RunControl { return &g.debugger.Run }

// RulerGutter returns where the raster ruler sits in the canvas with the
// trays open.
func RulerGutter() image.Rectangle { return rulerGutter }

// OpenTrays returns where the trays sit in the canvas with the trays open.
func OpenTrays() debugger.Trays { return trays }

// RulerAlpha returns how far the raster ruler has faded in, from 0 to 1.
func (g *Game) RulerAlpha() float32 { return g.rulerAlpha() }

// SetGrid turns the Debugger's grid overlay to grid, as [#] would.
func (g *Game) SetGrid(grid debugger.Grid) { g.debugger.Grid = grid }

// GridAlpha returns how far the grid overlay has faded in, from 0 to 1.
func (g *Game) GridAlpha() float32 { return g.gridAlpha() }

// CanvasPoint returns where screen point p is in the canvas.
func (g *Game) CanvasPoint(p image.Point) image.Point { return g.canvasPoint(p) }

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
// as F6 does.
func (g *Game) MarkCheckpoint() { g.markCheckpoint() }

// PausedOSDShows reports whether Draw writes PAUSED over the picture.
func (g *Game) PausedOSDShows() bool { return g.pausedOSDShows() }

// PausedOSDRect returns where in the canvas the word PAUSED goes.
func PausedOSDRect() image.Rectangle {
	return widget.OSDRect(pausedOSDText, pausedOSDRight, pausedOSDTop)
}
