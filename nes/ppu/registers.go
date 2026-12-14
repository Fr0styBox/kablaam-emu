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

// $2000 (PPUCTRL) bits.
const (
	ctrlNametable            = 0x03 // bits 0-1: the base nametable
	ctrlVAddrIncrement       = 0x4  // bit 2: a $2007 access adds 32 to V, not 1
	ctrlSpriteTileSelect     = 0x8  // bit 3: 8x8 sprites' patterns are at $1000, not $0000; 8x16 sprites ignore it
	ctrlBackgroundTileSelect = 0x10 // bit 4: the background's patterns are at $1000, not $0000
	ctrlSpriteSize           = 0x20 // bit 5: sprites are 8x16, not 8x8
	ctrlNMIEnable            = 0x80 // bit 7: NMI at the start of vblank
)

// $2001 (PPUMASK) bits. Bit 0, greyscale, is Deferred.
const (
	maskLeftColumnBackgroundShow = 0x02 // bit 1: show the background in pixels 0-7
	maskLeftColumnSpritesShow    = 0x04 // bit 2: show sprites in pixels 0-7
	maskBackgroundRenderEnable   = 0x08 // bit 3: show the background
	maskSpriteRenderingEnable    = 0x10 // bit 4: show sprites
	maskColorEmphasisBits        = 0xE0 // bits 5-7: emphasise red, green and blue
)

// $2002 (PPUSTATUS) bits.
const (
	statusSpriteOverflow = 0x20 // bit 5: sprite overflow
	statusSpriteZeroHit  = 0x40 // bit 6: sprite 0 hit
	statusVBlank         = 0x80 // bit 7: vblank
)

// $2005 (PPUSCROLL). The first write is X: coarse X goes to T's coarse X and
// fine X to X. The second is Y: coarse Y and fine Y go to T's fields of
// those names.
const (
	scrollCoarseShift = 3    // bits 3-7 hold the coarse scroll
	scrollFine        = 0x07 // bits 0-2: the fine scroll, in pixels
)

// $2006 (PPUADDR). The first write is the high part, the second the low
// byte.
const (
	addrHigh   = 0x3F               // bits 0-5 of the first write: an address's high 6 bits
	tLowByte   = 0xFF               // T bits 0-7, from the second write
	tHighShift = 8                  // where the first write's bits sit in T
	tHigh      = 0x7F << tHighShift // $7F00: T bits 8-14; the first write clears bit 14, which it can't supply
)

// ReadRegister reads register reg, with the side effects the read has on the
// hardware. Write-only registers, and the bits a read doesn't define yet (the
// open-bus bits, a Landmark), read as 0.
func (p *PPU) ReadRegister(reg Register) byte {
	switch reg {
	case StatusRegister:
		// Vblank goes out in bit 7, and the read clears it, which also lowers
		// NMI. It resets the write latch whether or not vblank was set.
		// Sprite 0 hit and sprite overflow go out in bits 6 and 5 and
		// stay set: only the pre-render line clears them.
		p.W = false
		var status byte
		if p.VBlank {
			p.VBlank = false
			status = statusVBlank
		}
		if p.SpriteOverflow {
			status |= statusSpriteOverflow
		}
		if p.SpriteZeroHit {
			status |= statusSpriteZeroHit
		}
		return status
	case OAMDataRegister:
		// Unlike a write, a read leaves OAMAddress where it is. During
		// rendering the hardware reads sprite evaluation's memory instead,
		// which isn't emulated yet: evaluation runs whole on one Dot.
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
			p.ReadBuffer = p.read(addr &^ vramA12)
		} else {
			p.ReadBuffer = p.read(addr)
		}
		p.incrementV()
		return value
	}
	return 0
}

// WriteRegister writes v to register reg. Writes to read-only $2002 are
// ignored, though the observer still hears of them.
func (p *PPU) WriteRegister(reg Register, v byte) {
	// Reported first, with v as written: a write's own changes, such as an
	// attribute byte losing bits, are the PPU's, not the game's.
	p.reportRegisterWritten(reg, v)
	switch reg {
	case CtrlRegister:
		// Bits 0-1 also select the base nametable, which T keeps.
		p.Ctrl = v
		p.T = p.T&^vramNametable | uint16(v&ctrlNametable)<<vramNametableShift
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
			coarseY := uint16(v>>scrollCoarseShift) << vramCoarseYShift
			fineY := uint16(v&scrollFine) << vramFineYShift
			p.T = p.T&^(vramCoarseY|vramFineY) | coarseY | fineY
		} else {
			p.T = p.T&^vramCoarseX | uint16(v>>scrollCoarseShift)
			p.X = v & scrollFine
		}
		p.W = !p.W
	case AddressRegister:
		// Two writes, high part then low byte, toggling W. Only the second
		// changes V, so the address takes effect whole, and only the second
		// can move A12: V bit 12 drives it, unless the PPU is fetching, when
		// the fetches do.
		if p.W {
			p.T = p.T&^tLowByte | uint16(v)
			p.V = p.T
			if !p.isFetching() {
				p.setA12(p.V&vramA12 != 0)
			}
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

// incrementV moves V on after a $2007 access: by 1, the next byte, or with
// Ctrl bit 2 set by 32, the next row of nametable tiles. A step can carry
// into bit 12 or out of it, so it sets A12 from V. Unlike a $2006 write, it
// does so while fetching too: $2007 accesses during rendering, which also
// move V oddly, are not emulated yet.
func (p *PPU) incrementV() {
	var step uint16 = 1
	if p.Ctrl&ctrlVAddrIncrement != 0 {
		step = tilesPerLine
	}
	p.V += step
	p.setA12(p.V&vramA12 != 0)
}
