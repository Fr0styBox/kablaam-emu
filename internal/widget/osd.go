package widget

// This file is the TV's on-screen display (docs/design/ui.md, 2): green pixel
// type with a drop shadow, over the picture.

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// OSDPixel is how many pixels wide and high each pixel of the OSD's font is
// drawn: 3, so it matches an NES pixel in the 3x picture the TV writes it on.
const OSDPixel = 3

// Departure Mono's measures, in its own pixels. It is drawn on an 11-pixel
// grid, so only a size that is a whole multiple of 11 is sharp.
const (
	osdGrid      = 11
	osdAscent    = 11 // from the top of a line to the baseline
	osdCapHeight = 8  // a capital's or a digit's height above the baseline
	osdSize      = osdGrid * OSDPixel
)

// OSDRect is where DrawOSD draws s: the box round its capitals, without the
// shadow. right and top are the box's right and top edges, since the OSD sits
// at the picture's top right.
func OSDRect(s string, right, top int) image.Rectangle {
	return image.Rect(right-int(Width(s, OSD)), top, right, top+osdCapHeight*OSDPixel)
}

// DrawOSD draws s, in capitals or digits, as a TV's on-screen display does,
// with its top-right corner at (right, top): OSDGreen over a shadow one font
// pixel down and to the right.
func DrawOSD(dst *ebiten.Image, s string, right, top int) {
	x := float64(OSDRect(s, right, top).Min.X)
	y := float64(top - (osdAscent-osdCapHeight)*OSDPixel) // the line's top, above the capitals'
	Text(dst, s, OSD, x+OSDPixel, y+OSDPixel, OSDShadow)
	Text(dst, s, OSD, x, y, OSDGreen)
}
