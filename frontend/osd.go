package frontend

// This file is what the window writes over the picture as a TV would: PAUSED,
// like a paused VCR's, where an old TV shows its channel number. Its type and
// colours are the widget package's, for the channel number to share
// (docs/design/ui.md, 4.2).

import (
	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// osdInset is how far in from the picture's top and right edges the on-screen
// display sits, in window pixels: 12 NES pixels, about the 5% a TV's own
// display keeps clear of the screen's edge.
const osdInset = 12 * Scale

// The paused indicator: its text, and its top-right corner in the canvas.
const (
	pausedOSDText  = "PAUSED"
	pausedOSDRight = debugger.SideTrayWidth + WindowWidth - osdInset
	pausedOSDTop   = osdInset
)

// pausedOSDShows reports whether PAUSED is over the picture: while run control
// is paused, whatever the reason, and the trays are shut. With any of the
// trays out, the control row's state message says it. A stop on an error isn't
// a pause, and shows its error. A Shot leaves it out.
func (g *Game) pausedOSDShows() bool {
	return g.Console != nil && g.debugger.Run.State() == debugger.Paused && !g.drawer.showing() && !g.noPausedOSD
}

// drawPausedOSD draws PAUSED on the canvas, if it shows.
func (g *Game) drawPausedOSD() {
	if g.pausedOSDShows() {
		widget.DrawOSD(g.canvas, pausedOSDText, pausedOSDRight, pausedOSDTop)
	}
}
