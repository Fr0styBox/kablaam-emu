package frontend

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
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

// out is how far out the trays are, from 0 (shut) to 1 (open). It follows
// smoothstep, an S-curve that starts and finishes slowly, so the trays ease
// out rather than jump.
func (d drawer) out() float64 {
	t := float64(d.tick) / slideTicks
	return t * t * (3 - 2*t)
}

// window is the OS window, as far as the Frontend changes it. It has no way
// to move or resize it: that is the player's to do (ADR 0008).
type window interface {
	SetTitle(title string)
	IsFullscreen() bool
	SetFullscreen(fullscreen bool)
	SetPointerHidden(hide bool)
}

// ebitenWindow is the real window, through Ebitengine.
type ebitenWindow struct{}

func (ebitenWindow) SetTitle(title string)         { ebiten.SetWindowTitle(title) }
func (ebitenWindow) IsFullscreen() bool            { return ebiten.IsFullscreen() }
func (ebitenWindow) SetFullscreen(fullscreen bool) { ebiten.SetFullscreen(fullscreen) }

// SetPointerHidden hides the mouse pointer while it is over the window, or shows it.
func (ebitenWindow) SetPointerHidden(hide bool) {
	mode := ebiten.CursorModeVisible
	if hide {
		mode = ebiten.CursorModeHidden
	}
	ebiten.SetCursorMode(mode)
}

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
