package tv_test

import (
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// TestArtsOpeningIsWhereTheCodeSays flood-fills the transparent pixels out
// from the middle of the art, so a new render with other proportions fails here
// rather than showing a gap round the picture.
func TestArtsOpeningIsWhereTheCodeSays(t *testing.T) {
	f, err := os.Open("model/tv-frame.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got != tv.ArtSize {
		t.Errorf("the art is %v, but artSize is %v", got, tv.ArtSize)
	}

	got := transparentAround(img, img.Bounds().Size().Div(2))
	if got != tv.Opening {
		t.Errorf("the art's opening is %v, but opening is %v", got, tv.Opening)
	}
	if got.Min.X == 0 || got.Min.Y == 0 {
		t.Errorf("the opening %v runs to the art's edge, want the cabinet all round it", got)
	}
}

// transparentAround is the bounds of the pixels under half opaque that join up
// with start.
func transparentAround(img image.Image, start image.Point) image.Rectangle {
	const halfOpaque = 0x8000 // of RGBA's 16-bit alpha
	seen := map[image.Point]bool{start: true}
	todo := []image.Point{start}
	var found image.Rectangle
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		found = found.Union(image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))})
		for _, step := range []image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			next := p.Add(step)
			if !next.In(img.Bounds()) || seen[next] {
				continue
			}
			if _, _, _, a := img.At(next.X, next.Y).RGBA(); a < halfOpaque {
				seen[next] = true
				todo = append(todo, next)
			}
		}
	}
	return found
}
