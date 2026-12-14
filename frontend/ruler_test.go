package frontend_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
)

func TestRulerSitsDownThePicturesLeftEdge(t *testing.T) {
	// In the canvas with the trays open: the picture at 3x from x 400, and
	// the ruler's gutter, 24 pixels wide, just left of it and full height.
	// The ruler's 262 rows of 3 fill its top 786 pixels.
	picture := image.Rect(400, 0, 1168, 720)
	ruler := image.Rect(376, 0, 400, 994)

	if got := frontend.RulerGutter(); got != ruler {
		t.Errorf("RulerGutter() = %v, want %v", got, ruler)
	}

	// The side trays run full height either side, and the bottom tray sits
	// between them under the picture, clear of vblank's band.
	trays := frontend.OpenTrays()
	tests := []struct {
		name      string
		got, want image.Rectangle
	}{
		{"left", trays.Left, image.Rect(0, 0, 376, 994)},
		{"right", trays.Right, image.Rect(1168, 0, 1568, 994)},
		{"bottom", trays.Bottom, image.Rect(400, 720, 1168, 994)},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s tray = %v, want %v", tt.name, tt.got, tt.want)
		}
		if tt.got.Overlaps(ruler) || tt.got.Overlaps(picture) {
			t.Errorf("%s tray %v overlaps the ruler %v or the picture %v", tt.name, tt.got, ruler, picture)
		}
	}
}

func TestRulerFadesInOnceTheTraysAreOpen(t *testing.T) {
	// The fade takes 6 ticks, 100 ms, and starts once the trays are at rest.
	const fadeTicks = 6
	g, _ := newTrayGame(t, 500, 100)
	g.ToggleDebugger()

	steps := []struct {
		ticks int // more ticks run
		want  float32
	}{
		{traySlideTicks, 0}, // the trays have just come to rest
		{fadeTicks / 2, 0.5},
		{fadeTicks / 2, 1},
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
