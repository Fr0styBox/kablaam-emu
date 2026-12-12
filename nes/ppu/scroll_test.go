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

// At Dot 256 coarse X steps as well as Y, so these rows expect both.
func TestYIncrement(t *testing.T) {
	tests := []drawTest{
		{
			// V $6060: fine Y 6, coarse Y 3, coarse X 0. Fine Y 7 sets V bit
			// 12, which while rendering is no A12 report: the fetches drive
			// A12 then, not V.
			name: "Dot 256 increments fine Y 6 to 7 and coarse X 0 to 1",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x6060,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x7061
			},
		},
		{
			// V $71C2: fine Y 7, coarse Y 14, coarse X 2.
			name: "fine Y 7 wraps to 0 and carries into coarse Y 14 to 15",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x71C2,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x01E3
			},
		},
		{
			// V $71E4: fine Y 7, coarse Y 15, coarse X 4.
			name: "coarse Y 15 to 16",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x71E4,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x0205
			},
		},
		{
			// Row 29 is a nametable's last row of tiles: the attribute table
			// fills rows 30 and 31. V $77A6: fine Y 7, nametable 1, coarse Y
			// 29, coarse X 6. Nametable 1 is top-right; below it is 3.
			name: "coarse Y 29 wraps to 0 and switches nametable 1 to 3, keeping the left/right bit",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x77A6,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x0C07
			},
		},
		{
			// V $7BA8: fine Y 7, nametable 2, coarse Y 29, coarse X 8.
			// Walking down from nametable 2 comes back to 0.
			name: "coarse Y 29 in a bottom nametable wraps to the top one",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x7BA8,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x0009
			},
		},
		{
			// A scroll can put coarse Y on the attribute rows, 30 and 31. V
			// $77C9: fine Y 7, nametable 1, coarse Y 30, coarse X 9.
			name: "coarse Y 30 to 31 doesn't wrap",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x77C9,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x07EA
			},
		},
		{
			// V $77EA: fine Y 7, nametable 1, coarse Y 31, coarse X 10.
			name: "coarse Y 31 wraps to 0 without switching nametables",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x77EA,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x040B
			},
		},
		{
			name: "Dots 253-255 leave V alone",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      253,
				Mask:     maskBackground,
				V:        0x2000,
			},
			dots: 3,
			want: func(p *ppu.PPU) { p.Dot = 256 },
		},
		{
			name: "Dots 254-256 increment once",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          254,
				Mask:         maskBackground,
				V:            0x2000,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x3001
			},
		},
		{
			name: "rendering off leaves V alone",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      256,
				Mask:     maskNoRendering,
				V:        0x2000,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 257 },
		},
		{
			name: "Scanline 239 increments",
			start: ppu.PPU{
				Scanline:     239,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x2000,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x3001
			},
		},
		{
			name: "Scanline 260 leaves V alone",
			start: ppu.PPU{
				Scanline: 260,
				Dot:      256,
				Mask:     maskBackground,
				V:        0x2000,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 257 },
		},
		{
			name: "the pre-render line increments",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      256,
				Mask:     maskBackground,
				V:        0x2000,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 257
				p.V = 0x3001
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

func TestHorizontalCopy(t *testing.T) {
	tests := []drawTest{
		{
			// V $7BE0 has every bit set but coarse X and the left/right bit;
			// T $041F has only those. T stays as it is.
			name: "Dot 257 copies T's coarse X and left/right bit into V, keeping V's other bits (V $7BE0, T $041F to $7FFF)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      257,
				Mask:     maskBackground,
				V:        0x7BE0,
				T:        0x041F,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 258
				p.V = 0x7FFF
			},
		},
		{
			name: "the copy clears those bits where T's are 0 and leaves T's other bits behind (V $041F, T $7BE0 to $0000)",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      257,
				Mask:     maskBackground,
				V:        0x041F,
				T:        0x7BE0,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 258
				p.V = 0x0000
			},
		},
		{
			// V $2005: fine Y 2, coarse X 5. Dot 256 makes it fine Y 3, coarse
			// X 6; Dot 257 then takes T's coarse X 12 and left/right bit.
			name: "Dots 256-258 increment Y at 256, then copy at 257",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          256,
				Mask:         maskBackground,
				V:            0x2005,
				T:            0x040C,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 3,
			want: func(p *ppu.PPU) {
				p.Dot = 259
				p.V = 0x340C
			},
		},
		{
			name: "Dots 258-260 don't copy",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      258,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x041F,
			},
			dots: 3,
			want: func(p *ppu.PPU) { p.Dot = 261 },
		},
		{
			name: "rendering off doesn't copy",
			start: ppu.PPU{
				Scanline: 5,
				Dot:      257,
				Mask:     maskNoRendering,
				V:        0x0005,
				T:        0x041F,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 258 },
		},
		{
			name: "Scanline 240 doesn't copy",
			start: ppu.PPU{
				Scanline: 240,
				Dot:      257,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x041F,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 258 },
		},
		{
			name: "the pre-render line copies",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      257,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x041F,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 258
				p.V = 0x041F
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

func TestVerticalCopy(t *testing.T) {
	tests := []drawTest{
		{
			// V $041F has only coarse X and the left/right bit set; T $7BE0
			// has every other bit. Fine Y 7 sets V bit 12, still no A12
			// report while rendering. T stays as it is.
			name: "Dot 280 of the pre-render line copies T's fine Y, coarse Y and top/bottom bit into V, keeping V's other bits (V $041F, T $7BE0 to $7FFF)",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      280,
				Mask:     maskBackground,
				V:        0x041F,
				T:        0x7BE0,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 281
				p.V = 0x7FFF
			},
		},
		{
			name: "the copy clears those bits where T's are 0 and leaves T's other bits behind (V $7BE0, T $041F to $0000)",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      280,
				Mask:     maskBackground,
				V:        0x7BE0,
				T:        0x041F,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 281
				p.V = 0x0000
			},
		},
		{
			name: "Dots 277-279 don't copy",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      277,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x7BE0,
			},
			dots: 3,
			want: func(p *ppu.PPU) { p.Dot = 280 },
		},
		{
			// The copy repeats on every Dot from 280 to 304, so a T written
			// partway through still reaches V. Starting at 304 stands for
			// that write: V hasn't had this T copied yet.
			name: "Dot 304 still copies",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      304,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x7BE0,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 305
				p.V = 0x7BE5
			},
		},
		{
			// As for Dot 304: every Dot of 280-304 copies, not only the ends.
			name: "Dot 292, mid-range, copies too",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      292,
				Mask:     maskBackground,
				V:        0x0006,
				T:        0x3420,
			},
			dots: 1,
			want: func(p *ppu.PPU) {
				p.Dot = 293
				p.V = 0x3026
			},
		},
		{
			name: "Dots 305-307 don't copy",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      305,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x7BE0,
			},
			dots: 3,
			want: func(p *ppu.PPU) { p.Dot = 308 },
		},
		{
			name: "Scanline 239's Dots 280-304 don't copy",
			start: ppu.PPU{
				Scanline: 239,
				Dot:      280,
				Mask:     maskBackground,
				V:        0x0005,
				T:        0x7BE0,
			},
			dots: 25,
			want: func(p *ppu.PPU) { p.Dot = 305 },
		},
		{
			name: "rendering off doesn't copy",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      280,
				Mask:     maskNoRendering,
				V:        0x0005,
				T:        0x7BE0,
			},
			dots: 1,
			want: func(p *ppu.PPU) { p.Dot = 281 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}

// Whole lines, ending before the next Scanline's Dot 0 so nothing draws.
// They pin the V that drawScanlineBackground reads at Dot 0: two tiles past
// the first tile it draws.
func TestScrollLines(t *testing.T) {
	tests := []drawTest{
		{
			// V $30E2: fine Y 3, coarse Y 7, coarse X 2. T $5E9F: coarse X 31
			// in nametable 3, with fine Y 5 and coarse Y 20, which a visible
			// line doesn't copy. Dot 256 moves fine Y to 4, Dot 257 takes
			// coarse X 31 and the left/right bit, and Dots 328 and 336 step
			// to coarse X 1, back in the left nametable.
			name: "a visible Scanline, Dots 1-340, leaves V one row down at T's coarse X plus 2 tiles (coarse X 31 in nametable 1 wraps to 1 in nametable 0)",
			start: ppu.PPU{
				Scanline:     5,
				Dot:          1,
				Mask:         maskBackground,
				V:            0x30E2,
				T:            0x5E9F,
				OAM:          offscreenOAM(),
				SecondaryOAM: emptySecondaryOAM(),
			},
			dots: 340,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 6, 0
				p.V = 0x40E1
			},
		},
		{
			// V $0B6D: nametable 2, coarse Y 27, coarse X 13, left over from
			// the last Frame. T $2C45: fine Y 2, nametable 3, coarse Y 2,
			// coarse X 5. Dot 257 copies T's horizontal bits, Dots 280-304
			// its vertical ones, and Dots 328 and 336 step coarse X to 7.
			// The line ends the Frame.
			name: "the pre-render line, Dots 1-340, leaves V at T plus 2 tiles, ready for Scanline 0",
			start: ppu.PPU{
				Scanline: 261,
				Dot:      1,
				Mask:     maskBackground,
				V:        0x0B6D,
				T:        0x2C45,
			},
			dots: 340,
			want: func(p *ppu.PPU) {
				p.Scanline, p.Dot = 0, 0
				p.Frame = 1
				p.V = 0x2C47
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDraw(t, tt) })
	}
}
