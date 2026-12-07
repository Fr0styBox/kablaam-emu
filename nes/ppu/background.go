package ppu

const (
	pixelsPerTile              = 8
	tilesPerLine               = 32
	tilesFetchedPerLine        = tilesPerLine + 1
	preFetchOffset             = 2
	leftColumnWidth            = 8
	tilesPerAttributeCellShift = 2
)

const (
	leftmostPixelBit           = 7
	plane1Offset               = 8
	quadrantBit                = 0x02
	attributePaletteBits       = 0x03
	horizontalNametableBit     = 0x1
	shiftMaskBitsToPixelBits   = 1
	attributesBytesPerRowShift = 3
	bytesPerTileShift          = 4
	patternTableSize           = 0x1000
)

const (
	transparentColor = 0
	backdropEntry    = 0
)

func (p *PPU) drawScanlineBackground() {
	fineY := p.V & vramFineY >> vramFineYShift
	nametable := p.V & vramNametable >> vramNametableShift
	coarseY := p.V & vramCoarseY >> vramCoarseYShift
	coarseX := p.V & vramCoarseX

	// pre-line reverse wrap
	coarseX = (coarseX + tilesPerLine - preFetchOffset) % tilesPerLine
	if coarseX >= tilesPerLine-preFetchOffset {
		nametable ^= horizontalNametableBit //flip bit 1
	}

	colorEmphasis := uint16(p.Mask) & maskColorEmphasisBits << shiftMaskBitsToPixelBits
	if p.Mask&maskBackgroundRenderEnable == 0 {
		for i := range screenWidth {
			p.FrameBuffer[p.Scanline][i] = uint16(p.Palette[backdropEntry]) | colorEmphasis
		}
	} else {
		for tile := range tilesFetchedPerLine {
			tileIndex := uint16(p.read(nametableAddressSpaceStart | (nametable<<vramNametableShift | coarseY<<vramCoarseYShift | coarseX)))

			var baseAddr uint16
			if p.Ctrl&ctrlBackgroundTileSelect != 0 {
				baseAddr = patternTableSize
			}

			plane0Address := baseAddr | tileIndex<<bytesPerTileShift | fineY
			plane0Data := p.read(plane0Address)

			plane1Address := plane0Address + plane1Offset
			plane1Data := p.read(plane1Address)

			attributeX := coarseX >> tilesPerAttributeCellShift
			attributeY := coarseY >> tilesPerAttributeCellShift

			attributeAddress := nametableAddressSpaceStart | nametable<<vramNametableShift | attributeTableOffset | attributeY<<attributesBytesPerRowShift | attributeX
			attributeByte := p.read(attributeAddress)

			quadrantShift := coarseY&quadrantBit<<1 | coarseX&quadrantBit

			paletteID := attributeByte >> quadrantShift & attributePaletteBits

			for pixel := range pixelsPerTile {
				x := pixelsPerTile*tile + pixel - int(p.X)
				if x < 0 || x >= screenWidth {
					continue
				}
				plane0Bit := plane0Data >> (leftmostPixelBit - pixel) & 1
				plane1Bit := plane1Data >> (leftmostPixelBit - pixel) & 1
				pixelColor := plane1Bit<<1 | plane0Bit
				if x < leftColumnWidth && p.Mask&maskLeftColumnBackgroundShow == 0 {
					pixelColor = transparentColor
				}
				paletteColor := paletteID*colorsPerPalette | pixelColor
				if pixelColor == transparentColor {
					paletteColor = backdropEntry
				}
				p.FrameBuffer[p.Scanline][x] = uint16(p.Palette[paletteColor]) | colorEmphasis
			}
			coarseX++
			if coarseX >= tilesPerLine {
				coarseX = 0
				nametable ^= horizontalNametableBit //flip bit 0
			}
		}
	}
}
