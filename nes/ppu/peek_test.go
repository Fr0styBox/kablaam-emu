package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestPeek(t *testing.T) {
	tests := []peekTest{
		{
			// V is elsewhere, so a read at V fails, and ReadBuffer differs
			// from CHR $0123, so returning the buffer fails too.
			name:  "peeking $0123 returns CHR $0123 and changes nothing",
			start: ppu.PPU{Ctrl: 0x12, Mask: 0x34, VBlank: true, W: true, V: 0x1234, T: 0x35A5, X: 4, ReadBuffer: 0x56},
			cart:  fakeCartridge{CHR: [0x2000]byte{0x0123: 0xC3, 0x1234: 0x9A}},
			addr:  0x0123,
			want:  0xC3,
		},
		{
			// $1ABC has A12 high and V $0123 has it low, so a Peek that
			// moved V there and back would report A12 twice. The fake starts
			// with a low report on record, as A12 would be at V $0123.
			name:  "peeking $1ABC returns CHR $1ABC and reports no A12",
			start: ppu.PPU{Dots: 9090, W: true, V: 0x0123, ReadBuffer: 0x56},
			cart:  fakeCartridge{CHR: [0x2000]byte{0x0123: 0xC3, 0x1ABC: 0x7E}, A12Calls: 2, A12Dots: 8080},
			addr:  0x1ABC,
			want:  0x7E,
		},
		{
			// Each nametable row also fills the byte the other layout would
			// pick, so a wrong decode returns that instead.
			name: "peeking $2412 with horizontal mirroring returns Nametables $012",
			start: ppu.PPU{
				W: true, V: 0x2000, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x012: 0xC3, 0x412: 0x3C},
			},
			cart: fakeCartridge{Mirror: ppu.Horizontal},
			addr: 0x2412,
			want: 0xC3,
		},
		{
			name: "peeking $2412 with vertical mirroring returns Nametables $412",
			start: ppu.PPU{
				W: true, V: 0x2000, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x012: 0xD4, 0x412: 0x4D},
			},
			cart: fakeCartridge{Mirror: ppu.Vertical},
			addr: 0x2412,
			want: 0x4D,
		},
		{
			// $3812 is $2812, which horizontal mirroring puts in the second
			// 1 KiB.
			name: "peeking $3812 mirrors $2812",
			start: ppu.PPU{
				W: true, V: 0x2000, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x012: 0xE5, 0x412: 0x5E},
			},
			cart: fakeCartridge{Mirror: ppu.Horizontal},
			addr: 0x3812,
			want: 0x5E,
		},
		{
			// A $2007 read at $3F05 returns the palette byte but refills the
			// buffer from the nametable byte under it, at $2F05: Nametables
			// $705 with horizontal mirroring.
			name: "peeking $3F05 returns Palette $05 and leaves the read buffer alone",
			start: ppu.PPU{
				W: true, V: 0x2000, ReadBuffer: 0x56,
				Nametables: [2048]byte{0x705: 0xA7},
				Palette:    [32]byte{0x05: 0x2A},
			},
			cart: fakeCartridge{Mirror: ppu.Horizontal},
			addr: 0x3F05,
			want: 0x2A,
		},
		{
			// Palette $10 is never read, so a Peek that reads it returns $11.
			name:  "peeking $3F10 returns Palette $00",
			start: ppu.PPU{W: true, V: 0x2000, ReadBuffer: 0x56, Palette: [32]byte{0x00: 0x0F, 0x10: 0x11}},
			addr:  0x3F10,
			want:  0x0F,
		},
		{
			name:  "peeking $3FF7 returns Palette $17",
			start: ppu.PPU{W: true, V: 0x2000, ReadBuffer: 0x56, Palette: [32]byte{0x07: 0x07, 0x17: 0x27}},
			addr:  0x3FF7,
			want:  0x27,
		},
		{
			// The address bus is 14 bits, so a caller can pass V, whose bit
			// 14 rendering can set, as is. Kept, bits 14-15 would land in the
			// palette, so Palette $03 holds a byte that fails the row.
			name:  "peeking $C123 ignores bits 14-15 and returns CHR $0123",
			start: ppu.PPU{W: true, V: 0x2000, ReadBuffer: 0x56, Palette: [32]byte{0x03: 0x13}},
			cart:  fakeCartridge{CHR: [0x2000]byte{0x0123: 0xC3}},
			addr:  0xC123,
			want:  0xC3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkPeek(t, tt) })
	}
}
