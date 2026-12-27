package widget

// This file draws the mainframe the Debugger's trays are mounted in, its
// fittings, and the bezel that makes the picture the scope's own screen
// (docs/design/ui.md, 2, Shape). frontend/mainframe.go says where they go.

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// How wide the bezel round the picture can be, in window pixels.
const (
	BezelWidth     = 28
	BezelThinWidth = 7
)

// The mainframe's parts.
var (
	partMainframe = part{name: "mainframe"} // its face, which repeats
	partBezel     = part{name: "bezel", margin: BezelWidth, cut: 34}
	partBezelThin = part{name: "bezel-thin", margin: BezelThinWidth, cut: 12}
	partHandle    = part{name: "handle", cut: 48}
	partVent      = part{name: "vent", cut: 8}
	partScrew     = part{name: "screw"}
)

// The fittings' sizes, in window pixels. A handle's and a screw's take in
// their shadows. Vents are as wide as there is room for.
const (
	HandleWidth = 80
	VentHeight  = 8
	ScrewSize   = 22
)

// Mainframe draws the mainframe's textured face over r.
func Mainframe(dst *ebiten.Image, r image.Rectangle) { partMainframe.repeat(dst, r) }

// PictureBezel draws a bezel round r, outside it. Its width is BezelWidth,
// BezelThinWidth, or 0 for none.
func PictureBezel(dst *ebiten.Image, r image.Rectangle, width int) {
	switch width {
	case BezelWidth:
		partBezel.stretch(dst, r)
	case BezelThinWidth:
		partBezelThin.stretch(dst, r)
	}
}

// Handle draws an upright handle that fills r, which is HandleWidth wide.
func Handle(dst *ebiten.Image, r image.Rectangle) { partHandle.stretch(dst, r) }

// Vent draws a louvre that fills r, which is VentHeight high.
func Vent(dst *ebiten.Image, r image.Rectangle) { partVent.stretch(dst, r) }

// Screw draws a screw centred on c.
func Screw(dst *ebiten.Image, c image.Point) { partScrew.stamp(dst, c) }
