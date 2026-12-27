package frontend

// This file is what the TV writes over the picture: its channel number, and
// in the same place PAUSED, like a paused VCR's, and the volume as it changes.
// The tv package draws it.

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/debugger"
)

// pausedOSDText is the paused indicator's text.
const pausedOSDText = "PAUSED"

// osd is the TV's on-screen display's text, or empty for none.
func (g *Game) osd() string {
	switch {
	case g.volumeShown > 0:
		return fmt.Sprintf("VOLUME %d", g.Volume)
	case g.pausedOSDShows():
		return pausedOSDText
	case g.power.running, g.signal() == signalSnow:
		return channelOSDText
	default:
		return ""
	}
}

// pausedOSDShows reports whether PAUSED is over the picture: while run control
// is paused, whatever the reason, and the trays are in. With any of the trays
// out, the control row's state message says it, but for reduced motion's
// crossfade, where the TV fades with it on. A stop on an error isn't a pause,
// and shows its error. A Shot leaves it out unless asked.
func (g *Game) pausedOSDShows() bool {
	onTV := !g.traysOut() || g.crossfading()
	return g.Console != nil && g.debugger.Run.State() == debugger.Paused && onTV && !g.noPausedOSD
}
