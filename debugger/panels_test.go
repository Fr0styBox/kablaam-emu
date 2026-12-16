package debugger_test

import (
	"image/color"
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
