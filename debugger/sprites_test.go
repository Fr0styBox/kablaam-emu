package debugger_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// transparent is what a sprite's colour 0 pixels hold: nothing, so whatever
// the preview is drawn over shows through.
var transparent = color.RGBA{}

// spriteAt is where TestDrawSprite draws its sprite in the image, so a
// sprite drawn at (0, 0) by mistake doesn't pass.
var spriteAt = image.Pt(3, 5)

// topLeft is a tile whose only pixel is its top-left one, in colour 1, so
// a flip moves it to another corner.
var topLeft = [16]byte{0: 0x80}

// tallTiles returns 8 KiB of CHR holding an 8x16 sprite's two tiles, 2
// and 3, in pattern table table: tile 2 is topLeft, and tile 3 has only
// its top-left pixel too, in colour 2.
func tallTiles(table int) []byte {
	chr := chrWith(table, 2, topLeft)
	copy(chr[table*0x1000+3*16:], []byte{8: 0x80})
	return chr
}

func TestSpriteLines(t *testing.T) {
	tests := []struct {
		name   string
		ctrl   byte
		oam    map[int]byte
		sprite int
		want   []string
	}{
		{
			name:   "an 8x8 sprite, unflipped, in front",
			oam:    map[int]byte{48: 120, 49: 0x3A, 50: 0x01, 51: 88},
			sprite: 12,
			want: []string{
				"64 sprites at 2x, 8x8",
				"#12  Y 120  X 88",
				"tile $3A  palette SPR 1",
				"flip H off  V off  behind BG off",
			},
		},
		{
			// Attribute bits 2-4 are unused, so they change nothing shown.
			name:   "flipped both ways, behind the background",
			oam:    map[int]byte{0: 0xEF, 1: 0xFF, 2: 0xFF, 3: 0xF8},
			sprite: 0,
			want: []string{
				"64 sprites at 2x, 8x8",
				"#0  Y 239  X 248",
				"tile $FF  palette SPR 3",
				"flip H on  V on  behind BG on",
			},
		},
		{
			name:   "8x16 sprites",
			ctrl:   0x20,
			sprite: 63,
			want: []string{
				"64 sprites at 2x, 8x16",
				"#63  Y 0  X 0",
				"tile $00  palette SPR 0",
				"flip H off  V off  behind BG off",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newViewConsole(nil, cartridge.Horizontal)
			c.PPU.Ctrl = tt.ctrl
			for i, v := range tt.oam {
				c.PPU.OAM[i] = v
			}

			got := debugger.SpriteLines(&c.PPU, tt.sprite)

			if !slices.Equal(got, tt.want) {
				t.Errorf("SpriteLines() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSpriteHeight(t *testing.T) {
	tests := []struct {
		ctrl byte
		want int
	}{
		{0x00, 8},
		{0x08, 8},  // bit 3 picks 8x8 sprites' table, not their size
		{0x20, 16}, // bit 5: 8x16 sprites
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("Ctrl $%02X", tt.ctrl), func(t *testing.T) {
			c := newViewConsole(nil, cartridge.Horizontal)
			c.PPU.Ctrl = tt.ctrl
			if got := debugger.SpriteHeight(&c.PPU); got != tt.want {
				t.Errorf("SpriteHeight() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDrawSprite(t *testing.T) {
	tests := []struct {
		name   string
		ctrl   byte
		chr    []byte
		oam    map[int]byte // OAM bytes by index: sprite n's Y, tile, attributes and X are 4n to 4n+3
		sprite int
		pixels []pixel // relative to the sprite's top-left corner
	}{
		{
			name:   "a tile in sprite palette 0, colour 0 transparent",
			chr:    chrWith(0, 1, tileRow0),
			oam:    map[int]byte{1: 1}, // sprite 0's tile is 1
			sprite: 0,
			pixels: []pixel{
				{0, 0, rgb(0x14)},
				{1, 0, rgb(0x15)},
				{2, 0, rgb(0x16)},
				{3, 0, transparent},
				{0, 1, transparent},
			},
		},
		{
			name:   "attribute bits 0-1 pick the sprite palette",
			chr:    chrWith(0, 1, tileRow0),
			oam:    map[int]byte{1: 1, 2: 0x02}, // sprite palette 2, palette 6
			sprite: 0,
			pixels: []pixel{{0, 0, rgb(0x34)}, {1, 0, rgb(0x35)}, {2, 0, rgb(0x36)}, {3, 0, transparent}},
		},
		{
			// Sprite 9's bytes start at 4*9 = 36: Y, then the tile at 37.
			name:   "a later sprite reads its own bytes",
			chr:    chrWith(0, 1, tileRow0),
			oam:    map[int]byte{37: 1, 38: 0x03, 1: 0xFF},
			sprite: 9,
			pixels: []pixel{{0, 0, rgb(0x18)}, {1, 0, rgb(0x19)}},
		},
		{
			name:   "Ctrl bit 3 takes 8x8 sprites' tiles from $1000",
			ctrl:   0x08,
			chr:    chrWith(1, 1, tileRow0),
			oam:    map[int]byte{1: 1},
			pixels: []pixel{{0, 0, rgb(0x14)}, {1, 0, rgb(0x15)}},
		},
		{
			name:   "with Ctrl bit 3 clear, the tiles at $1000 aren't used",
			chr:    chrWith(1, 1, tileRow0),
			oam:    map[int]byte{1: 1},
			pixels: []pixel{{0, 0, transparent}, {1, 0, transparent}},
		},
		{
			name:   "attribute bit 6 flips the sprite left to right",
			chr:    chrWith(0, 1, topLeft),
			oam:    map[int]byte{1: 1, 2: 0x40},
			pixels: []pixel{{7, 0, rgb(0x14)}, {0, 0, transparent}},
		},
		{
			name:   "attribute bit 7 flips the sprite top to bottom",
			chr:    chrWith(0, 1, topLeft),
			oam:    map[int]byte{1: 1, 2: 0x80},
			pixels: []pixel{{0, 7, rgb(0x14)}, {0, 0, transparent}},
		},
		{
			name:   "both flips",
			chr:    chrWith(0, 1, topLeft),
			oam:    map[int]byte{1: 1, 2: 0xC0},
			pixels: []pixel{{7, 7, rgb(0x14)}, {0, 0, transparent}},
		},
		{
			// An 8x16 sprite is two tiles, the even one on top: tile $02
			// is tiles 2 and 3.
			name:   "8x16: the even tile on top, the next below",
			ctrl:   0x20,
			chr:    tallTiles(0),
			oam:    map[int]byte{1: 0x02},
			pixels: []pixel{{0, 0, rgb(0x14)}, {0, 8, rgb(0x15)}, {0, 15, transparent}},
		},
		{
			name:   "8x16: tile bit 0 takes the tiles from $1000",
			ctrl:   0x20,
			chr:    tallTiles(1),
			oam:    map[int]byte{1: 0x03}, // tiles 2 and 3 at $1000
			pixels: []pixel{{0, 0, rgb(0x14)}, {0, 8, rgb(0x15)}},
		},
		{
			name:   "8x16 sprites ignore Ctrl bit 3",
			ctrl:   0x28,
			chr:    tallTiles(0),
			oam:    map[int]byte{1: 0x02},
			pixels: []pixel{{0, 0, rgb(0x14)}, {0, 8, rgb(0x15)}},
		},
		{
			// Flipping top to bottom flips the whole sprite, so the bottom
			// tile's rows come first.
			name:   "8x16: attribute bit 7 flips both tiles as one",
			ctrl:   0x20,
			chr:    tallTiles(0),
			oam:    map[int]byte{1: 0x02, 2: 0x80},
			pixels: []pixel{{0, 15, rgb(0x14)}, {0, 7, rgb(0x15)}, {0, 0, transparent}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newViewConsole(tt.chr, cartridge.Horizontal)
			c.PPU.Ctrl = tt.ctrl
			for i, v := range tt.oam {
				c.PPU.OAM[i] = v
			}
			before := c.PPU
			img := image.NewRGBA(image.Rect(0, 0, 32, 32))
			// Fill the image, so a pixel the sprite leaves alone can't pass
			// for a transparent one.
			for i := range img.Pix {
				img.Pix[i] = 0xAA
			}

			debugger.DrawSprite(img, &c.PPU, tt.sprite, spriteAt)

			shifted := make([]pixel, len(tt.pixels))
			for i, px := range tt.pixels {
				shifted[i] = pixel{px.x + spriteAt.X, px.y + spriteAt.Y, px.want}
			}
			checkPixels(t, img, shifted)
			if c.PPU != before {
				t.Errorf("DrawSprite() changed the PPU")
			}
		})
	}
}
