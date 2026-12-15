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

// TileGrid is the tile grid's record of the scroll each visible Scanline
// was last drawn with, as the PPU observer reported it during run control's
// Steps (ADR 0009). A Scanline's entry is replaced as the PPU draws it
// again, so the record matches the picture: this Frame's Scanlines above
// the beam, and last Frame's below it. The zero TileGrid has no Scanline
// reported.
type TileGrid struct {
	scanlines [palette.Height]drawnScroll
}

// drawnScroll is the scroll one visible Scanline's background was drawn
// with. The zero drawnScroll is a Scanline with no background tiles drawn,
// or none reported.
type drawnScroll struct {
	tiles bool // the background was drawn, so v and x place its tiles
	v     uint16
	x     byte
}

// drawn records that scanline was drawn with v and fine X x, and whether
// its background was drawn. With the background off the Scanline shows the
// backdrop, with no tiles to follow, and V stands still if sprites are off
// too, so the scroll it holds means nothing.
func (g *TileGrid) drawn(scanline int, v uint16, x byte, background bool) {
	if !background {
		g.scanlines[scanline] = drawnScroll{}
		return
	}
	g.scanlines[scanline] = drawnScroll{tiles: true, v: v, x: x}
}

// Edges returns where the tile grid's lines fall on scanline, one of the
// 240 the picture shows. A Scanline drawn with no background, or not yet
// reported, falls back to the screen's own grid.
//
// Only V's fine Y and the fine X move the lines. V's coarse X and coarse Y
// pick which tile is drawn, so they move the picture by whole tiles, and
// the grid not at all.
func (g *TileGrid) Edges(scanline int) TileEdges {
	s := g.scanlines[scanline]
	if !s.tiles {
		return TileEdges{LastRow: scanline%tileSize == tileSize-1}
	}
	return TileEdges{FineX: s.x, LastRow: s.v&vFineY == vFineY}
}

// vFineY is where V keeps its fine Y, the row within the tile: bits 12-14.
// All three set is row 7, the tile's last. It mirrors the PPU's own
// constant, which the PPU doesn't export.
const vFineY = 0x7000

// tileEdgeMaskBytes is the size of the tile grid's edge mask: RGBA, a Dot
// to a pixel.
const tileEdgeMaskBytes = 4 * palette.Width * palette.Height

// fillTileEdgeMask fills pix, tileEdgeMaskBytes long, with the edge mask
// the grid overlay's shader reads: a Dot to a pixel, with red set on a
// tile's last column and green on its last row, as g's Edges place them.
// Blue is clear and alpha set, which the shader doesn't read.
func fillTileEdgeMask(pix []byte, g *TileGrid) {
	for y := range palette.Height {
		edges := g.Edges(y)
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
