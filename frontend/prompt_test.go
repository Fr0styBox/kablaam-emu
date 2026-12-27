package frontend_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
)

func TestPromptIsCentredAndFitsTheGlass(t *testing.T) {
	plate := image.Pt(300, 100)
	tests := []struct {
		name    string
		picture image.Rectangle
		want    image.Rectangle
	}{
		{"full size with room for it", image.Rect(100, 100, 1000, 700), image.Rect(400, 350, 700, 450)},
		{"exactly at its limit, 9/10 of the glass", image.Rect(0, 0, 334, 400), image.Rect(17, 150, 317, 250)},
		{"shrunk to a narrow glass", image.Rect(0, 0, 200, 200), image.Rect(10, 70, 190, 130)},
		{"shrunk to a low glass", image.Rect(0, 0, 900, 100), image.Rect(315, 5, 585, 95)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.PlaceIn(tt.picture, plate); got != tt.want {
				t.Errorf("PlaceIn(%v, %v) = %v, want %v", tt.picture, plate, got, tt.want)
			}
		})
	}
}

func TestPromptPlateHoldsItsLines(t *testing.T) {
	size := frontend.PromptPlate()
	plate := image.Rectangle{Max: size}
	for name, r := range frontend.PromptParts() {
		t.Run(name, func(t *testing.T) {
			if !r.In(plate.Inset(8)) {
				t.Errorf("it is at %v, want it at least 8 px inside the plate, %v", r, plate)
			}
		})
	}
}
