package debugger

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/palette"
)

// Grid is which grid the overlay draws over the picture, in the Debugger
// view only (docs/design/ui.md, 4.8, Picture caption). The zero Grid is
// off.
type Grid uint8

const (
	GridOff            Grid = iota
	GridTiles               // a line every 8th Dot, along the screen's tile edges
	GridPixels              // a line between every two Dots
	GridTilesAndPixels      // both
	gridModes               // how many there are
)

// tiles reports whether g draws the tile grid.
func (g Grid) tiles() bool { return g == GridTiles || g == GridTilesAndPixels }

// pixels reports whether g draws the pixel grid.
func (g Grid) pixels() bool { return g == GridPixels || g == GridTilesAndPixels }

// Next is the grid that [#] switches to from g: off, tiles, pixels, tiles
// and pixels, then off again.
func (g Grid) Next() Grid { return (g + 1) % gridModes }

// String names g as the picture caption does.
func (g Grid) String() string {
	switch g {
	case GridOff:
		return "off"
	case GridTiles:
		return "tiles"
	case GridPixels:
		return "pixels"
	case GridTilesAndPixels:
		return "tiles and pixels"
	}
	return fmt.Sprintf("Grid(%d)", uint8(g))
}

// PictureCaption is the picture caption's text: the picture's size and the
// scale it is drawn at, then the grid that is on.
func PictureCaption(scale int, grid Grid) []string {
	size := fmt.Sprintf("%d x %d at %dx", palette.Width, palette.Height, scale)
	if grid == GridOff {
		return []string{size, "Grid off"}
	}
	return []string{size, "Grid: " + grid.String()}
}

// gridShaderSource is the grid overlay, a Kage shader run over the picture
// at scale. It draws only the grid's lines and leaves the rest transparent,
// so it goes over the picture already drawn, and the ColorScale it is drawn
// with, which reaches it as color, fades it.
//
// The pixel grid darkens the last screen pixel of each Dot, across and
// down. The tile grid takes the last screen pixel of every 8th Dot instead,
// and pushes it away from its own brightness, darker if it is light and
// lighter if it is dark, so it shows on any game colour. Where the two
// cross, the tile grid wins.
const gridShaderSource = `//kage:unit pixels
package main

var Scale float  // screen pixels per Dot
var Tiles float  // 1 draws the tile grid
var Pixels float // 1 draws the pixel grid

const tileDots = 8        // a tile is 8 Dots wide and 8 high
const lightLuma = 0.5     // above it a colour counts as light
const tileShift = 0.45    // how far a tile line moves its colour toward black or white
const pixelShade = 0.8    // what a pixel line keeps of its colour

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	c := imageSrc0At(src)
	p := floor(src - imageSrc0Origin())
	if Tiles > 0 {
		tile := Scale * tileDots
		t := mod(p, tile)
		if t.x == tile-1 || t.y == tile-1 {
			// Rec. 601 luma: how bright the colour looks.
			if dot(c.rgb, vec3(0.299, 0.587, 0.114)) > lightLuma {
				return vec4(c.rgb*(1-tileShift), 1) * color
			}
			return vec4(c.rgb+(1-c.rgb)*tileShift, 1) * color
		}
	}
	// At 1x every screen pixel is a Dot's last, so there is no grid to draw.
	if Pixels > 0 && Scale > 1 {
		d := mod(p, Scale)
		if d.x == Scale-1 || d.y == Scale-1 {
			return vec4(c.rgb*pixelShade, 1) * color
		}
	}
	return vec4(0)
}
`

// gridView draws the grid overlay. The shader is compiled on the first draw
// with a grid on, and scaled, the picture at scale that the shader reads, is
// made then too; both are kept from tick to tick.
type gridView struct {
	shader *ebiten.Shader
	scaled *ebiten.Image
}

// draw draws grid over picture, which is already on screen at scale with its
// top-left corner at at, faded by alpha, from 0 (unseen) to 1.
func (v *gridView) draw(screen, picture *ebiten.Image, grid Grid, at image.Point, scale int, alpha float32) {
	if grid == GridOff || alpha <= 0 {
		return
	}
	if v.shader == nil {
		s, err := newGridShader()
		if err != nil {
			// The source is a constant, which TestGridShaderCompiles
			// compiles, so this is a bug, not a state the user can reach.
			panic(fmt.Sprintf("grid shader: %v", err))
		}
		v.shader = s
	}
	size := picture.Bounds().Size().Mul(scale)
	if v.scaled == nil || v.scaled.Bounds().Size() != size {
		v.scaled = ebiten.NewImage(size.X, size.Y)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(scale), float64(scale)) // nearest, as the Frontend draws it
	v.scaled.Clear()
	v.scaled.DrawImage(picture, &op)

	var sop ebiten.DrawRectShaderOptions
	sop.Images[0] = v.scaled
	sop.Uniforms = map[string]any{
		"Scale":  float32(scale),
		"Tiles":  uniformBool(grid.tiles()),
		"Pixels": uniformBool(grid.pixels()),
	}
	sop.GeoM.Translate(float64(at.X), float64(at.Y))
	sop.ColorScale.ScaleAlpha(alpha)
	screen.DrawRectShader(size.X, size.Y, v.shader, &sop)
}

// newGridShader compiles gridShaderSource.
func newGridShader() (*ebiten.Shader, error) {
	return ebiten.NewShader([]byte(gridShaderSource))
}

// uniformBool returns on as a shader uniform: 1 for true, 0 for false,
// since Kage has no bool uniforms.
func uniformBool(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
