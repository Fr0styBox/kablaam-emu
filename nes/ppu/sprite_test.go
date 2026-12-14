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
				p.SpriteZeroInRange = true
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
				p.SpriteZeroInRange = true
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
				p.SpriteZeroInRange = true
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
				p.SpriteZeroInRange = true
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
				p.SpriteZeroInRange = true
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
		{
			// OAM sprite 0 at Y 100 ($64) is on Scanline 101, so Scanline
			// 100 keeps it, in slot 0, and records that slot 0 is sprite 0.
			name: "Scanline 100 keeping OAM sprite 0 sets SpriteZeroInRange",
			start: ppu.PPU{
				Scanline:     100,
				Dot:          256,
				Mask:         maskSprites,
				OAM:          oamWith(map[int][4]byte{0: {0x64, 0x21, 0x02, 0x48}}),
				SecondaryOAM: staleSecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith([4]byte{0x64, 0x21, 0x02, 0x48})
				p.SpriteZeroInRange = true
			},
		},
		{
			// Sprite 0 at Y 80 ($50) is out of range; sprite 1, at Y 100,
			// fills slot 0 instead. The flag starts set, as an earlier
			// line's evaluation would leave it.
			name: "Scanline 100 with sprite 1 in slot 0 and sprite 0 out of range clears SpriteZeroInRange",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Mask:     maskSprites,
				OAM: oamWith(map[int][4]byte{
					0: {0x50, 0x21, 0x02, 0x48},
					1: {0x64, 0x33, 0x01, 0x70},
				}),
				SecondaryOAM:      staleSecondaryOAM(),
				SpriteZeroInRange: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1001
				p.SecondaryOAM = secondaryOAMWith([4]byte{0x64, 0x33, 0x01, 0x70})
				p.SpriteZeroInRange = false
			},
		},
		{
			// The same OAM as the row above, which clears the flag with
			// rendering on. With it off nothing is evaluated, so the flag
			// stays as an earlier line left it.
			name: "rendering off (Mask $E7) leaves SpriteZeroInRange set",
			start: ppu.PPU{
				Scanline: 100,
				Dot:      256,
				Mask:     maskNoRendering,
				OAM: oamWith(map[int][4]byte{
					0: {0x50, 0x21, 0x02, 0x48},
					1: {0x64, 0x33, 0x01, 0x70},
				}),
				SecondaryOAM:      staleSecondaryOAM(),
				SpriteZeroInRange: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 257 },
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

// The Mask value for the sprite drawing rows: sprites shown (bit 4) in the
// left 8 pixels too (bit 2), with the background hidden.
const maskSpritesLeft = 0x14

// The rows run Dot 0 of a visible Scanline, where it is drawn whole, with
// SecondaryOAM set as the previous Scanline's evaluation would leave it. A
// sprite at Y is on Scanlines Y+1 onwards, so on Scanline S it draws pattern
// row S-1-Y. A sprite is its 4 bytes: Y, tile, attribute, X.
func TestSpriteDraw(t *testing.T) {
	tests := []drawTest{
		{
			// Tile 1's row 0 is planes $F0 and $CC at CHR $0010 and $0018:
			// colours 3,3,1,1,2,2,0,0. Attribute $00 is palette 4, entries
			// $10-$13. Background palette 0 holds other colours, so a sprite
			// drawn in palette 0 fails. Colour 0 is transparent and the
			// background is hidden, so pixels 14-15 stay the backdrop.
			name: "slot 0's sprite at Y 10, X 8, on Scanline 11 draws its pattern row 0 in palette 4 at pixels 8-15",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Scanline 18 is the sprite's 8th and last line: pattern row 7,
			// planes $3C and $0F at CHR $0017 and $001F, colours
			// 0,0,1,1,3,3,2,2. Row 0 keeps its pattern from the row above, so
			// a draw of the wrong row shows different colours.
			name: "on Scanline 18 the same sprite draws its pattern row 7",
			start: ppu.PPU{
				Scanline:     18,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x17: 0x3C, 0x1F: 0x0F}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 18, backdrop)
				copy(p.FrameBuffer[18][8:], []uint16{backdrop, backdrop, 0x15, 0x15, 0x37, 0x37, 0x26, 0x26})
			},
		},
		{
			// Ctrl $08: tile 1 is at $1010 and $1018. The same tile at $0000
			// holds another pattern, $0F and $33, so a fetch from the wrong
			// table draws other colours.
			name: "Ctrl bit 3 set fetches 8x8 patterns from $1000",
			start: ppu.PPU{
				Scanline:     11,
				Ctrl:         0x08,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0x0F, 0x18: 0x33, 0x1010: 0xF0, 0x1018: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Ctrl $10: the background's table is $1000, the sprites' $0000.
			// $1000 holds the other pattern, so following the background's
			// bit draws other colours.
			name: "Ctrl bit 3 clear fetches from $0000 even with Ctrl bit 4 (background at $1000) set",
			start: ppu.PPU{
				Scanline:     11,
				Ctrl:         0x10,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x1010: 0x0F, 0x1018: 0x33}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Palette 5 is entries $14-$17. Palettes 4 and 6 hold other
			// colours, so dropping attribute bit 0, or reading it as bit 1,
			// draws them.
			name: "attribute $01 draws in palette 5",
			start: ppu.PPU{
				Scanline: 11,
				Mask:     maskSpritesLeft,
				Palette: [32]byte{
					0:    backdrop,
					0x11: 0x15, 0x12: 0x26, 0x13: 0x37,
					0x15: 0x05, 0x16: 0x16, 0x17: 0x27,
					0x19: 0x09, 0x1A: 0x1A, 0x1B: 0x2B,
				},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x01, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x27, 0x27, 0x05, 0x05, 0x16, 0x16, backdrop, backdrop})
			},
		},
		{
			// Palette 6 is entries $18-$1B, with palettes 4 and 5 holding
			// other colours.
			name: "attribute $02 draws in palette 6",
			start: ppu.PPU{
				Scanline: 11,
				Mask:     maskSpritesLeft,
				Palette: [32]byte{
					0:    backdrop,
					0x11: 0x15, 0x12: 0x26, 0x13: 0x37,
					0x15: 0x05, 0x16: 0x16, 0x17: 0x27,
					0x19: 0x09, 0x1A: 0x1A, 0x1B: 0x2B,
				},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x02, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x2B, 0x2B, 0x09, 0x09, 0x1A, 0x1A, backdrop, backdrop})
			},
		},
		{
			// Row 0's colours 3,3,1,1,2,2,0,0 mirrored: 0,0,2,2,1,1,3,3.
			// Attribute $40 is palette 4, so only the flip bit is set.
			name: "horizontal flip (attribute bit 6) draws the row right to left",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x40, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{backdrop, backdrop, 0x26, 0x26, 0x15, 0x15, 0x37, 0x37})
			},
		},
		{
			// Attribute $80 on Scanline 11, the sprite's first line: pattern
			// row 7, planes $3C and $0F, colours 0,0,1,1,3,3,2,2. Row 0 keeps
			// its pattern, so an unflipped draw shows other colours.
			name: "vertical flip (attribute bit 7) on the sprite's first line draws pattern row 7",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x80, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x17: 0x3C, 0x1F: 0x0F}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{backdrop, backdrop, 0x15, 0x15, 0x37, 0x37, 0x26, 0x26})
			},
		},
		{
			// Attribute $C0: row 7's colours 0,0,1,1,3,3,2,2 mirrored, so
			// 2,2,3,3,1,1,0,0.
			name: "both flips draw row 7 right to left",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0xC0, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x17: 0x3C, 0x1F: 0x0F}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x26, 0x26, 0x37, 0x37, 0x15, 0x15, backdrop, backdrop})
			},
		},
		{
			// Eight copies of the sprite, slot n at X 16n, so each slot's
			// pixels are apart from the others'.
			name: "all 8 slots draw, slot 7 included",
			start: ppu.PPU{
				Scanline: 11,
				Mask:     maskSpritesLeft,
				Palette:  [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith(
					[4]byte{10, 1, 0x00, 0}, [4]byte{10, 1, 0x00, 16},
					[4]byte{10, 1, 0x00, 32}, [4]byte{10, 1, 0x00, 48},
					[4]byte{10, 1, 0x00, 64}, [4]byte{10, 1, 0x00, 80},
					[4]byte{10, 1, 0x00, 96}, [4]byte{10, 1, 0x00, 112},
				),
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				for slot := range 8 {
					copy(p.FrameBuffer[11][16*slot:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26})
				}
			},
		},
		{
			// Every slot is $FF: Y 255, tile $FF, X 255. Tile $FF, at
			// $0FF0-$0FFF, is colour 3 in every row, so drawing an empty
			// slot puts a pixel at 255 or beyond.
			name: "an empty slot ($FF) draws nothing, even where tile $FF is opaque",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 0x1F: 0x3F},
				SecondaryOAM: emptySecondaryOAM(),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: opaqueTileFF()},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
			},
		},
		{
			// X $FC puts row 0's colours 3,3,1,1 at pixels 252-255. Its
			// other 4 pixels, colours 2,2,0,0, are off the screen; wrapped
			// round, they would put $26 at pixels 0 and 1.
			name: "a sprite at X $FC draws pixels 252-255 and nothing wraps to pixels 0-3",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 0xFC}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][252:], []uint16{0x37, 0x37, 0x15, 0x15})
			},
		},
		{
			// The pre-render line doesn't evaluate, so at Scanline 0's Dot 0
			// SecondaryOAM still holds what Scanline 239 found: here a
			// sprite at Y 239, for Scanline 240.
			name: "Scanline 0 draws no sprites even when SecondaryOAM holds one",
			start: ppu.PPU{
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{239, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 0, backdrop)
			},
		},
		{
			// Scanline 239, the last drawn, is the first line of a sprite at
			// Y 238.
			name: "Scanline 239 draws its sprites",
			start: ppu.PPU{
				Scanline:     239,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{238, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 239, backdrop)
				copy(p.FrameBuffer[239][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// From Scanline 0's Dot 256 to Scanline 1's Dot 1: evaluation
			// keeps sprite 5, at Y 0, and Scanline 1 draws its row 0.
			// Rendering is on, so V moves too: from $0000, Dot 256 steps
			// coarse X and fine Y ($1001), Dot 257 copies T's horizontal
			// bits ($1000), and Dots 328 and 336 step coarse X ($1002).
			name: "a sprite at Y 0, evaluated on Scanline 0's Dot 256, is drawn on Scanline 1",
			start: ppu.PPU{
				Dot:          256,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				OAM:          oamWith(map[int][4]byte{5: {0, 1, 0x00, 8}}),
				SecondaryOAM: staleSecondaryOAM(),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 86,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 1, 1
				p.V = 0x1002
				p.SecondaryOAM = secondaryOAMWith([4]byte{0, 1, 0x00, 8})
				fillRow(&p.FrameBuffer, 1, backdrop)
				copy(p.FrameBuffer[1][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// The 8x16 rows set Ctrl bit 5. A sprite's tile bit 0 picks its pattern
// table, and the rest of the tile number its top tile; the bottom tile
// follows it. Each row also fills the tiles a wrong choice would fetch with
// another pattern, $0F and $33: colours 0,0,2,2,1,1,3,3.
func TestSprite8x16(t *testing.T) {
	tests := []drawTest{
		{
			// Ctrl $28: 8x16, and bit 3, which 8x8 sprites would take
			// their table from. Tile $02 is even, so its table is $0000:
			// row 0 is at $0020 and $0028.
			name: "an even tile ($02) on row 0 draws tile $02 from $0000, even with Ctrl bit 3 set",
			start: ppu.PPU{
				Scanline:     11,
				Ctrl:         0x28,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 0x02, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xF0, 0x28: 0xCC, 0x1020: 0x0F, 0x1028: 0x33}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Ctrl $20: 8x16 with bit 3 clear. Tile $03 is odd, so its
			// table is $1000, and its top tile is $02: row 0 is at $1020
			// and $1028. Tile $02 at $0000 and tile $03 in either table
			// hold the other pattern.
			name: "an odd tile ($03) on row 0 draws tile $02 from $1000, even with Ctrl bit 3 clear",
			start: ppu.PPU{
				Scanline:     11,
				Ctrl:         0x20,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 0x03, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{
				0x1020: 0xF0, 0x1028: 0xCC,
				0x0020: 0x0F, 0x0028: 0x33,
				0x0030: 0x0F, 0x0038: 0x33,
				0x1030: 0x0F, 0x1038: 0x33,
			}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Scanline 19 is row 8 of the sprite at Y 10: the bottom tile's
			// row 0. Tile $03's top tile is $02, so the bottom one is $03,
			// at $1030 and $1038. Tile $04, which follows tile $03 itself,
			// and tile $03 at $0000 hold the other pattern.
			name: "tile $03 on row 8 draws the bottom tile, $03 at $1000, row 0",
			start: ppu.PPU{
				Scanline:     19,
				Ctrl:         0x20,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 0x03, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{
				0x1030: 0xF0, 0x1038: 0xCC,
				0x1040: 0x0F, 0x1048: 0x33,
				0x0030: 0x0F, 0x0038: 0x33,
			}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 19, backdrop)
				copy(p.FrameBuffer[19][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Scanline 26 is row 15, the sprite's last: the bottom tile's
			// row 7, planes $3C and $0F at $1037 and $103F, colours
			// 0,0,1,1,3,3,2,2. The top tile's row 7 holds the other
			// pattern.
			name: "tile $03 on row 15 draws the bottom tile's row 7",
			start: ppu.PPU{
				Scanline:     26,
				Ctrl:         0x20,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 0x03, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{
				0x1037: 0x3C, 0x103F: 0x0F,
				0x1027: 0x0F, 0x102F: 0x33,
			}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 26, backdrop)
				copy(p.FrameBuffer[26][8:], []uint16{backdrop, backdrop, 0x15, 0x15, 0x37, 0x37, 0x26, 0x26})
			},
		},
		{
			// Tile $04 is even: table $0000, top tile $04, bottom tile $05,
			// whose row 0 is at $0050 and $0058. Ctrl $28 sets bit 3 too.
			// Tile $04's own row 8, and tile $05 at $1000, hold the other
			// pattern.
			name: "an even tile ($04) on row 8 draws the bottom tile, $05 at $0000, row 0",
			start: ppu.PPU{
				Scanline:     19,
				Ctrl:         0x28,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 0x04, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{
				0x0050: 0xF0, 0x0058: 0xCC,
				0x0048: 0x0F,
				0x1050: 0x0F, 0x1058: 0x33,
			}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 19, backdrop)
				copy(p.FrameBuffer[19][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Attribute $80 on Scanline 11, row 0: flipped, it draws row 15,
			// the bottom tile's row 7, at $1037 and $103F, colours
			// 0,0,1,1,3,3,2,2. The top tile's rows 0 and 7, which a flip
			// within one tile would draw, hold the other pattern.
			name: "vertical flip on row 0 draws the bottom tile's row 7",
			start: ppu.PPU{
				Scanline:     11,
				Ctrl:         0x20,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 0x03, 0x80, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{
				0x1037: 0x3C, 0x103F: 0x0F,
				0x1020: 0x0F, 0x1028: 0x33,
				0x1027: 0x0F, 0x102F: 0x33,
			}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{backdrop, backdrop, 0x15, 0x15, 0x37, 0x37, 0x26, 0x26})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// The Mask value for the priority rows: the background and sprites both
// shown, in the left 8 pixels too.
const maskBackgroundSprites = 0x1E

// The priority rows draw a background over the sprites' pixels: V $0002 starts
// the row at nametable tile 0, so nametable byte 1 is the tile at pixels
// 8-15. Background palette 0 is $11, $22, $33; sprite palette 5 is $05,
// $16, $27.
func TestSpritePriority(t *testing.T) {
	tests := []drawTest{
		{
			// Background tile 2 is colour 1 ($11) in every pixel. The sprite
			// is tile 1 in palette 5: colours 3,3,1,1,2,2,0,0. Palette 5's
			// entry 0, $14, holds $3F, which a colour 0 pixel must not
			// draw; nor may it draw the backdrop over the background.
			name: "a front sprite's colour 0 pixels show the background beneath, not its palette's entry 0",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskBackgroundSprites,
				V:            0x0002,
				Nametables:   [2048]byte{1: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x14: 0x3F, 0x15: 0x05, 0x16: 0x16, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x01, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x20: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x27, 0x27, 0x05, 0x05, 0x16, 0x16, 0x11, 0x11})
			},
		},
		{
			// Sprite tile 3 is colour 3 ($27) in every pixel, over
			// background tile 2's colour 1.
			name: "a front sprite covers opaque background pixels",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskBackgroundSprites,
				V:            0x0002,
				Nametables:   [2048]byte{1: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x15: 0x05, 0x16: 0x16, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x01, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 8, 16, 0x27)
			},
		},
		{
			// Attribute $21: behind the background, palette 5. Background
			// tile 1 is colours 3,3,1,1,2,2,0,0; the sprite, tile 3, is
			// colour 3 throughout, so it shows only at pixels 14-15.
			name: "a behind-background sprite shows only where the background is colour 0",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskBackgroundSprites,
				V:            0x0002,
				Nametables:   [2048]byte{1: 1},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x15: 0x05, 0x16: 0x16, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x21, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, 0x27, 0x27})
			},
		},
		{
			// Background tile 2 is colour 1 in every pixel, and palette 0's
			// colour 1 is the backdrop's own value, $21. The pixels are
			// still opaque, so the behind-background sprite, colour 3 ($27)
			// throughout, stays hidden.
			name: "a behind-background sprite stays hidden behind opaque background drawn in the backdrop's value",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskBackgroundSprites,
				V:            0x0002,
				Nametables:   [2048]byte{1: 2},
				Palette:      [32]byte{0: backdrop, 1: backdrop, 2: 0x22, 3: 0x33, 0x15: 0x05, 0x16: 0x16, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x21, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
			},
		},
		{
			// Background hidden. Slot 0 is tile 1 in palette 4: colours
			// 3,3,1,1,2,2,0,0 ($37, $15, $26). Slot 1, at the same X, is
			// tile 3 in palette 5: colour 3 ($27) throughout. Slot 0 wins
			// pixels 8-13; at its colour 0 pixels, 14-15, slot 1 shows.
			name: "where two sprites overlap, the lower slot's opaque pixels win and its colour 0 pixels show the higher slot",
			start: ppu.PPU{
				Scanline: 11,
				Mask:     maskSpritesLeft,
				Palette:  [32]byte{0: backdrop, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37, 0x15: 0x05, 0x16: 0x16, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith(
					[4]byte{10, 1, 0x00, 8},
					[4]byte{10, 3, 0x01, 8},
				),
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, 0x27, 0x27})
			},
		},
		{
			// Background tile 1 at pixels 8-15: colours 3,3,1,1,2,2,0,0;
			// pixels 16-23 are blank. Slot 0 is tile 3 behind the
			// background, palette 5 ($27), at X 8. Slot 1 is tile 3 in
			// front, palette 4 ($37), at X 12. At 12-13 slot 0 wins the
			// sprites and loses to the background, so slot 1 never shows
			// there; at 14-15 the background is colour 0 and slot 0 shows;
			// at 16-19 only slot 1 is there.
			name: "a behind-background sprite in a lower slot hides a front sprite beneath opaque background, and shows itself over colour 0",
			start: ppu.PPU{
				Scanline:   11,
				Mask:       maskBackgroundSprites,
				V:          0x0002,
				Nametables: [2048]byte{1: 1},
				Palette:    [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x13: 0x37, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith(
					[4]byte{10, 3, 0x21, 8},
					[4]byte{10, 3, 0x00, 12},
				),
				FrameBuffer: staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][8:], []uint16{0x33, 0x33, 0x11, 0x11, 0x22, 0x22, 0x27, 0x27, 0x37, 0x37, 0x37, 0x37})
			},
		},
		{
			// Mask $14: the background hidden. Tile 2, colour 1 throughout,
			// would cover the sprite at pixels 8-15 if it were shown.
			name: "a behind-background sprite draws over the backdrop with the background off",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				V:            0x0002,
				Nametables:   [2048]byte{1: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x21, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 8, 16, 0x27)
			},
		},
		{
			// Mask $1C: both shown, but the background not in pixels 0-7
			// (bit 1 clear) while sprites are (bit 2 set). Tile 2, colour 1
			// ($11) throughout, fills pixels 0-15. The sprite at X 4, behind
			// the background, shows at 4-7 and is covered at 8-11.
			name: "a behind-background sprite shows in pixels 0-7 where Mask bit 1 hides the background",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         0x1C,
				V:            0x0002,
				Nametables:   [2048]byte{0: 2, 1: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x17: 0x27},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x21, 4}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 4, 8, 0x27)
				fillPixels(&p.FrameBuffer, 11, 8, 16, 0x11)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// The Mask rows put the sprite from TestSpriteDraw (tile 1, palette 4:
// colours 3,3,1,1,2,2,0,0 as $37, $15, $26) or an opaque one (tile 3,
// colour 3, $37) on Scanline 11.
func TestSpriteMask(t *testing.T) {
	tests := []drawTest{
		{
			// Mask $0A: the background shown, in the left column too, and
			// sprites not. Background tile 2, colour 1 ($11), fills pixels
			// 8-15, under a front sprite that would cover it.
			name: "Mask bit 4 clear draws no sprites, with the background shown",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskBackground,
				V:            0x0002,
				Nametables:   [2048]byte{1: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 8, 16, 0x11)
			},
		},
		{
			name: "Mask bit 2 set draws a sprite at X 0 in pixels 0-7",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskSpritesLeft,
				Palette:      [32]byte{0: backdrop, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 0}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				copy(p.FrameBuffer[11][0:], []uint16{0x37, 0x37, 0x15, 0x15, 0x26, 0x26, backdrop, backdrop})
			},
		},
		{
			// Mask $1A: both shown, the background in the left column too
			// (bit 1), sprites not (bit 2 clear). Background tile 2, colour
			// 1 ($11), fills pixels 0-15. The front sprite at X 4, colour 3
			// ($37) throughout, is hidden at 4-7, where the background
			// shows, and drawn at 8-11.
			name: "Mask bit 2 clear hides a sprite at X 4 in pixels 0-7, showing the background there, and draws pixels 8-11",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         0x1A,
				V:            0x0002,
				Nametables:   [2048]byte{0: 2, 1: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 2: 0x22, 3: 0x33, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x00, 4}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 0, 16, 0x11)
				fillPixels(&p.FrameBuffer, 11, 8, 12, 0x37)
			},
		},
		{
			// Mask $B4: emphasis bits 5 and 7 (%101 in bits 5-7, so $140
			// in a pixel's bits 6-8), sprites shown, background hidden.
			// The sprite's $37, $15 and $26 become $177, $155 and $166,
			// and the backdrop $161.
			name: "emphasis bits 5 and 7 go into sprite pixels",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         0xB4,
				Palette:      [32]byte{0: backdrop, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, 0x161)
				copy(p.FrameBuffer[11][8:], []uint16{0x177, 0x177, 0x155, 0x155, 0x166, 0x166})
			},
		},
		{
			// Mask $54: emphasis bit 6 alone (%010, so $080 in a pixel).
			// The sprite's $37, $15 and $26 become $B7, $95 and $A6, and
			// the backdrop $A1; the stale pixels' bits 6 and 8 must clear.
			name: "emphasis bit 6 goes into sprite pixels",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         0x54,
				Palette:      [32]byte{0: backdrop, 0x11: 0x15, 0x12: 0x26, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 1, 0x00, 8}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x10: 0xF0, 0x18: 0xCC}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, 0xA1)
				copy(p.FrameBuffer[11][8:], []uint16{0xB7, 0xB7, 0x95, 0x95, 0xA6, 0xA6})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// The draw rows run Dot 0 of Scanline 11, where the Scanline is drawn
// whole, with the background and sprites shown in the left column too and
// slot 0 holding OAM's sprite 0 (SpriteZeroInRange). A hit at pixel x is
// due on Dot x+1, the Dot that outputs that pixel, so the draw only
// records the Dot; the flag waits for it.
func TestSpriteZeroHit(t *testing.T) {
	tests := []drawTest{
		{
			// Background tile 2 is colour 1 ($11) throughout, at pixels
			// 16-31. Sprite tile 3, pattern $3F in both planes, is colour 0
			// at its pixels 0-1 and colour 3 ($37) at 2-7: at X 20, opaque
			// from pixel 22. The first opaque pair is at 22, so the hit is
			// due on Dot 23, not on 21 (the sprite's X) or 22 (the pixel).
			name: "sprite 0 at X 20 with pattern $3F over opaque background makes a hit due on Dot 23",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0x3F, 0x38: 0x3F}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 22, 28, 0x37)
				p.SpriteZeroHitDot = 23
			},
		},
		{
			// Sprite tile 3 is colour 3 ($37) throughout, at pixels 20-27.
			// Nametable byte 2 is tile 0, transparent, at pixels 16-23, and
			// byte 3 tile 2, colour 1 ($11), at 24-31. The sprite is
			// opaque from 20, but the background only from 24, so the hit
			// is due on Dot 25.
			name: "sprite 0 at X 20 over background transparent at pixels 16-23 makes a hit due on Dot 25",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 24, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 20, 28, 0x37)
				p.SpriteZeroHitDot = 25
			},
		},
		{
			// Sprite tile 4, pattern $C0, is opaque at its pixels 0-1;
			// flipped (attribute $40) at X 20, those land on 27 and 26.
			// The background is opaque at 16-31, so the hit is the
			// leftmost of the two, 26, due on Dot 27.
			name: "horizontally flipped sprite 0 with pattern $C0 at X 20 makes a hit due on Dot 27",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 4, 0x40, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x40: 0xC0, 0x48: 0xC0}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 26, 28, 0x37)
				p.SpriteZeroHitDot = 27
			},
		},
		{
			// Attribute $20: behind the background, which is opaque at
			// 16-31, so the sprite at 20-27 is hidden throughout. The hit
			// goes by opacity, not by what is drawn, so it is due on Dot
			// 21.
			name: "sprite 0 behind the background (attribute $20) still makes a hit due",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x20, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				p.SpriteZeroHitDot = 21
			},
		},
		{
			// Ctrl $20: 8x16. The sprite at Y 2 is on Scanline 11's row 8,
			// its bottom tile's row 0: tile 5, colour 3 throughout. The top
			// tile, 4, is transparent, so a hit read from it finds nothing.
			name: "8x16 sprite 0 overlapping with its bottom tile makes a hit due",
			start: ppu.PPU{
				Scanline:          11,
				Ctrl:              0x20,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{2, 4, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x50: 0xFF, 0x58: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 20, 28, 0x37)
				p.SpriteZeroHitDot = 21
			},
		},
		{
			// The first Dot 25 row's overlap, but slot 0 holds some other
			// sprite, so no hit is due.
			name: "with SpriteZeroInRange clear, slot 0's sprite over opaque background makes no hit",
			start: ppu.PPU{
				Scanline:     11,
				Mask:         maskBackgroundSprites,
				V:            0x0002,
				Nametables:   [2048]byte{2: 2, 3: 2},
				Palette:      [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM: secondaryOAMWith([4]byte{10, 3, 0x00, 20}),
				FrameBuffer:  staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 20, 28, 0x37)
			},
		},
		{
			// Slot 0, sprite 0, is at X 100, where the background is
			// transparent; slot 1's sprite, at X 20, overlaps the opaque
			// background at 16-31. Only sprite 0 hits.
			name: "slot 1 overlapping while slot 0 doesn't makes no hit",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 100}, [4]byte{10, 3, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 20, 28, 0x37)
				fillPixels(&p.FrameBuffer, 11, 100, 108, 0x37)
			},
		},
		{
			// Sprite tile 5, pattern $01, is opaque at its pixel 7 only:
			// at X 247, pixel 254. Nametable byte 31 puts opaque
			// background at 248-255. Pixel 254 is the last that can hit,
			// on Dot 255.
			name: "sprite 0 opaque only at pixel 254 makes a hit due on Dot 255",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{31: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 5, 0x00, 247}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x50: 0x01, 0x58: 0x01}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 248, 256, 0x11)
				p.FrameBuffer[11][254] = 0x37
				p.SpriteZeroHitDot = 255
			},
		},
		{
			// One pixel right of the row above: at X 248 the opaque pixel
			// is 255, over opaque background, but pixel 255 never hits.
			name: "sprite 0 opaque only at pixel 255 makes no hit",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{31: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 5, 0x00, 248}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x50: 0x01, 0x58: 0x01}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 248, 256, 0x11)
				p.FrameBuffer[11][255] = 0x37
			},
		},
		{
			// Mask $1C: both shown, sprites in the left column, the
			// background not. Background tile 2 is at 0-15 but hidden at
			// 0-7, the whole of the sprite at X 0, so no pixel overlaps.
			name: "Mask bit 1 clear with sprite 0 at X 0 makes no hit",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              0x1C,
				V:                 0x0002,
				Nametables:        [2048]byte{0: 2, 1: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 0}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 8, 16, 0x11)
				fillPixels(&p.FrameBuffer, 11, 0, 8, 0x37)
			},
		},
		{
			// Mask $1C again; the sprite at X 4 covers 4-11. The
			// background is hidden at 4-7 and shown from 8, the first
			// pixel past the clip, so the hit is due on Dot 9.
			name: "Mask bit 1 clear with sprite 0 at X 4 makes a hit due on Dot 9",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              0x1C,
				V:                 0x0002,
				Nametables:        [2048]byte{0: 2, 1: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 4}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 8, 16, 0x11)
				fillPixels(&p.FrameBuffer, 11, 4, 12, 0x37)
				p.SpriteZeroHitDot = 9
			},
		},
		{
			// Mask $1A: both shown, the background in the left column, the
			// sprites not. The sprite at X 4 is hidden at 4-7 and drawn
			// from 8, so the hit is due on Dot 9 again.
			name: "Mask bit 2 clear with sprite 0 at X 4 makes a hit due on Dot 9",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              0x1A,
				V:                 0x0002,
				Nametables:        [2048]byte{0: 2, 1: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 4}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 0, 16, 0x11)
				fillPixels(&p.FrameBuffer, 11, 8, 12, 0x37)
				p.SpriteZeroHitDot = 9
			},
		},
		{
			// Both layers shown in the left column: the sprite at X 0
			// hits at pixel 0, the first Dot that outputs a pixel.
			name: "Mask bits 1 and 2 set with sprite 0 at X 0 makes a hit due on Dot 1",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{0: 2, 1: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 0}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 0, 16, 0x11)
				fillPixels(&p.FrameBuffer, 11, 0, 8, 0x37)
				p.SpriteZeroHitDot = 1
			},
		},
		{
			// Mask $14: sprites only. The nametable still names opaque
			// tiles at 16-31, but the background isn't drawn.
			name: "background off (Mask $14) makes no hit",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskSpritesLeft,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 20, 28, 0x37)
			},
		},
		{
			// Mask $0A: the background only. Sprite 0 overlaps it but
			// isn't drawn.
			name: "sprites off (Mask $0A) makes no hit",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackground,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
			},
		},
		{
			// SecondaryOAM and SpriteZeroInRange as Scanline 239 left them,
			// sprite 0 at Y 239 ($EF), X 20, over opaque background. The
			// pre-render line doesn't evaluate, so Scanline 0 draws no
			// sprites and finds no hit.
			name: "Scanline 0 makes no hit even with SpriteZeroInRange set and SecondaryOAM overlapping",
			start: ppu.PPU{
				Scanline:          0,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{0xEF, 3, 0x00, 20}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 0, backdrop)
				fillPixels(&p.FrameBuffer, 0, 16, 32, 0x11)
			},
		},
		{
			// A hit left due from an earlier Scanline, on Dot 23. Sprite 0
			// at X 100 is over transparent background, so this Scanline
			// has none.
			name: "a Scanline with no overlap clears a stale SpriteZeroHitDot",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{2: 2, 3: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 100}),
				SpriteZeroInRange: true,
				SpriteZeroHitDot:  23,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 1
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 16, 32, 0x11)
				fillPixels(&p.FrameBuffer, 11, 100, 108, 0x37)
				p.SpriteZeroHitDot = 0
			},
		},
		{
			// The timing rows start mid-Scanline with a hit already due,
			// as the draw at Dot 0 left it. Dot 22 is the one before.
			name: "running Dot 22 with a hit due on Dot 23 leaves SpriteZeroHit clear",
			start: ppu.PPU{
				Scanline:          11,
				Dot:               22,
				Mask:              maskBackgroundSprites,
				SpriteZeroInRange: true,
				SpriteZeroHitDot:  23,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 23
				p.SpriteZeroHit = false
			},
		},
		{
			// The hit fires on its Dot and is no longer due, so a later
			// Scanline that skips the draw can't fire it again.
			name: "running Dot 23 with a hit due on Dot 23 sets SpriteZeroHit and clears SpriteZeroHitDot",
			start: ppu.PPU{
				Scanline:          11,
				Dot:               23,
				Mask:              maskBackgroundSprites,
				SpriteZeroInRange: true,
				SpriteZeroHitDot:  23,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 24
				p.SpriteZeroHit = true
				p.SpriteZeroHitDot = 0
			},
		},
		{
			// Dots 21, 22 and 23: one CPU cycle's worth, ending on the hit.
			name: "three Dots from Dot 21 set SpriteZeroHit",
			start: ppu.PPU{
				Scanline:          11,
				Dot:               21,
				Mask:              maskBackgroundSprites,
				SpriteZeroInRange: true,
				SpriteZeroHitDot:  23,
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 24
				p.SpriteZeroHit = true
				p.SpriteZeroHitDot = 0
			},
		},
		{
			// Dots 23, 24 and 25: the hit, then 2 Dots past it. Dot 24 ends
			// a tile fetch, so coarse X steps.
			name: "three Dots from Dot 23 set SpriteZeroHit",
			start: ppu.PPU{
				Scanline:          11,
				Dot:               23,
				Mask:              maskBackgroundSprites,
				SpriteZeroInRange: true,
				SpriteZeroHitDot:  23,
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 26
				p.V = 0x0001
				p.SpriteZeroHit = true
				p.SpriteZeroHitDot = 0
			},
		},
		{
			// The draw and the hit in one Advance: Dot 0 finds the hit at
			// pixel 0 and Dot 1 fires it, the earliest a hit can come.
			name: "two Dots from Dot 0 with sprite 0 at X 0 set SpriteZeroHit",
			start: ppu.PPU{
				Scanline:          11,
				Mask:              maskBackgroundSprites,
				V:                 0x0002,
				Nametables:        [2048]byte{0: 2, 1: 2},
				Palette:           [32]byte{0: backdrop, 1: 0x11, 0x13: 0x37},
				SecondaryOAM:      secondaryOAMWith([4]byte{10, 3, 0x00, 0}),
				SpriteZeroInRange: true,
				FrameBuffer:       staleFrame(),
			},
			cart: fakeCartridge{CHR: [0x2000]byte{0x20: 0xFF, 0x30: 0xFF, 0x38: 0xFF}},
			dots: 2,
			want: func(p *ppu.PPU) {
				p.Dot = 2
				fillRow(&p.FrameBuffer, 11, backdrop)
				fillPixels(&p.FrameBuffer, 11, 0, 16, 0x11)
				fillPixels(&p.FrameBuffer, 11, 0, 8, 0x37)
				p.SpriteZeroHit = true
			},
		},
		{
			// The pre-render line's Dot 0 comes before the clear.
			name: "running Scanline 261 Dot 0 leaves SpriteZeroHit set",
			start: ppu.PPU{
				Scanline:      261,
				Dot:           0,
				SpriteZeroHit: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 1 },
		},
		{
			name: "running Scanline 261 Dot 1 clears SpriteZeroHit",
			start: ppu.PPU{
				Scanline:      261,
				Dot:           1,
				SpriteZeroHit: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 2
				p.SpriteZeroHit = false
			},
		},
		{
			// Dots 0, 1 and 2: one CPU cycle's worth, past the clear.
			name: "three Dots from Scanline 261 Dot 0 clear SpriteZeroHit",
			start: ppu.PPU{
				Scanline:      261,
				Dot:           0,
				SpriteZeroHit: true,
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 3
				p.SpriteZeroHit = false
			},
		},
		{
			// $E7 sets every Mask bit but the two rendering bits: the clear
			// doesn't wait for rendering.
			name: "with rendering off, running Scanline 261 Dot 1 still clears SpriteZeroHit",
			start: ppu.PPU{
				Scanline:      261,
				Dot:           1,
				Mask:          maskNoRendering,
				SpriteZeroHit: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 2
				p.SpriteZeroHit = false
			},
		},
		{
			// The start of vblank sets VBlank and leaves the hit flag.
			name: "running Scanline 241 Dot 1 leaves SpriteZeroHit set",
			start: ppu.PPU{
				Scanline:      241,
				Dot:           1,
				SpriteZeroHit: true,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 2
				p.VBlank = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}
