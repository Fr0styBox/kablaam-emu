package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestNMI(t *testing.T) {
	tests := []nmiTest{
		{
			name:  "vblank set with Ctrl $80 raises NMI",
			start: ppu.PPU{Scanline: 250, Ctrl: 0x80, VBlank: true},
			want:  true,
		},
		{
			// Every Ctrl bit but NMI enable.
			name:  "vblank set with Ctrl $7F leaves NMI low",
			start: ppu.PPU{Scanline: 250, Ctrl: 0x7F, VBlank: true},
			want:  false,
		},
		{
			name:  "vblank clear with Ctrl $80 leaves NMI low",
			start: ppu.PPU{Scanline: 100, Ctrl: 0x80},
			want:  false,
		},
		{
			name:  "running Scanline 241 Dot 1 with NMI enabled raises NMI",
			start: ppu.PPU{Scanline: 241, Dot: 1, Ctrl: 0x80},
			run:   func(p *ppu.PPU) { p.Advance(1) },
			want:  true,
		},
		{
			name:  "running Scanline 261 Dot 1 lowers NMI",
			start: ppu.PPU{Scanline: 261, Dot: 1, Ctrl: 0x80, VBlank: true},
			run:   func(p *ppu.PPU) { p.Advance(1) },
			want:  false,
		},
		{
			name:  "reading register 2 during vblank lowers NMI",
			start: ppu.PPU{Scanline: 250, Ctrl: 0x80, VBlank: true},
			run:   func(p *ppu.PPU) { p.ReadRegister(2) },
			want:  false,
		},
		{
			name:  "writing $00 to register 0 during vblank lowers NMI",
			start: ppu.PPU{Scanline: 250, Ctrl: 0x80, VBlank: true},
			run:   func(p *ppu.PPU) { p.WriteRegister(0, 0x00) },
			want:  false,
		},
		{
			name:  "writing $80 to register 0 during vblank raises NMI",
			start: ppu.PPU{Scanline: 250, VBlank: true},
			run:   func(p *ppu.PPU) { p.WriteRegister(0, 0x80) },
			want:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkNMI(t, tt) })
	}
}
