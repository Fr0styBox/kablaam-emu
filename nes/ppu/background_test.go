package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// The backdrop in these tests is Palette[0] = $21.
const backdrop = 0x21

func TestScanlineDraw(t *testing.T) {
	tests := []drawTest{
		{
			name: "running Dot 0 of Scanline 5 fills row 5 with the backdrop, overwriting stale pixels, and leaves row 6 stale",
			start: ppu.PPU{
				Scanline:    5,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
			},
		},
		{
			name: "stopping on Scanline 5 Dot 0 leaves row 5 undrawn",
			start: ppu.PPU{
				Scanline:    4,
				Dot:         340,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Scanline, p.Dot = 5, 0 },
		},
		{
			// Dot 340 and Scanline 5's Dots 0, 1 and 2: the Advance runs 2
			// Dots past the Scanline's start, as the CPU's 3-Dot steps can.
			name: "overshooting Scanline 5's start by 2 Dots draws row 5",
			start: ppu.PPU{
				Scanline:    4,
				Dot:         340,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 5, 3
				fillRow(&p.FrameBuffer, 5, backdrop)
			},
		},
		{
			name: "Scanline 239 draws row 239",
			start: ppu.PPU{
				Scanline:    239,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 239, backdrop)
			},
		},
		{
			name: "Scanline 240 draws nothing",
			start: ppu.PPU{
				Scanline:    239,
				Dot:         340,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 2,
			want: func(p *ppu.PPU) { p.Scanline, p.Dot = 240, 1 },
		},
		{
			name: "one Frame of Dots from Scanline 0 Dot 0 draws all 240 rows",
			start: ppu.PPU{
				Frame:       5,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 341 * 262,
			want: func(p *ppu.PPU) {
				p.Frame = 6
				for y := range p.FrameBuffer {
					fillRow(&p.FrameBuffer, y, backdrop)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}
