package frontend

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
)

// The canvas with the Debugger's trays all the way open: a side tray each
// side of the picture, and the bottom tray's height below.
const (
	openCanvasWidth  = debugger.SideTrayWidth + WindowWidth + debugger.SideTrayWidth
	openCanvasHeight = WindowHeight + debugger.BottomTrayHeight
)

// trays is where the trays sit in the open canvas, the picture's top-left
// corner at (debugger.SideTrayWidth, 0). The side trays run its full
// height, and the bottom tray sits between them, under the picture. The
// left tray gives up its right edge to the raster ruler.
var trays = debugger.Trays{
	Left:   image.Rect(0, 0, debugger.SideTrayWidth-debugger.RulerWidth, openCanvasHeight),
	Right:  image.Rect(debugger.SideTrayWidth+WindowWidth, 0, openCanvasWidth, openCanvasHeight),
	Bottom: image.Rect(debugger.SideTrayWidth, WindowHeight, debugger.SideTrayWidth+WindowWidth, openCanvasHeight),
	Scale:  Scale,
}

// pictureRect is where the picture sits in the open canvas.
var pictureRect = image.Rect(debugger.SideTrayWidth, 0, debugger.SideTrayWidth+WindowWidth, WindowHeight)

// rulerGutter is where the raster ruler sits in the open canvas: down the
// picture's left edge, and on below it, beside the bottom tray, for
// vblank's band.
var rulerGutter = image.Rect(
	debugger.SideTrayWidth-debugger.RulerWidth, 0,
	debugger.SideTrayWidth, openCanvasHeight,
)

// rulerFadeTicks is how many ticks the raster ruler takes to fade in once
// the trays are open: 100 ms at 60 Hz (docs/design/ui.md, 4.7).
const rulerFadeTicks = 6

// fadeRuler moves the raster ruler's fade on a tick: in while the trays are
// at rest open, and out at once otherwise. Update calls it before the trays
// slide, so the fade starts on the tick after they arrive.
func (g *Game) fadeRuler() {
	if g.drawer.opened() {
		g.rulerFade = min(g.rulerFade+1, rulerFadeTicks)
	} else {
		g.rulerFade = 0
	}
}

// rulerAlpha is how far the raster ruler has faded in, from 0 (unseen) to
// 1.
func (g *Game) rulerAlpha() float32 { return float32(g.rulerFade) / rulerFadeTicks }

// gridAlpha is how far the grid overlay has faded in, from 0 (unseen) to 1.
// It fades in with the raster ruler, so it shows only in the Debugger view,
// and with the grid off it is 0.
func (g *Game) gridAlpha() float32 {
	if g.debugger.Grid == debugger.GridOff {
		return 0
	}
	return g.rulerAlpha()
}

// canvasPoint is where point p on the screen is in the canvas. Draw shows
// the canvas shifted left by however much of the left tray is still in.
func (g *Game) canvasPoint(p image.Point) image.Point {
	side, _ := g.drawer.extent()
	return p.Add(image.Pt(debugger.SideTrayWidth-side, 0))
}

// traysAtRest reports whether the trays have stopped moving: shut, or open
// with the raster ruler all the way faded in.
func (g *Game) traysAtRest() bool {
	if g.drawer.open {
		return g.drawer.opened() && g.rulerFade == rulerFadeTicks
	}
	return g.drawer.tick == 0
}

// slideTicks is how many ticks the trays take to open or shut: 0.3 s at
// 60 Hz.
const slideTicks = 18

// drawer is the trays' slide: open is where they are heading, and tick how
// far along they are, from 0 (shut) to slideTicks (open). Each tick moves
// tick one step toward open, so toggling mid-slide turns the slide around
// from where it is.
type drawer struct {
	open bool
	tick int
}

// step moves the slide one tick toward where it is heading.
func (d *drawer) step() {
	switch {
	case d.open && d.tick < slideTicks:
		d.tick++
	case !d.open && d.tick > 0:
		d.tick--
	}
}

// opened reports whether the trays are all the way open, at rest.
func (d drawer) opened() bool { return d.open && d.tick == slideTicks }

// showing reports whether any of the trays is out.
func (d drawer) showing() bool { return d.tick > 0 }

// extent is how far out each tray is, in canvas pixels: side for each side
// tray, bottom for the bottom one. They follow smoothstep, an S-curve that
// starts and finishes slowly, so the trays ease out rather than jump.
func (d drawer) extent() (side, bottom int) {
	t := float64(d.tick) / slideTicks
	eased := t * t * (3 - 2*t)
	return int(math.Round(eased * debugger.SideTrayWidth)), int(math.Round(eased * debugger.BottomTrayHeight))
}

// window is the OS window, as far as the trays need it. Positions and sizes
// are in device-independent pixels, which the canvas matches 1:1.
type window interface {
	Position() (x, y int)
	SetPosition(x, y int)
	SetSize(width, height int)
	SetTitle(title string)
}

// ebitenWindow is the real window, through Ebitengine.
type ebitenWindow struct{}

func (ebitenWindow) Position() (int, int)      { return ebiten.WindowPosition() }
func (ebitenWindow) SetPosition(x, y int)      { ebiten.SetWindowPosition(x, y) }
func (ebitenWindow) SetSize(width, height int) { ebiten.SetWindowSize(width, height) }
func (ebitenWindow) SetTitle(title string)     { ebiten.SetWindowTitle(title) }

// ToggleDebugger opens the Debugger's trays if they are shut or shutting,
// and shuts them if they are open or opening. ToggleKey calls it. While
// recording it does nothing: the trays hold the controls that pause and step
// the Console, which a Replay can't reproduce (see Record). A Replay playing
// can be watched through them.
func (g *Game) ToggleDebugger() {
	if g.recorder != nil {
		return
	}
	g.drawer.open = !g.drawer.open
}

// slideTrays moves the trays one tick, and fits the window around them: as
// big as the canvas, so nothing is scaled, and moved left by the left tray's
// extent, so the picture stays where it is on screen. The screen's left edge
// stops the window, and the picture moves right as far as it must; shifted
// remembers how far the window really moved, so shutting the trays puts it
// back.
func (g *Game) slideTrays() {
	before := g.drawer.tick
	g.drawer.step()
	if g.drawer.tick == before {
		return
	}
	side, _ := g.drawer.extent()
	x, y := g.window.Position()
	pictureX := x + g.shifted
	newX := max(pictureX-side, 0)
	g.shifted = pictureX - newX
	g.window.SetPosition(newX, y)
	g.window.SetSize(g.Layout(0, 0))
}
