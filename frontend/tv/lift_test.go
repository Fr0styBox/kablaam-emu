package tv_test

import (
	"image"
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// These tests check how the TV lifts away as the case opens (docs/design/ui.md,
// 4.7): the effects ease off, and the art grows to 106% as it fades.

func TestLiftEasesTheEffectsOff(t *testing.T) {
	set := tv.Settings{Effects: 80, Curve: 55, RoomLight: 70, Overscan: 40, Shape: tv.NESShape}
	tests := []struct {
		name              string
		amount            float64
		effects, overscan int
	}{
		{"in place", 0, 80, 40},
		{"a quarter lifted", 0.25, 60, 30},
		{"gone: the plain picture, all of it", 1, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := set
			want.Effects, want.Overscan = tt.effects, tt.overscan
			if got := tv.LiftedSettings(tv.Lift{Amount: tt.amount}, set); got != want {
				t.Errorf("settings = %+v, want %+v", got, want)
			}
		})
	}
}

func TestLiftGrowsTheArtRoundTheGlass(t *testing.T) {
	p := tv.Place(image.Pt(1920, 1080), tv.Default())
	// middle is the glass's centre, on the art at scale from (x, y).
	middle := func(scale, x, y float64) (float64, float64) {
		c := tv.Opening.Min.Add(tv.Opening.Max)
		return x + float64(c.X)/2*scale, y + float64(c.Y)/2*scale
	}
	wantX, wantY := middle(p.Scale, p.X, p.Y)
	for _, tt := range []struct{ amount, grown float64 }{{0, 1}, {0.5, 1.03}, {1, 1.06}} {
		scale, x, y := tv.LiftedArt(tv.Lift{Amount: tt.amount}, p)
		if got := scale / p.Scale; math.Abs(got-tt.grown) > 1e-9 {
			t.Errorf("lifted %v: the art is at %v of its scale, want %v", tt.amount, got, tt.grown)
		}
		// Glass is in whole pixels, so its centre is within one of the art's.
		if gotX, gotY := middle(scale, x, y); math.Abs(gotX-wantX) > 0.1 || math.Abs(gotY-wantY) > 0.1 {
			t.Errorf("lifted %v: the opening's centre is at (%.1f, %.1f), want it still at (%.1f, %.1f)", tt.amount, gotX, gotY, wantX, wantY)
		}
	}
}
