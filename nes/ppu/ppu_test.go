package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestAdvance(t *testing.T) {
	tests := []advanceTest{
		{
			name:  "one Dot moves Dot 10 to Dot 11 on the same Scanline",
			start: ppu.PPU{Scanline: 100, Dot: 10, Frame: 5},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 11 },
		},
		{
			name:  "three Dots move Dot 10 to Dot 13",
			start: ppu.PPU{Scanline: 100, Dot: 10, Frame: 5},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Dot = 13 },
		},
		{
			name:  "from Dot 340, one Dot moves to Dot 0 of the next Scanline, and Frame stays 5",
			start: ppu.PPU{Scanline: 100, Dot: 340, Frame: 5},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot = 101, 0 },
		},
		{
			name:  "from Dot 339, five Dots move to Dot 3 of the next Scanline",
			start: ppu.PPU{Scanline: 100, Dot: 339, Frame: 5},
			dots:  5,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot = 101, 3 },
		},
		{
			name:  "from Scanline 261 Dot 340, one Dot moves to Scanline 0 Dot 0 and Frame goes from 5 to 6",
			start: ppu.PPU{Scanline: 261, Dot: 340, Frame: 5},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.Frame = 0, 0, 6 },
		},
		{
			name:  "a wrap partway through one Advance counts the Frame",
			start: ppu.PPU{Scanline: 261, Dot: 338, Frame: 5},
			dots:  6,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.Frame = 0, 3, 6 },
		},
		{
			name:  "zero Dots changes nothing",
			start: ppu.PPU{Scanline: 100, Dot: 10, Frame: 5},
			dots:  0,
			want:  func(p *ppu.PPU) {},
		},
		{
			name:  "341×262 Dots from Scanline 0 Dot 0 return to Scanline 0 Dot 0, one Frame later",
			start: ppu.PPU{Frame: 5},
			dots:  341 * 262,
			want:  func(p *ppu.PPU) { p.Frame = 6 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAdvance(t, tt) })
	}
}
