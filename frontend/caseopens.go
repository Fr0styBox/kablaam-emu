package frontend

// This file is the case opening, from the Console view to the Debugger's
// (docs/design/ui.md, 4.7): the TV lifts away, and the trays and the picture move
// into place. Shutting plays the same frames backwards.

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// When each part comes, in 60 Hz ticks since F1.
const (
	liftTicks       = 9  // 150 ms: the effects ease off and the TV lifts away
	slideStart      = 6  // 100 ms: the trays start out, and the picture with them
	slideTicks      = 18 // 300 ms: how long they take
	caseTicks       = slideStart + slideTicks
	crossfadeTicks  = 6 // 100 ms: the whole of it with reduced motion
	crossfadeStride = caseTicks / crossfadeTicks
)

// stage is how far each part of the case opening has got, each from 0 (the
// Console view) to 1 (the Debugger view).
type stage struct {
	Lift float64 // the TV, gone at 1
	Out  float64 // the trays, and the picture on its way between them
	Fade float64 // the Debugger view over the Console view: less than 1 only in reduced motion's crossfade
}

// stage is how far each part has got at d's tick. With reduced motion nothing
// moves: the Debugger view fades in over the Console view, everything in its
// place in both.
func (d drawer) stage(reduceMotion bool) stage {
	if reduceMotion {
		s := stage{Fade: float64(d.tick) / caseTicks}
		if d.showing() {
			s.Out = 1
		}
		return s
	}
	return stage{
		Lift: smoothstep(float64(d.tick) / liftTicks),
		Out:  smoothstep(float64(d.tick-slideStart) / slideTicks),
		Fade: 1,
	}
}

// smoothstep is an S-curve from 0 to 1 as t goes from 0 to 1, and holds past
// either end. It starts and finishes slowly, so what follows it eases rather
// than jumps.
func smoothstep(t float64) float64 {
	t = min(max(t, 0), 1)
	return t * t * (3 - 2*t)
}

// stride is how many of the case's ticks go by in one of the clock's.
func stride(reduceMotion bool) int {
	if reduceMotion {
		return crossfadeStride
	}
	return 1
}

// stage is how far each part of the case opening has got this tick.
func (g *Game) stage() stage { return g.drawer.stage(g.Display.ReduceMotion) }

// crossfading reports whether both views show, one fading into the other.
func (g *Game) crossfading() bool { return g.drawer.showing() && g.stage().Fade < 1 }

// traysOut reports whether any of the trays is out. Until they start out they
// aren't laid out or drawn, since the screen may not have room for them yet.
func (g *Game) traysOut() bool { return g.stage().Out > 0 }

// needsTrayRoom reports whether the screen needs room for the trays: any of
// them is out, or comes out on the next tick.
func (g *Game) needsTrayRoom() bool {
	next := g.drawer
	if next.open {
		next.step(stride(g.Display.ReduceMotion))
	}
	return g.traysOut() || next.stage(g.Display.ReduceMotion).Out > 0
}

// lift is how the TV draws itself lifting away. Its picture is where view has
// it, so that the Debugger view can take it over from there.
func (g *Game) lift() tv.Lift {
	s := g.stage()
	place := tv.Place(g.screen, g.Display)
	open := divide(g.screen, 1, g.Display).Picture
	return tv.Lift{
		Amount:      s.Lift,
		Glass:       between(place.Glass, open, s.Out),
		Picture:     between(place.Picture, open, s.Out),
		FadePicture: g.signal() != signalGame,
	}
}

// drawCrossfade draws reduced motion's crossfade: the Console view, and the
// Debugger view over it as far as that has faded in.
func (g *Game) drawCrossfade(screen *ebiten.Image) {
	g.drawConsole(screen)
	size := screen.Bounds().Size()
	if g.fadeCanvas != nil && g.fadeCanvas.Bounds().Size() != size {
		g.fadeCanvas.Deallocate()
		g.fadeCanvas = nil
	}
	if g.fadeCanvas == nil {
		g.fadeCanvas = ebiten.NewImage(size.X, size.Y)
	}
	g.drawDebugger(g.fadeCanvas) // it covers all of the canvas, so there is nothing to clear
	var op ebiten.DrawImageOptions
	op.ColorScale.ScaleAlpha(float32(g.stage().Fade))
	screen.DrawImage(g.fadeCanvas, &op)
}
