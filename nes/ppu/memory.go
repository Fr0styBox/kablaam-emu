package ppu

// The PPU's memory: its 14-bit address space, with CHR at $0000-$1FFF, the
// nametables from $2000 and palette RAM from $3F00; and OAM, which is
// outside it.
const (
	// The nametables: four 1 KiB slots, each 960 tile bytes (32×30) and then
	// 64 attribute bytes.
	nametableAddressSpaceStart = 0x2000            // CHR is below, the nametables from here
	nametableSize              = 0x400             // one nametable slot, 1 KiB
	nametableSlots             = nametableSize * 4 // $1000: the slots at $2000-$2FFF, which $3000-$3EFF repeats
	attributeTableOffset       = 0x03C0            // where a slot's attribute bytes start

	addressSpaceSize = 0x4000 // the address bus is 14 bits, so V bit 14 doesn't reach memory

	// Palette RAM: 32 entries from $3F00, repeated up to $3FFF. An entry's
	// index holds the half in bit 4, the palette in bits 2-3 and the colour
	// in bits 0-1.
	paletteRAMStart  = 0x3F00 // the nametables are below, palette RAM from here
	paletteColorBits = 0x3F   // an entry holds 6 bits, a colour from the 64 the PPU can draw
	paletteSize      = 32     // entries; $3F20-$3FFF repeats them
	colorsPerPalette = 4      // so a palette's first entry is its number × 4
	paletteSprites   = 0x10   // index bit 4: the sprite palettes, $10-$1F

	// OAM: 64 sprites of 4 bytes each, in the order the sprite-byte
	// constants below name.
	oamAttributeBits = 0xE3 // the bits an attribute byte stores; OAM has no memory for bits 2-4
	bytesPerSprite   = 4
)

// A sprite's 4 bytes in OAM, by their offset from the sprite's first byte:
// an OAM address modulo bytesPerSprite.
const (
	spriteYPosByte = iota
	spriteTileIndexByte
	spriteAttributeByte
	spriteXPosByte
)

// Mirroring is how the cartridge wires the PPU's 2 KiB of nametable memory
// into its four nametable slots, $2000, $2400, $2800 and $2C00. It is the
// PPU's own type, since the PPU can't name the cartridge package's (ADR 0003).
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

// Cartridge is the PPU's view of the cartridge (ADR 0003). The PPU declares
// it; the Console adapts the real Mapper to it, and tests use a fake. CHR
// addresses are $0000-$1FFF. The PPU asks for Mirroring on every nametable
// access, so a Mapper that changes it at run time is followed at once.
//
// A12 reports a change of the A12 line: its new level, and the PPU's Dots
// when it changed. The PPU calls it only on a change, and knows nothing of
// what the cartridge does with it; MMC3 counts Scanlines on its rising edges,
// and other Mappers ignore it (ADR 0005).
type Cartridge interface {
	ReadCHR(addr uint16) uint8
	WriteCHR(addr uint16, v uint8)
	Mirroring() Mirroring
	A12(high bool, dots uint64)
}

// Peek returns the byte at addr in the PPU's address space, as a $2007 read
// would see it but with no side effects: V, ReadBuffer and A12 stay as they
// were, so the Debugger can look without changing what the game reads next.
// The address bus is 14 bits, so bits 14 and 15 of addr are ignored and a
// caller can pass V as is.
func (p *PPU) Peek(addr uint16) byte {
	return p.read(addr % addressSpaceSize)
}

// nametableIndex maps addr, a nametable address in $2000-$3EFF, to its byte
// in Nametables. $3000-$3EFF repeats $2000-$2EFF, and the cartridge's
// Mirroring decides which slots share each 1 KiB. A Mirroring with no case
// here gives an index out of range, so a missing layout fails at once.
func (p *PPU) nametableIndex(addr uint16) uint16 {
	address := addr % nametableAddressSpaceStart
	switch p.cart.Mirroring() {
	case Horizontal:
		// $2000 and $2400 are the first 1 KiB, $2800 and $2C00 the second.
		address %= nametableSlots
		if address < 2*nametableSize {
			return address % nametableSize
		}
		return (address % nametableSize) + nametableSize
	case Vertical:
		// $2000 and $2800 are the first 1 KiB, $2400 and $2C00 the second,
		// so the layout repeats every 2 KiB.
		address %= 2 * nametableSize
	}
	return address
}

// paletteIndex maps addr, a palette address in $3F00-$3FFF, to its entry in
// Palette. $3F00 is a multiple of the 32 entries, so the low 5 bits are the
// index. Colour 0 of each sprite palette is transparent and never drawn, so
// it has no byte of its own: clearing bit 4 sends it to colour 0 of the
// matching background palette.
func paletteIndex(addr uint16) uint16 {
	address := addr % paletteSize
	if address%colorsPerPalette == 0 {
		address &^= paletteSprites
	}
	return address
}

// read and write reach the PPU's address space: CHR below $2000, the
// nametables from there, and palette RAM from $3F00. addr must already be
// in the 14 bits of the address space; the callers drop the bits above them.

func (p *PPU) read(addr uint16) byte {
	switch {
	case addr < nametableAddressSpaceStart:
		return p.cart.ReadCHR(addr)
	case addr < paletteRAMStart:
		return p.Nametables[p.nametableIndex(addr)]
	default:
		return p.Palette[paletteIndex(addr)]
	}
}

func (p *PPU) write(addr uint16, v byte) {
	switch {
	case addr < nametableAddressSpaceStart:
		p.cart.WriteCHR(addr, v)
	case addr < paletteRAMStart:
		p.Nametables[p.nametableIndex(addr)] = v
	default:
		p.Palette[paletteIndex(addr)] = v & paletteColorBits
	}
}

// reportA12 tells the cartridge A12's new level, with Dots, when V moving on
// from oldV changed bit 12. Only changes are reported (ADR 0005). The
// background draw's fetches don't report A12 yet: once they do, A12 will
// follow the fetches while rendering, not V.
func (p *PPU) reportA12(oldV uint16) {
	a12Start := oldV & vramA12
	a12End := p.V & vramA12
	if a12End != a12Start {
		newA12 := a12End != 0
		p.cart.A12(newA12, p.Dots)
		p.A12 = newA12
	}
}
