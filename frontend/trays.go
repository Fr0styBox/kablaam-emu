package frontend

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
)

// The canvas with the Debugger's trays all the way open: a side tray each
// side of the picture, and the bottom tray below all three.
const (
	openCanvasWidth  = debugger.SideTrayWidth + WindowWidth + debugger.SideTrayWidth
	openCanvasHeight = WindowHeight + debugger.BottomTrayHeight
)

// trays is where the trays sit in the open canvas, the picture's top-left
// corner at (debugger.SideTrayWidth, 0).
var trays = debugger.Trays{
	Left:   image.Rect(0, 0, debugger.SideTrayWidth, WindowHeight),
	Right:  image.Rect(debugger.SideTrayWidth+WindowWidth, 0, openCanvasWidth, WindowHeight),
	Bottom: image.Rect(0, WindowHeight, openCanvasWidth, openCanvasHeight),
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
}

// ebitenWindow is the real window, through Ebitengine.
type ebitenWindow struct{}

func (ebitenWindow) Position() (int, int)      { return ebiten.WindowPosition() }
func (ebitenWindow) SetPosition(x, y int)      { ebiten.SetWindowPosition(x, y) }
func (ebitenWindow) SetSize(width, height int) { ebiten.SetWindowSize(width, height) }

// ToggleDebugger opens the Debugger's trays if they are shut or shutting,
// and shuts them if they are open or opening. ToggleKey calls it.
func (g *Game) ToggleDebugger() { g.drawer.open = !g.drawer.open }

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
