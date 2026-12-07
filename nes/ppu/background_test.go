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

// Mask values for the background rows: show the background (bit 3) in the
// left 8 pixels too (bit 1).
const maskBackground = 0x0A

func TestBackgroundTiles(t *testing.T) {
	tests := []drawTest{
		{
			// V's coarse X 2 is two tiles past the first tile drawn, so the
			// row starts at tile 0 of the nametable. Tile 1 is the only
			// non-blank one: its pattern is at CHR $0010 (plane 0) and $0018
			// (plane 1).
			name: "pattern planes 0 $F0 and 1 $CC draw colours 3,3,1,1,2,2,0,0",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// The same tile, now in palette 2: attribute byte $23C0 (its
			// nametable byte $3C0) gives the top-left 2×2 tiles palette 2 in
			// bits 0-1. Palette 2 is entries $08-$0B, and its entry $08 holds
			// a colour no pixel should draw.
			name: "a colour 0 pixel in palette 2 draws Palette[0], not Palette[8]",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1, 0x3C0: 0x02},
				Palette:     [32]byte{0: backdrop, 8: 0x08, 9: 0x19, 10: 0x2A, 11: 0x3B},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x3B, 0x3B, 0x19, 0x19, 0x2A, 0x2A, backdrop, backdrop})
			},
		},
		{
			// Tile 1 at coarse X 0 as before, and tile 2 at coarse X 1: its
			// planes, $0F at CHR $0020 and $3C at $0028, draw colours
			// 0,0,2,2,3,3,1,1.
			name: "the nametable byte picks the tile: two adjacent tiles draw different patterns",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1, 1: 2},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0x0F, 0x28: 0x3C}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop,
					backdrop, backdrop, 0x22, 0x22, 0x33, 0x33, 0x11, 0x11,
				})
			},
		},
		// The rows below draw tile 1's $F0/$CC planes in palette 0, as the
		// first row did, from wherever V points. A decoy tile 2 of all
		// colour 3 ($FF/$FF at CHR $0020) sits where a wrong fetch would land.
		{
			// The decoy is the same pattern at $0010, in the $0000 table.
			name: "Ctrl bit 4 fetches patterns from $1000",
			start: ppu.PPU{
				Scanline:    5,
				Ctrl:        0x10,
				Mask:        maskBackground,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xFF, 0x18: 0xFF, 0x1010: 0xF0, 0x1018: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// V $5002: fine Y 5, so the planes are at $0015 and $001D. Row 0
			// holds the decoy.
			name: "fine Y 5 picks pattern row 5",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x5002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xFF, 0x18: 0xFF, 0x15: 0xF0, 0x1D: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// V $2002: fine Y 2, planes at $0012 and $001A. Rows 0 and 5
			// hold the decoy.
			name: "fine Y 2 picks pattern row 2",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x2002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{
				0x10: 0xFF, 0x18: 0xFF, 0x15: 0xFF, 0x1D: 0xFF,
				0x12: 0xF0, 0x1A: 0xCC,
			}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// V $02A2: coarse Y 21, so tile 1 is at nametable byte
			// 21×32 = $2A0. The decoy is in row 0.
			name: "coarse Y 21 picks nametable row 21",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x02A2,
				Nametables:  [2048]byte{0: 2, 0x2A0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0xFF, 0x28: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// V $0142: coarse Y 10, tile 1 at nametable byte 10×32 = $140.
			// The decoy is in rows 0 and 21.
			name: "coarse Y 10 picks row 10",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0142,
				Nametables:  [2048]byte{0: 2, 0x2A0: 2, 0x140: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0xFF, 0x28: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// V $0C02: nametable 3, $2C00. Vertical mirroring puts it in the
			// second KiB, so tile 1 is at Nametables[$400]; the decoy is in
			// the first.
			name: "V's nametable 3 under vertical mirroring reads the second KiB",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0C02,
				Nametables:  [2048]byte{0: 2, 0x400: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR:    [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0xFF, 0x28: 0xFF},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		{
			// V $0402: nametable 1, $2400. Horizontal mirroring puts it in
			// the first KiB, so tile 1 is at Nametables[0]; the decoy is in
			// the second.
			name: "V's nametable 1 under horizontal mirroring reads the first KiB",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0402,
				Nametables:  [2048]byte{0: 1, 0x400: 2},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR:    [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0xFF, 0x28: 0xFF},
				Mirror: ppu.Horizontal,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop})
			},
		},
		// The attribute rows draw tile 1 in coarse X 0-7, and each palette's
		// entries hold their own index ($05-$07 for palette 1), so a pixel
		// names the entry it came from. Entries $04, $08 and $0C hold $30,
		// which no pixel should draw.
		{
			// Coarse Y 0, the top half of attribute row 0. Byte $3C0 is
			// $ED: palette 1 top-left, 3 top-right, and 2 and 3 in the
			// bottom quadrants, which this row mustn't use. Byte $3C1 is $C2:
			// palette 2 top-left, 0 top-right, 3 bottom-right.
			name: "the attribute byte's top quadrants give the palettes of tiles in the top half of an attribute cell",
			start: ppu.PPU{
				Scanline:   5,
				Mask:       maskBackground,
				V:          0x0002,
				Nametables: [2048]byte{0: 1, 1: 1, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1, 7: 1, 0x3C0: 0xED, 0x3C1: 0xC2},
				Palette: [32]byte{
					backdrop, 0x01, 0x02, 0x03,
					0x30, 0x05, 0x06, 0x07,
					0x30, 0x09, 0x0A, 0x0B,
					0x30, 0x0D, 0x0E, 0x0F,
				},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop, // palette 1
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop,
					0x0F, 0x0F, 0x0D, 0x0D, 0x0E, 0x0E, backdrop, backdrop, // palette 3
					0x0F, 0x0F, 0x0D, 0x0D, 0x0E, 0x0E, backdrop, backdrop,
					0x0B, 0x0B, 0x09, 0x09, 0x0A, 0x0A, backdrop, backdrop, // palette 2
					0x0B, 0x0B, 0x09, 0x09, 0x0A, 0x0A, backdrop, backdrop,
					0x03, 0x03, 0x01, 0x01, 0x02, 0x02, backdrop, backdrop, // palette 0
					0x03, 0x03, 0x01, 0x01, 0x02, 0x02, backdrop, backdrop,
				})
			},
		},
		{
			// V $0042: coarse Y 2, the bottom half of attribute row 0, so
			// tile 1 is in nametable bytes $40-$47. Byte $3C0 is $6F: palette
			// 2 bottom-left, 1 bottom-right, and 3 in both top quadrants,
			// which this row mustn't use. Byte $3C1 is $90: palette 1
			// bottom-left, 2 bottom-right.
			name: "the bottom quadrants apply where coarse Y bit 1 is set",
			start: ppu.PPU{
				Scanline: 5,
				Mask:     maskBackground,
				V:        0x0042,
				Nametables: [2048]byte{
					0x40: 1, 0x41: 1, 0x42: 1, 0x43: 1, 0x44: 1, 0x45: 1, 0x46: 1, 0x47: 1,
					0x3C0: 0x6F, 0x3C1: 0x90,
				},
				Palette: [32]byte{
					backdrop, 0x01, 0x02, 0x03,
					0x30, 0x05, 0x06, 0x07,
					0x30, 0x09, 0x0A, 0x0B,
					0x30, 0x0D, 0x0E, 0x0F,
				},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x0B, 0x0B, 0x09, 0x09, 0x0A, 0x0A, backdrop, backdrop, // palette 2
					0x0B, 0x0B, 0x09, 0x09, 0x0A, 0x0A, backdrop, backdrop,
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop, // palette 1
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop,
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop, // palette 1
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop,
					0x0B, 0x0B, 0x09, 0x09, 0x0A, 0x0A, backdrop, backdrop, // palette 2
					0x0B, 0x0B, 0x09, 0x09, 0x0A, 0x0A, backdrop, backdrop,
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

func TestBackgroundScroll(t *testing.T) {
	tests := []drawTest{
		{
			// V's coarse X 12, so the row starts at coarse X 10: tile 1
			// ($F0/$CC) there and tile 2 ($0F/$3C) at 11. Tile 3, all
			// colour 3 ($FF/$FF), sits at 12, where a draw starting at V
			// would begin, and at 9, where a draw 3 back would. Vertical
			// mirroring keeps nametable 1, where the row ends, blank: under
			// horizontal it would repeat nametable 0 and draw tile 3 again.
			name: "the first tile drawn is the one 2 before V's coarse X",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x000C,
				Nametables:  [2048]byte{9: 3, 10: 1, 11: 2, 12: 3},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR: [0x2000]byte{
					0x10: 0xF0, 0x18: 0xCC,
					0x20: 0x0F, 0x28: 0x3C,
					0x30: 0xFF, 0x38: 0xFF,
				},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x33, 0x33, 0x11, 0x11, 0x22, 0x22, backdrop, backdrop, // tile 1, coarse X 10
					backdrop, backdrop, 0x22, 0x22, 0x33, 0x33, 0x11, 0x11, // tile 2, coarse X 11
					0x33, 0x33, 0x33, 0x33, 0x33, 0x33, 0x33, 0x33, // tile 3, coarse X 12
				})
			},
		},
		{
			// V $0400: nametable 1, coarse X 0, so the row starts back in
			// nametable 0 at coarse X 30. Under vertical mirroring nametable
			// 0 is the first KiB and nametable 1 the second. Tiles 1 and 2
			// are at nametable 0's coarse X 30 and 31, in palette 1 from
			// attribute byte $3C7 (top-right, $04); tile 3 is at nametable
			// 1's coarse X 0, in palette 0. Nametable 1's coarse X 30 and 31
			// hold tile 3 as a decoy, with palette 2 from its byte $7C7.
			name: "V's coarse X 0 in nametable 1 starts at coarse X 30 of nametable 0",
			start: ppu.PPU{
				Scanline: 5,
				Mask:     maskBackground,
				V:        0x0400,
				Nametables: [2048]byte{
					30: 1, 31: 2, 0x3C7: 0x04,
					0x400: 3, 0x41E: 3, 0x41F: 3, 0x7C7: 0x08,
				},
				Palette: [32]byte{
					backdrop, 0x01, 0x02, 0x03,
					0x30, 0x05, 0x06, 0x07,
					0x30, 0x09, 0x0A, 0x0B,
				},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR: [0x2000]byte{
					0x10: 0xF0, 0x18: 0xCC,
					0x20: 0x0F, 0x28: 0x3C,
					0x30: 0xFF, 0x38: 0xFF,
				},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop, // tile 1, nametable 0 coarse X 30
					backdrop, backdrop, 0x06, 0x06, 0x07, 0x07, 0x05, 0x05, // tile 2, nametable 0 coarse X 31
					0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, // tile 3, nametable 1 coarse X 0
				})
			},
		},
		// The fine X rows start at nametable 0's coarse X 0: tile 1
		// (colours 3,3,1,1,2,2,0,0) there, tile 2 (0,0,2,2,3,3,1,1) at
		// coarse X 1, blank tiles to coarse X 31, and tile 1 again at
		// nametable 1's coarse X 0, the 33rd tile.
		{
			name: "fine X 5 drops the first 5 pixels and draws 5 of a 33rd tile",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0002,
				X:           5,
				Nametables:  [2048]byte{0: 1, 1: 2, 0x400: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR:    [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0x0F, 0x28: 0x3C},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x22, backdrop, backdrop, // tile 1's last 3 pixels
					backdrop, backdrop, 0x22, 0x22, 0x33, 0x33, 0x11, 0x11, // tile 2
				})
				copy(p.FrameBuffer[5][251:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22}) // the 33rd tile's first 5
			},
		},
		{
			name: "fine X 2 drops 2",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        maskBackground,
				V:           0x0002,
				X:           2,
				Nametables:  [2048]byte{0: 1, 1: 2, 0x400: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR:    [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0x0F, 0x28: 0x3C},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][:], []uint16{
					0x11, 0x11, 0x22, 0x22, backdrop, backdrop, // tile 1's last 6 pixels
					backdrop, backdrop, 0x22, 0x22, 0x33, 0x33, 0x11, 0x11, // tile 2
				})
				copy(p.FrameBuffer[5][254:], []uint16{0x33, 0x33}) // the 33rd tile's first 2
			},
		},
		{
			// V $0014: coarse X 20, so the row starts at nametable 0's coarse
			// X 18 and crosses into nametable 1 at its 15th tile, pixel 112.
			// Vertical mirroring keeps the two apart. Nametable 0's coarse X
			// 31 is tile 1 in palette 1 (byte $3C7, top-right, $04);
			// nametable 1's coarse X 0 is tile 2 in palette 2 (byte $7C0,
			// top-left, $02). Nametable 0's coarse X 0 holds tile 3 in
			// palette 3 ($3C0 = $03), where a wrap that kept the nametable
			// would land.
			name: "tiles past coarse X 31 come from the next horizontal nametable, attributes included",
			start: ppu.PPU{
				Scanline: 5,
				Mask:     maskBackground,
				V:        0x0014,
				Nametables: [2048]byte{
					0: 3, 31: 1, 0x3C0: 0x03, 0x3C7: 0x04,
					0x400: 2, 0x7C0: 0x02,
				},
				Palette: [32]byte{
					backdrop, 0x01, 0x02, 0x03,
					0x30, 0x05, 0x06, 0x07,
					0x30, 0x09, 0x0A, 0x0B,
					0x30, 0x0D, 0x0E, 0x0F,
				},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR: [0x2000]byte{
					0x10: 0xF0, 0x18: 0xCC,
					0x20: 0x0F, 0x28: 0x3C,
					0x30: 0xFF, 0x38: 0xFF,
				},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][104:], []uint16{
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop, // tile 1, nametable 0 coarse X 31
					backdrop, backdrop, 0x0A, 0x0A, 0x0B, 0x0B, 0x09, 0x09, // tile 2, nametable 1 coarse X 0
				})
			},
		},
		{
			// V $0C14: nametable 3, coarse X 20, so the row crosses from
			// nametable 3's coarse X 31 to nametable 2's coarse X 0 at pixel
			// 112. Horizontal mirroring puts nametables 2 and 3 in the second
			// KiB and 0 and 1 in the first, which holds the decoy: tile 3 in
			// palette 3 at coarse X 0. Nametable 3's coarse X 31 is tile 1
			// in palette 1 (its byte $3C7, top-right, $04); nametable 2's
			// coarse X 0 is tile 2 in palette 2 (byte $3C0, top-left, $02).
			name: "walking right from nametable 3 wraps to nametable 2, not 0",
			start: ppu.PPU{
				Scanline: 5,
				Mask:     maskBackground,
				V:        0x0C14,
				Nametables: [2048]byte{
					0: 3, 0x3C0: 0x03,
					0x41F: 1, 0x7C7: 0x04,
					0x400: 2, 0x7C0: 0x02,
				},
				Palette: [32]byte{
					backdrop, 0x01, 0x02, 0x03,
					0x30, 0x05, 0x06, 0x07,
					0x30, 0x09, 0x0A, 0x0B,
					0x30, 0x0D, 0x0E, 0x0F,
				},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR: [0x2000]byte{
					0x10: 0xF0, 0x18: 0xCC,
					0x20: 0x0F, 0x28: 0x3C,
					0x30: 0xFF, 0x38: 0xFF,
				},
				Mirror: ppu.Horizontal,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][104:], []uint16{
					0x07, 0x07, 0x05, 0x05, 0x06, 0x06, backdrop, backdrop, // tile 1, nametable 3 coarse X 31
					backdrop, backdrop, 0x0A, 0x0A, 0x0B, 0x0B, 0x09, 0x09, // tile 2, nametable 2 coarse X 0
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

func TestBackgroundMask(t *testing.T) {
	tests := []drawTest{
		{
			// Tile 1 at the start of the row would draw colours if the
			// background were shown. Mask $02 sets only the left-column bit,
			// which alone doesn't show the background.
			name: "background off draws the backdrop",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        0x02,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
			},
		},
		{
			// Mask $16: sprites shown (bit 4), in the left column too (bits 1
			// and 2), so rendering is on, but the background (bit 3) isn't.
			name: "sprites shown with the background off still draw the backdrop",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        0x16,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
			},
		},
		{
			// Mask $08: the background shown, but not in the left 8 pixels.
			// Tile 1 fills pixels 0-7 and tile 2 pixels 8-15.
			name: "Mask bit 1 clear draws the backdrop in pixels 0-7",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        0x08,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1, 1: 2},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0x0F, 0x28: 0x3C}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][8:], []uint16{backdrop, backdrop, 0x22, 0x22, 0x33, 0x33, 0x11, 0x11})
			},
		},
		{
			// Fine X 3 puts tile 1's last 5 pixels at 0-4 and tile 2 at
			// 5-12, so the clip ends 3 pixels into tile 2: pixel 7 would be
			// its colour 2 if the clip followed the first tile instead, and
			// pixel 8 is its 4th pixel, colour 2. Vertical mirroring keeps
			// the 33rd tile, nametable 1's coarse X 0, blank.
			name: "with fine X 3 and bit 1 clear, the backdrop covers exactly pixels 0-7",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        0x08,
				V:           0x0002,
				X:           3,
				Nametables:  [2048]byte{0: 1, 1: 2},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{
				CHR:    [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0x0F, 0x28: 0x3C},
				Mirror: ppu.Vertical,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, backdrop)
				copy(p.FrameBuffer[5][8:], []uint16{0x22, 0x33, 0x33, 0x11, 0x11}) // tile 2's pixels 3-7
			},
		},
		{
			// Mask $A0: emphasis bits 5 and 7, the background off. Each
			// pixel is the backdrop $21 with Mask bits 5-7 (%101) in bits 6-8:
			// $21 | $140 = $161. The stale pixels have all three emphasis
			// bits set, so a pixel that kept bit 7 (Mask bit 6) fails.
			name: "emphasis bits 5 and 7 go into every backdrop pixel, replacing stale emphasis bits",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        0xA0,
				Palette:     [32]byte{0: backdrop},
				FrameBuffer: staleFrame(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, 0x161)
			},
		},
		{
			// Mask $4A: emphasis bit 6 with the background shown. Mask bits
			// 5-7 are %010, so every pixel gains $080: tile 1's $33, $11 and
			// $22 become $B3, $91 and $A2, and the backdrop $21 becomes $A1.
			// The stale pixels' bits 6 and 8 must clear.
			name: "emphasis bit 6 goes into tile pixels",
			start: ppu.PPU{
				Scanline:    5,
				Mask:        0x4A,
				V:           0x0002,
				Nametables:  [2048]byte{0: 1},
				Palette:     [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33},
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 5, 0xA1)
				copy(p.FrameBuffer[5][:], []uint16{0xB3, 0xB3, 0x91, 0x91, 0xA2, 0xA2, 0xA1, 0xA1})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}
