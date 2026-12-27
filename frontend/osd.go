package frontend

// This file is what the window writes over the picture as a TV would: PAUSED,
// like a paused VCR's, where an old TV shows its channel number. Its type and
// colours are the widget package's, for the channel number to share
// (docs/design/ui.md, 4.2).

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// osdInset is how far in from the picture's top and right edges the on-screen
// display sits, in NES pixels: about the 5% a TV's own display keeps clear of
// the screen's edge.
const osdInset = 12

// pausedOSDText is the paused indicator's text.
const pausedOSDText = "PAUSED"

// osdCorner is the top-right corner of the on-screen display over picture.
func osdCorner(picture image.Rectangle) image.Point {
	inset := osdInset * picture.Dx() / palette.Width
	return image.Pt(picture.Max.X-inset, picture.Min.Y+inset)
}

// pausedOSDShows reports whether PAUSED is over the picture: while run control
// is paused, whatever the reason, and the trays are shut. With any of the
// trays out, the control row's state message says it. A stop on an error isn't
// a pause, and shows its error. A Shot leaves it out.
func (g *Game) pausedOSDShows() bool {
	return g.Console != nil && g.debugger.Run.State() == debugger.Paused && !g.drawer.showing() && !g.noPausedOSD
}

// drawPausedOSD draws PAUSED over picture, if it shows.
func (g *Game) drawPausedOSD(screen *ebiten.Image, picture image.Rectangle) {
	if g.pausedOSDShows() {
		at := osdCorner(picture)
		widget.DrawOSD(screen, pausedOSDText, at.X, at.Y)
	}
}
