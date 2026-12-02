// Package ppu emulates the NES's 2C02 picture processing unit. It keeps exact
// Scanline and Dot time, and the Console drives it 3 Dots per CPU cycle
// (ADR 0002).
package ppu

type Register int

const (
	CtrlRegister Register = iota
	MaskRegister
	StatusRegister
	OAMAddressRegister
	OAMDataRegister
	ScrollRegister
	AddressRegister
	DataRegister
)

const (
	dotsPerScanline   = 341
	scanlinesPerFrame = 262
	vblankLine        = 241 // the first Scanline of vblank
	vblankDot         = 1   // the Dot on which vblank is set, and later cleared
	preRenderLine     = 261 // the last Scanline of a Frame; vblank ends here

	statusVBlank  = 0x80
	ctrlNMIEnable = 0x80
)

// PPU is the picture processing unit's state. The exported fields are state,
// so Tooling can save and inspect them (ADR 0003). The zero PPU is the
// power-on state: Scanline 0, Dot 0, vblank clear.
type PPU struct {
	Scanline int    // the Scanline of the next Dot to run, 0-261
	Dot      int    // the next Dot to run on Scanline, 0-340
	Frame    uint64 // Frames completed; the Test-ROM harness watches it for Frame boundaries
	VBlank   bool   // the vblank flag: set on Scanline 241 Dot 1, cleared on Scanline 261 Dot 1
	Ctrl     byte
	Mask     byte
	W        bool
}

// Advance runs the PPU for dots Dots, one at a time, so that every event
// fires on its own Dot even when one call spans many, as an OAM DMA stall
// does.
func (p *PPU) Advance(dots int) {
	for range dots {
		// Events on the Dot about to run.
		if p.Scanline == vblankLine && p.Dot == vblankDot {
			p.VBlank = true
		}
		if p.Scanline == preRenderLine && p.Dot == vblankDot {
			p.VBlank = false
		}

		// Move to the next Dot. The wraps use >= so that a position past the
		// end, such as one loaded from a bad Save state, still recovers.
		p.Dot++
		if p.Dot >= dotsPerScanline {
			p.Scanline++
			p.Dot = 0
			if p.Scanline >= scanlinesPerFrame {
				p.Frame++
				p.Scanline = 0
			}
		}
	}
}

func (p *PPU) ReadRegister(reg Register) byte {
	switch reg {
	case StatusRegister:
		p.W = false
		var status byte
		if p.VBlank {
			p.VBlank = false
			status = statusVBlank
		}
		return status
	}
	return 0
}

func (p *PPU) WriteRegister(reg Register, v byte) {
	switch reg {
	case CtrlRegister:
		p.Ctrl = v
	case MaskRegister:
		p.Mask = v
	}
}

func (p *PPU) NMI() bool {
	return p.Ctrl&ctrlNMIEnable != 0 && p.VBlank
}
