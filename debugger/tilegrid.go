package debugger

import "github.com/seanscott00/kablaam-emu/internal/palette"

// TileEdges is where the tile grid's lines fall on one visible Scanline:
// on the background's real tile edges, which move with the scroll the
// Scanline was drawn with (docs/design/ui.md, section 6; ADR 0009).
type TileEdges struct {
	// FineX is how many Dots of the first tile are scrolled off the
	// screen's left edge, 0-7. A tile's last column is at every Dot x with
	// (x+FineX)%8 == 7.
	FineX byte
	// LastRow reports whether the Scanline is its tiles' last row, so the
	// grid's line runs along it.
	LastRow bool
}

// TileEdges returns where the tile grid's lines fall on scanline, one of
// the 240 the picture shows. A Scanline the PPU hasn't reported drawing
// falls back to the screen's own grid.
//
// Only V's fine Y and the fine X move the lines. V's coarse X and coarse Y
// pick which tile is drawn, so they move the picture by whole tiles, and
// the grid not at all.
func (r *RunControl) TileEdges(scanline int) TileEdges {
	s := r.scroll[scanline]
	if !s.drawn {
		return TileEdges{LastRow: scanline%tileSize == tileSize-1}
	}
	return TileEdges{FineX: s.x, LastRow: s.v&vFineY == vFineY}
}

// vFineY is where V keeps its fine Y, the row within the tile: bits 12-14.
// All three set is row 7, the tile's last.
const vFineY = 0x7000

// drawnScroll is the scroll one visible Scanline was drawn with, as the PPU
// observer reported it. The zero drawnScroll is a Scanline not reported.
type drawnScroll struct {
	drawn bool
	v     uint16
	x     byte
}

// scrollRecord is the scroll each visible Scanline was last drawn with. A
// Scanline's entry is replaced as the PPU draws it again, so the record
// matches the picture: this Frame's Scanlines above the beam, and last
// Frame's below it.
type scrollRecord [palette.Height]drawnScroll

// tileEdgeMaskBytes is the size of the tile grid's edge mask: RGBA, a Dot
// to a pixel.
const tileEdgeMaskBytes = 4 * palette.Width * palette.Height

// fillTileEdgeMask fills pix, tileEdgeMaskBytes long, with the edge mask
// the grid overlay's shader reads: a Dot to a pixel, with red set on a
// tile's last column and green on its last row, as r's TileEdges place them.
// Blue is clear and alpha set, which the shader doesn't read.
func fillTileEdgeMask(pix []byte, r *RunControl) {
	for y := range palette.Height {
		edges := r.TileEdges(y)
		var row byte
		if edges.LastRow {
			row = 0xFF
		}
		for x := range palette.Width {
			var column byte
			if (x+int(edges.FineX))%tileSize == tileSize-1 {
				column = 0xFF
			}
			i := 4 * (y*palette.Width + x)
			pix[i], pix[i+1], pix[i+2], pix[i+3] = column, row, 0, 0xFF
		}
	}
}
