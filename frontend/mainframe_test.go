package frontend_test

import (
	"bytes"
	"image"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// These tests check what the Debugger view draws round the picture and the
// trays, and how it gives way as the space for it shrinks. The rectangles are
// worked out from the design's sizes (docs/design/ui.md, 2, Layout): a bezel of
// 28 or 7 pixels round the picture and the raster ruler's 24, and fittings in
// what is left between that and the side trays.

func TestMainframeUsesOnlySpareSpace(t *testing.T) {
	type column struct{ screws, handles, vents bool }
	all := column{true, true, true}
	tests := []struct {
		name        string
		window      image.Point
		scale       int
		bezel       int
		left, right column
	}{
		{"fullscreen 1080p", image.Pt(1920, 1080), 3, 28, all, all},
		{"a maximised 1080p window", image.Pt(1920, 1009), 3, 7, all, all},
		{"2x, the bottom tray wider than the picture", image.Pt(1920, 780), 2, 7, all, column{screws: true}},
		{"the window it starts at", image.Pt(1568, 994), 3, 0, column{}, column{}},
		{"smaller, at 2x", image.Pt(1568, 780), 2, 0, column{}, column{}},
		{"the least that isn't shrunk", image.Pt(1568, 514), 1, 0, column{}, column{}},
		{"shrunk to fit", image.Pt(784, 720), 3, 0, column{}, column{}},
		{"shrunk, and wide", image.Pt(1000, 257), 1, 0, column{}, column{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.Divide(tt.window, true, 1).Trays.Scale; got != tt.scale {
				t.Errorf("the picture is at %dx, want %dx", got, tt.scale)
			}
			m := frontend.MainframeOf(tt.window, 1)
			if m.Bezel != tt.bezel {
				t.Errorf("the bezel is %d wide, want %d", m.Bezel, tt.bezel)
			}
			left := column{len(m.Left.Screws) > 0, !m.Left.Handle.Empty(), len(m.Left.Vents) > 0}
			if left != tt.left {
				t.Errorf("on the left: %+v, want %+v", left, tt.left)
			}
			right := column{len(m.Right.Screws) > 0, !m.Right.Handle.Empty(), len(m.Right.Vents) > 0}
			if right != tt.right {
				t.Errorf("on the right: %+v, want %+v", right, tt.right)
			}
		})
	}
}

func TestMainframeLayoutAtFullscreen(t *testing.T) {
	m := frontend.MainframeOf(image.Pt(1920, 1080), 1)
	// The picture is (576, 43)-(1344, 763), and vblank is 22 Scanlines at 3x.
	if want := image.Rect(552, 43, 1344, 763); m.Glass != want {
		t.Errorf("Glass = %v, want %v, the picture and the ruler", m.Glass, want)
	}
	if want := image.Rect(552, 763, 576, 829); m.Slot != want {
		t.Errorf("Slot = %v, want %v, vblank's band", m.Slot, want)
	}
	// The columns are x 376 to 524 and 1372 to 1520.
	for _, c := range []struct {
		name   string
		got    frontend.Fittings
		screws []image.Point
		handle image.Rectangle
	}{
		{"left", m.Left, []image.Point{{401, 23}, {499, 23}, {401, 1057}, {499, 1057}}, image.Rect(410, 70, 490, 330)},
		{"right", m.Right, []image.Point{{1397, 23}, {1495, 23}, {1397, 1057}, {1495, 1057}}, image.Rect(1406, 70, 1486, 330)},
	} {
		if !slices.Equal(c.got.Screws, c.screws) {
			t.Errorf("%s: Screws = %v, want %v", c.name, c.got.Screws, c.screws)
		}
		if c.got.Handle != c.handle {
			t.Errorf("%s: Handle = %v, want %v", c.name, c.got.Handle, c.handle)
		}
	}
}

func TestANarrowColumnHasOneLineOfScrews(t *testing.T) {
	// At 1920x780 the right column is x 1472 to 1520: too narrow for two
	// screws side by side.
	m := frontend.MainframeOf(image.Pt(1920, 780), 1)
	if want := []image.Point{{1496, 23}, {1496, 757}}; !slices.Equal(m.Right.Screws, want) {
		t.Errorf("Screws = %v, want %v", m.Right.Screws, want)
	}
}

func TestMainframeNeverCoversAnything(t *testing.T) {
	const screwRadius = 7
	for w := 300; w <= 2600; w += 37 {
		for h := 200; h <= 1500; h += 31 {
			window := image.Pt(w, h)
			v, m := frontend.Divide(window, true, 1), frontend.MainframeOf(window, 1)
			bezel := m.Glass.Inset(-m.Bezel)
			taken := []image.Rectangle{v.Trays.Left, v.Trays.Right, v.Trays.Bottom}
			for _, tray := range taken {
				if bezel.Overlaps(tray) {
					t.Fatalf("window %v: the bezel %v overlaps the tray %v", window, bezel, tray)
				}
			}
			if !bezel.In(image.Rectangle{Max: v.Screen}) {
				t.Fatalf("window %v: the bezel %v runs off the screen %v", window, bezel, v.Screen)
			}
			taken = append(taken, bezel, v.Ruler)
			for _, f := range []frontend.Fittings{m.Left, m.Right} {
				parts := append(slices.Clone(f.Vents), f.Handle)
				for _, s := range f.Screws {
					parts = append(parts, image.Rectangle{Min: s, Max: s}.Inset(-screwRadius))
				}
				for i, a := range parts {
					for _, b := range slices.Concat(parts[i+1:], taken) {
						if a.Overlaps(b) {
							t.Fatalf("window %v: the fitting %v overlaps %v", window, a, b)
						}
					}
				}
			}
		}
	}
}

func TestMainframeMovesWithTheSlide(t *testing.T) {
	window := image.Pt(1920, 1080)
	rest := frontend.MainframeOf(window, 1)
	tests := []struct {
		name  string
		out   float64
		off   int             // how far the side trays, and so the fittings, are still off
		glass image.Rectangle // the picture, and as much of the ruler's strip as is out
		slot  image.Rectangle // under that strip, as much of it as is out
	}{
		// The TV's glass is (419, 107)-(1402, 850).
		{"about to move", 0, 400, image.Rect(419, 107, 1402, 850), image.Rect(419, 850, 419, 850)},
		// The picture is halfway to (576, 43)-(1344, 763).
		{"halfway", 0.5, 200, image.Rect(486, 75, 1373, 806), image.Rect(486, 806, 498, 839)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := frontend.MainframeOf(window, tt.out)
			if m.Bezel != rest.Bezel {
				t.Errorf("the bezel is %d wide, want %d throughout", m.Bezel, rest.Bezel)
			}
			if m.Glass != tt.glass {
				t.Errorf("Glass = %v, want %v, round the picture", m.Glass, tt.glass)
			}
			if m.Slot != tt.slot {
				t.Errorf("Slot = %v, want %v", m.Slot, tt.slot)
			}
			if want := rest.Left.Handle.Sub(image.Pt(tt.off, 0)); m.Left.Handle != want {
				t.Errorf("the left handle is at %v, want %v", m.Left.Handle, want)
			}
			if want := rest.Right.Handle.Add(image.Pt(tt.off, 0)); m.Right.Handle != want {
				t.Errorf("the right handle is at %v, want %v", m.Right.Handle, want)
			}
			if got, want := m.Left.Screws[0], rest.Left.Screws[0].Sub(image.Pt(tt.off, 0)); got != want {
				t.Errorf("the first left screw is at %v, want %v", got, want)
			}
			if got, want := m.Right.Vents[0], rest.Right.Vents[0].Add(image.Pt(tt.off, 0)); got != want {
				t.Errorf("the first right vent is at %v, want %v", got, want)
			}
		})
	}
}

func TestShotStopsTheSlidePartWay(t *testing.T) {
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	const frame = 25 // the trays would be open by then, so they wait for it
	s := &frontend.Shot{Game: g, Frame: frame, Debugger: true, Slide: caseTraysStartTick + traySlideTicks/2, Out: &out}

	tickUntilReady(t, s)
	for range 2 { // and it stays there until it is drawn
		if got := sideTrayOut(g); got != 200 {
			t.Errorf("the right tray is %d pixels out, want 200, halfway", got)
		}
		if got := g.Console.PPU.Frame; got != frame {
			t.Errorf("PPU.Frame = %d, want %d", got, frame)
		}
		shotTick(t, s, 3)
	}
}
