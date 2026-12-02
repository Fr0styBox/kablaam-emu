// Package ppu emulates the NES's 2C02 picture processing unit. It keeps exact
// Scanline and Dot time, and the Console drives it 3 Dots per CPU cycle
// (ADR 0002). The CPU reaches it through eight registers, and its NMI output
// signals vblank to the CPU.
package ppu

// Register numbers one of the PPU's eight registers, 0-7: CtrlRegister is
// $2000, and so on up to DataRegister at $2007. Mapping the CPU addresses
// $2000-$3FFF onto them is the Console's job. Numbers outside 0-7 read as 0
// and ignore writes.
type Register int

// The registers, in address order from $2000.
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

	// Register bits.
	statusVBlank  = 0x80 // $2002 bit 7: vblank
	ctrlNMIEnable = 0x80 // $2000 bit 7: NMI at the start of vblank
)

// PPU is the picture processing unit's state. The exported fields are state,
// so Tooling can save and inspect them (ADR 0003). The zero PPU is the
// power-on state: Scanline 0, Dot 0, vblank clear.
type PPU struct {
	Scanline int    // the Scanline of the next Dot to run, 0-261
	Dot      int    // the next Dot to run on Scanline, 0-340
	Frame    uint64 // Frames completed; the Test-ROM harness watches it for Frame boundaries
	VBlank   bool   // the vblank flag: set on Scanline 241 Dot 1, cleared on Scanline 261 Dot 1
	Ctrl     byte   // the last byte written to $2000 (PPUCTRL); bit 7 enables NMI
	Mask     byte   // the last byte written to $2001 (PPUMASK)
	W        bool   // the write latch $2005 and $2006 share: false means the next write is the first; a $2002 read resets it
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

// ReadRegister reads register reg, with the side effects the read has on the
// hardware. Write-only registers, and the bits a read doesn't define yet (the
// open-bus bits, a Landmark), read as 0.
func (p *PPU) ReadRegister(reg Register) byte {
	switch reg {
	case StatusRegister:
		// Vblank goes out in bit 7, and the read clears it, which also lowers
		// NMI. It resets the write latch whether or not vblank was set.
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

// WriteRegister writes v to register reg. Writes to read-only $2002 are
// ignored.
func (p *PPU) WriteRegister(reg Register, v byte) {
	switch reg {
	case CtrlRegister:
		p.Ctrl = v
	case MaskRegister:
		p.Mask = v
	}
}

// NMI reports the PPU's NMI output: high while vblank is set and Ctrl enables
// NMI. It is computed from that state on each call, so enabling NMI during
// vblank raises it again. The Console turns its rising edge into the CPU's
// NMI.
func (p *PPU) NMI() bool {
	return p.Ctrl&ctrlNMIEnable != 0 && p.VBlank
}
