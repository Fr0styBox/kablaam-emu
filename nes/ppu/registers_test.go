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
			want:  func(p *ppu.PPU) { p.Ctrl = 0xA5 },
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
