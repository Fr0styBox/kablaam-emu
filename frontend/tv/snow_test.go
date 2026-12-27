package tv_test

import (
	"bytes"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/palette"
)

// snowAt returns the snow at tick, as RGBA pixels.
func snowAt(tick uint64) []byte {
	pix := make([]byte, palette.Width*palette.Height*4) // RGBA
	tv.SnowPixels(pix, tick)
	return pix
}

func TestSnowIsMostlyDarkAndNeverBlackOrWhite(t *testing.T) {
	// The prototype's snow: blue from 18 to 168, squared so that most of it is
	// dark, and red and green a little under blue. Half of it is under a
	// quarter of the way up, which is 55.5.
	pix := snowAt(1)
	dark := 0
	for i := 0; i < len(pix); i += 4 {
		r, g, b, a := pix[i], pix[i+1], pix[i+2], pix[i+3]
		if b < 18 || b > 168 || r > g || g > b || a != 0xFF {
			t.Fatalf("pixel %d = %d, %d, %d, %d, want blue 18 to 168, red <= green <= blue, and opaque", i/4, r, g, b, a)
		}
		if b < 56 {
			dark++
		}
	}
	if share := float64(dark) / (palette.Width * palette.Height); share < 0.48 || share > 0.52 {
		t.Errorf("%.3f of the snow is in its darkest quarter, want about half", share)
	}
}

func TestSnowMovesByTheTick(t *testing.T) {
	if bytes.Equal(snowAt(1), snowAt(2)) {
		t.Error("ticks 1 and 2 have the same snow, want it to move")
	}
	if !bytes.Equal(snowAt(7), snowAt(7)) {
		t.Error("tick 7 has different snow each time, want the same, so a screenshot repeats")
	}
}

func TestReduceMotionStillsTheSnow(t *testing.T) {
	still := tv.Default()
	still.ReduceMotion = true
	if a, b := tv.SnowTick(still, 1), tv.SnowTick(still, 500); a != b {
		t.Errorf("SnowTick at ticks 1 and 500 = %d and %d, want the same with ReduceMotion", a, b)
	}
	if a, b := tv.SnowTick(tv.Default(), 1), tv.SnowTick(tv.Default(), 500); a == b {
		t.Errorf("SnowTick at ticks 1 and 500 = %d both times, want it to move", a)
	}
}
