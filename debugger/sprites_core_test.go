package debugger_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// spriteNoiseCHR returns 8 KiB of CHR filled with a fixed pseudo-random
// pattern: every tile different, using all four colours, and different
// under each flip. So a preview that reads the wrong tile, table or row, or
// flips the wrong way, draws different pixels from the Core's.
func spriteNoiseCHR() []byte {
	chr := make([]byte, 0x2000)
	x := uint32(1)
	for i := range chr {
		// A linear congruential generator: cheap, and the same every run.
		x = x*1664525 + 1013904223
		chr[i] = byte(x >> 24)
	}
	return chr
}

// TestDrawSpriteMatchesCore checks that the Sprites panel's preview of a
// sprite is what the PPU draws for it. Each case puts one sprite in OAM,
// with the background off so it's drawn over the backdrop, runs the PPU for
// a Frame, and compares the sprite's box in FrameBuffer with DrawSprite's
// preview, where the preview's transparent pixels show the backdrop.
func TestDrawSpriteMatchesCore(t *testing.T) {
	const (
		maskSprites = 0x14      // Mask: sprites on, left column shown; the background off
		frameDots   = 262 * 341 // a Frame: 262 Scanlines of 341 Dots
		spriteX     = 100
		spriteY     = 50 // the PPU draws a sprite from Scanline Y+1
	)
	tests := []struct {
		name       string
		ctrl       byte
		height     int // the rows compared, set here rather than by SpriteHeight, the code under test
		sprite     int
		tile       byte
		attributes byte
	}{
		{name: "8x8, sprite palette 0", height: 8, tile: 0x01, attributes: 0x00},
		{name: "8x8, tiles at $1000", ctrl: 0x08, height: 8, tile: 0x01, attributes: 0x00},
		{name: "8x8, flipped left to right, sprite palette 1", height: 8, tile: 0x02, attributes: 0x41},
		{name: "8x8, flipped top to bottom, sprite palette 2, tiles at $1000", ctrl: 0x08, height: 8, tile: 0x03, attributes: 0x82},
		{name: "8x8, both flips, sprite palette 3", height: 8, tile: 0xFE, attributes: 0xC3},
		{name: "8x8, behind the background, which is transparent", height: 8, tile: 0x05, attributes: 0x20},
		{name: "8x8, a later sprite", height: 8, sprite: 37, tile: 0x06, attributes: 0x01},
		{name: "8x16, even tile: tiles at $0000", ctrl: 0x20, height: 16, tile: 0x04, attributes: 0x00},
		{name: "8x16, odd tile: tiles at $1000, flipped left to right", ctrl: 0x20, height: 16, tile: 0x07, attributes: 0x41},
		{name: "8x16, flipped top to bottom", ctrl: 0x20, height: 16, tile: 0x0A, attributes: 0x82},
		{name: "8x16, both flips, Ctrl bit 3 ignored", ctrl: 0x28, height: 16, tile: 0x0C, attributes: 0xC3},
		{name: "8x16, odd tile, both flips, sprite palette 1", ctrl: 0x20, height: 16, tile: 0xFF, attributes: 0xC1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newViewConsole(spriteNoiseCHR(), cartridge.Horizontal)
			c.PPU.Ctrl = tt.ctrl
			c.PPU.Mask = maskSprites
			// Every other sprite sits at Y $FF, below the screen.
			for i := range c.PPU.OAM {
				c.PPU.OAM[i] = 0xFF
			}
			copy(c.PPU.OAM[tt.sprite*4:], []byte{spriteY, tt.tile, tt.attributes, spriteX})

			c.PPU.Advance(frameDots)

			// Rows DrawSprite leaves undrawn stay transparent, so a preview
			// that stops short shows the backdrop where the Core drew.
			preview := image.NewRGBA(image.Rect(0, 0, debugger.SpriteWidth, tt.height))
			debugger.DrawSprite(preview, &c.PPU, tt.sprite, image.Point{})

			opaque := 0
			for y := range tt.height {
				for x := range debugger.SpriteWidth {
					got := preview.RGBAAt(x, y)
					if got != transparent {
						opaque++
					} else {
						got = backdrop
					}
					core := c.PPU.FrameBuffer[spriteY+1+y][spriteX+x]
					if want := palette.RGBA(core); got != want {
						t.Errorf("sprite pixel (%d, %d): preview %v, Core %v (colour $%02X)", x, y, got, want, core)
					}
				}
			}
			// A sprite that's all colour 0 would match anything blank.
			if opaque == 0 {
				t.Errorf("the preview has no opaque pixels, so the comparison proves nothing")
			}
		})
	}
}
