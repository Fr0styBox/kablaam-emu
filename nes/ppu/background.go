package ppu

// The background's geometry: the screen is 32 tiles of 8×8 pixels across,
// and an attribute byte covers a cell of 4×4 tiles.
const (
	pixelsPerTile              = 8
	tilesPerLine               = 32               // also the nametable bytes in a row of tiles
	rowsPerNametable           = 30               // rows of tiles; the attribute table fills rows 30 and 31
	totalCoarseYRows           = 32               // the rows coarse Y's 5 bits can count
	tilesFetchedPerLine        = tilesPerLine + 1 // one more than fit, so fine X can bring in the 33rd tile's pixels
	preFetchOffset             = 2                // the tiles the previous line's Dots 321-336 fetched, which V has already passed
	leftColumnWidth            = 8                // the pixels Mask bit 1 hides of the background, and bit 2 of the sprites
	tilesPerAttributeCellShift = 2                // 4 tiles per attribute cell, each way
)

// How the background's bytes are laid out: the pattern table's planes, the
// attribute table's quadrants, and the emphasis bits a pixel carries.
const (
	leftmostPixelBit           = 7    // a pattern byte's bit 7 is its tile's leftmost pixel
	plane1Offset               = 8    // a tile's plane 1 rows follow its 8 plane 0 rows
	quadrantBit                = 0x02 // coarse X or Y bit 1: the right or bottom half of an attribute cell
	attributePaletteBits       = 0x03 // the 2 bits of an attribute byte one quadrant uses
	horizontalNametableBit     = 0x1  // in the 2-bit nametable number, the left/right bit (V bit 10)
	verticalNametableBit       = 0x2  // in the 2-bit nametable number, the top/bottom bit (V bit 11)
	shiftMaskBitsToPixelBits   = 1    // Mask bits 5-7 to a pixel's bits 6-8
	attributesBytesPerRowShift = 3    // 8 attribute bytes per row of cells
	bytesPerTileShift          = 4    // 16 bytes per tile: 8 rows of plane 0, then 8 of plane 1
	patternTableSize           = 0x1000
)

// A pixel of colour 0 is transparent, whatever its palette. A background
// pixel of colour 0 draws palette entry 0, the backdrop, shared by all eight
// palettes; a sprite pixel of colour 0 draws nothing, leaving what is below.
const (
	transparentColor = 0
	backdropEntry    = 0
)

// drawScanlineBackground draws the background of the current Scanline into
// its row of FrameBuffer, all 256 pixels at once (ADR 0002). It reads where
// to start from V and fine X, and leaves V as it is: V's own moves while
// rendering happen on their Dots.
//
// At the start of a Scanline V is two tiles past the first tile drawn,
// since the previous line's last Dots fetched those two tiles and moved V
// on twice. The draw starts two tiles back and walks right across 33 tiles,
// passing into the next horizontal nametable after coarse X 31, and keeps
// the 256 pixels that fine X leaves on screen.
//
// Each pixel is a colour from Palette, with Mask's emphasis bits in bits
// 6-8. With the background off, every pixel is the backdrop.
//
// It returns which pixels are opaque, for the sprites drawn over them: the
// hardware weighs a sprite against the background's pattern colour, not
// the palette value it draws, which can equal the backdrop's. A pixel the
// left-column clip hides, or any pixel with the background off, is not
// opaque.
func (p *PPU) drawScanlineBackground() [screenWidth]bool {
	fineY := p.V & vramFineY >> vramFineYShift
	nametable := p.V & vramNametable >> vramNametableShift
	coarseY := p.V & vramCoarseY >> vramCoarseYShift
	coarseX := p.V & vramCoarseX

	var opaqueBackground [screenWidth]bool

	// Step back over the two prefetched tiles. From coarse X 0 or 1 that
	// crosses into the other horizontal nametable.
	coarseX = (coarseX + tilesPerLine - preFetchOffset) % tilesPerLine
	if coarseX >= tilesPerLine-preFetchOffset {
		nametable ^= horizontalNametableBit
	}

	colorEmphasis := p.colorEmphasis()
	if p.Mask&maskBackgroundRenderEnable == 0 {
		for i := range screenWidth {
			p.FrameBuffer[p.Scanline][i] = uint16(p.Palette[backdropEntry]) | colorEmphasis
		}
	} else {
		for tile := range tilesFetchedPerLine {
			// The fetches, as the hardware makes them for each tile: the
			// nametable byte, the two pattern bytes of fine Y's row, and the
			// attribute byte.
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

			// The attribute byte holds a palette for each 2×2-tile quadrant
			// of its cell: top-left in bits 0-1, top-right 2-3, bottom-left
			// 4-5, bottom-right 6-7. Bit 1 of coarse Y and coarse X picks
			// the quadrant, and so the shift.
			quadrantShift := coarseY&quadrantBit<<1 | coarseX&quadrantBit

			paletteID := attributeByte >> quadrantShift & attributePaletteBits

			for pixel := range pixelsPerTile {
				// Fine X moves the row left, so the first tile's first
				// pixels and the 33rd tile's last ones fall off the screen.
				x := pixelsPerTile*tile + pixel - int(p.X)
				if x < 0 || x >= screenWidth {
					continue
				}
				plane0Bit := plane0Data >> (leftmostPixelBit - pixel) & 1
				plane1Bit := plane1Data >> (leftmostPixelBit - pixel) & 1
				pixelColor := plane1Bit<<1 | plane0Bit
				// The left-column clip goes by screen position, so it
				// covers pixels 0-7 whatever fine X is.
				if x < leftColumnWidth && p.Mask&maskLeftColumnBackgroundShow == 0 {
					pixelColor = transparentColor
				}
				paletteColor := paletteID*colorsPerPalette | pixelColor
				if pixelColor == transparentColor {
					paletteColor = backdropEntry
				} else {
					opaqueBackground[x] = true
				}
				p.FrameBuffer[p.Scanline][x] = uint16(p.Palette[paletteColor]) | colorEmphasis
			}
			coarseX++
			if coarseX >= tilesPerLine {
				coarseX = 0
				nametable ^= horizontalNametableBit
			}
		}
	}
	return opaqueBackground
}
