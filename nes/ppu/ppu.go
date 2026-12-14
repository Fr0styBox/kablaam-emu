// Package ppu emulates the NES's 2C02 picture processing unit. It keeps exact
// Scanline and Dot time, and the Console drives it 3 Dots per CPU cycle
// (ADR 0002). It draws each visible Scanline into FrameBuffer as palette
// colours, not RGB, leaving colour to the Frontend (ADR 0003). The CPU
// reaches it through eight registers, and its NMI output signals vblank to
// the CPU. The PPU has its own 14-bit address space: CHR on
// the cartridge, reached through Cartridge, and the nametables and palette
// RAM, which the PPU holds itself (ADR 0003). OAM, its sprite memory, is
// outside that space: the CPU reaches it through $2003 and $2004. It tells
// the cartridge each change of A12, the address line that selects the
// pattern table, for MMC3's Scanline counter (ADR 0005). Tooling can attach
// an Observer for the events its state doesn't keep: register writes and
// the scroll each Scanline is drawn with (ADR 0009).
package ppu

// The PPU's timing and picture size. A Frame is 262 Scanlines of 341 Dots,
// one fewer on an odd Frame while rendering (see skipsOddFrameDot);
// Scanlines 0-239 are drawn, 240 is idle, vblank runs from 241, and 261,
// the pre-render line, ends it.
const (
	dotsPerScanline   = 341
	scanlinesPerFrame = 262

	vblankLine    = 241 // the first Scanline of vblank
	vblankDot     = 1   // the Dot on which vblank is set, and later cleared
	preRenderLine = 261 // the last Scanline of a Frame; vblank ends here

	screenWidth      = 256 // pixels per Scanline, and FrameBuffer's columns
	visibleScanlines = 240 // the Scanlines drawn, and FrameBuffer's rows

	// The Dots of the events while rendering: V's moves (see scrollV),
	// sprite evaluation, the sprite fetches, and the odd-frame skip. Coarse
	// X also steps on every 8th Dot from 8 to 256.
	yIncrementDot             = 256 // V moves down a pixel row
	spriteEvaluationDot       = 256 // the next Scanline's sprites are found, where the hardware's evaluation ends
	horizontalCopyDot         = 257 // T's horizontal bits go back into V, for the next line
	verticalCopyRangeStart    = 280 // the pre-render line's Dots 280-304 copy T's vertical bits into V, for the next Frame
	verticalCopyRangeEnd      = 304
	spriteGroupRangeStart     = 257 // Dots 257-320 fetch the next line's sprites, one 8-Dot group per SecondaryOAM slot
	spriteGroupRangeEnd       = 320
	prefetchRangeStart        = 321 // Dots 321-336 fetch the next line's first two tiles
	prefetchRangeEnd          = 336
	oddFrameLastDotBeforeSkip = 338 // on the pre-render line of an odd Frame, the PPU goes from this Dot straight to 340, skipping 339

	// Where a Dot falls in its 8-Dot fetch group, as Dot % 8: each group
	// fetches one tile, Dots 1-8, 9-16, and so on, and the sprite groups
	// from Dot 257 keep the same alignment. A12 takes the group's pattern
	// table on its 4th Dot and goes low on its 8th, where a background
	// group's coarse X also steps (ADR 0005).
	tileGroup4thDot = 4
	tileGroup8thDot = 0
)

// The layout V and T share, yyy NN YYYYY XXXXX: coarse X and coarse Y pick a
// tile in a nametable, NN picks the nametable, and fine Y the pixel row
// within the tile. $2000, $2005 and $2006 fill these fields in T, and the
// background draw reads them from V, which moves through them while
// rendering. Each mask has its field's shift beside it; coarse X needs none.
const (
	vramCoarseX                = 0x1F   // bits 0-4
	vramCoarseY                = 0x03E0 // bits 5-9
	vramCoarseYShift           = 5
	vramFineY                  = 0x7000 // bits 12-14
	vramFineYShift             = 12
	vramNametable              = 0x0C00 // bits 10-11: bit 10 picks left or right, bit 11 top or bottom
	vramNametableShift         = 10
	vramHorizontalNametableBit = horizontalNametableBit << vramNametableShift       // bit 10
	vramHorizontalBits         = vramHorizontalNametableBit | vramCoarseX           // what the copy at horizontalCopyDot takes from T
	vramVerticalNametableBit   = verticalNametableBit << vramNametableShift         // bit 11
	vramVerticalBits           = vramVerticalNametableBit | vramCoarseY | vramFineY // what the copy at verticalCopyRangeStart-End takes from T

	vramA12 = 0x1000 // V bit 12: A12 while the PPU isn't fetching (ADR 0005)
)

// PPU is the picture processing unit's state. The exported fields are state,
// so Tooling can save and inspect them (ADR 0003). The zero PPU is the
// power-on state: Scanline 0, Dot 0, vblank clear.
type PPU struct {
	Scanline          int        // the Scanline of the next Dot to run, 0-261
	Dot               int        // the next Dot to run on Scanline, 0-340
	Dots              uint64     // Dots run since power-on; it only grows, so the A12 reports can time edges
	Frame             uint64     // Frames completed; the Test-ROM harness watches it for Frame boundaries, and its odd values mark the Frames that may skip a Dot
	VBlank            bool       // the vblank flag: set on Scanline 241 Dot 1, cleared on Scanline 261 Dot 1
	Ctrl              byte       // the last byte written to $2000 (PPUCTRL); bit 7 enables NMI
	Mask              byte       // the last byte written to $2001 (PPUMASK)
	W                 bool       // the write latch $2005 and $2006 share: false means the next write is the first; a $2002 read resets it
	V                 uint16     // the current VRAM address, 15 bits: where the next $2007 access goes, and while rendering the tile being fetched
	T                 uint16     // the temporary VRAM address: $2000, $2005 and $2006 build it, the second $2006 write copies it to V, and rendering copies it back in parts
	X                 byte       // fine X scroll, 0-7, from the first $2005 write
	ReadBuffer        byte       // what the next $2007 read returns: each read returns it and refills it from V
	Nametables        [2048]byte // the 2 KiB of nametable RAM, laid into $2000-$2FFF by the cartridge's Mirroring
	Palette           [32]byte   // palette RAM, $3F00-$3F1F: 32 entries of 6 bits, four of them shared (see paletteIndex)
	OAMAddress        byte       // where the next $2004 access goes in OAM, set by $2003; a byte, so it wraps from $FF to $00
	OAM               [256]byte  // object attribute memory: 64 sprites of 4 bytes, with bits 2-4 of each attribute byte always 0
	A12               bool       // the A12 level last reported to the cartridge: from the fetches while fetching, V bit 12 otherwise
	SecondaryOAM      [32]byte   // the next Scanline's sprites, up to 8 copied from OAM in OAM order, with unused slots $FF; the pre-render line leaves Scanline 239's
	SpriteOverflow    bool       // the sprite overflow flag, $2002 bit 5: set when a ninth sprite is in range, cleared on Scanline 261 Dot 1
	SpriteZeroInRange bool       // the last evaluation kept OAM's sprite 0, so slot 0 holds it: only sprite 0 can make a sprite 0 hit
	SpriteZeroHitDot  int        // the Dot on this Scanline where the draw found a sprite 0 hit due, 1-255; 0 for none
	SpriteZeroHit     bool       // the sprite 0 hit flag, $2002 bit 6: set on the hit's Dot, cleared on Scanline 261 Dot 1

	// FrameBuffer is the picture, indexed [y][x]. Each pixel is a colour
	// from Palette in bits 0-5, with Mask's emphasis bits 5-7 in bits 6-8
	// (ADR 0003).
	FrameBuffer [visibleScanlines][screenWidth]uint16

	cart     Cartridge // set by Connect
	observer Observer  // set by Observe; nil, the default, reports nothing
}

// Connect attaches the cartridge the PPU reaches CHR and Mirroring through,
// and reports A12 to. Call it before any $2006 or $2007 access.
func (p *PPU) Connect(cart Cartridge) { p.cart = cart }

// NMI reports the PPU's NMI output: high while vblank is set and Ctrl enables
// NMI. It is computed from that state on each call, so enabling NMI during
// vblank raises it again. The Console turns its rising edge into the CPU's
// NMI.
func (p *PPU) NMI() bool {
	return p.Ctrl&ctrlNMIEnable != 0 && p.VBlank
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
			p.SpriteOverflow = false
			p.SpriteZeroHit = false
		}

		// A visible Scanline is drawn whole as its Dot 0 runs (ADR 0002),
		// so a register write later in the Scanline shows from the next.
		// The sprites go over the background, which tells them where it is
		// opaque. The observer hears of the draw first, with the V and X it
		// reads.
		if p.Scanline < visibleScanlines && p.Dot == 0 {
			p.reportScanlineDrawn()
			opaqueBackground := p.drawScanlineBackground()
			p.drawScanlineSprites(opaqueBackground)
		}

		// The draw found sprite 0's hit, but the flag waits for the Dot
		// that outputs the pixel (ADR 0002). The hit is then no longer
		// due, so it fires once.
		if p.Scanline < visibleScanlines && p.Dot == p.SpriteZeroHitDot && p.SpriteZeroHitDot > 0 {
			p.SpriteZeroHit = true
			p.SpriteZeroHitDot = 0
		}

		// Each visible Scanline finds the next one's sprites, all at once
		// (ADR 0002). The pre-render line doesn't evaluate, so Scanline 0
		// shows no sprites: the one-line offset in a sprite's Y.
		if p.Scanline < visibleScanlines && p.Dot == spriteEvaluationDot {
			p.evaluateSprites()
		}

		// While the PPU is fetching, V moves by itself and the fetches
		// drive A12; each checks for itself whether it is.
		p.scrollV()
		p.checkA12()

		// Step past Dot 339 when this Frame skips it. Dot 339 never runs,
		// so it adds nothing to Dots.
		if p.skipsOddFrameDot() {
			p.Dot++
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
	}
}

// skipsOddFrameDot reports whether the Dot about to run is the last before
// the odd-frame skip: the pre-render line's Dot 338, on an odd Frame, with
// rendering on. Then that Frame is one Dot short. Rendering is checked on
// this Dot, so a $2001 write just before it decides the skip. Frame counts
// completed Frames, so the power-on Frame, 0, is even.
func (p *PPU) skipsOddFrameDot() bool {
	return p.renderingOn() && p.Scanline == preRenderLine && p.Dot == oddFrameLastDotBeforeSkip && p.Frame%2 == 1
}

// renderingOn reports whether Mask shows the background or the sprites,
// either one: then the PPU fetches on the lines that draw.
func (p *PPU) renderingOn() bool {
	return p.Mask&(maskBackgroundRenderEnable|maskSpriteRenderingEnable) != 0
}

// scrollV makes V's moves while rendering, on the Dot about to run: on the
// visible Scanlines and the pre-render line, which fetch tiles, and not on
// Scanlines 240-260. V follows the fetches: a step right after each tile, a
// pixel row down at the end of the line's tiles, then T's horizontal scroll
// for the next line. The pre-render line also takes T's vertical scroll, so
// each Frame starts where the scroll registers say.
//
// The moves leave A12 unreported, though fine Y can flip V's bit 12: while
// rendering the fetches drive the address bus, not V.
func (p *PPU) scrollV() {
	if !p.isFetching() {
		return
	}

	// Coarse X steps after each tile fetch: this line's tiles end on Dots
	// 8-256, the next line's first two on Dots 328 and 336.
	if p.inBackgroundGroup() {
		if p.Dot%pixelsPerTile == tileGroup8thDot {
			p.incrementCoarseX()
		}
	}
	if p.Dot == yIncrementDot {
		p.incrementFineAndCoarseY()
	}
	if p.Dot == horizontalCopyDot {
		p.copyFromT(vramHorizontalBits)
	}
	// The copy repeats on every Dot of the range, so a T written partway
	// through still reaches V.
	if p.Dot >= verticalCopyRangeStart && p.Dot <= verticalCopyRangeEnd && p.Scanline == preRenderLine {
		p.copyFromT(vramVerticalBits)
	}
}

// inBackgroundGroup reports whether the Dot about to run is in one of the
// background's fetch groups: the line's 32 tiles at Dots 1-256, or the next
// line's first two at Dots 321-336.
func (p *PPU) inBackgroundGroup() bool {
	return (p.Dot > 0 && p.Dot <= yIncrementDot) || (p.Dot >= prefetchRangeStart && p.Dot <= prefetchRangeEnd)
}

// inSpriteGroup reports whether the Dot about to run is in one of the
// sprites' fetch groups, Dots 257-320: one for each SecondaryOAM slot, which
// the hardware fetches even when the slot is empty or the sprites are hidden.
func (p *PPU) inSpriteGroup() bool {
	return p.Dot >= spriteGroupRangeStart && p.Dot <= spriteGroupRangeEnd
}

// isFetching reports whether the PPU is fetching tiles: rendering is on, and
// the Scanline is a visible one or the pre-render line. Then V moves by
// itself and the fetches, not V, drive A12 (ADR 0005).
func (p *PPU) isFetching() bool {
	return p.renderingOn() && (p.Scanline < visibleScanlines || p.Scanline == preRenderLine)
}

// copyFromT sets the bits of V that mask selects to T's, leaving the rest.
func (p *PPU) copyFromT(mask uint16) {
	p.V &^= mask
	p.V |= p.T & mask
}

// incrementFineAndCoarseY moves V down one pixel row: fine Y counts the
// rows of a tile, then carries into coarse Y.
func (p *PPU) incrementFineAndCoarseY() {
	fineY := p.V & vramFineY >> vramFineYShift
	const lastFineY = 7
	if fineY < lastFineY {
		p.V += 1 << vramFineYShift
	} else {
		p.V &^= vramFineY
		nextCoarseY := p.V&vramCoarseY>>vramCoarseYShift + 1
		switch nextCoarseY {
		case rowsPerNametable:
			// Past the last row of tiles: on to the nametable below.
			p.V &^= vramCoarseY
			p.V ^= vramVerticalNametableBit
		case totalCoarseYRows:
			// Rows 30 and 31 are the attribute table, reached only by a Y
			// scroll of 240-255. The 5-bit field just overflows, to row 0
			// of the same nametable.
			p.V &^= vramCoarseY
		default:
			p.V += 1 << vramCoarseYShift
		}
	}
}

// incrementCoarseX moves V right one tile, from coarse X 31 into the
// nametable beside it. Flipping the left/right bit leaves top or bottom
// alone, where adding to the 2-bit nametable number would carry into it.
func (p *PPU) incrementCoarseX() {
	if p.V&vramCoarseX+1 >= tilesPerLine {
		p.V &^= vramCoarseX
		p.V ^= vramHorizontalNametableBit
	} else {
		p.V++
	}
}

// checkA12 moves A12 on the Dot about to run, where its source switches or
// a fetch group moves it. Off the fetching lines, register accesses move it
// instead (see WriteRegister).
func (p *PPU) checkA12() {
	// Scanline 240 fetches nothing, so A12 goes back to V bit 12. With
	// rendering off it already is, and this is no change.
	if p.Scanline == visibleScanlines {
		if p.Dot == 0 {
			p.setA12(p.V&vramA12 != 0)
		}
		return
	}

	if p.isFetching() {
		// Each group raises A12 on its 4th Dot when its pattern table is
		// $1000: the background's, or for a sprite group the one its slot's
		// sprite uses (see spriteReportsA12). It drops A12 on its 8th. A
		// $2000 write between the two can't strand it high: the 8th Dot
		// drops it whatever Ctrl says.
		//
		// Dot 0 is a multiple of 8 too, and falls between groups, where
		// the fetches hold A12 low. That is where they take it over from V
		// on the pre-render line; on the other fetching lines it is
		// already low there, and this is no change.
		switch p.Dot % pixelsPerTile {
		case tileGroup8thDot:
			p.setA12(false)
		case tileGroup4thDot:
			if (p.inBackgroundGroup() && p.Ctrl&ctrlBackgroundTileSelect != 0) || p.spriteReportsA12() {
				p.setA12(true)
			}
		}
	}
}

// setA12 sets A12 to newA12 and tells the cartridge, with Dots, if that
// changes it. Only changes are reported (ADR 0005), so every report is an
// edge.
func (p *PPU) setA12(newA12 bool) {
	if p.A12 != newA12 {
		p.A12 = newA12
		p.cart.A12(newA12, p.Dots)
	}
}

// colorEmphasis returns Mask's emphasis bits, 5-7, moved to where a
// FrameBuffer pixel carries them, bits 6-8. The background and the sprites
// both add them to every pixel they draw.
func (p *PPU) colorEmphasis() uint16 {
	return uint16(p.Mask) & maskColorEmphasisBits << shiftMaskBitsToPixelBits
}
