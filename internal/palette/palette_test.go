package palette_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

func TestRGBA(t *testing.T) {
	tests := []struct {
		name  string
		pixel uint16
		want  color.RGBA
	}{
		{"grey $00", 0x00, color.RGBA{0x66, 0x66, 0x66, 0xFF}},
		{"blue $01", 0x01, color.RGBA{0x00, 0x2A, 0x88, 0xFF}},
		{"black $0F", 0x0F, color.RGBA{0x00, 0x00, 0x00, 0xFF}},
		{"red $16", 0x16, color.RGBA{0xB5, 0x31, 0x20, 0xFF}},
		{"white $30", 0x30, color.RGBA{0xFF, 0xFE, 0xFF, 0xFF}},
		{"last $3F", 0x3F, color.RGBA{0x00, 0x00, 0x00, 0xFF}},

		// Emphasis (bits 6-8: red, green, blue) dims the other two
		// channels to 3/4: $16 is B5 31 20.
		{"red emphasis", 0x40 | 0x16, color.RGBA{0xB5, 0x24, 0x18, 0xFF}},
		{"green emphasis", 0x80 | 0x16, color.RGBA{0x87, 0x31, 0x18, 0xFF}},
		{"blue emphasis", 0x100 | 0x16, color.RGBA{0x87, 0x24, 0x20, 0xFF}},
		{"red and green", 0xC0 | 0x16, color.RGBA{0x87, 0x24, 0x18, 0xFF}},
		{"all three dim once", 0x1C0 | 0x16, color.RGBA{0x87, 0x24, 0x18, 0xFF}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := palette.RGBA(tt.pixel); got != tt.want {
				t.Errorf("RGBA(%#03x) = %v, want %v", tt.pixel, got, tt.want)
			}
		})
	}
}

func TestImage(t *testing.T) {
	var frame [palette.Height][palette.Width]uint16
	frame[0][0] = 0x30   // white
	frame[0][255] = 0x01 // blue, top right
	frame[239][0] = 0x16 // red, bottom left
	frame[10][20] = 0x40 | 0x16

	img := palette.Image(&frame)

	if want := image.Rect(0, 0, 256, 240); img.Bounds() != want {
		t.Fatalf("Bounds() = %v, want %v", img.Bounds(), want)
	}
	tests := []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, color.RGBA{0xFF, 0xFE, 0xFF, 0xFF}},
		{255, 0, color.RGBA{0x00, 0x2A, 0x88, 0xFF}},
		{0, 239, color.RGBA{0xB5, 0x31, 0x20, 0xFF}},
		{20, 10, color.RGBA{0xB5, 0x24, 0x18, 0xFF}},
		{1, 1, color.RGBA{0x66, 0x66, 0x66, 0xFF}}, // $00
	}
	for _, tt := range tests {
		if got := img.RGBAAt(tt.x, tt.y); got != tt.want {
			t.Errorf("RGBAAt(%d, %d) = %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
}

// Image must take the PPU's FrameBuffer as it is: this fails to compile if
// their sizes drift apart.
func TestImageTakesPPUFrameBuffer(t *testing.T) {
	var p ppu.PPU
	if got, want := palette.Image(&p.FrameBuffer).RGBAAt(0, 0), palette.RGBA(0); got != want {
		t.Errorf("RGBAAt(0, 0) = %v, want %v", got, want)
	}
}
