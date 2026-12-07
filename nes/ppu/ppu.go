// Package ppu emulates the NES's 2C02 picture processing unit. It keeps exact
// Scanline and Dot time, and the Console drives it 3 Dots per CPU cycle
// (ADR 0002). The CPU reaches it through eight registers, and its NMI output
// signals vblank to the CPU. The PPU has its own 14-bit address space: CHR on
// the cartridge, reached through Cartridge, and the nametables and palette
// RAM, which the PPU holds itself (ADR 0003). OAM, its sprite memory, is
// outside that space: the CPU reaches it through $2003 and $2004. It tells
// the cartridge each change of A12, the address line that selects the
// pattern table, for MMC3's Scanline counter (ADR 0005).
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
	dotsPerScanline     = 341
	scanlinesPerFrame   = 262
	postRenderIdleLine  = 240
	vblankLine          = 241 // the first Scanline of vblank
	vblankDot           = 1   // the Dot on which vblank is set, and later cleared
	preRenderLine       = 261 // the last Scanline of a Frame; vblank ends here
	screenWidth         = 256
	pixelsPerTile       = 8
	tilesPerLine        = 32
	tilesFetchedPerLine = tilesPerLine + 1
	preFetchOffset      = 2
	leftColumnWidth     = 8

	// Register bits.
	ctrlNametable            = 0x03 // $2000 bits 0-1: the base nametable
	ctrlVAddrIncrement       = 0x4  // $2000 bit 2: a $2007 access adds 32 to V, not 1
	ctrlBackgroundTileSelect = 0x10
	ctrlNMIEnable            = 0x80 // $2000 bit 7: NMI at the start of vblank

	maskLeftColumnBackgroundShow = 0x02
	maskLeftColumnSpritesShow    = 0x04
	maskBackgroundRenderEnable   = 0x08
	maskSpriteRenderingEnable    = 0x10
	maskColorEmphasisBits        = 0xE0

	statusVBlank = 0x80 // $2002 bit 7: vblank

	// The PPU's address space. A mask on a written byte is named for its
	// register (ctrl, scroll, addr), a mask on T for the field it fills in
	// T, with the shift between them.
	tNametableShift                  = 10                               // where those bits sit in T
	tNametable                       = ctrlNametable << tNametableShift // $0C00: T bits 10-11
	nametableAddressSpaceStart       = 0x2000                           // CHR is below, the nametables from here
	nametableSize                    = 0x400                            // one nametable slot, 1 KiB
	nametableSlots                   = nametableSize * 4                // $1000: the slots at $2000-$2FFF, which $3000-$3EFF repeats
	attributeTableAddressSpaceOffset = 0x03C0

	addressSpaceSize = 0x4000 // the address bus is 14 bits, so V bit 14 doesn't reach memory

	// Palette RAM: 32 entries from $3F00, repeated up to $3FFF. An entry's
	// index holds the half in bit 4, the palette in bits 2-3 and the colour
	// in bits 0-1.
	paletteRAMStart  = 0x3F00 // the nametables are below, palette RAM from here
	paletteColorBits = 0x3F   // an entry holds 6 bits, a colour from the 64 the PPU can draw
	paletteSize      = 32     // entries; $3F20-$3FFF repeats them
	colorsPerPalette = 4
	paletteSprites   = 0x10 // index bit 4: the sprite palettes, $10-$1F

	// OAM: 64 sprites of 4 bytes each, in the order the sprite-byte
	// constants below name.
	oamAttributeBits = 0xE3 // the bits an attribute byte stores; OAM has no memory for bits 2-4
	bytesPerSprite   = 4

	// $2005 (PPUSCROLL). The first write is X: coarse X goes to T bits 0-4,
	// where it needs no shift, and fine X to X. The second is Y: coarse Y
	// goes to T bits 5-9 and fine Y to T bits 12-14.
	scrollCoarse      = 0x1F // the coarse scroll, in tiles, once shifted down
	scrollCoarseShift = 3    // bits 3-7 hold the coarse scroll
	scrollFine        = 0x07 // bits 0-2: the fine scroll, in pixels
	tCoarseYShift     = 5
	tCoarseY          = scrollCoarse << tCoarseYShift // $03E0: T bits 5-9
	tFineYShift       = 12
	tFineY            = scrollFine << tFineYShift // $7000: T bits 12-14

	// $2006 (PPUADDR). The first write is the high part, the second the low
	// byte.
	addrHigh   = 0x3F // bits 0-5 of the first write: an address's high 6 bits
	tLowByte   = 0xFF
	tHighShift = 8
	tHigh      = 0x7F << tHighShift // $7F00: T bits 8-14; the first write clears bit 14, which it can't supply
	vA12       = 0x1000             // V bit 12: A12 while the PPU isn't fetching (ADR 0005)
)

// A sprite's 4 bytes in OAM, by their offset from the sprite's first byte:
// an OAM address modulo bytesPerSprite.
const (
	spriteYPosByte = iota
	spriteTileIndexByte
	spriteAttributeByte
	spriteXPosByte
)

// PPU is the picture processing unit's state. The exported fields are state,
// so Tooling can save and inspect them (ADR 0003). The zero PPU is the
// power-on state: Scanline 0, Dot 0, vblank clear.
type PPU struct {
	Scanline    int        // the Scanline of the next Dot to run, 0-261
	Dot         int        // the next Dot to run on Scanline, 0-340
	Dots        uint64     // Dots run since power-on; it only grows, so the A12 reports can time edges
	Frame       uint64     // Frames completed; the Test-ROM harness watches it for Frame boundaries
	VBlank      bool       // the vblank flag: set on Scanline 241 Dot 1, cleared on Scanline 261 Dot 1
	Ctrl        byte       // the last byte written to $2000 (PPUCTRL); bit 7 enables NMI
	Mask        byte       // the last byte written to $2001 (PPUMASK)
	W           bool       // the write latch $2005 and $2006 share: false means the next write is the first; a $2002 read resets it
	V           uint16     // the current VRAM address, 15 bits: where the next $2007 access goes
	T           uint16     // the temporary VRAM address: $2000, $2005 and $2006 build it, and the second $2006 write copies it to V
	X           byte       // fine X scroll, 0-7, from the first $2005 write
	ReadBuffer  byte       // what the next $2007 read returns: each read returns it and refills it from V
	Nametables  [2048]byte // the 2 KiB of nametable RAM, laid into $2000-$2FFF by the cartridge's Mirroring
	Palette     [32]byte   // palette RAM, $3F00-$3F1F: 32 entries of 6 bits, four of them shared (see paletteIndex)
	OAMAddress  byte       // where the next $2004 access goes in OAM, set by $2003; a byte, so it wraps from $FF to $00
	OAM         [256]byte  // object attribute memory: 64 sprites of 4 bytes, with bits 2-4 of each attribute byte always 0
	FrameBuffer [240][256]uint16

	cart Cartridge // set by Connect
}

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

// Connect attaches the cartridge the PPU reaches CHR and Mirroring through,
// and reports A12 to. Call it before any $2006 or $2007 access.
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
		p.Dots++
		if p.Dot >= dotsPerScanline {
			p.Scanline++
			p.Dot = 0
			if p.Scanline >= scanlinesPerFrame {
				p.Frame++
				p.Scanline = 0
			}
		}
		if p.Scanline < postRenderIdleLine && p.Dot == 1 {
			p.drawScanlineBackground()
		}
	}
}

func (p *PPU) drawScanlineBackground() {
	fineY := p.V & tFineY >> tFineYShift
	nametable := p.V & tNametable >> tNametableShift
	coarseY := p.V & tCoarseY >> tCoarseYShift
	coarseX := (p.V & scrollCoarse)

	// pre-line reverse wrap
	coarseX = (coarseX + (tilesPerLine - preFetchOffset)) % tilesPerLine
	if coarseX >= (tilesPerLine - preFetchOffset) {
		nametable ^= 0x1 //flip bit 1
	}

	colorEmphasis := uint16(p.Mask) & maskColorEmphasisBits << 1
	if p.Mask&maskBackgroundRenderEnable == 0 {
		for i := range screenWidth {
			p.FrameBuffer[p.Scanline][i] = uint16(p.Palette[0]) | colorEmphasis
		}
	} else {
		for tile := range tilesFetchedPerLine {
			tileIndex := uint16(p.read(nametableAddressSpaceStart | (nametable<<tNametableShift | coarseY<<tCoarseYShift | coarseX)))
			plane0Address := uint16(p.Ctrl&ctrlBackgroundTileSelect)<<8 | (tileIndex)<<4 | (fineY)
			plane1Address := plane0Address + 8
			plane0Data := p.read(plane0Address)
			plane1Data := p.read(plane1Address)
			attributeX := coarseX >> 2
			attributeY := coarseY >> 2
			attributeAddress := nametableAddressSpaceStart | nametable<<tNametableShift | attributeTableAddressSpaceOffset | attributeY<<3 | attributeX
			attributeByte := p.read(attributeAddress)
			quadrantShift := coarseY&0x02<<1 | coarseX&0x02
			paletteID := attributeByte >> byte(quadrantShift) & 0x03
			for pixel := range pixelsPerTile {
				xPos := pixelsPerTile*tile + pixel - int(p.X)
				if xPos < 0 || xPos >= screenWidth {
					continue
				}
				plane0Bit := plane0Data >> (7 - pixel) & 1
				plane1Bit := plane1Data >> (7 - pixel) & 1
				pixelColor := plane1Bit<<1 | plane0Bit
				if xPos < leftColumnWidth && p.Mask&maskLeftColumnBackgroundShow == 0 {
					pixelColor = 0
				}
				if pixelColor == 0 {
					p.FrameBuffer[p.Scanline][xPos] = uint16(p.Palette[0])
				} else {
					p.FrameBuffer[p.Scanline][xPos] = uint16(p.Palette[paletteID<<2|pixelColor])
				}
				p.FrameBuffer[p.Scanline][xPos] |= colorEmphasis
			}
			coarseX++
			if coarseX >= tilesPerLine {
				coarseX = 0
				nametable ^= 0x1 //flip bit 0
			}
		}
	}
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
// in the 14 bits of the address space; the callers drop V's bit 14.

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

// incrementV moves V on after a $2007 access: by 1, the next byte, or with
// Ctrl bit 2 set by 32, the next row of nametable tiles. A step can carry
// into bit 12 or out of it, so it reports A12.
func (p *PPU) incrementV() {
	var step uint16 = 1
	if p.Ctrl&ctrlVAddrIncrement != 0 {
		step = 32
	}
	oldV := p.V
	p.V += step
	p.reportA12(oldV)
}

// reportA12 tells the cartridge A12's new level, with Dots, when V moving on
// from oldV changed bit 12. Only changes are reported (ADR 0005). Rendering
// doesn't drive A12 yet: while it does, A12 will follow the fetches, not V.
func (p *PPU) reportA12(oldV uint16) {
	a12Start := oldV & vA12
	a12End := p.V & vA12
	if a12End != a12Start {
		p.cart.A12(a12End != 0, p.Dots)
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
	case OAMDataRegister:
		// Unlike a write, a read leaves OAMAddress where it is. During
		// rendering the hardware reads sprite evaluation's memory instead
		// (milestone 5).
		return p.OAM[p.OAMAddress]
	case DataRegister:
		// The read is buffered: it returns what the previous read fetched,
		// and fetches the byte at V for the next one. Palette RAM is inside
		// the PPU, so a palette read returns its entry at once. The fetch
		// still goes out on the external bus, where the nametable RAM
		// ignores A12, so the buffer takes the nametable byte at V - $1000.
		value := p.ReadBuffer
		addr := p.V % addressSpaceSize
		if addr >= paletteRAMStart {
			value = p.read(addr)
			p.ReadBuffer = p.read(addr &^ vA12)
		} else {
			p.ReadBuffer = p.read(addr)
		}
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
		// Bits 0-1 also select the base nametable, which T keeps.
		p.Ctrl = v
		p.T = p.T&^tNametable | uint16(v&ctrlNametable)<<tNametableShift
	case MaskRegister:
		p.Mask = v
	case OAMAddressRegister:
		p.OAMAddress = v
	case OAMDataRegister:
		// The byte goes to OAMAddress, which then moves on, so a run of
		// writes fills OAM in order; OAM DMA writes this way too. An
		// attribute byte loses bits 2-4, which OAM has no memory for.
		if p.OAMAddress%bytesPerSprite == spriteAttributeByte {
			v &= oamAttributeBits
		}
		p.OAM[p.OAMAddress] = v
		p.OAMAddress++
	case ScrollRegister:
		// Two writes, X then Y, toggling W.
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
		// Two writes, high part then low byte, toggling W. Only the second
		// changes V, so the address takes effect whole, and only the second
		// can move A12.
		if p.W {
			oldV := p.V
			p.T = p.T&^tLowByte | uint16(v)
			p.V = p.T
			p.reportA12(oldV)
		} else {
			p.T = p.T&^tHigh | uint16(v&addrHigh)<<tHighShift
		}
		p.W = !p.W
	case DataRegister:
		addr := p.V % addressSpaceSize
		p.write(addr, v)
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
