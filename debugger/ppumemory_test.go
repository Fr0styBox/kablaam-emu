package debugger_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// The palettes the views are drawn in: a backdrop, then three colours for
// each palette that can't be mistaken for another's. Entry 4 is background
// palette 1's colour 0, which the PPU never draws, so it holds a colour that
// a view must not show.
var testPalette = [32]byte{
	0x0F, 0x01, 0x02, 0x03, // background 0: the backdrop, then three blues
	0x30, 0x11, 0x12, 0x13, // background 1
	0x00, 0x21, 0x22, 0x23, // background 2
	0x00, 0x31, 0x32, 0x33, // background 3
	0x00, 0x14, 0x15, 0x16, // sprites 0
	0x00, 0x24, 0x25, 0x26, // sprites 1
	0x00, 0x34, 0x35, 0x36, // sprites 2
	0x00, 0x18, 0x19, 0x1A, // sprites 3
}

// rgb is colour v as the views draw it.
func rgb(v byte) color.RGBA { return palette.RGBA(uint16(v)) }

// backdrop is the colour every colour-0 pixel shows, whatever its palette.
var backdrop = rgb(testPalette[0])

// tileRow0 is a tile whose top row starts with one pixel of each colour,
// 1, 2, 3, then 0 for the rest of the tile: plane 0 holds each pixel's low
// bit and plane 1, 8 bytes on, its high bit.
var tileRow0 = [16]byte{0: 0b1010_0000, 8: 0b0110_0000}

// newViewConsole returns a Console on an NROM board with chr as its CHR-ROM,
// wired with mirroring, and testPalette in palette RAM. The views only read
// the PPU, so it is never reset; only the test that checks them against the
// Core runs it.
func newViewConsole(chr []byte, mirroring cartridge.Mirroring) *nes.Console {
	var c nes.Console
	c.Connect(cartridge.NewNROM(make([]byte, 0x4000), chr, mirroring))
	c.PPU.Palette = testPalette
	return &c
}

// chrWith returns 8 KiB of CHR with tile in pattern table table (0 at
// $0000, 1 at $1000) as tile number n.
func chrWith(table, n int, tile [16]byte) []byte {
	chr := make([]byte, 0x2000)
	copy(chr[table*0x1000+n*16:], tile[:])
	return chr
}

// pixel is one pixel a view must show.
type pixel struct {
	x, y int
	want color.RGBA
}

// checkPixels reports each of pixels that img doesn't show.
func checkPixels(t *testing.T, img *image.RGBA, pixels []pixel) {
	t.Helper()
	for _, px := range pixels {
		if got := img.RGBAAt(px.x, px.y); got != px.want {
			t.Errorf("pixel (%d, %d) = %v, want %v", px.x, px.y, got, px.want)
		}
	}
}

func TestDrawNametables(t *testing.T) {
	tests := []struct {
		name      string
		mirroring cartridge.Mirroring
		ctrl      byte
		chr       []byte
		// nametables is what to put in the PPU's 2 KiB of nametable RAM,
		// by index: the first 1 KiB, then the second.
		nametables map[int]byte
		pixels     []pixel
	}{
		{
			name:       "a tile's colours in background palette 0",
			chr:        chrWith(0, 1, tileRow0),
			nametables: map[int]byte{0: 1}, // tile 1 at the top-left
			pixels: []pixel{
				{0, 0, rgb(0x01)},
				{1, 0, rgb(0x02)},
				{2, 0, rgb(0x03)},
				{3, 0, backdrop},
				{0, 1, backdrop}, // the tile's second row is all colour 0
				{8, 0, backdrop}, // tile 0, the next one along, is blank
			},
		},
		{
			// An attribute byte covers 4x4 tiles, 2 bits per 2x2 quadrant:
			// top-left in bits 0-1, top-right 2-3, bottom-left 4-5 and
			// bottom-right 6-7.
			name: "the attribute byte picks each quadrant's palette",
			chr:  chrWith(0, 1, tileRow0),
			nametables: map[int]byte{
				0: 1, 2: 1, 64: 1, 66: 1, // tile 1 in each quadrant of the first cell
				0x3C0: 0b11_10_01_00,
			},
			pixels: []pixel{
				{0, 0, rgb(0x01)},
				{16, 0, rgb(0x11)},
				{0, 16, rgb(0x21)},
				{16, 16, rgb(0x31)},
				{19, 0, backdrop}, // colour 0 is the backdrop, not palette 1's entry 4
			},
		},
		{
			name:       "Ctrl bit 4 takes the tiles from $1000",
			ctrl:       0x10,
			chr:        chrWith(1, 1, tileRow0),
			nametables: map[int]byte{0: 1},
			pixels:     []pixel{{0, 0, rgb(0x01)}, {1, 0, rgb(0x02)}},
		},
		{
			// Each nametable's last tile, row 29 column 31, ends at its
			// bottom-right corner: the bottom-right of the whole view is
			// (511, 479).
			name:       "vertical mirroring: $2000 and $2800 share, $2400 and $2C00 share",
			mirroring:  cartridge.Vertical,
			chr:        chrWith(0, 1, [16]byte{7: 0x01}), // only the bottom-right pixel, colour 1
			nametables: map[int]byte{0x3BF: 1},           // the first 1 KiB's last tile
			pixels: []pixel{
				{255, 239, rgb(0x01)}, // $2000
				{511, 239, backdrop},  // $2400
				{255, 479, rgb(0x01)}, // $2800
				{511, 479, backdrop},  // $2C00
			},
		},
		{
			name:       "horizontal mirroring: $2000 and $2400 share, $2800 and $2C00 share",
			mirroring:  cartridge.Horizontal,
			chr:        chrWith(0, 1, [16]byte{7: 0x01}),
			nametables: map[int]byte{0x400 + 0x3BF: 1}, // the second 1 KiB's last tile
			pixels: []pixel{
				{255, 239, backdrop},
				{511, 239, backdrop},
				{255, 479, rgb(0x01)},
				{511, 479, rgb(0x01)},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newViewConsole(tt.chr, tt.mirroring)
			c.PPU.Ctrl = tt.ctrl
			for i, v := range tt.nametables {
				c.PPU.Nametables[i] = v
			}
			before := c.PPU
			img := image.NewRGBA(image.Rect(0, 0, debugger.NametablesWidth, debugger.NametablesHeight))

			debugger.DrawNametables(img, &c.PPU)

			checkPixels(t, img, tt.pixels)
			if c.PPU != before {
				t.Errorf("DrawNametables() changed the PPU")
			}
		})
	}
}

func TestDrawPatternTable(t *testing.T) {
	tests := []struct {
		name       string
		chr        []byte
		table, pal int
		pixels     []pixel
	}{
		{
			// The table is 16 tiles to a row, so tile 1 is the second one.
			name:  "table 0 in background palette 0",
			chr:   chrWith(0, 1, tileRow0),
			table: 0, pal: 0,
			pixels: []pixel{
				{8, 0, rgb(0x01)},
				{9, 0, rgb(0x02)},
				{10, 0, rgb(0x03)},
				{11, 0, backdrop},
				{0, 0, backdrop}, // tile 0 is blank
			},
		},
		{
			name:  "table 1 is the tiles at $1000",
			chr:   chrWith(1, 0x11, tileRow0), // the second row's second tile
			table: 1, pal: 0,
			pixels: []pixel{{8, 8, rgb(0x01)}, {9, 8, rgb(0x02)}},
		},
		{
			name:  "table 1 ignores the tiles at $0000",
			chr:   chrWith(0, 1, tileRow0),
			table: 1, pal: 0,
			pixels: []pixel{{8, 0, backdrop}},
		},
		{
			name:  "a background palette",
			chr:   chrWith(0, 1, tileRow0),
			table: 0, pal: 3,
			pixels: []pixel{{8, 0, rgb(0x31)}, {9, 0, rgb(0x32)}, {10, 0, rgb(0x33)}},
		},
		{
			// Palettes 4-7 are the sprite palettes, $3F10-$3F1F. Their
			// colour 0 shows the backdrop, as the background's does.
			name:  "a sprite palette",
			chr:   chrWith(0, 1, tileRow0),
			table: 0, pal: 5,
			pixels: []pixel{{8, 0, rgb(0x24)}, {9, 0, rgb(0x25)}, {10, 0, rgb(0x26)}, {11, 0, backdrop}},
		},
		{
			name:  "the last tile is at the bottom-right",
			chr:   chrWith(1, 0xFF, [16]byte{7: 0x01, 15: 0x01}), // only the bottom-right pixel, colour 3
			table: 1, pal: 0,
			pixels: []pixel{{127, 127, rgb(0x03)}, {126, 127, backdrop}, {127, 126, backdrop}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newViewConsole(tt.chr, cartridge.Horizontal)
			before := c.PPU
			img := image.NewRGBA(image.Rect(0, 0, debugger.PatternTableSize, debugger.PatternTableSize))

			debugger.DrawPatternTable(img, &c.PPU, tt.table, tt.pal)

			checkPixels(t, img, tt.pixels)
			if c.PPU != before {
				t.Errorf("DrawPatternTable() changed the PPU")
			}
		})
	}
}

func TestScrollWindow(t *testing.T) {
	tests := []struct {
		name  string
		t     uint16 // T: yyy NN YYYYY XXXXX, fine Y, nametable, coarse Y, coarse X
		fineX byte
		want  image.Rectangle
	}{
		{"no scroll", 0x0000, 0, image.Rect(0, 0, 256, 240)},
		{"coarse X and fine X", 5, 3, image.Rect(43, 0, 43+256, 240)},
		{"coarse Y and fine Y", 0x5000 | 2<<5, 0, image.Rect(0, 21, 256, 21+240)},
		{"nametable 1 is to the right", 0x0400, 0, image.Rect(256, 0, 512, 240)},
		{"nametable 2 is below", 0x0800, 0, image.Rect(0, 240, 256, 480)},
		{
			// Past the view's right and bottom edges, the window wraps round
			// to its left and top: the outline is drawn there too.
			name:  "nametable 3, scrolled, runs past both edges",
			t:     0x1C00 | 1<<5 | 1,
			fineX: 7,
			want:  image.Rect(256+15, 240+9, 512+15, 480+9),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newViewConsole(nil, cartridge.Horizontal)
			c.PPU.T, c.PPU.X = tt.t, tt.fineX
			c.PPU.V = 0x2C00 // V is where the PPU is now, not the scroll

			if got := debugger.ScrollWindow(&c.PPU); got != tt.want {
				t.Errorf("ScrollWindow() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWraps(t *testing.T) {
	// The copies sit one view, 512x480, to the left, above, and both.
	tests := []struct {
		name   string
		window image.Rectangle
		want   [4]image.Rectangle
	}{
		{
			name:   "inside the view: the copies all lie outside it",
			window: image.Rect(0, 0, 256, 240),
			want: [4]image.Rectangle{
				image.Rect(0, 0, 256, 240),
				image.Rect(-512, 0, -256, 240),
				image.Rect(0, -480, 256, -240),
				image.Rect(-512, -480, -256, -240),
			},
		},
		{
			name:   "past both edges: each copy brings a corner in",
			window: image.Rect(271, 249, 527, 489),
			want: [4]image.Rectangle{
				image.Rect(271, 249, 527, 489),
				image.Rect(-241, 249, 15, 489), // its left edge is off the view, its right edge at 15
				image.Rect(271, -231, 527, 9),  // its bottom edge at 9
				image.Rect(-241, -231, 15, 9),  // the top-left corner
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := debugger.Wraps(tt.window); got != tt.want {
				t.Errorf("Wraps(%v) = %v, want %v", tt.window, got, tt.want)
			}
		})
	}
}
