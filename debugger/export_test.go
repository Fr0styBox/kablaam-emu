package debugger

import "github.com/hajimehoshi/ebiten/v2"

// CompileGridShader compiles the grid overlay's Kage shader, so the external
// tests can check it compiles without a window to draw it in.
func CompileGridShader() (*ebiten.Shader, error) { return newGridShader() }

// TileEdgeMask returns the tile grid's edge mask for r's record, as the
// grid overlay's shader reads it: RGBA, a Dot to a pixel.
func TileEdgeMask(r *RunControl) []byte {
	pix := make([]byte, tileEdgeMaskBytes)
	fillTileEdgeMask(pix, r.TileGrid())
	return pix
}
