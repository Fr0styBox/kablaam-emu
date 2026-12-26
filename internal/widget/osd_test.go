package widget_test

import (
	"image"
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

func TestOSDRect(t *testing.T) {
	// Each character is 7 font pixels wide and its capitals 8 high, at 3
	// window pixels each: 21 x 24.
	tests := []struct {
		name string
		s    string
		want image.Rectangle
	}{
		{"a word", "PAUSED", image.Rect(700-6*21, 40, 700, 64)},
		{"a channel number, at the same right edge", "3", image.Rect(700-21, 40, 700, 64)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := widget.OSDRect(tc.s, 700, 40); got != tc.want {
				t.Errorf("OSDRect(%q, 700, 40) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}

func TestOSDTypeSitsOnWholePixels(t *testing.T) {
	// The font's own pixels land on the window's, with no blurred edges, only
	// if its baseline and its characters' widths are whole.
	m := widget.Face(widget.OSD).Metrics()
	measures := []struct {
		name string
		got  float64
	}{
		{"ascent", m.HAscent},
		{"descent", m.HDescent},
		{"cap height", m.CapHeight},
		{"a character's width", widget.Width("P", widget.OSD)},
	}
	for _, tc := range measures {
		t.Run(tc.name, func(t *testing.T) {
			if math.Mod(tc.got, widget.OSDPixel) != 0 {
				t.Errorf("%s = %v window pixels, want a multiple of %d", tc.name, tc.got, widget.OSDPixel)
			}
		})
	}
}
