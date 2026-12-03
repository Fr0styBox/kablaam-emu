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
	ctrlVAddrIncrement = 0x4
	ctrlNMIEnable      = 0x80 // $2000 bit 7: NMI at the start of vblank
	statusVBlank       = 0x80 // $2002 bit 7: vblank

	ctrlNametable              = 0x03                             // $2000 bits 0-1: the base nametable
	tNametableShift            = 10                               // where those bits sit in T
	tNametable                 = ctrlNametable << tNametableShift // $0C00: T bits 10-11
	nametableAddressSpaceStart = 0x2000
	nametableSize              = 0x400
	tilemapSize                = nametableSize * 2
	nametableSlots             = nametableSize * 4

	addressSpaceSize = 0x4000

	scrollCoarse      = 0x1F
	scrollCoarseShift = 3
	scrollFine        = 0x07
	tCoarseYShift     = 5
	tCoarseY          = scrollCoarse << tCoarseYShift
	tFineYShift       = 12
	tFineY            = scrollFine << tFineYShift

	addrHigh   = 0x3F
	tLowByte   = 0xFF
	tHighShift = 8
	tHigh      = 0x7F << tHighShift
)

// PPU is the picture processing unit's state. The exported fields are state,
// so Tooling can save and inspect them (ADR 0003). The zero PPU is the
// power-on state: Scanline 0, Dot 0, vblank clear.
type PPU struct {
	Scanline   int    // the Scanline of the next Dot to run, 0-261
	Dot        int    // the next Dot to run on Scanline, 0-340
	Frame      uint64 // Frames completed; the Test-ROM harness watches it for Frame boundaries
	VBlank     bool   // the vblank flag: set on Scanline 241 Dot 1, cleared on Scanline 261 Dot 1
	Ctrl       byte   // the last byte written to $2000 (PPUCTRL); bit 7 enables NMI
	Mask       byte   // the last byte written to $2001 (PPUMASK)
	W          bool   // the write latch $2005 and $2006 share: false means the next write is the first; a $2002 read resets it
	V          uint16
	T          uint16
	X          byte
	ReadBuffer byte
	Nametables [2048]byte

	cart Cartridge
}

type Mirroring int

const (
	// Horizontal shares one nametable between $2000 and $2400 and the
	// other between $2800 and $2C00. It is the zero value, matching iNES
	// flag 6 bit 0 = 0.
	Horizontal Mirroring = iota
	// Vertical shares one nametable between $2000 and $2800 and the
	// other between $2400 and $2C00.
	Vertical
)

type Cartridge interface {
	ReadCHR(addr uint16) uint8
	WriteCHR(addr uint16, v uint8)
	Mirroring() Mirroring
}

func (p *PPU) Connect(cart Cartridge) { p.cart = cart }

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

func (p *PPU) nametableAddressing(addr uint16) uint16 {
	if p.cart.Mirroring() == Horizontal {
		address := addr % nametableAddressSpaceStart
		address %= nametableSlots
		if address < tilemapSize {
			return address % nametableSize
		} else {
			return (address % nametableSize) + nametableSize
		}
	}
	address := addr % nametableAddressSpaceStart
	address %= tilemapSize
	return address

}

func (p *PPU) read(workingAddress uint16) byte {
	var value byte
	workingAddress %= addressSpaceSize
	if workingAddress < nametableAddressSpaceStart {
		value = p.cart.ReadCHR(workingAddress)
	} else {
		value = p.Nametables[p.nametableAddressing(workingAddress)]
	}
	return value
}

func (p *PPU) write(workingAddress uint16, v byte) {
	workingAddress %= addressSpaceSize
	if workingAddress < nametableAddressSpaceStart {
		p.cart.WriteCHR(workingAddress, v)
	} else {
		p.Nametables[p.nametableAddressing(workingAddress)] = v
	}
}

func (p *PPU) incrementV() {
	vIncrement := 1

	if p.Ctrl&ctrlVAddrIncrement != 0 {
		vIncrement = 32
	}

	p.V += uint16(vIncrement)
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
	case DataRegister:
		value := p.ReadBuffer
		p.ReadBuffer = p.read(p.V)
		p.incrementV()
		return value
	}
	return 0
}

// WriteRegister writes v to register reg. Writes to read-only $2002 are
// ignored.
func (p *PPU) WriteRegister(reg Register, v byte) {
	switch reg {
	case CtrlRegister:
		p.Ctrl = v
		p.T = p.T&^tNametable | uint16(v&ctrlNametable)<<tNametableShift
	case MaskRegister:
		p.Mask = v
	case ScrollRegister:
		if p.W {
			coarseY := uint16(v>>scrollCoarseShift) << tCoarseYShift
			fineY := uint16(v&scrollFine) << tFineYShift
			p.T = p.T&^(tCoarseY|tFineY) | coarseY | fineY
		} else {
			p.T = p.T&^scrollCoarse | uint16(v>>scrollCoarseShift)
			p.X = v & scrollFine
		}
		p.W = !p.W
	case AddressRegister:
		if p.W {
			p.T = p.T&^tLowByte | uint16(v)
			p.V = p.T
		} else {
			p.T = p.T&^tHigh | uint16(v&addrHigh)<<tHighShift
		}
		p.W = !p.W
	case DataRegister:
		p.write(p.V, v)
		p.incrementV()
	}
}

// NMI reports the PPU's NMI output: high while vblank is set and Ctrl enables
// NMI. It is computed from that state on each call, so enabling NMI during
// vblank raises it again. The Console turns its rising edge into the CPU's
// NMI.
func (p *PPU) NMI() bool {
	return p.Ctrl&ctrlNMIEnable != 0 && p.VBlank
}
