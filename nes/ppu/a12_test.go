package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// Ctrl values for the A12 rows: the background pattern table at $1000 (bit 4
// alone), and every bit but that one.
const (
	ctrlBackground1000   = 0x10
	ctrlNoBackground1000 = 0xEF
)

func TestBackgroundA12(t *testing.T) {
	tests := []drawTest{
		{
			// Group 1 is Dots 1-8; its 4th Dot sets A12 to the background
			// table's level, $1000's high. Dot 4 runs with Dots at 50003.
			name: "group 1 raises A12 on Dot 4",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      1,
				Dots:     50000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
			},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Dot = 5
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 50003 },
		},
		{
			// Row 1's PPU one Dot later, with its high report on record.
			// Group 1's 8th Dot sets A12 back low, and is also where coarse
			// X steps. Dot 8 runs with Dots at 50007.
			name: "group 1 drops A12 on Dot 8",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      5,
				Dots:     50004,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
				A12:      true,
			},
			cart: fakeCartridge{A12Calls: 1, A12High: true, A12Dots: 50003},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0001
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 2, false, 50007 },
		},
		{
			// A12 went high on Dot 4 with the background at $1000; a $2000
			// write has since moved it to $0000. The 8th Dot still drops
			// A12, so the cartridge sees the fall. Dot 8 runs at Dots 60007.
			name: "a group whose table moved to $0000 after its Dot 4 still drops A12 on Dot 8",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      6,
				Dots:     60005,
				Mask:     maskBackground,
				A12:      true,
			},
			cart: fakeCartridge{A12Calls: 1, A12High: true, A12Dots: 60003},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0001
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 2, false, 60007 },
		},
		{
			// The other way round: A12 stayed low on Dot 4 with the
			// background at $0000, and a $2000 write has since moved it to
			// $1000. Going low on Dot 8 is no change, so nothing is reported.
			name: "a group whose table moved to $1000 after its Dot 4 makes no change on Dot 8",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      5,
				Dots:     70004,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
			},
			cart: fakeCartridge{A12Calls: 2, A12Dots: 69999},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Dot = 9
				p.V = 0x0001
			},
		},
		{
			// 32 groups at Dots 1-256 and 2 prefetch groups at 321-336, each
			// a rise and a fall: 68 changes, the last on Dot 336 (Dots
			// 80335). V moves as scrolling moves it, ending at $1002 (fine Y
			// 1, coarse X 2); its bit 12 is set, but while fetching A12
			// follows the fetches, so A12 ends low.
			name: "a visible Scanline's Dots 1-340 make 68 changes, the last low on Dot 336",
			start: ppu.PPU{
				Scanline:     30,
				Dot:          1,
				Dots:         80000,
				Ctrl:         ctrlBackground1000,
				Mask:         maskBackground,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 340,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 31, 0
				p.V = 0x1002
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 68, false, 80335 },
		},
		{
			// Prefetch group 1 is Dots 321-328, group 2 Dots 329-336. Dots
			// 321-332 take in group 1's rise and fall and group 2's rise,
			// the last on Dot 332 (Dots 90011). Coarse X steps on Dot 328.
			name: "the prefetch groups rise on Dot 324, fall on 328 and rise on 332",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      321,
				Dots:     90000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
			},
			dots: 12,
			want: func(p *ppu.PPU) {
				p.Dot = 333
				p.V = 0x0001
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 3, true, 90011 },
		},
		{
			// The pre-render line fetches as a visible one does. It stops at
			// Dot 336, short of Dot 339, which the odd-frame skip (#111)
			// may drop. V moves as on a visible line, and the vertical copy
			// from T ($0000) then clears its fine Y: it ends at $0002.
			name: "the pre-render line's Dots 1-336 make 68 changes, the last low on Dot 336",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      1,
				Dots:     100000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
			},
			dots: 336,
			want: func(p *ppu.PPU) {
				p.Dot = 337
				p.V = 0x0002
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 68, false, 100335 },
		},
		{
			// Dots 337-340 of Scanline 260, then 0-4 of the pre-render line:
			// its group 1 rises on Dot 4, the 9th Dot run (Dots 110008).
			// Dot 1 clears vblank on the way.
			name: "Scanline 260's end runs on into the pre-render line's rise on Dot 4",
			start: ppu.PPU{
				Scanline: 260,
				Dot:      337,
				Dots:     110000,
				VBlank:   true,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
			},
			dots: 9,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 261, 5
				p.VBlank = false
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 110008 },
		},
		{
			// Scanline 240 fetches nothing, so it has no groups.
			name: "Scanline 240 makes no changes",
			start: ppu.PPU{
				Scanline: 240,
				Dots:     120000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
			},
			dots: 341,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 241, 0
			},
		},
		{
			// With neither the background nor the sprites shown, the PPU
			// fetches nothing, on any line.
			name: "rendering off (Mask $E7) makes no changes",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      1,
				Dots:     130000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskNoRendering,
			},
			dots: 340,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 31, 0
			},
		},
		{
			// Rendering is on when either is shown, and then the background
			// tiles are fetched even though the background is hidden.
			name: "sprites alone (Mask $10) turn the background fetches on",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      1,
				Dots:     140000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskSprites,
			},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Dot = 5
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 140003 },
		},
		{
			// Every Ctrl bit but the background table's: the groups set A12
			// low, which it already is. The row stops at Dot 256, before the
			// sprite groups, which Ctrl bit 3 puts at $1000 (milestone 5).
			// V takes 32 coarse X steps and the Y increment: $1400.
			name: "the background at $0000 makes no changes (Ctrl $EF)",
			start: ppu.PPU{
				Scanline:     30,
				Dot:          1,
				Dots:         150000,
				Ctrl:         ctrlNoBackground1000,
				Mask:         maskBackground,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 256,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x1400
			},
		},
		{
			// Scanline 239's last Dot is still fetching, and A12 is low
			// there. On Scanline 240 the fetches stop and A12 is V bit 12
			// again: set in V $1000 (fine Y 1), so A12 rises on Dot 0, the
			// 2nd Dot run (Dots 160001).
			name: "entering Scanline 240 with V bit 12 set reports A12 high on its Dot 0",
			start: ppu.PPU{
				Scanline: 239,
				Dot:      340,
				Dots:     160000,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
				V:        0x1000,
			},
			dots: 2,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 240, 1
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 160001 },
		},
		{
			// Row 13 the other way round: through vblank A12 is V bit 12,
			// high in V $1000, and the cartridge has that rise on record.
			// The pre-render line fetches, and its Dot 0 falls between
			// groups, so A12 drops there, the 2nd Dot run (Dots 170001).
			name: "entering the pre-render line with A12 high reports A12 low on its Dot 0",
			start: ppu.PPU{
				Scanline: 260,
				Dot:      340,
				Dots:     170000,
				VBlank:   true,
				Ctrl:     ctrlBackground1000,
				Mask:     maskBackground,
				V:        0x1000,
				A12:      true,
			},
			cart: fakeCartridge{A12Calls: 5, A12High: true, A12Dots: 150000},
			dots: 2,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 261, 1
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 6, false, 170001 },
		},
		{
			// Row 14 with rendering off: the pre-render line fetches
			// nothing, so A12 stays V bit 12, high in V $1000, and the
			// cartridge hears nothing.
			name: "entering the pre-render line with rendering off leaves A12 at V bit 12",
			start: ppu.PPU{
				Scanline: 260,
				Dot:      340,
				Dots:     180000,
				VBlank:   true,
				Ctrl:     ctrlBackground1000,
				Mask:     maskNoRendering,
				V:        0x1000,
				A12:      true,
			},
			cart: fakeCartridge{A12Calls: 5, A12High: true, A12Dots: 150000},
			dots: 2,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 261, 1
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// More Ctrl values for the sprite A12 rows: 8x8 sprites at $1000 (bit 3
// alone), and 8x16 sprites (bit 5 alone), which ignore bit 3.
const (
	ctrlSprites1000 = 0x08
	ctrlSprites8x16 = 0x20
)

func TestSpriteA12(t *testing.T) {
	tests := []drawTest{
		{
			// Sprite group 1 is Dots 257-264; its 4th Dot sets A12 to the
			// sprite table's level, $1000's high. Mask shows only the
			// background: the sprites are fetched whenever rendering is on.
			// Dot 260 runs with Dots at 200003.
			name: "sprite group 1 raises A12 on Dot 260 with sprites at $1000 (Ctrl $08), shown or not",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      257,
				Dots:     200000,
				Ctrl:     ctrlSprites1000,
				Mask:     maskBackground,
			},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Dot = 261
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 200003 },
		},
		{
			// Row 1's PPU one Dot later, with its high report on record.
			// Sprite group 1's 8th Dot sets A12 back low. Dot 264 runs with
			// Dots at 210007.
			name: "sprite group 1 drops A12 on Dot 264",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      261,
				Dots:     210004,
				Ctrl:     ctrlSprites1000,
				Mask:     maskBackground,
				A12:      true,
			},
			cart: fakeCartridge{A12Calls: 1, A12High: true, A12Dots: 210003},
			dots: 4,
			want: func(p *ppu.PPU) {
				p.Dot = 265
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 2, false, 210007 },
		},
		{
			// A12 went high on Dot 260 with the sprites at $1000; a $2000
			// write has since moved them to $0000. The 8th Dot still drops
			// A12. Dot 264 runs at Dots 220007.
			name: "a sprite group whose table moved to $0000 after its Dot 4 still drops A12 on its Dot 8",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      262,
				Dots:     220005,
				Mask:     maskBackground,
				A12:      true,
			},
			cart: fakeCartridge{A12Calls: 1, A12High: true, A12Dots: 220003},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 265
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 2, false, 220007 },
		},
		{
			// From background group 31 to the end of the prefetch groups,
			// with the background at $0000: only the 8 sprite groups move
			// A12, a rise and a fall each, the last on Dot 320 (Dots
			// 230079). V steps on Dots 248 and 256, moves down on 256, takes
			// T's horizontal bits ($0000) on 257 and steps on 328 and 336:
			// $1002.
			name: "Dots 241-336 with only the sprites at $1000 make 16 changes, the last low on Dot 320",
			start: ppu.PPU{
				Scanline:     30,
				Dot:          241,
				Dots:         230000,
				Ctrl:         ctrlSprites1000,
				Mask:         maskBackground,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 96,
			want: func(p *ppu.PPU) {
				p.Dot = 337
				p.V = 0x1002
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 16, false, 230079 },
		},
		{
			// Every Ctrl bit but the sprite table's and the 8x16 one: the
			// sprite groups set A12 low, which it already is. The
			// background is at $1000, but its groups are outside the row.
			name: "8x8 sprites at $0000 make no changes on Dots 257-320 (Ctrl $D7)",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      257,
				Dots:     240000,
				Ctrl:     0xD7,
				Mask:     maskBackground,
			},
			dots: 64,
			want: func(p *ppu.PPU) {
				p.Dot = 321
			},
		},
		{
			// 34 background groups and 8 sprite groups, all at $1000, each
			// a rise and a fall: 84 changes, the last on Dot 336 (Dots
			// 250335). V moves as in TestBackgroundA12's whole-line row.
			name: "a visible Scanline's Dots 1-340 with both tables at $1000 make 84 changes, the last low on Dot 336",
			start: ppu.PPU{
				Scanline:     30,
				Dot:          1,
				Dots:         250000,
				Ctrl:         ctrlBackground1000 | ctrlSprites1000,
				Mask:         maskBackground,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 340,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 31, 0
				p.V = 0x1002
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 84, false, 250335 },
		},
		{
			// The pre-render line fetches sprites as a visible line does,
			// here with only the sprites shown. The copies from T ($0000)
			// leave V at $0000. The last fall is on Dot 320 (Dots 260063).
			name: "the pre-render line's sprite groups make 16 changes, the last low on Dot 320",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      257,
				Dots:     260000,
				Ctrl:     ctrlSprites1000,
				Mask:     maskSprites,
			},
			dots: 64,
			want: func(p *ppu.PPU) {
				p.Dot = 321
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 16, false, 260063 },
		},
		{
			// Scanline 240 fetches nothing, sprites included.
			name: "Scanline 240 makes no changes with sprites at $1000",
			start: ppu.PPU{
				Scanline: 240,
				Dot:      257,
				Dots:     270000,
				Ctrl:     ctrlSprites1000,
				Mask:     maskBackground,
			},
			dots: 64,
			want: func(p *ppu.PPU) {
				p.Dot = 321
			},
		},
		{
			// Nor does vblank's last line, just before the pre-render line.
			name: "Scanline 260 makes no changes with sprites at $1000",
			start: ppu.PPU{
				Scanline: 260,
				Dot:      257,
				Dots:     280000,
				VBlank:   true,
				Ctrl:     ctrlSprites1000,
				Mask:     maskBackground,
			},
			dots: 64,
			want: func(p *ppu.PPU) {
				p.Dot = 321
			},
		},
		{
			// With neither the background nor the sprites shown, a visible
			// line fetches no sprites either.
			name: "rendering off makes no changes with sprites at $1000",
			start: ppu.PPU{
				Scanline: 30,
				Dot:      257,
				Dots:     290000,
				Ctrl:     ctrlSprites1000,
				Mask:     maskNoRendering,
			},
			dots: 64,
			want: func(p *ppu.PPU) {
				p.Dot = 321
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}
