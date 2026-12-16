package debugger_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestFlags(t *testing.T) {
	// Set flags are upper case, clear ones lower; bit 5 is '-' either way.
	tests := []struct {
		name string
		p    uint8
		want string
	}{
		{"after reset", 0x24, "nv-bdIzc"},
		{"every flag set", 0xFF, "NV-BDIZC"},
		{"none set", 0x00, "nv-bdizc"},
		{"N and C", 0x81, "Nv-bdizC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := debugger.Flags(tt.p); got != tt.want {
				t.Errorf("Flags($%02X) = %q, want %q", tt.p, got, tt.want)
			}
		})
	}
}

func TestGroupDigits(t *testing.T) {
	// Counters are grouped in threes by spaces: 6 838 112.
	tests := []struct {
		n    uint64
		want string
	}{
		{0, "0"},
		{7, "7"},
		{999, "999"},
		{1_000, "1 000"},
		{29_781, "29 781"},
		{6_838_112, "6 838 112"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := debugger.GroupDigits(tt.n); got != tt.want {
				t.Errorf("GroupDigits(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}

func TestPPULines(t *testing.T) {
	tests := []struct {
		name string
		ppu  ppu.PPU
		want []string
	}{
		{
			name: "power-on",
			ppu:  ppu.PPU{},
			want: []string{
				"Scanline 0  Dot 0  Frame 0",
				"Ctrl $00  NMI off  Nametable $2000  V += 1",
				"BG patterns $0000  Sprites $0000 8x8",
				"Mask $00  BG off, left off  Sprites off, left off",
				"Greyscale off  Emphasis ---",
				"V $0000  NT 0  coarse X 0 Y 0  fine Y 0",
				"T $0000  NT 0  coarse X 0 Y 0  fine Y 0",
				"X 0  W 0",
			},
		},
		{
			// Ctrl bit 6 (EXT) does nothing on the NES, so the raw byte is
			// its only trace. 8x16 sprites ignore bit 3: each tile number's
			// bit 0 picks their pattern table.
			name: "every bit set",
			ppu: ppu.PPU{
				Scanline: 241, Dot: 1, Frame: 60,
				Ctrl: 0xFF, Mask: 0xFF,
				V: 0x7FFF, T: 0x23C0, X: 7, W: true,
			},
			want: []string{
				"Scanline 241  Dot 1  Frame 60",
				"Ctrl $FF  NMI on  Nametable $2C00  V += 32",
				"BG patterns $1000  Sprites 8x16, tile bit 0 picks patterns",
				"Mask $FF  BG on, left on  Sprites on, left on",
				"Greyscale on  Emphasis RGB",
				"V $7FFF  NT 3  coarse X 31 Y 31  fine Y 7",
				"T $23C0  NT 0  coarse X 0 Y 30  fine Y 2", // the attribute table's address
				"X 7  W 1",
			},
		},
		{
			// 8x8 sprites take their patterns from bit 3.
			name: "8x8 sprites at $1000",
			ppu:  ppu.PPU{Ctrl: 0x08, V: 0x1065, T: 0x0800},
			want: []string{
				"Scanline 0  Dot 0  Frame 0",
				"Ctrl $08  NMI off  Nametable $2000  V += 1",
				"BG patterns $0000  Sprites $1000 8x8",
				"Mask $00  BG off, left off  Sprites off, left off",
				"Greyscale off  Emphasis ---",
				"V $1065  NT 0  coarse X 5 Y 3  fine Y 1",
				"T $0800  NT 2  coarse X 0 Y 0  fine Y 0",
				"X 0  W 0",
			},
		},
		{
			// One bit from each pair, to catch decodes that read the wrong bit.
			name: "mixed bits",
			ppu: ppu.PPU{
				Scanline: 261, Dot: 340, Frame: 1,
				Ctrl: 0x91, // NMI, BG patterns $1000, nametable 1
				Mask: 0x4A, // green emphasis, BG on, BG left on
				V:    0x0400, T: 0x0400, X: 3,
			},
			want: []string{
				"Scanline 261  Dot 340  Frame 1",
				"Ctrl $91  NMI on  Nametable $2400  V += 1",
				"BG patterns $1000  Sprites $0000 8x8",
				"Mask $4A  BG on, left on  Sprites off, left off",
				"Greyscale off  Emphasis -G-",
				"V $0400  NT 1  coarse X 0 Y 0  fine Y 0",
				"T $0400  NT 1  coarse X 0 Y 0  fine Y 0",
				"X 3  W 0",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := debugger.PPULines(&tt.ppu)
			if !slices.Equal(got, tt.want) {
				t.Errorf("PPULines() =\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}

func TestSwatches(t *testing.T) {
	var p ppu.PPU
	p.Palette[0] = 0x0F  // the backdrop: black
	p.Palette[1] = 0x30  // white
	p.Palette[5] = 0x16  // red
	p.Palette[17] = 0x2A // green: sprite palette 0, colour 1
	// Entry 16 is sprite palette 0's colour 0, which shares the backdrop's
	// byte, so whatever sits in its own slot is never read.
	p.Palette[16] = 0x30
	// Palette RAM holds 6 bits. Bits 6-7 of a byte must not be read as the
	// frame buffer's emphasis bits, which would dim the swatch.
	p.Palette[3] = 0xF0 // colour $30 with bits 6-7 set

	got := debugger.Swatches(&p)

	black := color.RGBA{0x00, 0x00, 0x00, 0xFF}
	white := color.RGBA{0xFF, 0xFE, 0xFF, 0xFF}
	grey := color.RGBA{0x66, 0x66, 0x66, 0xFF} // colour $00, what untouched entries hold
	tests := []struct {
		name  string
		entry int
		want  debugger.Swatch
	}{
		{"backdrop", 0, debugger.Swatch{Value: 0x0F, RGBA: black}},
		{"background colour", 1, debugger.Swatch{Value: 0x30, RGBA: white}},
		{"untouched entry", 2, debugger.Swatch{Value: 0x00, RGBA: grey}},
		{"bits above the colour ignored", 3, debugger.Swatch{Value: 0x30, RGBA: white}},
		{"second background palette", 5, debugger.Swatch{Value: 0x16, RGBA: color.RGBA{0xB5, 0x31, 0x20, 0xFF}}},
		{"sprite colour 0 shows the backdrop", 16, debugger.Swatch{Value: 0x0F, RGBA: black}},
		{"sprite colour", 17, debugger.Swatch{Value: 0x2A, RGBA: color.RGBA{0x5C, 0xE4, 0x30, 0xFF}}},
		{"last entry", 31, debugger.Swatch{Value: 0x00, RGBA: grey}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got[tt.entry] != tt.want {
				t.Errorf("Swatches()[%d] = %+v, want %+v", tt.entry, got[tt.entry], tt.want)
			}
		})
	}
}
