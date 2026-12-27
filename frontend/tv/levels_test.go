package tv_test

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// These tests check what the shader is told. What it draws needs the GPU, and
// is checked by eye with kablaam -shot -display.

func near(got float32, want float64) bool { return math.Abs(float64(got)-want) < 0.0005 }

func TestEffectsScalesTheSixBelowIt(t *testing.T) {
	s := tv.Settings{Curve: 10, Scanlines: 20, Glow: 30, Shimmer: 40, Phosphor: 50, Glass: 60, Overscan: 100}
	tests := []struct {
		name    string
		effects int
		share   float64
	}{
		{"off, so every effect is", 0, 0},
		{"half", 50, 0.5},
		{"all", 100, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := s
			s.Effects = tt.effects
			l := tv.LevelsFor(tv.Place(image.Pt(1568, 994), s), s, 0)
			for _, e := range []struct {
				name string
				got  float32
				want float64
			}{
				{"Curve", l.Curve, 0.1 * tt.share}, {"Scanlines", l.Scanlines, 0.2 * tt.share},
				{"Glow", l.Glow, 0.3 * tt.share}, {"Shimmer", l.Shimmer, 0.4 * tt.share},
				{"Phosphor", l.Phosphor, 0.5 * tt.share}, {"Glass", l.Glass, 0.6 * tt.share},
			} {
				if !near(e.got, e.want) {
					t.Errorf("%s = %v, want %v", e.name, e.got, e.want)
				}
			}
			// Overscan isn't an effect: the frame hides the edge regardless.
			if !near(l.Overscan, 0.08) {
				t.Errorf("Overscan = %v, want 0.08, the most", l.Overscan)
			}
		})
	}
}

func TestShowsScanlines(t *testing.T) {
	// With no frame and no overscan, the picture's 240 rows fill the height.
	s := tv.Settings{Frame: tv.FrameNone}
	tests := []struct {
		screen image.Point
		want   bool
	}{
		{image.Pt(1568, 720), true},
		{image.Pt(1568, 481), true},
		{image.Pt(1568, 480), false}, // 2 pixels to a row
		{image.Pt(256, 240), false},
	}
	for _, tt := range tests {
		if got := tv.Place(tt.screen, s).ShowsScanlines(s); got != tt.want {
			t.Errorf("at %v: ShowsScanlines() = %t, want %t", tt.screen, got, tt.want)
		}
	}
}

func TestReduceMotionStillsTheShimmer(t *testing.T) {
	s := tv.Default()
	s.ReduceMotion = true
	l := tv.LevelsFor(tv.Place(image.Pt(1568, 994), s), s, 0)
	if l.Shimmer != 0 {
		t.Errorf("Shimmer = %v, want 0", l.Shimmer)
	}
	if !near(l.Scanlines, 0.45) {
		t.Errorf("Scanlines = %v, want 0.45 still: they don't move", l.Scanlines)
	}
}

func TestShapeReachesTheShader(t *testing.T) {
	tests := []struct {
		name        string
		shape       tv.Shape
		fill, width float64
	}{
		{"filling the glass", tv.FillGlass, 1, 1},
		{"the NES's shape, 833 of the glass's 905", tv.NESShape, 0, 833.0 / 905},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tv.Settings{Shape: tt.shape}
			l := tv.LevelsFor(tv.Place(image.Pt(1568, 994), s), s, 0)
			if !near(l.Fill, tt.fill) || !near(l.Width, tt.width) {
				t.Errorf("Fill, Width = %v, %v, want %v, %v", l.Fill, l.Width, tt.fill, tt.width)
			}
		})
	}
}

func TestRowsIsScreenPixelsPerNESRow(t *testing.T) {
	// The scanlines fade out by it: at 2 pixels a row they are gone.
	tests := []struct {
		name     string
		screen   image.Point
		overscan int
		want     float64
	}{
		{"3 pixels", image.Pt(960, 720), 0, 3},
		{"2 pixels", image.Pt(640, 480), 0, 2},
		{"overscan enlarges what is left, 720 for 84% of 240 rows", image.Pt(960, 720), 100, 720 / (240 * 0.84)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tv.Settings{Frame: tv.FrameNone, Overscan: tt.overscan}
			if l := tv.LevelsFor(tv.Place(tt.screen, s), s, 0); !near(l.Rows, tt.want) {
				t.Errorf("Rows = %v, want %v", l.Rows, tt.want)
			}
		})
	}
}

func TestShimmerComesRoundEvery14Seconds(t *testing.T) {
	// 14 s is two rolls of the band, and a whole number of the rows' drifts,
	// so starting again doesn't show.
	s := tv.Default()
	p := tv.Place(image.Pt(1568, 994), s)
	tests := []struct {
		name string
		tick uint64
		want float64
	}{
		{"the start", 0, 0},
		{"a second and a half in", 90, 1.5},
		{"the last tick", 839, 839.0 / 60},
		{"round again", 840, 0},
		{"a second in, after very many rounds", 840_000_000_060, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if l := tv.LevelsFor(p, s, tt.tick); !near(l.Time, tt.want) {
				t.Errorf("tick %d: Time = %v s, want %v", tt.tick, l.Time, tt.want)
			}
		})
	}
}

func TestOSDStaysInTheVisiblePicture(t *testing.T) {
	// The word's top right corner is 12 NES pixels in from the edges the
	// overscan leaves, in the 3x picture it is written on.
	tests := []struct {
		name     string
		overscan int
		want     image.Point
	}{
		{"no overscan", 0, image.Pt(768-36, 36)},
		{"the most, 8% of 768 and of 720 lost", 100, image.Pt(768-36-61, 36+58)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tv.OSDCorner(tv.Settings{Overscan: tt.overscan}); got != tt.want {
				t.Errorf("OSDCorner() at Overscan %d = %v, want %v", tt.overscan, got, tt.want)
			}
		})
	}
}

func TestShaderCompiles(t *testing.T) {
	if _, err := ebiten.NewShader(tv.ShaderSource); err != nil {
		t.Error(err)
	}
}
