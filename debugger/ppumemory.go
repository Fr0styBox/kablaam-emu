package debugger

// This file draws the PPU memory panel's views: the four nametables, the two
// pattern tables, and where the scroll window sits over the nametables. They
// read the PPU only through Peek, so drawing them changes nothing the game
// sees.

import (
	"image"
	"image/color"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// The views' sizes, in NES pixels: the four nametables two by two, as they
// sit in $2000-$2FFF, and a pattern table's 256 tiles, 16 by 16.
const (
	NametablesWidth  = 2 * palette.Width
	NametablesHeight = 2 * palette.Height
	PatternTableSize = patternTableTiles * tileSize
)

// The PPU's memory as the views read it.
const (
	tileSize          = 8      // a tile is 8x8 pixels
	bytesPerTile      = 16     // 8 rows of plane 0, then 8 rows of plane 1
	patternTableBytes = 0x1000 // table 0 at $0000, table 1 at $1000
	patternTableTiles = 16     // tiles to a row and rows to a table, as views lay them out

	nametableColumns = palette.Width / tileSize  // 32 tiles across
	nametableRows    = palette.Height / tileSize // 30 rows; the attribute table follows them
	attributeTable   = 0x3C0                     // a nametable's attribute bytes, after its tiles
	attributeCell    = 4                         // an attribute byte covers 4x4 tiles, 2x2 to each palette

	paletteBase = 0x3F00
)

// DrawNametables draws the four nametables into dst, which must be
// NametablesWidth by NametablesHeight from (0, 0): $2000 top-left, $2400
// top-right, $2800 bottom-left and $2C00 bottom-right. Each nametable comes
// through the cartridge's Mirroring, so two of them show the same memory.
// Tiles come from the pattern table Ctrl picks for the background, in the
// palettes their attribute bytes pick.
func DrawNametables(dst *image.RGBA, p *ppu.PPU) {
	patterns := pick(p.Ctrl&ctrlBGPatterns, uint16(patternTableBytes), 0)
	for nametable := range 4 {
		base := uint16(nametableBase + nametable*nametableSize)
		left, top := nametable%2*palette.Width, nametable/2*palette.Height
		for row := range nametableRows {
			for column := range nametableColumns {
				tile := p.Peek(base + uint16(row*nametableColumns+column))
				colors := paletteColors(p, attributePalette(p, base, row, column))
				drawTile(dst, p, patterns+uint16(tile)*bytesPerTile,
					image.Pt(left+column*tileSize, top+row*tileSize), colors)
			}
		}
	}
}

// attributePalette returns the background palette, 0-3, of the tile at row
// and column of the nametable at base.
func attributePalette(p *ppu.PPU, base uint16, row, column int) int {
	cellsPerRow := nametableColumns / attributeCell
	attribute := p.Peek(base + attributeTable + uint16(row/attributeCell*cellsPerRow+column/attributeCell))
	// Each quadrant of the cell has 2 bits: top-left lowest, then top-right,
	// bottom-left and bottom-right.
	quadrant := row%attributeCell/2*2 + column%attributeCell/2
	return int(attribute>>(2*quadrant)) & 0x03
}

// DrawPatternTable draws pattern table table, 0 at $0000 or 1 at $1000, into
// dst, which must be PatternTableSize square from (0, 0). Its 256 tiles are
// laid out 16 to a row, in palette pal: 0-3 the background's, 4-7 the
// sprites'.
func DrawPatternTable(dst *image.RGBA, p *ppu.PPU, table, pal int) {
	colors := paletteColors(p, pal)
	base := uint16(table * patternTableBytes)
	for tile := range patternTableTiles * patternTableTiles {
		drawTile(dst, p, base+uint16(tile)*bytesPerTile,
			image.Pt(tile%patternTableTiles*tileSize, tile/patternTableTiles*tileSize), colors)
	}
}

// paletteColors returns the four colours of palette pal, 0-7, from palette
// RAM. Colour 0 of every palette is transparent, so the views show it as
// the backdrop, as the screen does.
func paletteColors(p *ppu.PPU, pal int) [colorsPerPalette]color.RGBA {
	var colors [colorsPerPalette]color.RGBA
	for i := range colors {
		entry := uint16(paletteBase + pal*colorsPerPalette + i)
		if i == 0 {
			entry = paletteBase
		}
		colors[i] = palette.RGBA(uint16(p.Peek(entry) & colorBits))
	}
	return colors
}

// drawTile draws the tile at addr in CHR into dst with its top-left corner
// at at, each pixel in its colour from colors.
func drawTile(dst *image.RGBA, p *ppu.PPU, addr uint16, at image.Point, colors [colorsPerPalette]color.RGBA) {
	for y := range tileSize {
		plane0 := p.Peek(addr + uint16(y))
		plane1 := p.Peek(addr + uint16(y) + tileSize)
		for x := range tileSize {
			dst.SetRGBA(at.X+x, at.Y+y, colors[pixelColor(plane0, plane1, x)])
		}
	}
}

// pixelColor returns the colour, 0-3, of pixel column, 0 at the left, of
// a tile row whose plane bytes are plane0 and plane1. A plane
// byte's bit 7 is the row's leftmost pixel.
func pixelColor(plane0, plane1 byte, column int) int {
	bit := tileSize - 1 - column
	return int(plane0>>bit&1 | plane1>>bit&1<<1)
}

// ScrollWindow is where the screen's top-left corner sits in the
// nametables, as the next Frame starts drawing them: T, which the game's
// $2000 and $2005 writes set and the PPU copies into V to start each
// Scanline, and fine X. V itself has moved on by the time the Frame ends.
//
// The window is a screen's size, in the nametable view's pixels. Past the
// view's right or bottom edge it wraps round to the left or top, as the
// PPU's fetches do, so it can run past them: Wraps gives the copies that
// cover the parts that wrap.
//
// A game that changes the scroll mid-Frame, for a status bar, shows only
// the scroll it last set. Coarse Y 30 and 31 point into the attribute
// table, which only a misbehaving game scrolls to; the window then sits
// lower than the rows the PPU fetches.
func ScrollWindow(p *ppu.PPU) image.Rectangle {
	nametable := int(p.T & vramNametable >> vramNametableShift)
	x := nametable%2*palette.Width + int(p.T&vramCoarseX)*tileSize + int(p.X)
	y := nametable/2*palette.Height + int(p.T&vramCoarseY>>vramCoarseYShift)*tileSize +
		int(p.T&vramFineY>>vramFineYShift)
	return image.Rect(x, y, x+palette.Width, y+palette.Height)
}

// Wraps returns window, a ScrollWindow, and its copies one nametable view
// to the left, above, and both. Drawn clipped to the view, they show the
// window wrapping round from its right and bottom edges to its left and
// top, with no edge where it wraps.
func Wraps(window image.Rectangle) [4]image.Rectangle {
	return [4]image.Rectangle{
		window,
		window.Sub(image.Pt(NametablesWidth, 0)),
		window.Sub(image.Pt(0, NametablesHeight)),
		window.Sub(image.Pt(NametablesWidth, NametablesHeight)),
	}
}
