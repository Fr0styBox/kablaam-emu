package frontend_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
)

func TestGridFadesInWithTheRuler(t *testing.T) {
	// The grid is the Debugger view's, never the Console view's: it shows
	// only with the trays open, and fades in with the raster ruler.
	const fadeTicks = 6
	g, _ := newTrayGame(t, 500, 100)
	g.SetGrid(debugger.GridTiles)
	tick(t, g, 1)
	if got := g.GridAlpha(); got != 0 {
		t.Errorf("trays shut: GridAlpha() = %v, want 0", got)
	}

	g.ToggleDebugger()
	tick(t, g, traySlideTicks+fadeTicks/2)
	if got := g.GridAlpha(); got != 0.5 {
		t.Errorf("halfway through the ruler's fade: GridAlpha() = %v, want 0.5", got)
	}
	tick(t, g, fadeTicks/2)
	if got := g.GridAlpha(); got != 1 {
		t.Errorf("ruler faded in: GridAlpha() = %v, want 1", got)
	}

	// Off draws nothing, however far the fade has gone.
	g.SetGrid(debugger.GridOff)
	if got := g.GridAlpha(); got != 0 {
		t.Errorf("grid off: GridAlpha() = %v, want 0", got)
	}

	// Shutting the trays hides it at once, before they move.
	g.SetGrid(debugger.GridPixels)
	g.ToggleDebugger()
	tick(t, g, 1)
	if got := g.GridAlpha(); got != 0 {
		t.Errorf("1 tick into shutting: GridAlpha() = %v, want 0", got)
	}
}
