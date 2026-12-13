package ppu

const (
	bytesPerSprite         = 4
	spriteFiller           = 0xFF // fills SecondaryOAM's unused slots; an empty slot fetches tile $FF (ADR 0005)
	maxSpritesPerScanline  = 8    // the sprites one Scanline can show; a ninth sets the overflow flag
	singleTileSpriteHeight = 8    // an 8x8 sprite's height; an 8x16 sprite is two tiles, twice as tall
	spriteWidth            = 8
	spriteLastColumn       = spriteWidth - 1
	spriteYOffset          = 1
	spriteTileBit0         = 0x1
)

// A sprite's 4 bytes in OAM, by their offset from the sprite's first byte:
// an OAM address modulo bytesPerSprite.
const (
	spriteYPosByte = iota
	spriteTileIndexByte
	spriteAttributeByte
	spriteXPosByte
)

const (
	oamAttributeBits              = 0xE3
	spriteAttributePaletteBits    = 0x3
	spriteAttributePriorityBit    = 0x20
	spriteAttributeHorizontalFlip = 0x40
	spriteAttributeVerticalFlip   = 0x80
)

func (p *PPU) drawScanlineSprites(opaqueBackground [screenWidth]bool) {
	if p.Mask&maskSpriteRenderingEnable == 0 || p.Scanline == 0 {
		return
	}
	height := p.spriteHeight()
	colorEmphasis := uint16(p.Mask) & maskColorEmphasisBits << shiftMaskBitsToPixelBits
	var pixelClaim [screenWidth]bool
	for sprite := range maxSpritesPerScanline {
		s := p.SecondaryOAM[sprite*bytesPerSprite:][:bytesPerSprite]
		spriteY := s[spriteYPosByte]
		if spriteY == spriteFiller {
			continue
		}

		spriteAttributes := s[spriteAttributeByte]
		spriteTileIndex := s[spriteTileIndexByte]
		spriteX := s[spriteXPosByte]

		row := p.Scanline - int(spriteY) - spriteYOffset
		if spriteAttributes&spriteAttributeVerticalFlip != 0 {
			row = height - 1 - row
		}

		var baseAddr uint16

		if height == singleTileSpriteHeight {
			if p.Ctrl&ctrlSpriteTileSelect != 0 {
				baseAddr = patternTableSize
			}
		} else {
			if spriteTileIndex&spriteTileBit0 != 0 {
				baseAddr = patternTableSize
			}
			spriteTileIndex = spriteTileIndex &^ spriteTileBit0
			if row >= singleTileSpriteHeight {
				spriteTileIndex++
				row %= singleTileSpriteHeight
			}
		}

		plane0Address := baseAddr | uint16(spriteTileIndex)<<bytesPerTileShift | uint16(row)
		plane0Data := p.read(plane0Address)

		plane1Address := plane0Address + plane1Offset
		plane1Data := p.read(plane1Address)

		paletteID := spriteAttributes & spriteAttributePaletteBits

		for pixel := range spriteWidth {
			// Fine X moves the row left, so the first tile's first
			// pixels and the 33rd tile's last ones fall off the screen.
			x := uint16(spriteX) + uint16(pixel)
			if spriteAttributes&spriteAttributeHorizontalFlip != 0 {
				x = uint16(spriteX) + uint16(spriteLastColumn) - uint16(pixel)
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
			if p.Mask&maskLeftColumnSpritesShow == 0 && x < leftColumnWidth {
				continue
			}

			paletteColor := paletteSprites | paletteID*colorsPerPalette | pixelColor

			pixelClaim[x] = true
			if spriteAttributes&spriteAttributePriorityBit != 0 && opaqueBackground[x] {
				continue
			}
			p.FrameBuffer[p.Scanline][x] = uint16(p.Palette[paletteColor]) | colorEmphasis
		}
	}
}

func (p *PPU) spriteHeight() int {
	if p.Ctrl&ctrlSpriteSize == 0 {
		return singleTileSpriteHeight
	}
	return singleTileSpriteHeight * 2
}

// evaluateSprites finds the sprites on the next Scanline, with rendering on:
// it copies the first 8 in OAM order into SecondaryOAM and sets
// SpriteOverflow if a ninth is in range. A sprite at Y is on Scanlines Y+1
// to Y+height, so this Scanline keeps those whose Y it is, or is up to
// height-1 Scanlines past. With rendering off, SecondaryOAM and the flag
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
	// slots no sprite fills are left $FF.
	for i := range p.SecondaryOAM {
		p.SecondaryOAM[i] = spriteFiller
	}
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
			copy(p.SecondaryOAM[slot*bytesPerSprite:], p.OAM[sprite*bytesPerSprite:(sprite+1)*bytesPerSprite])
			slot++
		}
	}
}
