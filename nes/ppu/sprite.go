package ppu

// OAM and the sprites: 64 sprites of 4 bytes each, in the order the
// sprite-byte constants below name. Sprite evaluation copies up to 8 of
// them, in that layout, into SecondaryOAM, and the draw reads them there.
const (
	bytesPerSprite         = 4
	spriteFiller           = 0xFF // fills SecondaryOAM's unused slots; an empty slot fetches tile $FF (ADR 0005)
	maxSpritesPerScanline  = 8    // the sprites one Scanline can show; a ninth sets the overflow flag
	singleTileSpriteHeight = 8    // an 8x8 sprite's height; an 8x16 sprite is two tiles, twice as tall
	spriteWidth            = 8    // pixels across, one tile, whatever the height
	spriteLastColumn       = spriteWidth - 1
	spriteYOffset          = 1               // a sprite at Y starts on Scanline Y+1: each Scanline draws what the one before it evaluated
	spriteTileBit0         = 0x1             // in 8x16, tile bit 0 picks the pattern table, and the rest the top tile
	spriteZeroIndex        = 0               // the sprite whose overlap with the background sets the hit flag: OAM's first, which evaluation always puts in slot 0
	noSpriteZeroHitPixel   = screenWidth - 1 // the hardware never flags a hit at the last pixel, 255
)

// A sprite's 4 bytes in OAM, by their offset from the sprite's first byte:
// an OAM address modulo bytesPerSprite.
const (
	spriteYPosByte = iota
	spriteTileIndexByte
	spriteAttributeByte
	spriteXPosByte
)

// A sprite's attribute byte.
const (
	oamAttributeBits              = 0xE3 // the bits an attribute byte stores; OAM has no memory for bits 2-4
	spriteAttributePaletteBits    = 0x3  // bits 0-1: sprite palette 4-7
	spriteAttributePriorityBit    = 0x20 // bit 5: behind the background, where the background is opaque
	spriteAttributeHorizontalFlip = 0x40 // bit 6: the row is drawn right to left
	spriteAttributeVerticalFlip   = 0x80 // bit 7: the rows are drawn bottom to top, over both tiles of an 8x16 sprite
)

// drawScanlineSprites draws the current Scanline's sprites, the ones in
// SecondaryOAM, over the background in FrameBuffer, all at once (ADR 0002).
// opaqueBackground is what drawScanlineBackground returned for this
// Scanline.
//
// Where sprites overlap, the lowest slot with an opaque pixel wins the
// pixel, and only then does its priority bit weigh it against the
// background. So a sprite behind an opaque background pixel still hides the
// sprites in higher slots there, as on the hardware.
//
// Scanline 0 draws none: the pre-render line doesn't evaluate, so
// SecondaryOAM still holds what Scanline 239 found for Scanline 240.
//
// The draw also finds sprite 0 hit: the leftmost pixel where sprite 0 is
// opaque over an opaque background pixel, behind it or not. It records the
// Dot that outputs that pixel in SpriteZeroHitDot, and Advance sets the
// flag when that Dot runs. A pixel the left-column clip hides, of either
// layer, is transparent, so it never hits.
func (p *PPU) drawScanlineSprites(opaqueBackground [screenWidth]bool) {
	if p.Mask&maskSpriteRenderingEnable == 0 || p.Scanline == 0 {
		return
	}

	// A hit found on an earlier Scanline has fired by now, so this
	// Scanline's draw starts with none due.
	p.SpriteZeroHitDot = 0

	height := p.spriteHeight()
	colorEmphasis := p.colorEmphasis()
	// The pixels a lower slot has already won, whether or not it drew there.
	var pixelClaim [screenWidth]bool
	for slot := range maxSpritesPerScanline {
		sprite := p.secondaryOAMSprite(slot)

		// An empty slot draws nothing: the hardware fetches tile $FF for
		// it but loads a transparent pattern. No sprite at Y 255 is ever
		// kept, so Y alone marks one.
		if sprite.y == spriteFiller {
			continue
		}

		hFlipped := sprite.attributes&spriteAttributeHorizontalFlip != 0
		vFlipped := sprite.attributes&spriteAttributeVerticalFlip != 0

		row := p.Scanline - int(sprite.y) - spriteYOffset
		if vFlipped {
			row = height - 1 - row
		}

		// The pattern: an 8x8 sprite's from the table Ctrl bit 3 picks. An
		// 8x16 sprite is a pair of tiles in the table its tile bit 0 picks,
		// the even one on top and the odd one below it. tileIndex is the
		// tile fetched, which for 8x16 is not the sprite's own.
		var baseAddr uint16
		tileIndex := sprite.tileIndex
		if height == singleTileSpriteHeight {
			if p.Ctrl&ctrlSpriteTileSelect != 0 {
				baseAddr = patternTableSize
			}
		} else {
			if tileIndex&spriteTileBit0 != 0 {
				baseAddr = patternTableSize
			}
			tileIndex = tileIndex &^ spriteTileBit0
			if row >= singleTileSpriteHeight {
				tileIndex++
				row %= singleTileSpriteHeight
			}
		}

		plane0Address := baseAddr | uint16(tileIndex)<<bytesPerTileShift | uint16(row)
		plane0Data := p.read(plane0Address)

		plane1Address := plane0Address + plane1Offset
		plane1Data := p.read(plane1Address)

		paletteID := sprite.attributes & spriteAttributePaletteBits

		for pixel := range spriteWidth {
			// In uint16, not byte, so a sprite near the right edge drops
			// its last pixels instead of wrapping them round to the left.
			// x walks left to right on screen whatever the flip, so the
			// first hit found is the leftmost; a flip reads the pattern
			// from the other end instead.
			x := uint16(sprite.x) + uint16(pixel)
			if hFlipped {
				pixel = spriteLastColumn - pixel
			}
			if x >= screenWidth {
				continue
			}
			if pixelClaim[x] {
				continue
			}

			plane0Bit := plane0Data >> (leftmostPixelBit - pixel) & 1
			plane1Bit := plane1Data >> (leftmostPixelBit - pixel) & 1
			pixelColor := plane1Bit<<1 | plane0Bit
			if pixelColor == transparentColor {
				continue
			}
			// The left-column clip goes by screen position, like the
			// background's. A hidden pixel is transparent, so it claims
			// nothing.
			if x < leftColumnWidth && p.Mask&maskLeftColumnSpritesShow == 0 {
				continue
			}

			paletteColor := paletteSprites | paletteID*colorsPerPalette | pixelColor

			// The pixel is this sprite's even if the background covers
			// it, so the claim comes before the priority check.
			pixelClaim[x] = true
			// Pixel x goes out on Dot x+1, so that is where the hit is
			// due. Only the first overlap counts.
			if opaqueBackground[x] {
				if p.SpriteZeroInRange && slot == spriteZeroIndex && p.SpriteZeroHitDot == 0 && x < noSpriteZeroHitPixel {
					p.SpriteZeroHitDot = int(x) + 1
				}
				if sprite.attributes&spriteAttributePriorityBit != 0 {
					continue
				}
			}
			p.FrameBuffer[p.Scanline][x] = uint16(p.Palette[paletteColor]) | colorEmphasis
		}
	}
}

// spriteHeight returns the sprites' height in Scanlines from Ctrl bit 5:
// 8, or 16 for 8x16 sprites. Evaluation and the draw both read it, each
// when it runs.
func (p *PPU) spriteHeight() int {
	if p.Ctrl&ctrlSpriteSize == 0 {
		return singleTileSpriteHeight
	}
	return singleTileSpriteHeight * 2
}

// evaluateSprites finds the sprites on the next Scanline, with rendering on:
// it copies the first 8 in OAM order into SecondaryOAM and sets
// SpriteOverflow if a ninth is in range. It sets SpriteZeroInRange when
// it keeps OAM's sprite 0, which as the first checked always takes slot 0,
// and clears it otherwise. A sprite at Y is on Scanlines Y+1
// to Y+height, so this Scanline keeps those whose Y it is, or is up to
// height-1 Scanlines past. With rendering off, SecondaryOAM and the flags
// stay as they are.
//
// The hardware's overflow check goes wrong after the eighth sprite, and
// can miss a ninth or see one that isn't there; that bug is Deferred, and
// this check is the correct one.
func (p *PPU) evaluateSprites() {
	if !p.renderingOn() {
		return
	}
	// Empty every slot first, as the hardware does on Dots 1-64, so the
	// slots no sprite fills are left $FF, and forget the last line's
	// sprite 0.
	for i := range p.SecondaryOAM {
		p.SecondaryOAM[i] = spriteFiller
	}
	p.SpriteZeroInRange = false

	height := p.spriteHeight()
	slot := 0
	for sprite := range len(p.OAM) / bytesPerSprite {
		// In int, not byte: a sprite at Y 255 plus its height would wrap
		// round to the top Scanlines.
		y := int(p.OAM[sprite*bytesPerSprite])
		row := p.Scanline - y
		if row >= 0 && row < height {
			// SecondaryOAM is full: the ninth only sets the flag, and the
			// slots are complete, so the search can stop.
			if slot == maxSpritesPerScanline {
				p.SpriteOverflow = true
				return
			}
			if sprite == spriteZeroIndex {
				p.SpriteZeroInRange = true
			}
			copy(p.SecondaryOAM[slot*bytesPerSprite:], p.OAM[sprite*bytesPerSprite:(sprite+1)*bytesPerSprite])
			slot++
		}
	}
}

// spriteReportsA12 reports whether the Dot about to run is in a sprite
// fetch group whose pattern table is $1000, so that its 4th Dot raises A12
// (ADR 0005). 8x8 sprites all use the table Ctrl bit 3 picks. An 8x16
// group uses tile bit 0 of the sprite in its slot, read live, so it sees
// what Dot 256 evaluated, or on the pre-render line what Scanline 239 left.
// An empty slot holds tile $FF, so its group fetches from $1000, as the
// hardware's does.
func (p *PPU) spriteReportsA12() bool {
	if !p.inSpriteGroup() {
		return false
	}
	if p.spriteHeight() == singleTileSpriteHeight {
		return p.Ctrl&ctrlSpriteTileSelect != 0
	}
	// Group n, from 0, is Dots 257+8n to 264+8n, and fetches slot n.
	fetchSlot := (p.Dot - spriteGroupRangeStart) / pixelsPerTile
	sprite := p.secondaryOAMSprite(fetchSlot)
	return sprite.tileIndex&spriteTileBit0 != 0
}

// spriteOAMData is one sprite's 4 bytes, unpacked from OAM's layout.
type spriteOAMData struct {
	y          byte
	tileIndex  byte
	attributes byte
	x          byte
}

// secondaryOAMSprite returns the sprite in SecondaryOAM slot slot, 0-7. An
// empty slot gives $FF in every field.
func (p *PPU) secondaryOAMSprite(slot int) spriteOAMData {
	s := p.SecondaryOAM[slot*bytesPerSprite:][:bytesPerSprite]
	spriteY := s[spriteYPosByte]
	spriteAttributes := s[spriteAttributeByte]
	spriteTileIndex := s[spriteTileIndexByte]
	spriteX := s[spriteXPosByte]
	return spriteOAMData{y: spriteY, tileIndex: spriteTileIndex, attributes: spriteAttributes, x: spriteX}
}
