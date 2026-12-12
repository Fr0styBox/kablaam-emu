package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// The rows run Dot 256 of a Scanline, where evaluation runs whole, with
// sprites alone shown (Mask $10) unless a row says otherwise. Dot 256 also
// steps coarse X and fine Y, so from V $0000 every such row ends with V
// $1001. A sprite is its 4 OAM bytes: Y, tile, attribute, X.
func TestSpriteEvaluation(t *testing.T) {
	tests := []drawTest{
		{
			// Sprite 3: Y $64 (100), tile $12, attribute $C1, X $34. Its
			// first Scanline is 101, so Scanline 100, which evaluates for
			// 101, keeps it. Sprite 3, not 0, so a copy from the start of
			// OAM fails.
			name: "Scanline 100 keeps the sprite at Y 100 in slot 0 and fills the other slots with $FF",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          oamWith(map[int][4]byte{3: {0x64, 0x12, 0xC1, 0x34}}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith([4]byte{0x64, 0x12, 0xC1, 0x34})
			},
		},
		{
			// An 8x8 sprite at Y is on Scanlines Y+1 to Y+8, so Scanline 100,
			// evaluating for 101, keeps Y 93 to 100. Sprites 0-3 sit at Y
			// 101 ($65), 100 ($64), 92 ($5C) and 93 ($5D): the two kept land
			// in OAM order, Y 100 first. Ctrl $DF sets every bit but bit 5,
			// the sprite height, so a check of the wrong bit sees 8x16 and
			// keeps Y 92 too.
			name: "8x8 (Ctrl $DF) keeps Y 100 and 93 in OAM order, not 92 or 101",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Ctrl:     0xDF,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0: {0x65, 0x01, 0x00, 0x10},
					1: {0x64, 0x02, 0x41, 0x20},
					2: {0x5C, 0x03, 0x82, 0x30},
					3: {0x5D, 0x04, 0xC3, 0x40},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x64, 0x02, 0x41, 0x20},
					[4]byte{0x5D, 0x04, 0xC3, 0x40},
				)
			},
		},
		{
			// An 8x16 sprite at Y is on Scanlines Y+1 to Y+16, so Scanline
			// 100 keeps Y 85 to 100. Sprites 0-3 sit at Y 84 ($54), 100
			// ($64), 101 ($65) and 85 ($55). Y 85 is out of an 8x8 sprite's
			// reach, so a height stuck at 8 drops it.
			name: "8x16 (Ctrl $20) keeps Y 85 and 100, not 84 or 101",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Ctrl:     0x20,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0: {0x54, 0x11, 0x00, 0x50},
					1: {0x64, 0x12, 0x41, 0x60},
					2: {0x65, 0x13, 0x82, 0x70},
					3: {0x55, 0x14, 0xC3, 0x80},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x64, 0x12, 0x41, 0x60},
					[4]byte{0x55, 0x14, 0xC3, 0x80},
				)
			},
		},
		{
			// Eight sprites in range, Y 93 to 100, at OAM 0, 5, 10, 20, 31,
			// 40, 50 and 63, the last sprite; the sprites between are off
			// screen. Each one's tile and X are its OAM index. Eight is the
			// limit, not past it, so SpriteOverflow stays clear.
			name: "exactly 8 in range, spread through OAM between sprites out of range, are all kept and leave SpriteOverflow clear",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0:  {0x64, 0, 0x00, 0},
					5:  {0x5D, 5, 0x01, 5},
					10: {0x60, 10, 0x02, 10},
					20: {0x63, 20, 0x03, 20},
					31: {0x5E, 31, 0x20, 31},
					40: {0x61, 40, 0x40, 40},
					50: {0x5F, 50, 0x80, 50},
					63: {0x62, 63, 0xE3, 63},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x64, 0, 0x00, 0},
					[4]byte{0x5D, 5, 0x01, 5},
					[4]byte{0x60, 10, 0x02, 10},
					[4]byte{0x63, 20, 0x03, 20},
					[4]byte{0x5E, 31, 0x20, 31},
					[4]byte{0x61, 40, 0x40, 40},
					[4]byte{0x5F, 50, 0x80, 50},
					[4]byte{0x62, 63, 0xE3, 63},
				)
			},
		},
		{
			// Eight in range at OAM 0, 2, ..., 14, then a ninth at 15 and a
			// tenth at 30, all at Y 96. The ninth directly follows the
			// eighth, where the hardware's buggy overflow check still reads
			// a Y byte (Deferred), so it agrees.
			name: "a ninth in range sets SpriteOverflow and isn't kept",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0:  {0x60, 0, 0, 0},
					2:  {0x60, 2, 0, 2},
					4:  {0x60, 4, 0, 4},
					6:  {0x60, 6, 0, 6},
					8:  {0x60, 8, 0, 8},
					10: {0x60, 10, 0, 10},
					12: {0x60, 12, 0, 12},
					14: {0x60, 14, 0, 14},
					15: {0x60, 15, 0, 15},
					30: {0x60, 30, 0, 30},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x60, 0, 0, 0},
					[4]byte{0x60, 2, 0, 2},
					[4]byte{0x60, 4, 0, 4},
					[4]byte{0x60, 6, 0, 6},
					[4]byte{0x60, 8, 0, 8},
					[4]byte{0x60, 10, 0, 10},
					[4]byte{0x60, 12, 0, 12},
					[4]byte{0x60, 14, 0, 14},
				)
				p.SpriteOverflow = true
			},
		},
		{
			// The last nine sprites, OAM 55-63, at Y 93 to 100 and 93 again:
			// which sprites make the ninth doesn't matter, and a loop that
			// stops short of sprite 63 misses it.
			name: "nine sprites at OAM 55-63 set SpriteOverflow",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					55: {0x5D, 55, 0, 55},
					56: {0x5E, 56, 0, 56},
					57: {0x5F, 57, 0, 57},
					58: {0x60, 58, 0, 58},
					59: {0x61, 59, 0, 59},
					60: {0x62, 60, 0, 60},
					61: {0x63, 61, 0, 61},
					62: {0x64, 62, 0, 62},
					63: {0x5D, 63, 0, 63},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x5D, 55, 0, 55},
					[4]byte{0x5E, 56, 0, 56},
					[4]byte{0x5F, 57, 0, 57},
					[4]byte{0x60, 58, 0, 58},
					[4]byte{0x61, 59, 0, 59},
					[4]byte{0x62, 60, 0, 60},
					[4]byte{0x63, 61, 0, 61},
					[4]byte{0x64, 62, 0, 62},
				)
				p.SpriteOverflow = true
			},
		},
		{
			// Y 88 ($58) is 12 Scanlines above 100: in an 8x16 sprite's
			// reach, out of an 8x8 one's.
			name: "8x16 nine sprites at Y 88 set SpriteOverflow",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Ctrl:     0x20,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0: {0x58, 0, 0, 0},
					1: {0x58, 1, 0, 1},
					2: {0x58, 2, 0, 2},
					3: {0x58, 3, 0, 3},
					4: {0x58, 4, 0, 4},
					5: {0x58, 5, 0, 5},
					6: {0x58, 6, 0, 6},
					7: {0x58, 7, 0, 7},
					8: {0x58, 8, 0, 8},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x58, 0, 0, 0},
					[4]byte{0x58, 1, 0, 1},
					[4]byte{0x58, 2, 0, 2},
					[4]byte{0x58, 3, 0, 3},
					[4]byte{0x58, 4, 0, 4},
					[4]byte{0x58, 5, 0, 5},
					[4]byte{0x58, 6, 0, 6},
					[4]byte{0x58, 7, 0, 7},
				)
				p.SpriteOverflow = true
			},
		},
		{
			// The flag is set once per Frame at most and only the pre-render
			// line clears it, so a line with exactly 8 leaves it as it was.
			name: "an evaluation finding 8 or fewer leaves SpriteOverflow set",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0: {0x61, 0, 0, 0},
					1: {0x61, 1, 0, 1},
					2: {0x61, 2, 0, 2},
					3: {0x61, 3, 0, 3},
					4: {0x61, 4, 0, 4},
					5: {0x61, 5, 0, 5},
					6: {0x61, 6, 0, 6},
					7: {0x61, 7, 0, 7},
				}),
				SecondaryOAM:   staleSecondaryOAM(),
				SpriteOverflow: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0x61, 0, 0, 0},
					[4]byte{0x61, 1, 0, 1},
					[4]byte{0x61, 2, 0, 2},
					[4]byte{0x61, 3, 0, 3},
					[4]byte{0x61, 4, 0, 4},
					[4]byte{0x61, 5, 0, 5},
					[4]byte{0x61, 6, 0, 6},
					[4]byte{0x61, 7, 0, 7},
				)
			},
		},
		{
			// The first Scanline that evaluates keeps a sprite for Scanline 1.
			name: "Scanline 0 keeps a sprite at Y 0",
			start: ppu.PPU{
				Scanline:     0,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          oamWith(map[int][4]byte{9: {0x00, 0x21, 0x02, 0x80}}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith([4]byte{0x00, 0x21, 0x02, 0x80})
			},
		},
		{
			// Y 255 plus a height wraps past 0 in a byte, so a check in
			// bytes can see every Y-255 sprite on Scanlines 0-7. All 64
			// sprites are at Y 255 here; sprite 0's other bytes stand out.
			name: "Scanline 0 doesn't keep a sprite at Y 255",
			start: ppu.PPU{
				Scanline:     0,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          oamWith(map[int][4]byte{0: {0xFF, 0x22, 0x03, 0x90}}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = emptySecondaryOAM()
			},
		},
		{
			// Y 239 ($EF) is on Scanline 240, which isn't drawn, but the
			// last visible Scanline evaluates for it.
			name: "Scanline 239 with nine sprites at Y 239 sets SpriteOverflow",
			start: ppu.PPU{
				Scanline: 239,
				Dot:      256,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0: {0xEF, 0, 0, 0},
					1: {0xEF, 1, 0, 1},
					2: {0xEF, 2, 0, 2},
					3: {0xEF, 3, 0, 3},
					4: {0xEF, 4, 0, 4},
					5: {0xEF, 5, 0, 5},
					6: {0xEF, 6, 0, 6},
					7: {0xEF, 7, 0, 7},
					8: {0xEF, 8, 0, 8},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith(
					[4]byte{0xEF, 0, 0, 0},
					[4]byte{0xEF, 1, 0, 1},
					[4]byte{0xEF, 2, 0, 2},
					[4]byte{0xEF, 3, 0, 3},
					[4]byte{0xEF, 4, 0, 4},
					[4]byte{0xEF, 5, 0, 5},
					[4]byte{0xEF, 6, 0, 6},
					[4]byte{0xEF, 7, 0, 7},
				)
				p.SpriteOverflow = true
			},
		},
		{
			// Y 240 ($F0) starts on Scanline 241: off screen.
			name: "Scanline 239 with nine sprites at Y 240 keeps none and leaves SpriteOverflow clear",
			start: ppu.PPU{
				Scanline:     239,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0xF0),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = emptySecondaryOAM()
			},
		},
		{
			// Scanline 240 doesn't fetch, so V stays too. Y 240 would be in
			// range if the line evaluated.
			name: "Scanline 240 doesn't evaluate",
			start: ppu.PPU{
				Scanline:     240,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0xF0),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 257 },
		},
		{
			// Nine sprites at Y 0, and the rest at Y 255: 260 is 5 Scanlines
			// past Y 255, and a Scanline taken as a byte, 260 to 4, is 4
			// past Y 0.
			name: "Scanline 260 doesn't evaluate",
			start: ppu.PPU{
				Scanline:     260,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0x00),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 257 },
		},
		{
			// The pre-render line fetches what Scanline 239 left, so its
			// sprite list stays. As for Scanline 260, both Y 255 (6 above
			// 261) and Y 0 (5 above 261 taken as a byte) would be in range.
			// V moves as on a visible line.
			name: "the pre-render line doesn't evaluate",
			start: ppu.PPU{
				Scanline:     261,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0x00),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
			},
		},
		{
			// From Scanline 240 Dot 0 to Scanline 261 Dot 0, crossing the
			// start of vblank. Y 245 ($F5) would be in range on Scanlines
			// 245-252.
			name: "Scanlines 240-260, run whole, evaluate nothing",
			start: ppu.PPU{
				Scanline:     240,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0xF5),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 341 * 21,
			want: func(p *ppu.PPU) {
				p.Scanline = 261
				p.VBlank = true
			},
		},
		{
			// Stops on Dot 256, not yet run. Coarse X steps on Dots 8-248:
			// 31 times.
			name: "Dots 1-255 don't evaluate",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          1,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0x64),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 255,
			want: func(p *ppu.PPU) {
				p.Dot = 256
				p.V = 0x001F
			},
		},
		{
			// Stops on Scanline 101's Dot 0, not yet run, so nothing draws.
			// Dot 257 copies T's coarse X, 0, and Dots 328 and 336 step it
			// to 2.
			name: "Dots 257-340 don't evaluate",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          257,
				Mask:         maskSprites,
				OAM:          nineSpritesAt(0x64),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 84,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 101, 0
				p.V = 0x0002
			},
		},
		{
			// Dots 254, 255 and 256: one CPU cycle's worth, ending past the
			// evaluation.
			name: "three Dots from Dot 254 evaluate on Dot 256",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          254,
				Mask:         maskSprites,
				OAM:          oamWith(map[int][4]byte{12: {0x5E, 0x31, 0x22, 0xA0}}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith([4]byte{0x5E, 0x31, 0x22, 0xA0})
			},
		},
		{
			// $E7 sets every Mask bit but the two rendering bits. Nothing
			// fetches, so V stays too.
			name: "rendering off (Mask $E7) doesn't evaluate",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          256,
				Mask:         maskNoRendering,
				OAM:          nineSpritesAt(0x64),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 257 },
		},
		{
			// Sprites hidden, the background shown: evaluation still runs,
			// as it does whenever rendering is on.
			name: "the background alone (Mask $08) evaluates",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          256,
				Mask:         0x08,
				OAM:          oamWith(map[int][4]byte{40: {0x5F, 0x41, 0x23, 0xB0}}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith([4]byte{0x5F, 0x41, 0x23, 0xB0})
			},
		},
		{
			// From Scanline 0 Dot 0 to Scanline 240 Dot 0. Nine sprites at
			// Y 50 ($32) overflow Scanlines 50-57; sprite 20, at Y 235
			// ($EB), is the only one Scanline 239 keeps. Each line draws the
			// backdrop, Palette[0] = 0, over a zero FrameBuffer, so the
			// picture stays as it was. V moves down 240 pixel rows, 30 rows
			// of tiles, into the nametable below (bit 11), and each line
			// ends at coarse X 2: $0802.
			name: "Scanlines 0-239, run whole, end with Scanline 239's sprites and keep an earlier line's overflow",
			start: ppu.PPU{
				Mask: maskSprites,
				OAM: oamWith(map[int][4]byte{
					0:  {0x32, 0, 0, 0},
					1:  {0x32, 1, 0, 1},
					2:  {0x32, 2, 0, 2},
					3:  {0x32, 3, 0, 3},
					4:  {0x32, 4, 0, 4},
					5:  {0x32, 5, 0, 5},
					6:  {0x32, 6, 0, 6},
					7:  {0x32, 7, 0, 7},
					8:  {0x32, 8, 0, 8},
					20: {0xEB, 0x51, 0x43, 0xC0},
				}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 341 * 240,
			want: func(p *ppu.PPU) {
				p.Scanline = 240
				p.V = 0x0802
				p.SecondaryOAM = secondaryOAMWith([4]byte{0xEB, 0x51, 0x43, 0xC0})
				p.SpriteOverflow = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// The overflow flag stays set until the pre-render line's Dot 1 clears it,
// as vblank is cleared. Evaluation sets it (TestSpriteEvaluation).
func TestSpriteOverflow(t *testing.T) {
	tests := []advanceTest{
		{
			name:  "running Scanline 261 Dot 0 leaves SpriteOverflow set",
			start: ppu.PPU{Scanline: 261, Dot: 0, SpriteOverflow: true},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot = 1 },
		},
		{
			name:  "running Scanline 261 Dot 1 clears SpriteOverflow",
			start: ppu.PPU{Scanline: 261, Dot: 1, SpriteOverflow: true},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot, p.SpriteOverflow = 2, false },
		},
		{
			// Dots 0, 1 and 2: one CPU cycle's worth, past the clear.
			name:  "three Dots from Scanline 261 Dot 0 clear SpriteOverflow",
			start: ppu.PPU{Scanline: 261, Dot: 0, SpriteOverflow: true},
			dots:  3,
			want:  func(p *ppu.PPU) { p.Dot, p.SpriteOverflow = 3, false },
		},
		{
			// $E7 sets every Mask bit but the two rendering bits: the clear
			// doesn't wait for rendering.
			name:  "with rendering off, running Scanline 261 Dot 1 still clears SpriteOverflow",
			start: ppu.PPU{Scanline: 261, Dot: 1, Mask: maskNoRendering, SpriteOverflow: true},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot, p.SpriteOverflow = 2, false },
		},
		{
			// The start of vblank sets VBlank and leaves the overflow flag.
			name:  "running Scanline 241 Dot 1 leaves SpriteOverflow set",
			start: ppu.PPU{Scanline: 241, Dot: 1, SpriteOverflow: true},
			dots:  1,
			want:  func(p *ppu.PPU) { p.Dot, p.VBlank = 2, true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAdvance(t, tt) })
	}
}
