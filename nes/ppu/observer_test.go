package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestObserverRegisterWritten(t *testing.T) {
	tests := []observerTest{
		{
			// Scanline and Dot differ, so reporting them swapped fails.
			name:  "a $2000 write reports the register, the value, and the Scanline and Dot",
			start: ppu.PPU{Scanline: 17, Dot: 123},
			run: func(p *ppu.PPU) {
				p.WriteRegister(ppu.CtrlRegister, 0xA5)
			},
			wantWrites: []written{{ppu.CtrlRegister, 0xA5, 17, 123}},
		},
		{
			// Each register gets its own value, so a report that names the
			// wrong register or drops one fails. The last Dot of the Frame
			// sets every bit Scanline and Dot can reach. The $2006 write is
			// a second one (the $2005 before it set W), so V moves to $0016
			// and the $2007 write lands in CHR.
			name:  "every register, read-only $2002 included, reports its own number",
			start: ppu.PPU{Scanline: 261, Dot: 340},
			run: func(p *ppu.PPU) {
				for reg := ppu.CtrlRegister; reg <= ppu.DataRegister; reg++ {
					p.WriteRegister(reg, 0x10+byte(reg))
				}
			},
			wantWrites: []written{
				{ppu.CtrlRegister, 0x10, 261, 340},
				{ppu.MaskRegister, 0x11, 261, 340},
				{ppu.StatusRegister, 0x12, 261, 340},
				{ppu.OAMAddressRegister, 0x13, 261, 340},
				{ppu.OAMDataRegister, 0x14, 261, 340},
				{ppu.ScrollRegister, 0x15, 261, 340},
				{ppu.AddressRegister, 0x16, 261, 340},
				{ppu.DataRegister, 0x17, 261, 340},
			},
		},
		{
			// OAMAddress 2 is sprite 0's attribute byte, which OAM keeps as
			// $E3. Tooling sees what the game wrote.
			name:  "a $2004 attribute byte reports the byte written, $FF, not the $E3 OAM keeps",
			start: ppu.PPU{Scanline: 100, Dot: 7, OAMAddress: 2},
			run: func(p *ppu.PPU) {
				p.WriteRegister(ppu.OAMDataRegister, 0xFF)
			},
			wantWrites: []written{{ppu.OAMDataRegister, 0xFF, 100, 7}},
		},
		{
			// At a visible Scanline's Dot 0, where an Advance would draw it.
			// A write doesn't advance the PPU, so nothing is drawn.
			name:  "a write reports no Scanline drawn",
			start: ppu.PPU{Scanline: 50, Dot: 0, V: 0x1234, X: 3},
			run: func(p *ppu.PPU) {
				p.WriteRegister(ppu.MaskRegister, 0x1E)
			},
			wantWrites: []written{{ppu.MaskRegister, 0x1E, 50, 0}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkObserver(t, tt)
		})
	}
}
