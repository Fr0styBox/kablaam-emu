package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// More Mask values for the scrolling rows: sprites shown and the background
// hidden (bit 4 alone), and every bit but the two that turn rendering on.
const (
	maskSprites     = 0x10
	maskNoRendering = 0xE7
)

func TestCoarseXIncrement(t *testing.T) {
	tests := []drawTest{
		{
			// V $7BFE: fine Y 7, nametable 2, coarse Y 31, coarse X 30. Only
			// coarse X should move.
			name: "Dot 8 increments coarse X 30 to 31, leaving V's other bits ($7BFE to $7BFF)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      8,
				Mask:     maskBackground,
				V:        0x7BFE,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x7BFF
			},
		},
		{
			// Nametable 2 is bottom-left; its right-hand neighbour is 3.
			name: "coarse X 31 wraps to 0 and switches to the right nametable ($7BFF to $7FE0)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      8,
				Mask:     maskBackground,
				V:        0x7BFF,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x7FE0
			},
		},
		{
			// Walking right from nametable 3 comes back to 2, keeping bit 11.
			name: "coarse X 31 in nametable 3 wraps to nametable 2 ($7FFF to $7BE0)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      8,
				Mask:     maskBackground,
				V:        0x7FFF,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x7BE0
			},
		},
		{
			name: "Dots 5-7 leave V alone",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      5,
				Mask:     maskBackground,
				V:        0x0005,
			},
			dots: 3,
			want: func(p *ppu.PPU) { p.Dot = 8 },
		},
		{
			name: "Dots 6-8, a 3-Dot step past Dot 8, increment once",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      6,
				Mask:     maskBackground,
				V:        0x0005,
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0006
			},
		},
		{
			// Dots 8, 16, ..., 248: 31 increments. V $30E1 is fine Y 3,
			// coarse Y 7, coarse X 1, so coarse X passes 31 once, wrapping
			// to 0 in nametable 1.
			name: "Dots 1-255 increment 31 times, every 8 Dots (coarse X 1 wraps to 0 in nametable 1)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      1,
				Mask:     maskBackground,
				V:        0x30E1,
			},
			dots: 255,
			want: func(p *ppu.PPU) {
				p.Dot = 256
				p.V = 0x34E0
			},
		},
		{
			// Dots 264, 272, ..., 320 fetch sprites, not background tiles.
			name: "Dots 258-327 leave V alone",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      258,
				Mask:     maskBackground,
				V:        0x0005,
			},
			dots: 70,
			want: func(p *ppu.PPU) { p.Dot = 328 },
		},
		{
			// The next Scanline's first two tiles, fetched at the end of this
			// one. The Advance stops before Scanline 6's Dot 0, so nothing
			// draws. V $2043 is fine Y 2, coarse Y 2, coarse X 3.
			name: "Dots 320-340 increment twice, at 328 and 336 (coarse X 3 to 5)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      320,
				Mask:     maskBackground,
				V:        0x2043,
			},
			dots: 21,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 6, 0
				p.V = 0x2045
			},
		},
		{
			name: "Mask bit 4 alone (sprites) increments too",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      8,
				Mask:     maskSprites,
				V:        0x0010,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0011
			},
		},
		{
			name: "rendering off (Mask $E7) leaves V alone",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      8,
				Mask:     maskNoRendering,
				V:        0x0010,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 9 },
		},
		{
			name: "Scanline 239 increments",
			start: ppu.PPU{
				Scanline: 239,
				Dot:      8,
				Mask:     maskBackground,
				V:        0x0011,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0012
			},
		},
		{
			name: "Scanline 240 leaves V alone",
			start: ppu.PPU{
				Scanline: 240,
				Dot:      8,
				Mask:     maskBackground,
				V:        0x0011,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 9 },
		},
		{
			// From Scanline 240 Dot 0 to Scanline 261 Dot 0, crossing the
			// start of vblank, which sets VBlank.
			name: "Scanlines 240-260, run whole, leave V alone",
			start: ppu.PPU{
				Scanline: 240,
				Mask:     maskBackground,
				V:        0x0011,
			},
			dots: 341 * 21,
			want: func(p *ppu.PPU) {
				p.Scanline = 261
				p.VBlank = true
			},
		},
		{
			name: "the pre-render line increments",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      8,
				Mask:     maskBackground,
				V:        0x0011,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0012
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}
