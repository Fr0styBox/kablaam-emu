package debugger

// This file draws the Sprites (OAM) panel's previews and describes the
// sprite picked in it. Like the PPU memory views, it reads the PPU only
// through its exported state and Peek, and it knows nothing of the widgets
// that draw the panel (pputray.go).

import (
	"fmt"
	"image"
	"image/color"

	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// OAM holds 64 sprites of 4 bytes: Y, tile, attributes, X.
const (
	spriteCount    = 64
	bytesPerSprite = 4
)

// A sprite's four bytes in OAM, in order.
const (
	spriteY = iota
	spriteTile
	spriteAttributes
	spriteX
)

// The attribute byte's bits.
const (
	attrPalette = 0x03 // the sprite palette, 0-3, which is palette 4-7
	attrBehind  = 0x20 // draw the sprite behind the background
	attrFlipH   = 0x40 // flip the sprite left to right
	attrFlipV   = 0x80 // flip the sprite top to bottom

	tileTable8x16 = 0x01 // an 8x16 sprite's tile number bit that picks its table
)

// spriteBytes returns sprite's four bytes in OAM.
func spriteBytes(p *ppu.PPU, sprite int) []byte {
	return p.OAM[sprite*bytesPerSprite:][:bytesPerSprite]
}

// spritePalette returns the palette, 4-7, a sprite's attribute byte picks.
func spritePalette(attributes byte) int {
	return colorsPerPalette + int(attributes&attrPalette)
}

// SpritesScale is the scale the panel draws its sprite previews at.
const SpritesScale = 2

// SpriteLines is the Sprites panel's text under its previews: how they are
// drawn, then sprite's fields, decoded. Y and X are OAM's bytes as they
// are; the PPU draws a sprite one Scanline below its Y.
func SpriteLines(p *ppu.PPU, sprite int) []string {
	b := spriteBytes(p, sprite)
	attributes := b[spriteAttributes]
	return []string{
		fmt.Sprintf("%d sprites at %dx, %dx%d", spriteCount, SpritesScale, SpriteWidth, SpriteHeight(p)),
		fmt.Sprintf("#%d  Y %d  X %d", sprite, b[spriteY], b[spriteX]),
		// Named as the Palette panel's SPR row and the pattern tables' picker
		// name it: SPR 0-3.
		fmt.Sprintf("tile $%02X  palette SPR %d", b[spriteTile], attributes&attrPalette),
		fmt.Sprintf("flip H %s  V %s  behind BG %s",
			onOff(attributes&attrFlipH), onOff(attributes&attrFlipV), onOff(attributes&attrBehind)),
	}
}

// SpriteWidth is every sprite's width, in NES pixels.
const SpriteWidth = tileSize

// SpriteHeight is the sprites' height, in NES pixels, as Ctrl bit 5 sets
// it: 8, or 16 for 8x16 sprites.
func SpriteHeight(p *ppu.PPU) int {
	return pick(p.Ctrl&ctrlSprite8x16, 2*tileSize, tileSize)
}

// DrawSprite draws sprite, 0-63, into dst with its top-left corner at at,
// as the PPU would draw it, at 1x: SpriteWidth by SpriteHeight pixels, in
// its palette and flipped as its attribute byte says. Its colour 0 pixels
// are left transparent.
func DrawSprite(dst *image.RGBA, p *ppu.PPU, sprite int, at image.Point) {
	b := spriteBytes(p, sprite)
	attributes := b[spriteAttributes]
	colors := paletteColors(p, spritePalette(attributes))
	colors[0] = color.RGBA{}

	height := SpriteHeight(p)
	addr := spritePatternAddr(p.Ctrl, b[spriteTile])
	for y := range height {
		row := pick(attributes&attrFlipV, height-1-y, y)
		// An 8x16 sprite's bottom tile is the next one in its table, so
		// its rows start a whole tile on from the top one's.
		rowAddr := addr + uint16(row/tileSize*bytesPerTile+row%tileSize)
		plane0 := p.Peek(rowAddr)
		plane1 := p.Peek(rowAddr + tileSize)
		for x := range tileSize {
			column := pick(attributes&attrFlipH, tileSize-1-x, x)
			dst.SetRGBA(at.X+x, at.Y+y, colors[pixelColor(plane0, plane1, column)])
		}
	}
}

// spritePatternAddr returns where in CHR a sprite with tile number tile
// starts, under Ctrl ctrl. An 8x8 sprite's table is Ctrl bit 3's. An 8x16
// sprite ignores that bit: its tile number's bit 0 picks the table, and
// the rest picks the even tile of the pair it draws.
func spritePatternAddr(ctrl, tile byte) uint16 {
	if ctrl&ctrlSprite8x16 != 0 {
		table := uint16(tile&tileTable8x16) * patternTableBytes
		return table + uint16(tile&^tileTable8x16)*bytesPerTile
	}
	return pick(ctrl&ctrlSpritePatterns, uint16(patternTableBytes), 0) + uint16(tile)*bytesPerTile
}
