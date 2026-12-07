package testroms_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
)

func TestWritePNG(t *testing.T) {
	var frame [palette.Height][palette.Width]uint16
	frame[0][255] = 0x01        // blue, top right
	frame[239][0] = 0x40 | 0x16 // red with red emphasis, bottom left
	dir := t.TempDir()

	path, err := testroms.WritePNG(dir, "suite/rom", &frame)
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(dir, "suite", "rom.png"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if want := image.Rect(0, 0, 256, 240); img.Bounds() != want {
		t.Fatalf("Bounds() = %v, want %v", img.Bounds(), want)
	}
	tests := []struct {
		x, y int
		want color.RGBA
	}{
		{255, 0, color.RGBA{0x00, 0x2A, 0x88, 0xFF}},
		{0, 239, color.RGBA{0xB5, 0x24, 0x18, 0xFF}},
		{0, 0, color.RGBA{0x66, 0x66, 0x66, 0xFF}},
	}
	for _, tt := range tests {
		// color.RGBAModel.Convert turns whatever colour type the decoder
		// chose back into a color.RGBA, so it compares with ==.
		if got := color.RGBAModel.Convert(img.At(tt.x, tt.y)); got != tt.want {
			t.Errorf("At(%d, %d) = %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
}

// Writing a frame again replaces the PNG rather than failing.
func TestWritePNGOverwrites(t *testing.T) {
	var frame [palette.Height][palette.Width]uint16
	dir := t.TempDir()
	if _, err := testroms.WritePNG(dir, "rom", &frame); err != nil {
		t.Fatal(err)
	}
	if _, err := testroms.WritePNG(dir, "rom", &frame); err != nil {
		t.Errorf("second write: %v", err)
	}
}
