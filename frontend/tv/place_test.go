package tv_test

import (
	"image"
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// The TV's art is 2560 x 1720 and its opening (473, 200)-(1874, 1257). The
// numbers are worked out by hand from the design's framing (docs/design/ui.md,
// 4.2): a third of the way, in scale and centre, from the art at 97% of the
// largest that fits to its opening at 86% of the largest that fits.

func TestPlaceFramesTheTVAThirdOfTheWayIn(t *testing.T) {
	tests := []struct {
		name   string
		screen image.Point
		scale  float64
		glass  image.Rectangle // 2 pixels under the frame all round
	}{
		// 0.56057 whole and 0.80874 cropped, so 0.64329.
		{"the window it starts at", image.Pt(1568, 994), 0.64329, image.Rect(286, 99, 1191, 783)},
		// 0.56395 whole and 0.81362 cropped, so 0.64718.
		{"the design's example", image.Pt(1920, 1000), 0.64718, image.Rect(459, 99, 1369, 787)},
		// The width decides both: 0.22734 and 0.36831, so 0.27433.
		{"tall", image.Pt(600, 1000), 0.27433, image.Rect(86, 329, 475, 623)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := tv.Place(tt.screen, tv.Settings{Frame: tv.FrameTV})
			if math.Abs(p.Scale-tt.scale) > 0.00005 {
				t.Errorf("Scale = %.5f, want %.5f", p.Scale, tt.scale)
			}
			if p.Glass != tt.glass {
				t.Errorf("Glass = %v, want %v", p.Glass, tt.glass)
			}
		})
	}
}

func TestPlaceWithNoFrameIsAsLargeAsFits(t *testing.T) {
	tests := []struct {
		name   string
		screen image.Point
		shape  tv.Shape
		glass  image.Rectangle
	}{
		{"4:3, the height decides", image.Pt(1000, 600), tv.FillGlass, image.Rect(100, 0, 900, 600)},
		{"4:3, the width decides", image.Pt(800, 1000), tv.FillGlass, image.Rect(0, 200, 800, 800)},
		// 256 pixels of 8:7 by 240 rows is 128:105.
		{"the NES's shape, the height decides", image.Pt(1000, 630), tv.NESShape, image.Rect(116, 0, 884, 630)},
		{"the NES's shape, the width decides", image.Pt(768, 1000), tv.NESShape, image.Rect(0, 185, 768, 815)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := tv.Place(tt.screen, tv.Settings{Frame: tv.FrameNone, Shape: tt.shape})
			if p.Glass != tt.glass {
				t.Errorf("Glass = %v, want %v", p.Glass, tt.glass)
			}
			if p.Picture != tt.glass {
				t.Errorf("Picture = %v, want all the glass, %v", p.Picture, tt.glass)
			}
		})
	}
}

func TestPlacePutsThePictureOnTheGlass(t *testing.T) {
	// The glass is (286, 99)-(1191, 783), 905 x 684. The NES's shape at that
	// height is 833.8 wide, which leaves 36 at each side to the nearest pixel.
	tests := []struct {
		name  string
		shape tv.Shape
		want  image.Rectangle
	}{
		{"filling it", tv.FillGlass, image.Rect(286, 99, 1191, 783)},
		{"in the NES's shape", tv.NESShape, image.Rect(322, 99, 1155, 783)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tv.Place(image.Pt(1568, 994), tv.Settings{Shape: tt.shape}).Picture; got != tt.want {
				t.Errorf("Picture = %v, want %v", got, tt.want)
			}
		})
	}
}
