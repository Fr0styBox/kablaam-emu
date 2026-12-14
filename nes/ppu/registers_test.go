package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestPPUCTRL(t *testing.T) {
	writes := []writeTest{
		{
			name:  "writing register 0 stores the byte in Ctrl",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true},
			reg:   0,
			v:     0xA5,
			want: func(p *ppu.PPU) {
				p.Ctrl = 0xA5
				p.T = 0x0400 // bits 0-1 of $A5, into T bits 10-11
			},
		},
		{
			// T starts with every bit set, so the write must clear bit 10
			// and leave the rest alone. $A6 has bits 0-1 = 10, the reverse
			// of the row above, so the two rows can't both pass with a
			// fixed value.
			name:  "writing register 0 copies bits 0-1 into T bits 10-11",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x7FFF, X: 3, ReadBuffer: 0x56},
			reg:   0,
			v:     0xA6,
			want: func(p *ppu.PPU) {
				p.Ctrl = 0xA6
				p.T = 0x7BFF
			},
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// $2000 is write-only: what a read returns is open bus, not
			// checked here.
			name:  "reading register 0 changes nothing",
			start: ppu.PPU{Ctrl: 0x80, Mask: 0x34, VBlank: true, W: true},
			reg:   0,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}

func TestPPUMASK(t *testing.T) {
	writes := []writeTest{
		{
			name:  "writing register 1 stores the byte in Mask",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true},
			reg:   1,
			v:     0x5A,
			want:  func(p *ppu.PPU) { p.Mask = 0x5A },
		},
		{
			// Turning rendering off ($18 to $00) leaves the overflow flag
			// for the pre-render line to clear.
			name:  "writing register 1 with $00 leaves SpriteOverflow set",
			start: ppu.PPU{Mask: 0x18, SpriteOverflow: true},
			reg:   1,
			v:     0x00,
			want:  func(p *ppu.PPU) { p.Mask = 0x00 },
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// $2001 is write-only: what a read returns is open bus, not
			// checked here.
			name:  "reading register 1 changes nothing",
			start: ppu.PPU{Ctrl: 0x80, Mask: 0x34, VBlank: true, W: true},
			reg:   1,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}

func TestPPUSTATUS(t *testing.T) {
	// Bits 7 (vblank), 6 (sprite 0 hit) and 5 (sprite overflow) are checked;
	// bits 0-4 are open bus (a Landmark).
	reads := []readTest{
		{
			// Unlike vblank, the overflow flag survives the read. Vblank is
			// clear, so bit 7 is clear too.
			name:     "reading register 2 with SpriteOverflow set returns bit 5 set and leaves it set",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, SpriteOverflow: true},
			reg:      2,
			bits:     0xA0,
			wantBits: 0x20,
			want:     func(p *ppu.PPU) {},
		},
		{
			// The reverse of the row above: bit 7 set, bit 5 clear, so a
			// bit 5 set from the wrong flag, or always, fails.
			name:     "reading register 2 with vblank set and SpriteOverflow clear returns bit 5 clear",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true},
			reg:      2,
			bits:     0xA0,
			wantBits: 0x80,
			want:     func(p *ppu.PPU) { p.VBlank = false },
		},
		{
			// Like the overflow flag, the hit flag survives the read; only
			// the pre-render line clears it. Bits 7 and 5 are clear, so a
			// bit 6 taken from either flag fails.
			name:     "reading register 2 with SpriteZeroHit set returns bit 6 set and leaves it set",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, SpriteZeroHit: true},
			reg:      2,
			bits:     0xE0,
			wantBits: 0x40,
			want:     func(p *ppu.PPU) {},
		},
		{
			// The reverse: bits 7 and 5 set, bit 6 clear, so a bit 6 set
			// from the wrong flag, or always, fails.
			name:     "reading register 2 with vblank and SpriteOverflow set and SpriteZeroHit clear returns bit 6 clear",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, SpriteOverflow: true},
			reg:      2,
			bits:     0xE0,
			wantBits: 0xA0,
			want:     func(p *ppu.PPU) { p.VBlank = false },
		},
		{
			name:     "reading register 2 with vblank set returns bit 7 set and clears vblank",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true},
			reg:      2,
			bits:     0x80,
			wantBits: 0x80,
			want:     func(p *ppu.PPU) { p.VBlank = false },
		},
		{
			name:     "reading register 2 with vblank clear returns bit 7 clear",
			start:    ppu.PPU{Ctrl: 0x92, Mask: 0x34},
			reg:      2,
			bits:     0x80,
			wantBits: 0x00,
			want:     func(p *ppu.PPU) {},
		},
		{
			name:     "reading register 2 resets w",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, W: true},
			reg:      2,
			bits:     0x80,
			wantBits: 0x00,
			want:     func(p *ppu.PPU) { p.W = false },
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}

	writes := []writeTest{
		{
			// $2002 is read-only. $FF would set vblank if the write landed.
			name:  "writing register 2 changes nothing",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, W: true},
			reg:   2,
			v:     0xFF,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}
}

func TestOAMADDR(t *testing.T) {
	writes := []writeTest{
		{
			// OAMAddress starts at $A5 and $5A is its complement, so every
			// bit must change.
			name:  "writing register 3 stores the byte in OAMAddress",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x5678, OAMAddress: 0xA5},
			reg:   3,
			v:     0x5A,
			want:  func(p *ppu.PPU) { p.OAMAddress = 0x5A },
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// $2003 is write-only: what a read returns is open bus, not
			// checked here.
			name:  "reading register 3 changes nothing",
			start: ppu.PPU{Ctrl: 0x80, Mask: 0x34, VBlank: true, W: true, OAMAddress: 0xA5},
			reg:   3,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}

func TestOAMDATA(t *testing.T) {
	writes := []writeTest{
		{
			// $43 is byte 3 of sprite 16, its X position, so all 8 bits are
			// stored. OAM $43 starts at $5A, the complement of $A5, so every
			// bit must change.
			name:  "writing at OAMAddress $43 stores the byte in OAM $43 and adds 1 to OAMAddress",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x5678, OAMAddress: 0x43, OAM: [256]byte{0x43: 0x5A}},
			reg:   4,
			v:     0xA5,
			want: func(p *ppu.PPU) {
				p.OAM[0x43] = 0xA5
				p.OAMAddress = 0x44
			},
		},
		{
			// $42 is byte 2 of sprite 16, its attributes. Bits 2-4 of an
			// attribute byte don't exist in OAM, so they are never stored.
			// $42 rather than $02, so a check for one fixed address fails.
			name:  "writing $FF at OAMAddress $42, an attribute byte, stores $E3",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x5678, OAMAddress: 0x42},
			reg:   4,
			v:     0xFF,
			want: func(p *ppu.PPU) {
				p.OAM[0x42] = 0xE3
				p.OAMAddress = 0x43
			},
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// Unlike a write, a read leaves OAMAddress where it is.
			name:     "reading at OAMAddress $87 returns OAM $87 and leaves OAMAddress alone",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x5678, OAMAddress: 0x87, OAM: [256]byte{0x87: 0xC9}},
			reg:      4,
			bits:     0xFF,
			wantBits: 0xC9,
			want:     func(p *ppu.PPU) {},
		},
		{
			// A second address and value, so a read that returns a fixed
			// byte or a fixed address's byte fails one of the two rows.
			name:     "reading at OAMAddress $1E returns OAM $1E",
			start:    ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x5678, OAMAddress: 0x1E, OAM: [256]byte{0x1E: 0x36, 0x87: 0xC9}},
			reg:      4,
			bits:     0xFF,
			wantBits: 0x36,
			want:     func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}

func TestPPUSCROLL(t *testing.T) {
	writes := []writeTest{
		{
			// $7B is %01111_011: coarse X 15 in bits 3-7, fine X 3 in bits
			// 0-2. T starts with every bit set, so T bit 4 must clear and
			// bits 5-14 must stay set. X starts at %100, so every bit of X
			// must change.
			name:  "first write stores bits 3-7 in T bits 0-4 and bits 0-2 in X, and sets w",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, V: 0x1234, T: 0x7FFF, X: 4, ReadBuffer: 0x56},
			reg:   5,
			v:     0x7B,
			want: func(p *ppu.PPU) {
				p.T = 0x7FEF
				p.X = 3
				p.W = true
			},
		},
		{
			// $AF is %10101_111: coarse Y %10101 in bits 3-7, fine Y 7 in
			// bits 0-2. T starts with only bits 0-4 and 10-11 set, which
			// must stay set. The two fields differ, so swapping them fails.
			name:  "second write stores bits 0-2 in T bits 12-14 and bits 3-7 in T bits 5-9, and clears w",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x0C1F, X: 4, ReadBuffer: 0x56},
			reg:   5,
			v:     0xAF,
			want: func(p *ppu.PPU) {
				p.T = 0x7EBF // $0C1F | fine Y 7<<12 | coarse Y %10101<<5
				p.W = false
			},
		},
		{
			// $50 is %01010_000: coarse Y %01010, fine Y 0, the bits the
			// row above leaves clear. T starts with every bit set, so the
			// fine Y and coarse Y bits written as 0 must clear.
			name:  "second write clears the T bits it doesn't set",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x7FFF, X: 4, ReadBuffer: 0x56},
			reg:   5,
			v:     0x50,
			want: func(p *ppu.PPU) {
				p.T = 0x0D5F // $0C1F | coarse Y %01010<<5
				p.W = false
			},
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// $2005 is write-only: what a read returns is open bus, not
			// checked here. W starts set: unlike a $2002 read, this read
			// must not reset it.
			name:  "reading register 5 changes nothing",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x7FFF, X: 4, ReadBuffer: 0x56},
			reg:   5,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}

func TestPPUADDR(t *testing.T) {
	writes := []writeTest{
		{
			// $F5 is %11_110101: bits 0-5 are %110101, and bits 6-7, which
			// must not reach T, are set. T bits 8-13 start at %001010, so
			// bits set and cleared both show; bit 14 starts set and must
			// clear; the low byte $A5 must stay.
			name:  "first write stores bits 0-5 in T bits 8-13, clears T bit 14, and sets w",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, V: 0x1234, A12: true, T: 0x4AA5, X: 4, ReadBuffer: 0x56},
			reg:   6,
			v:     0xF5,
			want: func(p *ppu.PPU) {
				p.T = 0x35A5
				p.W = true
			},
		},
		{
			// $5A is the complement of T's low byte $A5, so every low bit
			// changes. T's high part $35 must stay, and V ($3BCD) shares
			// no byte with the result. V bit 12 is set before and after,
			// so A12 doesn't change.
			name:  "second write stores the byte in T's low byte, copies T to V, and clears w",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3BCD, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x355A
				p.V = 0x355A
				p.W = false
			},
		},
		{
			// V goes from $0BCD to $155A: bit 12 rises, so A12 goes high.
			name:  "second write that sets V bit 12 reports A12 high with Dots",
			start: ppu.PPU{Dots: 5000, W: true, V: 0x0BCD, T: 0x15A5},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x155A
				p.V = 0x155A
				p.W = false
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 5000 },
		},
		{
			// V goes from $1BCD to $055A: bit 12 falls, so A12 goes low. The
			// fake starts with a high report on record, so a call that
			// leaves A12High alone still fails.
			name:  "second write that clears V bit 12 reports A12 low with Dots",
			start: ppu.PPU{Dots: 7777, W: true, V: 0x1BCD, A12: true, T: 0x05A5},
			cart:  fakeCartridge{A12Calls: 3, A12High: true, A12Dots: 1234},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x055A
				p.V = 0x055A
				p.W = false
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 4, false, 7777 },
		},
		{
			// $15 sets T bit 12, but V ($0BCD) keeps bit 12 clear, and A12
			// follows V, so there is nothing to report until the second
			// write.
			name:  "first write that sets T bit 12 reports nothing",
			start: ppu.PPU{Dots: 1357, V: 0x0BCD, T: 0x05A5},
			reg:   6,
			v:     0x15,
			want: func(p *ppu.PPU) {
				p.T = 0x15A5
				p.W = true
			},
		},
		{
			// V goes from $1BCD to $155A: bit 12 stays set, so there is no
			// change to report.
			name:  "second write that leaves V bit 12 high reports nothing",
			start: ppu.PPU{Dots: 2468, W: true, V: 0x1BCD, A12: true, T: 0x15A5},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x155A
				p.V = 0x155A
				p.W = false
			},
		},
		{
			// The write that reports A12 high, made on Scanline 30 with
			// rendering on. The fetches drive A12 there, not V, and with
			// the background at $0000 they hold it low: V bit 12 rising
			// is no change to report.
			name:  "second write while rendering on Scanline 30 reports no A12",
			start: ppu.PPU{Scanline: 30, Dot: 98, Dots: 190000, Mask: maskBackground, W: true, V: 0x0BCD, T: 0x15A5},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x155A
				p.V = 0x155A
				p.W = false
			},
		},
		{
			// The same write on Scanline 240: rendering is on, but the line
			// fetches nothing, so V drives A12 and its bit 12 rising is
			// reported, with Dots.
			name:  "second write on Scanline 240 with rendering on reports A12 from V",
			start: ppu.PPU{Scanline: 240, Dot: 98, Dots: 200000, Mask: maskBackground, W: true, V: 0x0BCD, T: 0x15A5},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x155A
				p.V = 0x155A
				p.W = false
				p.A12 = true
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 1, true, 200000 },
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// $2006 is write-only: what a read returns is open bus, not
			// checked here. W starts set: unlike a $2002 read, this read
			// must not reset it.
			name:  "reading register 6 changes nothing",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2BCD, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:   6,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}

func TestPPUDATA(t *testing.T) {
	writes := []writeTest{
		{
			// CHR $0123 starts at $00, so the write must reach the
			// cartridge at exactly that address.
			name:     "writing at V $0123 writes CHR $0123 and adds 1 to V",
			start:    ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x0123, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:      7,
			v:        0xA7,
			want:     func(p *ppu.PPU) { p.V = 0x0124 },
			wantCart: func(c *fakeCartridge) { c.CHR[0x0123] = 0xA7 },
		},
		{
			// Ctrl $16 is $12, as in the row above, plus bit 2: the
			// increment goes from 1 to 32, across a row of nametable tiles.
			name:     "writing with Ctrl bit 2 set adds 32 to V",
			start:    ppu.PPU{Scanline: 241, Ctrl: 0x16, Mask: 0x34, VBlank: true, W: true, V: 0x0123, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:      7,
			v:        0xA7,
			want:     func(p *ppu.PPU) { p.V = 0x0143 },
			wantCart: func(c *fakeCartridge) { c.CHR[0x0123] = 0xA7 },
		},
		{
			// The write goes to CHR $0FFF, then V steps to $1000: bit 12
			// rises, so A12 goes high.
			name:     "writing at V $0FFF reports A12 high as V steps to $1000",
			start:    ppu.PPU{Dots: 4242, V: 0x0FFF},
			reg:      7,
			v:        0x9A,
			want:     func(p *ppu.PPU) { p.V, p.A12 = 0x1000, true },
			wantCart: func(c *fakeCartridge) { c.CHR[0x0FFF], c.A12Calls, c.A12High, c.A12Dots = 0x9A, 1, true, 4242 },
		},
		{
			// Ctrl bit 2 makes the step 32: V goes from $0FF0 to $1010, and
			// bit 12 rises.
			name:     "writing with Ctrl bit 2 set at V $0FF0 reports A12 high as V steps to $1010",
			start:    ppu.PPU{Dots: 6060, Ctrl: 0x04, V: 0x0FF0},
			reg:      7,
			v:        0x3C,
			want:     func(p *ppu.PPU) { p.V, p.A12 = 0x1010, true },
			wantCart: func(c *fakeCartridge) { c.CHR[0x0FF0], c.A12Calls, c.A12High, c.A12Dots = 0x3C, 1, true, 6060 },
		},
		{
			// Horizontal mirroring shares $2000 and $2400: both are the
			// first 1 KiB of Nametables. The cartridge must not change.
			name:  "writing at V $2412 with horizontal mirroring stores Nametables $012",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2412, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x012] = 0xA7
				p.V = 0x2413
			},
		},
		{
			// Horizontal: $2800 and $2C00 are the second 1 KiB.
			name:  "writing at V $2812 with horizontal mirroring stores Nametables $412",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2812, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x412] = 0xA7
				p.V = 0x2813
			},
		},
		{
			// Vertical: $2000 and $2800 are the first 1 KiB, $2400 and
			// $2C00 the second.
			name:  "writing at V $2412 with vertical mirroring stores Nametables $412",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2412, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Vertical},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x412] = 0xA7
				p.V = 0x2413
			},
		},
		{
			name:  "writing at V $2812 with vertical mirroring stores Nametables $012",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2812, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Vertical},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x012] = 0xA7
				p.V = 0x2813
			},
		},
		{
			// $3000-$3EFF mirrors $2000-$2EFF, so $3812 is $2812: with
			// horizontal mirroring, the second 1 KiB.
			name:  "writing at V $3812 mirrors $2812",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3812, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x412] = 0xA7
				p.V = 0x3813
			},
		},
		{
			// $3412 is $2412: with horizontal mirroring, the first 1 KiB.
			name:  "writing at V $3412 with horizontal mirroring mirrors $2412",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3412, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x012] = 0xA7
				p.V = 0x3413
			},
		},
		{
			// $3000 is the first address of the mirror, and is $2000: with
			// horizontal mirroring, the start of the first 1 KiB.
			name:  "writing at V $3000 with horizontal mirroring stores Nametables $000",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3000, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x000] = 0xA7
				p.V = 0x3001
			},
		},
		{
			// The PPU's address bus is 14 bits, so V bit 14 doesn't reach
			// it: $4123 is $0123. V itself keeps bit 14; incrementing V
			// past $3FFF gets there.
			name:     "writing at V $4123 writes CHR $0123",
			start:    ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x4123, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:      7,
			v:        0xA7,
			want:     func(p *ppu.PPU) { p.V = 0x4124 },
			wantCart: func(c *fakeCartridge) { c.CHR[0x0123] = 0xA7 },
		},
		{
			// Dropping bit 14 makes $6412 $2412, a nametable address: with
			// horizontal mirroring, the first 1 KiB.
			name:  "writing at V $6412 with horizontal mirroring stores Nametables $012",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x6412, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xA7,
			want: func(p *ppu.PPU) {
				p.Nametables[0x012] = 0xA7
				p.V = 0x6413
			},
		},
		{
			// Palette RAM starts at $3F00, so $3F05 is entry $05. The write
			// changes $15 to $2A, setting bits 1, 3 and 5 and clearing bits
			// 0, 2 and 4. It goes to palette RAM only: the nametable byte
			// under $3F05 stays as it was, which the whole-struct compare
			// checks.
			name:  "writing at V $3F05 stores Palette $05 and adds 1 to V",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3F05, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56, Palette: [32]byte{0x05: 0x15}},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0x2A,
			want: func(p *ppu.PPU) {
				p.Palette[0x05] = 0x2A
				p.V = 0x3F06
			},
		},
		{
			// Palette RAM is 6 bits wide, so $D5 is stored as $15. Against
			// the start value $2A, this sets bits 0, 2 and 4 and clears bits
			// 1, 3 and 5, the opposite of the row above. Entry $1E also needs
			// index bit 4, so a 4-bit index fails.
			name:  "writing $D5 at V $3F1E stores $15, only bits 0-5",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3F1E, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56, Palette: [32]byte{0x1E: 0x2A}},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0xD5,
			want: func(p *ppu.PPU) {
				p.Palette[0x1E] = 0x15
				p.V = 0x3F1F
			},
		},
		{
			// The 32 bytes repeat up to $3FFF, so $3FF7 is entry $17. $17
			// isn't one of the entries $3F10-$3F1C share with $3F00-$3F0C.
			name:  "writing at V $3FF7 mirrors $3F17",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3FF7, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56, Palette: [32]byte{0x17: 0x03}},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0x2C,
			want: func(p *ppu.PPU) {
				p.Palette[0x17] = 0x2C
				p.V = 0x3FF8
			},
		},
		{
			// $3F10 is the same byte as $3F00, so the write lands in entry
			// $00. Entry $10 starts with its own value, which must stay.
			name:  "writing at V $3F10 stores Palette $00",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3F10, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56, Palette: [32]byte{0x00: 0x0F, 0x10: 0x21}},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0x31,
			want: func(p *ppu.PPU) {
				p.Palette[0x00] = 0x31
				p.V = 0x3F11
			},
		},
		{
			// $3F1C is the same byte as $3F0C, so a case for $3F10 alone
			// fails here.
			name:  "writing at V $3F1C stores Palette $0C",
			start: ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3F1C, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56, Palette: [32]byte{0x0C: 0x1A, 0x1C: 0x07}},
			cart:  fakeCartridge{Mirror: ppu.Horizontal},
			reg:   7,
			v:     0x26,
			want: func(p *ppu.PPU) {
				p.Palette[0x0C] = 0x26
				p.V = 0x3F1D
			},
		},
	}
	for _, tt := range writes {
		t.Run(tt.name, func(t *testing.T) { checkWrite(t, tt) })
	}

	reads := []readTest{
		{
			// A read returns the byte the previous read fetched, $56, and
			// fetches the byte at V, $C3, for the next one.
			name: "reading returns the buffer and loads the buffer from the nametable byte at V, adding 1 to V",
			start: ppu.PPU{
				Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2412, T: 0x35A5, X: 4, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x012: 0xC3},
			},
			cart:     fakeCartridge{Mirror: ppu.Horizontal},
			reg:      7,
			bits:     0xFF,
			wantBits: 0x56,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0xC3
				p.V = 0x2413
			},
		},
		{
			name:     "reading at V $0123 loads the buffer from CHR $0123",
			start:    ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x0123, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:     fakeCartridge{CHR: [0x2000]byte{0x0123: 0xC3}},
			reg:      7,
			bits:     0xFF,
			wantBits: 0x56,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0xC3
				p.V = 0x0124
			},
		},
		{
			name: "reading with Ctrl bit 2 set adds 32 to V",
			start: ppu.PPU{
				Scanline: 241, Ctrl: 0x16, Mask: 0x34, VBlank: true, W: true, V: 0x2412, T: 0x35A5, X: 4, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x012: 0xC3},
			},
			cart:     fakeCartridge{Mirror: ppu.Horizontal},
			reg:      7,
			bits:     0xFF,
			wantBits: 0x56,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0xC3
				p.V = 0x2432
			},
		},
		{
			// The read fills the buffer from CHR $1FFF, then V steps to
			// $2000: bit 12 falls, so A12 goes low. The fake starts with a
			// high report on record, as A12 would be at V $1FFF.
			name:     "reading at V $1FFF reports A12 low as V steps to $2000",
			start:    ppu.PPU{Dots: 9090, V: 0x1FFF, A12: true, ReadBuffer: 0x56},
			cart:     fakeCartridge{CHR: [0x2000]byte{0x1FFF: 0xE1}, A12Calls: 2, A12High: true, A12Dots: 8080},
			reg:      7,
			bits:     0xFF,
			wantBits: 0x56,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0xE1
				p.V = 0x2000
				p.A12 = false
			},
			wantCart: func(c *fakeCartridge) { c.A12Calls, c.A12High, c.A12Dots = 3, false, 9090 },
		},
		{
			// V goes from $1234 to $1235: bit 12 stays set, so there is no
			// change to report.
			name:     "reading at V $1234 reports nothing as V steps to $1235",
			start:    ppu.PPU{Dots: 3131, V: 0x1234, A12: true, ReadBuffer: 0x56},
			cart:     fakeCartridge{CHR: [0x2000]byte{0x1234: 0x4B}},
			reg:      7,
			bits:     0xFF,
			wantBits: 0x56,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0x4B
				p.V = 0x1235
			},
		},
		{
			// A palette read isn't buffered: it returns entry $05, $2B, at
			// once, not the buffer's $56. The buffer still takes a byte, the
			// nametable byte under the palette: $3F05 - $1000 is $2F05,
			// which horizontal mirroring puts at Nametables $705. Bits 6-7
			// are open bus, a Landmark, so only bits 0-5 are checked.
			name: "reading at V $3F05 returns Palette $05 at once and loads the buffer from the nametable byte at V $2F05, adding 1 to V",
			start: ppu.PPU{
				Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3F05, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x705: 0xC3},
				Palette:    [32]byte{0x05: 0x2B},
			},
			cart:     fakeCartridge{Mirror: ppu.Horizontal},
			reg:      7,
			bits:     0x3F,
			wantBits: 0x2B,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0xC3
				p.V = 0x3F06
			},
		},
		{
			// $3F1C is the same byte as $3F0C, so the read returns entry
			// $0C's $1B, not entry $1C's $2D. The buffer takes $2F1C,
			// Nametables $71C.
			name: "reading at V $3F1C returns Palette $0C",
			start: ppu.PPU{
				Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3F1C, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x71C: 0x9E},
				Palette:    [32]byte{0x0C: 0x1B, 0x1C: 0x2D},
			},
			cart:     fakeCartridge{Mirror: ppu.Horizontal},
			reg:      7,
			bits:     0x3F,
			wantBits: 0x1B,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0x9E
				p.V = 0x3F1D
			},
		},
		{
			// The 32 bytes repeat up to $3FFF, so $3FF7 is entry $17. The
			// buffer takes $2FF7, Nametables $7F7.
			name: "reading at V $3FF7 returns Palette $17",
			start: ppu.PPU{
				Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x3FF7, A12: true, T: 0x35A5, X: 4, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x7F7: 0x4D},
				Palette:    [32]byte{0x17: 0x39},
			},
			cart:     fakeCartridge{Mirror: ppu.Horizontal},
			reg:      7,
			bits:     0x3F,
			wantBits: 0x39,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0x4D
				p.V = 0x3FF8
			},
		},
		{
			// V bit 14 doesn't reach memory, so $4123 is CHR $0123, not
			// palette RAM: the read is buffered like any CHR read.
			name:     "reading at V $4123 is buffered, as at $0123",
			start:    ppu.PPU{Scanline: 241, Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x4123, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:     fakeCartridge{CHR: [0x2000]byte{0x0123: 0xC3}},
			reg:      7,
			bits:     0xFF,
			wantBits: 0x56,
			want: func(p *ppu.PPU) {
				p.ReadBuffer = 0xC3
				p.V = 0x4124
			},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}
