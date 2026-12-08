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
		{
			// Starting from 1000, not 0, so setting Dots to the Advance's
			// count instead of adding it fails.
			name:  "Advance adds its Dots to Dots",
			start: ppu.PPU{Scanline: 100, Dot: 10, Frame: 5, Dots: 1000},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Dot, p.Dots = 13, 1003 },
		},
		{
			// 89342 is one Frame's 341×262 Dots: a count that resets with the
			// Frame would end at 0 or 1 instead.
			name:  "Dots keeps counting across a Frame wrap",
			start: ppu.PPU{Scanline: 261, Dot: 340, Frame: 5, Dots: 89341},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.Frame, p.Dots = 0, 0, 6, 89342 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAdvance(t, tt) })
	}
}

// TestOddFrameSkip pins the odd-frame Dot skip: on an odd Frame, while
// rendering is on, the pre-render line skips Dot 339, so that Frame is one
// Dot short. Frame counts completed Frames, so Frame 0 is even.
func TestOddFrameSkip(t *testing.T) {
	tests := []advanceTest{
		{
			// One Dot runs (Dot 338), so Dots grows by 1, not 2.
			name:  "on an odd Frame with the background on, one Dot from Scanline 261 Dot 338 moves to Dot 340",
			start: ppu.PPU{Scanline: 261, Dot: 338, Frame: 5, Mask: 0x08},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 340 },
		},
		{
			// Three Dots run (337, 338, 340): one CPU cycle's worth, crossing
			// both the skip and the Frame wrap.
			name:  "on an odd Frame with only sprites on, three Dots from Scanline 261 Dot 337 move to Scanline 0 Dot 0 of the next Frame",
			start: ppu.PPU{Scanline: 261, Dot: 337, Frame: 7, Mask: 0x10},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.Frame = 0, 0, 8 },
		},
		{
			name:  "on an even Frame with rendering on, three Dots from Scanline 261 Dot 337 move to Dot 340",
			start: ppu.PPU{Scanline: 261, Dot: 337, Frame: 6, Mask: 0x18},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Dot = 340 },
		},
		{
			// $E7 sets every Mask bit but the two rendering bits, so a skip
			// gated on Mask being non-zero fails.
			name:  "on an odd Frame with rendering off, one Dot from Scanline 261 Dot 338 moves to Dot 339",
			start: ppu.PPU{Scanline: 261, Dot: 338, Frame: 5, Mask: 0xE7},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 339 },
		},
		{
			name:  "on an odd Frame with rendering on, one Dot from Scanline 260 Dot 338 moves to Dot 339",
			start: ppu.PPU{Scanline: 260, Dot: 338, Frame: 5, Mask: 0x08},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 339 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAdvance(t, tt) })
	}
}

func TestVBlank(t *testing.T) {
	tests := []advanceTest{
		{
			name:  "running Scanline 241 Dot 0 leaves vblank clear",
			start: ppu.PPU{Scanline: 241, Dot: 0},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 1 },
		},
		{
			name:  "running Scanline 241 Dot 1 sets vblank",
			start: ppu.PPU{Scanline: 241, Dot: 1},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot, p.VBlank = 2, true },
		},
		{
			name:  "three Dots from Scanline 240 Dot 340 set vblank",
			start: ppu.PPU{Scanline: 240, Dot: 340},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.VBlank = 241, 2, true },
		},
		{
			name:  "vblank stays set through Scanlines 242–260",
			start: ppu.PPU{Scanline: 250, Dot: 100, VBlank: true},
			dots:  341 * 5,
			want:  func(p *ppu.PPU) { p.Scanline = 255 },
		},
		{
			name:  "running Scanline 261 Dot 0 leaves vblank set",
			start: ppu.PPU{Scanline: 261, Dot: 0, VBlank: true},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 1 },
		},
		{
			name:  "running Scanline 261 Dot 1 clears vblank",
			start: ppu.PPU{Scanline: 261, Dot: 1, VBlank: true},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot, p.VBlank = 2, false },
		},
		{
			name:  "vblank cleared during vblank stays clear",
			start: ppu.PPU{Scanline: 250, Dot: 100, VBlank: false},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 101 },
		},
		{
			// 1542 Dots = 514 CPU cycles × 3: 4 Scanlines and 178 Dots.
			name:  "a 1542-Dot Advance (an OAM DMA stall) that crosses Scanline 241 Dot 1 sets vblank",
			start: ppu.PPU{Scanline: 237, Dot: 0},
			dots:  1542,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.VBlank = 241, 178, true },
		},
		{
			// 7171 Dots = 21 Scanlines and 10 Dots.
			name:  "one Advance that crosses both Scanline 241 Dot 1 and Scanline 261 Dot 1 ends with vblank clear",
			start: ppu.PPU{Scanline: 240, Dot: 0},
			dots:  7171,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot = 261, 10 },
		},
		{
			// 1542 Dots = 4 Scanlines and 178 Dots, wrapping into the next Frame.
			name:  "a 1542-Dot Advance that crosses Scanline 261 Dot 1 clears vblank",
			start: ppu.PPU{Scanline: 258, Dot: 0, Frame: 5, VBlank: true},
			dots:  1542,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.Frame, p.VBlank = 0, 178, 6, false },
		},
		{
			name:  "three Dots from Scanline 241 Dot 0 set vblank",
			start: ppu.PPU{Scanline: 241, Dot: 0},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Dot, p.VBlank = 3, true },
		},
		{
			name:  "three Dots from Scanline 261 Dot 0 clear vblank",
			start: ppu.PPU{Scanline: 261, Dot: 0, VBlank: true},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Dot, p.VBlank = 3, false },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAdvance(t, tt) })
	}
}

// TestPowerOn pins the zero PPU as the power-on state: Scanline 0, Dot 0, so
// the first vblank comes after 241×341+1 Dots.
func TestPowerOn(t *testing.T) {
	tests := []advanceTest{
		{
			name:  "the zero PPU is still clear after 82,182 Dots",
			start: ppu.PPU{},
			dots:  82182,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot = 241, 1 },
		},
		{
			name:  "the zero PPU sets vblank after 82,183 Dots",
			start: ppu.PPU{},
			dots:  82183,
			want:  func(p *ppu.PPU) { p.Scanline, p.Dot, p.VBlank = 241, 2, true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAdvance(t, tt) })
	}
}
