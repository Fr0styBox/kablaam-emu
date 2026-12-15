package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes"
)

// tileEdgesRow is a test row checking the tile grid's edges on one Scanline.
type tileEdgesRow struct {
	name     string
	scanline int
	want     debugger.TileEdges
}

// checkTileEdges runs each row as a subtest against g.
func checkTileEdges(t *testing.T, g *debugger.TileGrid, rows []tileEdgesRow) {
	t.Helper()
	for _, tt := range rows {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.Edges(tt.scanline); got != tt.want {
				t.Errorf("Edges(%d) = %+v, want %+v", tt.scanline, got, tt.want)
			}
		})
	}
}

func TestTileEdgesBeforeAnyScanlineIsDrawn(t *testing.T) {
	// With no Scanline reported yet, the grid is the screen's own: lines
	// after every 8th Dot across, and under every 8th Scanline.
	var r debugger.RunControl
	checkTileEdges(t, r.TileGrid(), []tileEdgesRow{
		{"the first Scanline is inside a tile", 0, debugger.TileEdges{FineX: 0, LastRow: false}},
		{"the 8th Scanline is a last row", 7, debugger.TileEdges{FineX: 0, LastRow: true}},
		{"the 9th Scanline starts the next row of tiles", 8, debugger.TileEdges{FineX: 0, LastRow: false}},
		{"the picture's last Scanline is a last row", 239, debugger.TileEdges{FineX: 0, LastRow: true}},
	})
}

func TestTileEdgesFollowTheScroll(t *testing.T) {
	// Scrolled 3 Dots right and 5 down: Scanline 0 shows its tiles' row 5,
	// so their last row, row 7, is on Scanline 2, then every 8th after.
	c := newConsole(t, nil)
	scrollTo(c, 3, 5)
	var r debugger.RunControl
	r.RunFrame(c) // Frame 0 is drawn as power-on left it
	r.RunFrame(c) // Frame 1 is drawn scrolled; Frame 2's Scanline 0 too

	checkTileEdges(t, r.TileGrid(), []tileEdgesRow{
		{"the first Scanline shows row 5", 0, debugger.TileEdges{FineX: 3, LastRow: false}},
		{"row 7 is on Scanline 2", 2, debugger.TileEdges{FineX: 3, LastRow: true}},
		{"the screen's own last row isn't the tiles'", 7, debugger.TileEdges{FineX: 3, LastRow: false}},
		{"8 Scanlines on is a last row again", 10, debugger.TileEdges{FineX: 3, LastRow: true}},
		{"the picture's last Scanline", 239, debugger.TileEdges{FineX: 3, LastRow: false}},
	})
}

func TestTileEdgesSplitScreen(t *testing.T) {
	// A game that changes the scroll mid-Frame, as Super Mario Bros. does
	// under its status bar, gets each part's own grid. The beam stops on
	// Scanline 200: below it the picture, and the grid, are last Frame's.
	c := newConsole(t, nil)
	scrollTo(c, 3, 5)
	var r debugger.RunControl
	r.RunFrame(c)
	r.RunFrame(c) // a few Dots into Frame 2, drawn scrolled
	for c.PPU.Scanline < 100 {
		r.StepScanline(c)
	}
	c.PPU.X = 6 // Scanline 100 is drawn already; 101 on take the new scroll
	for c.PPU.Scanline < 200 {
		r.StepScanline(c)
	}

	tests := []struct {
		name     string
		scanline int
		want     byte // FineX
	}{
		{"the last Scanline before the change", 100, 3},
		{"the first Scanline after it", 101, 6},
		{"the beam's own Scanline, drawn as its Dot 0 ran", 200, 6},
		{"last Frame's, below the beam", 201, 3},
		{"last Frame's last Scanline", 239, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.TileGrid().Edges(tt.scanline).FineX; got != tt.want {
				t.Errorf("Edges(%d).FineX = %d, want %d", tt.scanline, got, tt.want)
			}
		})
	}
}

func TestTileEdgesWithTheBackgroundOff(t *testing.T) {
	// With the background off the picture is the backdrop, and V stands
	// still if sprites are off too: there are no tiles to mark, so the grid
	// is the screen's own, whatever scroll V was left holding.
	c := newConsole(t, nil)
	c.PPU.V = 0x7000 // fine Y 7, which would make every Scanline a last row
	c.PPU.X = 3
	var r debugger.RunControl
	r.RunFrame(c)
	r.RunFrame(c)

	checkTileEdges(t, r.TileGrid(), []tileEdgesRow{
		{"the first Scanline is inside a tile", 0, debugger.TileEdges{FineX: 0, LastRow: false}},
		{"the 8th Scanline is a last row", 7, debugger.TileEdges{FineX: 0, LastRow: true}},
	})
}

// scrollTo scrolls c's background fineX Dots right and fineY down, as two
// $2005 writes would, and turns the background on so the PPU renders and
// copies the scroll into V. The fine X takes effect at once; the fine Y
// waits for the pre-render Scanline.
func scrollTo(c *nes.Console, fineX, fineY byte) {
	const (
		backgroundOn = 0x0A // background on, left column shown
		tFineYShift  = 12   // T keeps its fine Y in bits 12-14
	)
	c.PPU.X = fineX
	c.PPU.T = uint16(fineY) << tFineYShift
	c.PPU.Mask = backgroundOn
}

func TestTileEdgeMask(t *testing.T) {
	// The shader reads the mask a Dot to a pixel: red on a tile's last
	// column, green on its last row.
	c := newConsole(t, nil)
	scrollTo(c, 3, 5)
	var r debugger.RunControl
	unscrolled := debugger.TileEdgeMask(&r)
	r.RunFrame(c)
	r.RunFrame(c)
	scrolled := debugger.TileEdgeMask(&r)

	tests := []struct {
		name             string
		mask             []byte
		x, y             int
		wantCol, wantRow bool
	}{
		{"unscrolled, inside a tile", unscrolled, 0, 0, false, false},
		{"unscrolled, last column", unscrolled, 7, 0, true, false},
		{"unscrolled, last row", unscrolled, 0, 7, false, true},
		{"unscrolled, the corner", unscrolled, 15, 15, true, true},
		{"unscrolled, the screen's last Dot", unscrolled, 255, 239, true, true},
		{"scrolled, inside a tile", scrolled, 7, 7, false, false},
		{"scrolled, last column", scrolled, 4, 0, true, false},
		{"scrolled, last row", scrolled, 0, 2, false, true},
		{"scrolled, the corner", scrolled, 12, 10, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := 4 * (tt.y*palette.Width + tt.x) // RGBA
			col, row := tt.mask[i] != 0, tt.mask[i+1] != 0
			if col != tt.wantCol || row != tt.wantRow {
				t.Errorf("Dot (%d, %d) column, row = %t, %t, want %t, %t", tt.x, tt.y, col, row, tt.wantCol, tt.wantRow)
			}
		})
	}
}
