package frontend

// This file divides the window's space between the picture and the Debugger's
// trays (ADR 0008; docs/design/ui.md, 2, Layout). The window's size is the
// player's choice, and nothing here changes it.

import (
	"image"
	"math"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
)

// bottomTrayMinWidth is the least width the bottom tray's controls and video
// memory fit in, in window pixels. It is the picture's at 3x.
const bottomTrayMinWidth = 768

// The least space each view can be laid out in: the picture alone at 1x, and
// with the trays around it. A smaller window shows the view shrunk to fit.
var (
	shutMin = image.Pt(palette.Width, palette.Height)
	openMin = image.Pt(
		debugger.SideTrayWidth+bottomTrayMinWidth+debugger.SideTrayWidth,
		palette.Height+debugger.BottomTrayHeight,
	)
)

// The window's size as it opens, on a screen with room for it: the trays all
// fit, with the picture between them at 3x.
const (
	startScale  = 3
	startWidth  = debugger.SideTrayWidth + palette.Width*startScale + debugger.SideTrayWidth
	startHeight = palette.Height*startScale + debugger.BottomTrayHeight
)

// view is where everything goes on the screen this tick.
type view struct {
	Screen  image.Point     // the screen's size, which Ebitengine shrinks to the window's if it is larger
	Picture image.Rectangle // where the picture is drawn; a whole-number scale only while the trays are at rest
	Trays   debugger.Trays  // the trays, partly off the screen while they slide
	Ruler   image.Rectangle // the raster ruler's gutter, down the open picture's left edge
}

// screenSize is the screen a window of size window is laid out on: the same
// size, so nothing is scaled, unless the view needs more. Then it is larger,
// in the window's proportions. trays is whether the view has the trays in it.
func screenSize(window image.Point, trays bool) image.Point {
	least := shutMin
	if trays {
		least = openMin
	}
	// Ebitengine can report a minimised window as empty, and won't take an
	// empty screen.
	w, h := max(window.X, 1), max(window.Y, 1)
	switch {
	case w >= least.X && h >= least.Y:
		return image.Pt(w, h)
	case least.X*h >= least.Y*w: // the width is the shorter of what it needs
		return image.Pt(least.X, ceilDiv(least.X*h, w))
	default:
		return image.Pt(ceilDiv(least.Y*w, h), least.Y)
	}
}

// ceilDiv is a/b rounded up, for positive a and b.
func ceilDiv(a, b int) int { return (a + b - 1) / b }

// divide lays out a window of size window on a screen of size screen, from
// screenSize, with the trays out by out, from 0 (shut) to 1 (open).
//
// The side trays stand at the window's edges. Between them the picture takes
// the largest whole-number scale that fits above the bottom tray, centred.
// The bottom tray starts at the picture's left edge, which keeps the raster
// ruler against the picture with room for vblank's band beside the tray. When
// that leaves the tray too little width, the picture gives way to the left.
func divide(window, screen image.Point, out float64) view {
	space := image.Rect(debugger.SideTrayWidth, 0, screen.X-debugger.SideTrayWidth, screen.Y-debugger.BottomTrayHeight)
	scale := fitScale(space.Size())
	open := centred(space, scale)
	bottomWidth := max(bottomTrayMinWidth, open.Dx())
	if x := space.Max.X - bottomWidth; open.Min.X > x {
		open = open.Add(image.Pt(x-open.Min.X, 0))
	}

	side := debugger.SideTrayWidth - along(0, debugger.SideTrayWidth, out) // how far the side trays are still off
	bottomTop := screen.Y - along(0, debugger.BottomTrayHeight, out)
	return view{
		Screen:  screen,
		Picture: between(shutPicture(window, screen), open, out),
		Trays: debugger.Trays{
			Left:   image.Rect(-side, 0, debugger.SideTrayWidth-debugger.RulerWidth-side, screen.Y),
			Right:  image.Rect(space.Max.X+side, 0, screen.X+side, screen.Y),
			Bottom: image.Rect(open.Min.X, bottomTop, open.Min.X+bottomWidth, bottomTop+debugger.BottomTrayHeight),
			Scale:  scale,
		},
		Ruler: image.Rect(open.Min.X-debugger.RulerWidth, open.Min.Y, open.Min.X, screen.Y),
	}
}

// shutPicture is where the picture sits with the trays shut, on screen. The
// trays can need a larger screen than the picture alone does, so its place is
// worked out for the picture alone, then enlarged to match: it stays where it
// was in the window.
func shutPicture(window, screen image.Point) image.Rectangle {
	alone := screenSize(window, false)
	r := centred(image.Rectangle{Max: alone}, fitScale(alone))
	x := func(v int) int { return int(math.Round(float64(v) * float64(screen.X) / float64(alone.X))) }
	y := func(v int) int { return int(math.Round(float64(v) * float64(screen.Y) / float64(alone.Y))) }
	return image.Rect(x(r.Min.X), y(r.Min.Y), x(r.Max.X), y(r.Max.Y))
}

// fitScale is the largest whole-number scale the picture fits space at, and
// at least 1.
func fitScale(space image.Point) int {
	return max(1, min(space.X/palette.Width, space.Y/palette.Height))
}

// centred is the picture at scale in the middle of space.
func centred(space image.Rectangle, scale int) image.Rectangle {
	size := image.Pt(palette.Width, palette.Height).Mul(scale)
	at := space.Min.Add(space.Size().Sub(size).Div(2))
	return image.Rectangle{at, at.Add(size)}
}

// between is the rectangle t of the way from a to b.
func between(a, b image.Rectangle, t float64) image.Rectangle {
	return image.Rect(
		along(a.Min.X, b.Min.X, t), along(a.Min.Y, b.Min.Y, t),
		along(a.Max.X, b.Max.X, t), along(a.Max.Y, b.Max.Y, t),
	)
}

// along is the whole number nearest t of the way from a to b.
func along(a, b int, t float64) int {
	return a + int(math.Round(float64(b-a)*t))
}

// MinSize is the smallest the window can be made: the picture at 1x. The
// Debugger's trays need more, and are shrunk to fit.
func MinSize() (width, height int) { return shutMin.X, shutMin.Y }

// StartSize is the size the window opens at on a monitor of the given size:
// room for the Debugger with the picture at 3x, or as much of that as the
// monitor has beside the window's title bar and the taskbar.
func StartSize(monitorWidth, monitorHeight int) (width, height int) {
	const barsHeight = 80 // a title bar and a taskbar, with a little to spare
	return min(startWidth, max(monitorWidth, shutMin.X)), min(startHeight, max(monitorHeight-barsHeight, shutMin.Y))
}
