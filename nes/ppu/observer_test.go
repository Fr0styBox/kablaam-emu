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

// Rendering is off unless a row says otherwise, so V holds still and the
// V reported is the one the row starts with.
func TestObserverScanlineDrawn(t *testing.T) {
	tests := []observerTest{
		{
			// Every bit V and X can hold is set, so a report that masks one
			// off fails.
			name:  "Scanline 0's Dot 0 reports Scanline 0 drawn with V and X",
			start: ppu.PPU{Scanline: 0, Dot: 0, V: 0x7FFF, X: 7},
			run: func(p *ppu.PPU) {
				p.Advance(1)
			},
			wantDraws: []drawn{{0, 0x7FFF, 7}},
		},
		{
			// The last visible Scanline. V and X differ from the row above,
			// so a hard-coded report fails, and bits set there are clear
			// here.
			name:      "Scanline 239's Dot 0 reports Scanline 239",
			start:     ppu.PPU{Scanline: 239, Dot: 0, V: 0x2A5A, X: 2},
			run:       func(p *ppu.PPU) { p.Advance(1) },
			wantDraws: []drawn{{239, 0x2A5A, 2}},
		},
		{
			// One past the visible Scanlines: the idle line draws nothing.
			name:  "Scanline 240's Dot 0 reports nothing",
			start: ppu.PPU{Scanline: 240, Dot: 0, V: 0x2A5A, X: 2},
			run:   func(p *ppu.PPU) { p.Advance(1) },
		},
		{
			// The pre-render line fetches like a visible one but draws
			// nothing.
			name:  "the pre-render line's Dot 0 reports nothing",
			start: ppu.PPU{Scanline: 261, Dot: 0, V: 0x2A5A, X: 2},
			run:   func(p *ppu.PPU) { p.Advance(1) },
		},
		{
			// The Advance ends on Scanline 6 Dot 0 without running it, so
			// no Dot here is one that draws.
			name:  "a visible Scanline's Dots 1-340 report nothing",
			start: ppu.PPU{Scanline: 5, Dot: 1, V: 0x0421, X: 1},
			run:   func(p *ppu.PPU) { p.Advance(340) },
		},
		{
			// A whole Scanline from its Dot 0, stopping just short of the
			// next one's: one draw, not one per Dot.
			name:      "341 Dots from a visible Scanline's Dot 0 report it once",
			start:     ppu.PPU{Scanline: 5, Dot: 0, V: 0x0421, X: 1},
			run:       func(p *ppu.PPU) { p.Advance(341) },
			wantDraws: []drawn{{5, 0x0421, 1}},
		},
		{
			// 262 Scanlines of 341 Dots, ending on the next Frame's
			// Scanline 0 Dot 0 without running it. Rendering is off, so the
			// even Frame has all its Dots anyway.
			name:  "a whole Frame reports Scanlines 0-239 in order",
			start: ppu.PPU{Scanline: 0, Dot: 0, V: 0x1C3D, X: 4},
			run:   func(p *ppu.PPU) { p.Advance(262 * 341) },
			wantDraws: func() []drawn {
				var draws []drawn
				for scanline := range 240 {
					draws = append(draws, drawn{scanline, 0x1C3D, 4})
				}
				return draws
			}(),
		},
		{
			// Background on. Dot 257 copies T's horizontal bits (nametable
			// bit 10, coarse X 30) into V: $2263 becomes $267E. The prefetch
			// steps coarse X on Dots 328 and 336: to 31 ($267F), then past
			// 31 into the other nametable, coarse X 0 ($2260). Scanline 1 is
			// drawn with that on its Dot 0, and Dot 8 steps coarse X again,
			// so the Advance ends on Dot 9 with V $2261. Start, drawn and
			// end V all differ, so reporting either end's V fails.
			name:      "rendering on: reports V as Dot 0 drew with it, after the prefetch moved it",
			start:     ppu.PPU{Scanline: 0, Dot: 257, Mask: 0x08, V: 0x2263, T: 0x041E, X: 5},
			run:       func(p *ppu.PPU) { p.Advance(93) },
			wantDraws: []drawn{{1, 0x2260, 5}},
		},
		{
			// Scanline 10 is drawn, then a first $2005 write on its Dot 1
			// sets X to 3 ($2B & 7), then Scanline 11 is drawn with it. The
			// write adds no draw of its own between the two, and each draw
			// reports X as it is then.
			name:  "a write between two draws reports nothing drawn of its own",
			start: ppu.PPU{Scanline: 10, Dot: 0, V: 0x0300, X: 6},
			run: func(p *ppu.PPU) {
				p.Advance(1)
				p.WriteRegister(ppu.ScrollRegister, 0x2B)
				p.Advance(341)
			},
			wantWrites: []written{{ppu.ScrollRegister, 0x2B, 10, 1}},
			wantDraws:  []drawn{{10, 0x0300, 6}, {11, 0x0300, 3}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkObserver(t, tt)
		})
	}
}

func TestObserve(t *testing.T) {
	tests := []observerTest{
		{
			// checkObserver attaches its observer before run, so detaching
			// first leaves it nothing: neither the write nor the draw on
			// Scanline 20's Dot 0 reaches it.
			name:  "Observe(nil) detaches: a later write and draw report nothing to the old observer",
			start: ppu.PPU{Scanline: 19, Dot: 340},
			run: func(p *ppu.PPU) {
				p.Observe(nil)
				p.WriteRegister(ppu.MaskRegister, 0x18)
				p.Advance(2)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkObserver(t, tt)
		})
	}
}
