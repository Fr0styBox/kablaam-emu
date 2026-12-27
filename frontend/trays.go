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
// 1. With reduced motion it is there from the first, and the whole view fades.
func (g *Game) rulerAlpha() float32 {
	if g.Display.ReduceMotion && g.drawer.showing() {
		return 1
	}
	return float32(g.rulerFade) / rulerFadeTicks
}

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
		return g.drawer.opened() && g.rulerAlpha() == 1
	}
	return g.drawer.tick == 0
}

// drawer is the way from the Console view to the Debugger's: open is where it
// is heading, and tick how far along it is, from 0 (shut) to caseTicks (open).
// caseopens.go says what shows on the way. Each tick moves tick toward open, so
// toggling part way turns it around from where it is.
type drawer struct {
	open bool
	tick int
}

// step moves tick by stride toward where it is heading.
func (d *drawer) step(stride int) {
	if d.open {
		d.tick = min(d.tick+stride, caseTicks)
	} else {
		d.tick = max(d.tick-stride, 0)
	}
}

// opened reports whether the trays are all the way open, at rest.
func (d drawer) opened() bool { return d.open && d.tick == caseTicks }

// showing reports whether any of the Debugger view shows: the case has started
// to open, or hasn't finished shutting.
func (d drawer) showing() bool { return d.tick > 0 }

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
