package frontend

// This file is what the Debugger view draws round its trays and the picture: a
// mainframe the trays are mounted in, and a bezel that makes the picture the
// scope's own screen (docs/design/ui.md, 2, Shape and Layout). They take only
// the space that divide leaves spare, so they never change where a tray or the
// picture goes.

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// mainframe is where everything round the trays and the picture goes this
// tick.
type mainframe struct {
	Glass       image.Rectangle // the scope's screen: the picture, and the raster ruler's strip beside it
	Bezel       int             // how wide the bezel round Glass is; 0 is none
	Slot        image.Rectangle // the well under the ruler's strip, for vblank's band
	Left, Right fittings        // what is in the space beside each side tray
}

// fittings is what is mounted in a column of the mainframe.
type fittings struct {
	Screws []image.Point     // their centres
	Handle image.Rectangle   // empty for none
	Vents  []image.Rectangle // from the top down
}

// layoutMainframe lays out the mainframe of a screen of size screen, with the
// trays out by out, as divide does. What there is of it is settled by the space
// spare with the trays open, so nothing comes or goes during the slide: the
// bezel follows the picture, and the fittings ride with the side trays.
//
// A screen too small for the trays has only the glass. That is a small window's
// while the TV lifts away, before the trays start out and it is enlarged.
func layoutMainframe(screen image.Point, out float64, display tv.Settings) mainframe {
	if screen.X < openMin.X || screen.Y < openMin.Y {
		return mainframe{Glass: divide(screen, out, display).Picture}
	}
	now, open := divide(screen, out, display), divide(screen, 1, display)
	bezel := bezelWidth(min(
		open.Picture.Min.Y, open.Trays.Bottom.Min.Y-open.Picture.Max.Y,
		open.Ruler.Min.X-open.Trays.Left.Max.X, open.Trays.Right.Min.X-open.Picture.Max.X,
	))

	// The raster ruler's strip opens beside the picture as it moves, and
	// vblank's slot under that.
	glass := now.Picture
	glass.Min.X -= along(0, open.Ruler.Dx(), out)
	slotHeight := along(0, open.Ruler.Max.Y-open.Picture.Max.Y, out)

	left := image.Rect(open.Trays.Left.Max.X, 0, open.Ruler.Min.X-bezel, screen.Y)
	right := image.Rect(max(open.Picture.Max.X+bezel, open.Trays.Bottom.Max.X), 0, open.Trays.Right.Min.X, screen.Y)
	return mainframe{
		Glass: glass,
		Bezel: bezel,
		Slot:  image.Rect(glass.Min.X, glass.Max.Y, now.Picture.Min.X, glass.Max.Y+slotHeight),
		Left:  fit(left.Add(now.Trays.Left.Min.Sub(open.Trays.Left.Min))),
		Right: fit(right.Add(now.Trays.Right.Min.Sub(open.Trays.Right.Min))),
	}
}

// bezelWidth is the widest bezel that fits in spare pixels round the glass, or
// 0 if none does.
func bezelWidth(spare int) int {
	switch {
	case spare >= widget.BezelWidth:
		return widget.BezelWidth
	case spare >= widget.BezelThinWidth:
		return widget.BezelThinWidth
	}
	return 0
}

// How the fittings are spaced in a column of the mainframe, in window pixels.
const (
	fittingsMinWidth  = 48  // a narrower column has none
	fittingsMinHeight = 600 // nor has a lower one; every screen shrunk for want of height is
	screwsMinWidth    = 72  // for screws side by side; a narrower column has one line of them
	handleMinWidth    = 96  // for a handle and vents
	screwX, screwY    = 25, 23
	handleTop         = 70
	handleBottom      = 330
	ventsTop          = 370
	ventsBottom       = 70 // from the column's foot
	ventInset         = 24 // from the column's sides
	ventPitch         = 2 * widget.VentHeight
)

// fit is the fittings there is room for in column, the mainframe from the
// screen's top to its foot beside a side tray.
func fit(column image.Rectangle) fittings {
	var f fittings
	if column.Dx() < fittingsMinWidth || column.Dy() < fittingsMinHeight {
		return f
	}
	middle := (column.Min.X + column.Max.X) / 2
	screws := []int{column.Min.X + screwX, column.Max.X - screwX}
	if column.Dx() < screwsMinWidth {
		screws = []int{middle}
	}
	for _, y := range [...]int{column.Min.Y + screwY, column.Max.Y - screwY} {
		for _, x := range screws {
			f.Screws = append(f.Screws, image.Pt(x, y))
		}
	}
	if column.Dx() < handleMinWidth {
		return f
	}
	f.Handle = image.Rect(middle-widget.HandleWidth/2, column.Min.Y+handleTop, middle+widget.HandleWidth/2, column.Min.Y+handleBottom)
	for y := column.Min.Y + ventsTop; y+widget.VentHeight <= column.Max.Y-ventsBottom; y += ventPitch {
		f.Vents = append(f.Vents, image.Rect(column.Min.X+ventInset, y, column.Max.X-ventInset, y+widget.VentHeight))
	}
	return f
}

// draw draws f.
func (f fittings) draw(screen *ebiten.Image) {
	for _, c := range f.Screws {
		widget.Screw(screen, c)
	}
	if !f.Handle.Empty() {
		widget.Handle(screen, f.Handle)
	}
	for _, r := range f.Vents {
		widget.Vent(screen, r)
	}
}

// drawMainframe draws the mainframe over the whole screen, the trays' shadows
// on it, and the bezel with an empty well in it for the picture and the raster
// ruler. The trays, the picture and the ruler go on top.
func (g *Game) drawMainframe(screen *ebiten.Image) {
	m := layoutMainframe(g.screen, g.stage().Out, g.Display)
	widget.Mainframe(screen, image.Rectangle{Max: g.screen})
	m.Left.draw(screen)
	m.Right.draw(screen)
	if g.traysOut() {
		g.debugger.DrawShadows(screen)
	}
	widget.PictureBezel(screen, m.Glass, m.Bezel)
	if !m.Slot.Empty() {
		widget.Recess(screen, m.Slot)
	}
	widget.Fill(screen, m.Glass, widget.Well)
}
