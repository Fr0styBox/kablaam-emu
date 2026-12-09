package debugger_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestCPULines(t *testing.T) {
	tests := []struct {
		name   string
		cpu    cpu.CPU
		cycles uint64
		want   []string
	}{
		{
			name:   "after reset",
			cpu:    cpu.CPU{PC: 0x8000, SP: 0xFD, P: 0x24},
			cycles: 7,
			want: []string{
				"PC $8000  SP $FD",
				"A $00  X $00  Y $00",
				"P $24  nv-bdIzc",
				"Cycles 7",
			},
		},
		{
			name:   "every flag set",
			cpu:    cpu.CPU{PC: 0xC5F5, SP: 0x00, A: 0xAA, X: 0x0F, Y: 0x80, P: 0xFF},
			cycles: 29_781,
			want: []string{
				"PC $C5F5  SP $00",
				"A $AA  X $0F  Y $80",
				"P $FF  NV-BDIZC",
				"Cycles 29781",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := debugger.CPULines(&tt.cpu, tt.cycles)
			if !slices.Equal(got, tt.want) {
				t.Errorf("CPULines() =\n%q\nwant\n%q", got, tt.want)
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

func TestOAMRows(t *testing.T) {
	var p ppu.PPU
	copy(p.OAM[0:], []byte{0x10, 0xA2, 0x03, 0x50})   // sprite 0
	copy(p.OAM[252:], []byte{0xEF, 0xFF, 0xE3, 0xF8}) // sprite 63

	got := debugger.OAMRows(&p)

	if len(got) != 64 {
		t.Fatalf("len(OAMRows()) = %d, want 64, one per sprite", len(got))
	}
	tests := []struct {
		name   string
		sprite int
		want   string
	}{
		{"first sprite", 0, " 0  Y $10  Tile $A2  Attr $03  X $50"},
		{"untouched sprite", 1, " 1  Y $00  Tile $00  Attr $00  X $00"},
		{"last sprite", 63, "63  Y $EF  Tile $FF  Attr $E3  X $F8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got[tt.sprite] != tt.want {
				t.Errorf("OAMRows()[%d] = %q, want %q", tt.sprite, got[tt.sprite], tt.want)
			}
		})
	}
}

func TestBreakpointsLine(t *testing.T) {
	tests := []struct {
		name string
		pcs  []uint16
		want string
	}{
		{"none", nil, "Breakpoints: none"},
		{"one", []uint16{0x8002}, "Breakpoints: $8002"},
		{"several", []uint16{0x0000, 0x8002, 0xFFFF}, "Breakpoints: $0000 $8002 $FFFF"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := debugger.BreakpointsLine(tt.pcs); got != tt.want {
				t.Errorf("BreakpointsLine(%04X) = %q, want %q", tt.pcs, got, tt.want)
			}
		})
	}
}

func TestParsePC(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		want   uint16
		wantOK bool
	}{
		{"hex", "8002", 0x8002, true},
		{"with a dollar", "$8002", 0x8002, true},
		{"lower case", "c000", 0xC000, true},
		{"spaces around", " C000 ", 0xC000, true},
		{"one digit", "0", 0x0000, true},
		{"highest address", "FFFF", 0xFFFF, true},
		{"empty", "", 0, false},
		{"dollar alone", "$", 0, false},
		{"past 16 bits", "10000", 0, false},
		{"not hex", "80G2", 0, false},
		{"negative", "-1", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := debugger.ParsePC(tt.text)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ParsePC(%q) = $%04X, %t, want $%04X, %t", tt.text, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
