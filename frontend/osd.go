package frontend

// This file is what the TV writes over the picture: PAUSED, like a paused
// VCR's, where an old TV shows its channel number. The tv package draws it.

import "github.com/seanscott00/kablaam-emu/debugger"

// pausedOSDText is the paused indicator's text.
const pausedOSDText = "PAUSED"

// osd is the TV's on-screen display's text, or empty for none.
func (g *Game) osd() string {
	if g.pausedOSDShows() {
		return pausedOSDText
	}
	return ""
}

// pausedOSDShows reports whether PAUSED is over the picture: while run control
// is paused, whatever the reason, and the trays are shut. With any of the
// trays out, the control row's state message says it. A stop on an error isn't
// a pause, and shows its error. A Shot leaves it out unless asked.
func (g *Game) pausedOSDShows() bool {
	return g.Console != nil && g.debugger.Run.State() == debugger.Paused && !g.drawer.showing() && !g.noPausedOSD
}
