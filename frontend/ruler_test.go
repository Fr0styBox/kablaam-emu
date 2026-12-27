package frontend_test

import "testing"

func TestRulerFadesInOnceTheTraysAreOpen(t *testing.T) {
	// The fade takes 6 ticks, 100 ms, and starts once the trays are at rest.
	g, _ := newTrayGame(t)
	g.ToggleDebugger()

	steps := []struct {
		ticks int // more ticks run
		want  float32
	}{
		{traySlideTicks, 0}, // the trays have just come to rest
		{rulerFadeTicks / 2, 0.5},
		{rulerFadeTicks / 2, 1},
		{5, 1},
	}
	ran := 0
	for _, s := range steps {
		tick(t, g, s.ticks)
		ran += s.ticks
		if got := g.RulerAlpha(); got != s.want {
			t.Errorf("after %d ticks RulerAlpha() = %v, want %v", ran, got, s.want)
		}
	}

	// Shutting the trays hides the ruler at once, before they move.
	g.ToggleDebugger()
	tick(t, g, 1)
	if got := g.RulerAlpha(); got != 0 {
		t.Errorf("1 tick into shutting RulerAlpha() = %v, want 0", got)
	}

	// Opening them again partway fades it in only once they are at rest.
	g.ToggleDebugger()
	tick(t, g, 1)
	if got := g.RulerAlpha(); got != 0 {
		t.Errorf("1 tick into reopening RulerAlpha() = %v, want 0", got)
	}
}
