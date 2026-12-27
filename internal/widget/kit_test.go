package widget_test

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

func TestNineSlice(t *testing.T) {
	part := image.Pt(48, 32)
	tests := []struct {
		name string
		to   image.Rectangle
		want []widget.Slice // from, then to
	}{
		{"stretched both ways", image.Rect(100, 200, 160, 240), []widget.Slice{
			{From: image.Rect(0, 0, 10, 10), To: image.Rect(100, 200, 110, 210)},
			{From: image.Rect(10, 0, 38, 10), To: image.Rect(110, 200, 150, 210)},
			{From: image.Rect(38, 0, 48, 10), To: image.Rect(150, 200, 160, 210)},
			{From: image.Rect(0, 10, 10, 22), To: image.Rect(100, 210, 110, 230)},
			{From: image.Rect(10, 10, 38, 22), To: image.Rect(110, 210, 150, 230)},
			{From: image.Rect(38, 10, 48, 22), To: image.Rect(150, 210, 160, 230)},
			{From: image.Rect(0, 22, 10, 32), To: image.Rect(100, 230, 110, 240)},
			{From: image.Rect(10, 22, 38, 32), To: image.Rect(110, 230, 150, 240)},
			{From: image.Rect(38, 22, 48, 32), To: image.Rect(150, 230, 160, 240)},
		}},
		{"smaller than its corners, which are cut to fit", image.Rect(0, 0, 12, 8), []widget.Slice{
			{From: image.Rect(0, 0, 6, 4), To: image.Rect(0, 0, 6, 4)},
			{From: image.Rect(42, 0, 48, 4), To: image.Rect(6, 0, 12, 4)},
			{From: image.Rect(0, 28, 6, 32), To: image.Rect(0, 4, 6, 8)},
			{From: image.Rect(42, 28, 48, 32), To: image.Rect(6, 4, 12, 8)},
		}},
		{"nowhere", image.Rectangle{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := widget.NineSlice(part, 10, tt.to)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d slices %v, want %d", len(got), got, len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("slice %d = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestTiles(t *testing.T) {
	tests := []struct {
		name string
		r    image.Rectangle
		want []image.Point
	}{
		{"wider than one, exactly one high", image.Rect(100, 50, 400, 306), []image.Point{{100, 50}, {356, 50}}},
		{"nowhere", image.Rectangle{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := widget.Tiles(256, tt.r); !slices.Equal(got, tt.want) {
				t.Errorf("Tiles = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestButtonLook(t *testing.T) {
	tests := []struct {
		name  string
		state widget.ButtonState
		part  string
		label color.RGBA
	}{
		{"raised when it can be pressed", widget.ButtonNormal, "key-up", widget.Silk},
		{"flush when disabled", widget.ButtonDisabled, "key-disabled", widget.Dim},
		{"pushed in, in silk, when selected", widget.ButtonSelected, "key-selected", widget.Bezel},
		{"pushed in when pressed", widget.ButtonPressed, "key-down", widget.Silk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := widget.KeyPart(tt.state); got != tt.part {
				t.Errorf("drawn from %q, want %q", got, tt.part)
			}
			if got := tt.state.LabelColour(); got != tt.label {
				t.Errorf("label colour %v, want %v", got, tt.label)
			}
		})
	}
}

// luminance is c's relative luminance, as WCAG 2 defines it.
func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(v uint32) float64 {
		s := float64(v) / 0xFFFF
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

// worstContrast is the lowest contrast text in c has against any pixel of img
// in r.
func worstContrast(c color.Color, img image.Image, r image.Rectangle) float64 {
	worst := math.Inf(1)
	text := luminance(c)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			under := luminance(img.At(x, y))
			worst = min(worst, (max(text, under)+0.05)/(min(text, under)+0.05))
		}
	}
	return worst
}

func TestTextContrast(t *testing.T) {
	const enough = 4.5 // docs/design/ui.md, 6
	type pair struct {
		name   string
		text   color.RGBA
		part   string
		border int // how far in from the part's edge text can start
	}
	pairs := []pair{
		{"silk on a tray", widget.Silk, "powder", 0},
		{"dim on a tray", widget.Dim, "powder", 0},
		{"silk in a well", widget.Silk, "well", 4},
		{"dim in a well", widget.Dim, "well", 4},
	}
	for name, state := range map[string]widget.ButtonState{
		"a raised key": widget.ButtonNormal, "a selected key": widget.ButtonSelected,
		"a disabled key": widget.ButtonDisabled, "a pressed key": widget.ButtonPressed,
	} {
		pairs = append(pairs, pair{"the label on " + name, state.LabelColour(), widget.KeyPart(state), 8})
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			img := widget.PartImage(p.part)
			got := worstContrast(p.text, img, img.Bounds().Inset(p.border))
			t.Logf("%.1f:1", got)
			if got < enough {
				t.Errorf("contrast %.2f:1 at the worst pixel, want at least %.1f:1", got, enough)
			}
		})
	}
}

// difference is how far apart two pixels are, in the channel furthest apart.
func difference(a, b color.Color) int {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	d := 0
	for _, p := range [...][2]uint32{{ar, br}, {ag, bg}, {ab, bb}, {aa, ba}} {
		d = max(d, int(max(p[0], p[1])-min(p[0], p[1]))>>8)
	}
	return d
}

// A nine-sliced part's middles are stretched, so along them it must look the
// same all the way, or the stretching shows.
func TestPartsStretchWithoutAGradient(t *testing.T) {
	const unseen = 6 // of 255, in one channel
	for name, cut := range widget.StretchedParts() {
		t.Run(name, func(t *testing.T) {
			img := widget.PartImage(name)
			b := img.Bounds()
			for y := range b.Dy() {
				for x := cut; x < b.Dx()-cut; x++ {
					if d := difference(img.At(x, y), img.At(b.Dx()/2, y)); d > unseen {
						t.Fatalf("row %d changes by %d at x %d", y, d, x)
					}
				}
			}
			for x := range b.Dx() {
				for y := cut; y < b.Dy()-cut; y++ {
					if d := difference(img.At(x, y), img.At(x, b.Dy()/2)); d > unseen {
						t.Fatalf("column %d changes by %d at y %d", x, d, y)
					}
				}
			}
		})
	}
}

// A texture repeats, so its opposite edges must meet as smoothly as any two
// neighbouring lines inside it do.
func TestTexturesRepeatWithoutASeam(t *testing.T) {
	for _, name := range []string{"powder", "mainframe"} {
		t.Run(name, func(t *testing.T) { checkSeam(t, widget.PartImage(name)) })
	}
}

// checkSeam checks that a texture's opposite edges meet.
func checkSeam(t *testing.T, img *image.NRGBA) {
	t.Helper()
	size := img.Bounds().Dx()
	if img.Bounds() != image.Rect(0, 0, 256, 256) {
		t.Fatalf("the texture is %v, want 256 x 256", img.Bounds())
	}
	step := func(at func(line, i int) color.Color, a, b int) int {
		sum := 0
		for i := range size {
			sum += difference(at(a, i), at(b, i))
		}
		return sum
	}
	for name, at := range map[string]func(line, i int) color.Color{
		"left and right": func(x, y int) color.Color { return img.At(x, y) },
		"top and bottom": func(y, x int) color.Color { return img.At(x, y) },
	} {
		t.Run(name, func(t *testing.T) {
			most := 0
			for line := range size - 1 {
				most = max(most, step(at, line, line+1))
			}
			if seam := step(at, size-1, 0); seam > most {
				t.Errorf("the edges differ by %d in all, more than any two lines inside, %d", seam, most)
			}
		})
	}
}
