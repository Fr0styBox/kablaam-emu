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
	// Only bit 7 (vblank) is checked: bits 5 and 6 are sprite flags
	// (milestone 5), and bits 0-4 are open bus (a Landmark).
	reads := []readTest{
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
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, V: 0x1234, T: 0x4AA5, X: 4, ReadBuffer: 0x56},
			reg:   6,
			v:     0xF5,
			want: func(p *ppu.PPU) {
				p.T = 0x35A5
				p.W = true
			},
		},
		{
			// $5A is the complement of T's low byte $A5, so every low bit
			// changes. T's high part $35 must stay, and V ($2BCD) shares
			// no byte with the result.
			name:  "second write stores the byte in T's low byte, copies T to V, and clears w",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2BCD, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:   6,
			v:     0x5A,
			want: func(p *ppu.PPU) {
				p.T = 0x355A
				p.V = 0x355A
				p.W = false
			},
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
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x2BCD, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			reg:   6,
			want:  func(p *ppu.PPU) {},
		},
	}
	for _, tt := range reads {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, tt) })
	}
}
