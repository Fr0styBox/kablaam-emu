package frontend

import (
	"image"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// CaseStage is how far each part of the case opening has got at tick, with
// reduced motion or without.
func CaseStage(tick int, reduceMotion bool) stage {
	return drawer{open: true, tick: tick}.stage(reduceMotion)
}

// Stage returns how far each part of the case opening has got.
func (g *Game) Stage() stage { return g.stage() }

// CaseTick returns where the Game is in the case opening.
func (g *Game) CaseTick() int { return g.drawer.tick }

// Lift is what the TV is given to draw itself lifting away.
func (g *Game) Lift() tv.Lift { return g.lift() }

// PromptHalts reports whether the prompt says a ROM will halt at power-on.
func (g *Game) PromptHalts() bool { return g.promptHalts() }

// MainframeAtScreen is what the Debugger view draws round its trays and the
// picture on a screen of size screen, which may be too small for the trays, with
// them out by out.
func MainframeAtScreen(screen image.Point, out float64) mainframe {
	return layoutMainframe(screen, out, tv.Default())
}
