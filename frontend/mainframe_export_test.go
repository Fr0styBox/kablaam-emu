package frontend

import (
	"image"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// MainframeOf is what the Debugger view draws round its trays and the picture
// in a window of size window, with the trays out by out, from 0 (shut) to 1
// (open), and the default Display.
func MainframeOf(window image.Point, out float64) mainframe {
	return layoutMainframe(screenSize(window, true), out, tv.Default())
}

// Fittings is what is mounted in a column of the mainframe.
type Fittings = fittings
