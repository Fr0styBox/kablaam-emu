package debugger_test

import (
	"fmt"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
)

// The PPU tray's Registers panel writes each register's value in a field,
// and decodes it in caption lines under or beside it.

func TestCtrlDetail(t *testing.T) {
	tests := []struct {
		name string
		ctrl byte
		want [2]string
	}{
		{"power-on", 0x00, [2]string{
			"NMI off  NT $2000  V += 1",
			"BG $0000  SPR $0000 8x8",
		}},
		// Bit 6 (EXT) does nothing on the NES, so the raw byte is its only
		// trace. 8x16 sprites ignore bit 3: each tile number's bit 0 picks
		// their pattern table.
		{"every bit set", 0xFF, [2]string{
			"NMI on  NT $2C00  V += 32",
			"BG $1000  SPR 8x16, tile bit 0 picks",
		}},
		// 8x8 sprites take their patterns from bit 3.
		{"8x8 sprites at $1000", 0x08, [2]string{
			"NMI off  NT $2000  V += 1",
			"BG $0000  SPR $1000 8x8",
		}},
		// One bit from each pair, to catch decodes that read the wrong bit.
		{"NMI, BG patterns $1000, nametable 1", 0x91, [2]string{
			"NMI on  NT $2400  V += 1",
			"BG $1000  SPR $0000 8x8",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := debugger.CtrlDetail(tt.ctrl); got != tt.want {
				t.Errorf("CtrlDetail($%02X) = %q, want %q", tt.ctrl, got, tt.want)
			}
		})
	}
}

func TestMaskDetail(t *testing.T) {
	tests := []struct {
		name string
		mask byte
		want [2]string
	}{
		{"power-on", 0x00, [2]string{
			"BG off, left 8 off  SPR off, left 8 off",
			"Greyscale off  Emphasis ---",
		}},
		{"every bit set", 0xFF, [2]string{
			"BG on, left 8 on  SPR on, left 8 on",
			"Greyscale on  Emphasis RGB",
		}},
		{"green emphasis, BG on, BG left on", 0x4A, [2]string{
			"BG on, left 8 on  SPR off, left 8 off",
			"Greyscale off  Emphasis -G-",
		}},
		{"sprites on, sprites left on, red and blue", 0xB4, [2]string{
			"BG off, left 8 off  SPR on, left 8 on",
			"Greyscale off  Emphasis R-B",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := debugger.MaskDetail(tt.mask); got != tt.want {
				t.Errorf("MaskDetail($%02X) = %q, want %q", tt.mask, got, tt.want)
			}
		})
	}
}

func TestVRAMDetail(t *testing.T) {
	// V and T are yyy NN YYYYY XXXXX: fine Y, nametable, coarse Y, coarse X.
	tests := []struct {
		addr uint16
		want string
	}{
		{0x0000, "NT 0  coarse X 0 Y 0  fine Y 0"},
		{0x7FFF, "NT 3  coarse X 31 Y 31  fine Y 7"},
		{0x23C0, "NT 0  coarse X 0 Y 30  fine Y 2"}, // the attribute table's address
		{0x1065, "NT 0  coarse X 5 Y 3  fine Y 1"},
		{0x0800, "NT 2  coarse X 0 Y 0  fine Y 0"},
		{0x0400, "NT 1  coarse X 0 Y 0  fine Y 0"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("$%04X", tt.addr), func(t *testing.T) {
			if got := debugger.VRAMDetail(tt.addr); got != tt.want {
				t.Errorf("VRAMDetail($%04X) = %q, want %q", tt.addr, got, tt.want)
			}
		})
	}
}
