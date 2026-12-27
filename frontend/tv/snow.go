package tv

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/palette"
)

// bytesPerPixel is an RGBA pixel's size.
const bytesPerPixel = 4

// The snow's brightness runs from snowDarkest to snowBrightest, and it is a
// little blue, as snow looks.
const (
	snowDarkest   = 18
	snowBrightest = 168
	snowRed       = 0.93 // of blue
	snowGreen     = 0.97 // of blue
)

// Snow is the picture of a channel with no signal, for Draw. It changes with
// each tick of the 60 Hz clock, unless s reduces motion, and a tick always has
// the same snow. The next call redraws the same image.
func (t *TV) Snow(s Settings, tick uint64) *ebiten.Image {
	if t.snow == nil {
		t.snow = ebiten.NewImage(palette.Width, palette.Height)
		t.snowPixels = make([]byte, palette.Width*palette.Height*bytesPerPixel)
	}
	snowPixels(t.snowPixels, snowTick(s, tick))
	t.snow.WritePixels(t.snowPixels)
	return t.snow
}

// snowTick is the tick whose snow shows at tick: always the same one with
// reduced motion, which leaves the snow still.
func snowTick(s Settings, tick uint64) uint64 {
	if s.ReduceMotion {
		return 0
	}
	return tick
}

// snowPixels fills pix, RGBA pixels, with tick's snow.
func snowPixels(pix []byte, tick uint64) {
	random := rand.New(rand.NewPCG(tick, 0))
	for i := 0; i < len(pix); i += bytesPerPixel {
		n := random.Float64()
		blue := snowDarkest + (snowBrightest-snowDarkest)*n*n // squared, so most of it is dark
		pix[i], pix[i+1], pix[i+2], pix[i+3] = byte(blue*snowRed), byte(blue*snowGreen), byte(blue), 0xFF
	}
}
