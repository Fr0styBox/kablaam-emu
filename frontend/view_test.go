package frontend_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// These tests check how the window's space is divided between the picture and
// the Debugger's trays. The rectangles are worked out from the design's sizes
// (docs/design/ui.md, 2, Layout): side trays 400 wide, the left one's last 24
// the raster ruler's, and a bottom tray 274 high and at least 768 wide.

func TestShutViewCentresThePicture(t *testing.T) {
	tests := []struct {
		name    string
		window  image.Point
		screen  image.Point
		picture image.Rectangle
	}{
		{"exactly 3x", image.Pt(768, 720), image.Pt(768, 720), image.Rect(0, 0, 768, 720)},
		{"a pixel short of 3x", image.Pt(768, 719), image.Pt(768, 719), image.Rect(128, 119, 640, 599)},
		{"the window it starts at, 4x", image.Pt(1568, 994), image.Pt(1568, 994), image.Rect(272, 17, 1296, 977)},
		{"fullscreen 1080p, 4x", image.Pt(1920, 1080), image.Pt(1920, 1080), image.Rect(448, 60, 1472, 1020)},
		{"tall, so the width decides", image.Pt(600, 1000), image.Pt(600, 1000), image.Rect(44, 260, 556, 740)},
		{"under 1x, shrunk to fit", image.Pt(128, 240), image.Pt(256, 480), image.Rect(0, 120, 256, 360)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := frontend.Divide(tt.window, false, 0)
			if v.Screen != tt.screen {
				t.Errorf("Screen = %v, want %v", v.Screen, tt.screen)
			}
			if v.Picture != tt.picture {
				t.Errorf("Picture = %v, want %v", v.Picture, tt.picture)
			}
		})
	}
}

func TestOpenViewDividesTheWindow(t *testing.T) {
	tests := []struct {
		name    string
		window  image.Point
		screen  image.Point
		scale   int
		picture image.Rectangle
		bottom  image.Rectangle
	}{
		{"the window it starts at", image.Pt(1568, 994), image.Pt(1568, 994),
			3, image.Rect(400, 0, 1168, 720), image.Rect(400, 720, 1168, 994)},
		{"a maximised 1080p window", image.Pt(1920, 1009), image.Pt(1920, 1009),
			3, image.Rect(576, 7, 1344, 727), image.Rect(576, 735, 1344, 1009)},
		{"fullscreen 1080p", image.Pt(1920, 1080), image.Pt(1920, 1080),
			3, image.Rect(576, 43, 1344, 763), image.Rect(576, 806, 1344, 1080)},
		{"a pixel short of 3x, picture centred", image.Pt(1920, 993), image.Pt(1920, 993),
			2, image.Rect(704, 119, 1216, 599), image.Rect(704, 719, 1472, 993)},
		{"2x, the bottom tray holding the picture left", image.Pt(1568, 754), image.Pt(1568, 754),
			2, image.Rect(400, 0, 912, 480), image.Rect(400, 480, 1168, 754)},
		{"1x", image.Pt(1568, 753), image.Pt(1568, 753),
			1, image.Rect(400, 119, 656, 359), image.Rect(400, 479, 1168, 753)},
		{"fullscreen 1440p, the bottom tray as wide as the picture", image.Pt(2560, 1440), image.Pt(2560, 1440),
			4, image.Rect(768, 103, 1792, 1063), image.Rect(768, 1166, 1792, 1440)},
		{"half the width it needs, shrunk to fit", image.Pt(784, 720), image.Pt(1568, 1440),
			3, image.Rect(400, 223, 1168, 943), image.Rect(400, 1166, 1168, 1440)},
		{"a width that doesn't divide evenly", image.Pt(287, 720), image.Pt(1568, 3934),
			3, image.Rect(400, 1470, 1168, 2190), image.Rect(400, 3660, 1168, 3934)},
		{"half the height it needs, shrunk to fit", image.Pt(1000, 257), image.Pt(2000, 514),
			1, image.Rect(832, 0, 1088, 240), image.Rect(832, 240, 1600, 514)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := frontend.Divide(tt.window, true, 1)
			if v.Screen != tt.screen {
				t.Fatalf("Screen = %v, want %v", v.Screen, tt.screen)
			}
			if v.Trays.Scale != tt.scale {
				t.Errorf("Trays.Scale = %d, want %d", v.Trays.Scale, tt.scale)
			}
			if v.Picture != tt.picture {
				t.Errorf("Picture = %v, want %v", v.Picture, tt.picture)
			}
			if v.Trays.Bottom != tt.bottom {
				t.Errorf("Trays.Bottom = %v, want %v", v.Trays.Bottom, tt.bottom)
			}
			// The side trays stand full height at the window's edges.
			w, h := tt.screen.X, tt.screen.Y
			if want := image.Rect(0, 0, 376, h); v.Trays.Left != want {
				t.Errorf("Trays.Left = %v, want %v", v.Trays.Left, want)
			}
			if want := image.Rect(w-400, 0, w, h); v.Trays.Right != want {
				t.Errorf("Trays.Right = %v, want %v", v.Trays.Right, want)
			}
			// The ruler runs down the picture's left edge from its top row,
			// and on beside the bottom tray, for vblank's band.
			if want := image.Rect(tt.picture.Min.X-24, tt.picture.Min.Y, tt.picture.Min.X, h); v.Ruler != want {
				t.Errorf("Ruler = %v, want %v", v.Ruler, want)
			}
		})
	}
}

func TestViewPartsNeverOverlap(t *testing.T) {
	// At rest nothing covers anything else, whatever size the window is
	// dragged to.
	for w := 300; w <= 2600; w += 37 {
		for h := 200; h <= 1500; h += 31 {
			v := frontend.Divide(image.Pt(w, h), true, 1)
			screen := image.Rectangle{Max: v.Screen}
			parts := []struct {
				name string
				rect image.Rectangle
			}{
				{"picture", v.Picture}, {"ruler", v.Ruler},
				{"left tray", v.Trays.Left}, {"right tray", v.Trays.Right}, {"bottom tray", v.Trays.Bottom},
			}
			for i, a := range parts {
				if !a.rect.In(screen) {
					t.Fatalf("window %dx%d: the %s %v runs off the screen %v", w, h, a.name, a.rect, screen)
				}
				for _, b := range parts[i+1:] {
					if a.rect.Overlaps(b.rect) {
						t.Fatalf("window %dx%d: the %s %v overlaps the %s %v", w, h, a.name, a.rect, b.name, b.rect)
					}
				}
			}
		}
	}
}

func TestViewPartwayOpen(t *testing.T) {
	// Halfway, each tray is half out from its edge of the window, and the
	// picture halfway from 4x in the middle to 3x above the bottom tray.
	v := frontend.Divide(image.Pt(1568, 994), true, 0.5)
	parts := []struct {
		name      string
		got, want image.Rectangle
	}{
		{"left tray", v.Trays.Left, image.Rect(-200, 0, 176, 994)},
		{"right tray", v.Trays.Right, image.Rect(1368, 0, 1768, 994)},
		{"bottom tray", v.Trays.Bottom, image.Rect(400, 857, 1168, 1131)},
		// Between (272, 17)-(1296, 977) and (400, 0)-(1168, 720).
		{"picture", v.Picture, image.Rect(336, 8, 1232, 848)},
	}
	for _, p := range parts {
		if p.got != p.want {
			t.Errorf("%s = %v, want %v", p.name, p.got, p.want)
		}
	}
}

func TestOpeningASmallWindowStartsWhereThePictureWas(t *testing.T) {
	// A window half as wide as the trays need is laid out at twice its size,
	// so the picture starts at twice its place: the same place in the window.
	v := frontend.Divide(image.Pt(784, 720), true, 0)
	if want := image.Rect(16, 0, 1552, 1440); v.Picture != want {
		t.Errorf("Picture = %v, want %v, twice (8, 0)-(776, 720)", v.Picture, want)
	}
}

func TestStartSizeFitsTheMonitor(t *testing.T) {
	tests := []struct {
		name          string
		monitor, want image.Point
	}{
		{"1080p has room for the Debugger with the picture at 3x", image.Pt(1920, 1080), image.Pt(1568, 994)},
		{"1440p, no larger", image.Pt(2560, 1440), image.Pt(1568, 994)},
		{"a small laptop, what it has less the bars", image.Pt(1366, 768), image.Pt(1366, 688)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if w, h := frontend.StartSize(tt.monitor.X, tt.monitor.Y); image.Pt(w, h) != tt.want {
				t.Errorf("StartSize(%v) = %d, %d, want %v", tt.monitor, w, h, tt.want)
			}
		})
	}
}
