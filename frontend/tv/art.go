package tv

import (
	"bytes"
	_ "embed" // for the art
	"image"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

// artPNG is the TV, front on, with a transparent background and a transparent
// opening where its screen is. model/README.md says how it was made.
//
//go:embed model/tv-frame.png
var artPNG []byte

// The art's size and the bounds of its opening, in its own pixels. They are
// written here rather than found in the PNG each time the window opens; a test
// checks them against it.
var (
	artSize = image.Pt(2560, 1720)
	opening = image.Rect(473, 200, 1874, 1257)
)

// loadArt decodes the art for the GPU.
func loadArt() (*ebiten.Image, error) {
	img, err := png.Decode(bytes.NewReader(artPNG))
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}
