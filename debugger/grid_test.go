package debugger_test

import (
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
)

func TestGridCyclesThroughItsModes(t *testing.T) {
	// [#] steps off, tiles, pixels, tiles and pixels, then back to off.
	want := []debugger.Grid{
		debugger.GridTiles,
		debugger.GridPixels,
		debugger.GridTilesAndPixels,
		debugger.GridOff,
	}
	var g debugger.Grid // the zero Grid is off
	for i, w := range want {
		g = g.Next()
		if g != w {
			t.Fatalf("after %d presses Grid = %v, want %v", i+1, g, w)
		}
	}
}

func TestGridString(t *testing.T) {
	tests := []struct {
		g    debugger.Grid
		want string
	}{
		{debugger.GridOff, "off"},
		{debugger.GridTiles, "tiles"},
		{debugger.GridPixels, "pixels"},
		{debugger.GridTilesAndPixels, "tiles and pixels"},
		{debugger.Grid(9), "Grid(9)"},
	}
	for _, tt := range tests {
		if got := tt.g.String(); got != tt.want {
			t.Errorf("Grid(%d).String() = %q, want %q", uint8(tt.g), got, tt.want)
		}
	}
}

func TestPictureCaption(t *testing.T) {
	// The picture's size and scale, then the grid that is on.
	tests := []struct {
		scale int
		grid  debugger.Grid
		want  []string
	}{
		{3, debugger.GridOff, []string{"256 x 240 at 3x", "Grid off"}},
		{3, debugger.GridTiles, []string{"256 x 240 at 3x", "Grid: tiles"}},
		{2, debugger.GridTilesAndPixels, []string{"256 x 240 at 2x", "Grid: tiles and pixels"}},
	}
	for _, tt := range tests {
		if got := debugger.PictureCaption(tt.scale, tt.grid); !slices.Equal(got, tt.want) {
			t.Errorf("PictureCaption(%d, %v) = %q, want %q", tt.scale, tt.grid, got, tt.want)
		}
	}
}

func TestGridShaderCompiles(t *testing.T) {
	// Kage compiles when the shader is made, before anything is drawn, so
	// a mistake in it shows here rather than as a panic in the window.
	if _, err := debugger.CompileGridShader(); err != nil {
		t.Fatalf("CompileGridShader() = %v, want nil", err)
	}
}
