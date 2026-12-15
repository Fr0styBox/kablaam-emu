package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
)

func TestTileEdgesBeforeAnyScanlineIsDrawn(t *testing.T) {
	// With no Scanline reported yet, the grid is the screen's own: lines
	// after every 8th Dot across, and under every 8th Scanline.
	var r debugger.RunControl
	tests := []struct {
		scanline int
		want     debugger.TileEdges
	}{
		{0, debugger.TileEdges{FineX: 0, LastRow: false}},
		{7, debugger.TileEdges{FineX: 0, LastRow: true}},
		{8, debugger.TileEdges{FineX: 0, LastRow: false}},
		{239, debugger.TileEdges{FineX: 0, LastRow: true}},
	}
	for _, tt := range tests {
		if got := r.TileEdges(tt.scanline); got != tt.want {
			t.Errorf("TileEdges(%d) = %+v, want %+v", tt.scanline, got, tt.want)
		}
	}
}

func TestTileEdgesFollowTheScroll(t *testing.T) {
	// Scrolled 3 Dots right and 5 down: Scanline 0 shows its tiles' row 5,
	// so their last row, row 7, is on Scanline 2, then every 8th after.
	c := newConsole(t, nil)
	scrollTo(c, 3, 5)
	var r debugger.RunControl
	r.RunFrame(c) // Frame 0 is drawn as power-on left it
	r.RunFrame(c) // Frame 1 is drawn scrolled; Frame 2's Scanline 0 too

	tests := []struct {
		scanline int
		want     debugger.TileEdges
	}{
		{0, debugger.TileEdges{FineX: 3, LastRow: false}},
		{2, debugger.TileEdges{FineX: 3, LastRow: true}},
		{7, debugger.TileEdges{FineX: 3, LastRow: false}},
		{10, debugger.TileEdges{FineX: 3, LastRow: true}},
		{239, debugger.TileEdges{FineX: 3, LastRow: false}},
	}
	for _, tt := range tests {
		if got := r.TileEdges(tt.scanline); got != tt.want {
			t.Errorf("TileEdges(%d) = %+v, want %+v", tt.scanline, got, tt.want)
		}
	}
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
		scanline int
		want     byte // FineX
	}{
		{100, 3},
		{101, 6},
		{200, 6}, // the beam's own Scanline, drawn as its Dot 0 ran
		{201, 3}, // last Frame's
		{239, 3},
	}
	for _, tt := range tests {
		if got := r.TileEdges(tt.scanline).FineX; got != tt.want {
			t.Errorf("TileEdges(%d).FineX = %d, want %d", tt.scanline, got, tt.want)
		}
	}
}

// scrollTo scrolls c's background fineX Dots right and fineY down, as two
// $2005 writes would, and turns the background on so the PPU renders and
// copies the scroll into V. The fine X takes effect at once; the fine Y
// waits for the pre-render Scanline.
func scrollTo(c *nes.Console, fineX, fineY byte) {
	const backgroundOn = 0x0A // background on, left column shown
	c.PPU.X = fineX
	c.PPU.T = uint16(fineY) << 12 // T's fine Y is bits 12-14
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
		i := 4 * (tt.y*256 + tt.x) // RGBA, 256 Dots to a row
		col, row := tt.mask[i] != 0, tt.mask[i+1] != 0
		if col != tt.wantCol || row != tt.wantRow {
			t.Errorf("%s: Dot (%d, %d) column, row = %t, %t, want %t, %t", tt.name, tt.x, tt.y, col, row, tt.wantCol, tt.wantRow)
		}
	}
}
