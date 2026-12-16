package widget_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

func TestRegionsAt(t *testing.T) {
	// Two regions overlap at (15, 15); the one added last is drawn on top.
	under := widget.Explanation{First: "under"}
	over := widget.Explanation{First: "over"}
	var regions widget.Regions
	regions.Add(image.Rect(0, 0, 20, 20), under, nil)
	regions.Add(image.Rect(10, 10, 30, 30), over, nil)

	tests := []struct {
		name  string
		p     image.Point
		want  string // the First of the region found; "" for none
		found bool
	}{
		{"only the first", image.Pt(5, 5), "under", true},
		{"both, the last added wins", image.Pt(15, 15), "over", true},
		{"only the second", image.Pt(25, 25), "over", true},
		{"neither", image.Pt(35, 5), "", false},
		{"a region's Max edge is outside it", image.Pt(30, 30), "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, ok := regions.At(tc.p)
			if ok != tc.found {
				t.Fatalf("At(%v) found = %t, want %t", tc.p, ok, tc.found)
			}
			if ok && r.Explain.First != tc.want {
				t.Errorf("At(%v) = %q, want %q", tc.p, r.Explain.First, tc.want)
			}
		})
	}
}

func TestHandleClicksTheRegionUnderTheCursor(t *testing.T) {
	clicked := ""
	var regions widget.Regions
	regions.Add(image.Rect(0, 0, 10, 10), widget.Explanation{}, func() { clicked = "a" })
	regions.Add(image.Rect(10, 0, 20, 10), widget.Explanation{}, func() { clicked = "b" })
	regions.Add(image.Rect(20, 0, 30, 10), widget.Explanation{}, nil) // nothing to click

	tests := []struct {
		name string
		in   widget.Input
		want string
	}{
		{"click on a", widget.Input{Cursor: image.Pt(5, 5), Click: true}, "a"},
		{"click on b", widget.Input{Cursor: image.Pt(15, 5), Click: true}, "b"},
		{"hover on a doesn't click", widget.Input{Cursor: image.Pt(5, 5)}, ""},
		{"right-click on a doesn't click", widget.Input{Cursor: image.Pt(5, 5), RightClick: true}, ""},
		{"click on a region with no action", widget.Input{Cursor: image.Pt(25, 5), Click: true}, ""},
		{"click on nothing", widget.Input{Cursor: image.Pt(50, 5), Click: true}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clicked = ""
			var line widget.ExplainLine
			line.Handle(regions, tc.in)
			if clicked != tc.want {
				t.Errorf("clicked %q, want %q", clicked, tc.want)
			}
		})
	}
}

func TestExplainLine(t *testing.T) {
	hint := widget.Explanation{First: "Point at anything to see what it is."}
	a := widget.Explanation{First: "A: accumulator."}
	x := widget.Explanation{First: "X: index register."}
	var regions widget.Regions
	regions.Add(image.Rect(0, 0, 10, 10), a, nil)
	regions.Add(image.Rect(10, 0, 20, 10), x, nil)
	regions.Add(image.Rect(20, 0, 30, 10), widget.Explanation{}, nil) // explains nothing

	overA := image.Pt(5, 5)
	overX := image.Pt(15, 5)
	overSilent := image.Pt(25, 5)
	overNothing := image.Pt(50, 5)

	// Each case is a sequence of ticks' input, and what the line shows
	// after the last.
	tests := []struct {
		name       string
		ticks      []widget.Input
		want       widget.Explanation
		wantPinned bool
	}{
		{"nothing hovered shows the hint", []widget.Input{{Cursor: overNothing}}, hint, false},
		{"hover shows the region's", []widget.Input{{Cursor: overA}}, a, false},
		{"a region that explains nothing shows the hint", []widget.Input{{Cursor: overSilent}}, hint, false},
		{"hover follows the cursor", []widget.Input{{Cursor: overA}, {Cursor: overX}}, x, false},
		{"hover ends when the cursor leaves", []widget.Input{{Cursor: overA}, {Cursor: overNothing}}, hint, false},
		{"right-click pins", []widget.Input{{Cursor: overA, RightClick: true}}, a, true},
		{"a pin stays while the cursor moves on",
			[]widget.Input{{Cursor: overA, RightClick: true}, {Cursor: overX}}, a, true},
		{"right-clicking another region pins that",
			[]widget.Input{{Cursor: overA, RightClick: true}, {Cursor: overX, RightClick: true}}, x, true},
		{"right-clicking nothing unpins",
			[]widget.Input{{Cursor: overA, RightClick: true}, {Cursor: overNothing, RightClick: true}}, hint, false},
		{"right-clicking a region that explains nothing unpins",
			[]widget.Input{{Cursor: overA, RightClick: true}, {Cursor: overSilent, RightClick: true}}, hint, false},
		{"Esc unpins, and hover shows again",
			[]widget.Input{{Cursor: overA, RightClick: true}, {Cursor: overX, Escape: true}}, x, false},
		{"a left click doesn't unpin",
			[]widget.Input{{Cursor: overA, RightClick: true}, {Cursor: overX, Click: true}}, a, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			line := widget.ExplainLine{Hint: hint}
			for _, in := range tc.ticks {
				line.Handle(regions, in)
			}
			got, pinned := line.Shown()
			if got != tc.want || pinned != tc.wantPinned {
				t.Errorf("Shown() = %q, %t, want %q, %t", got.First, pinned, tc.want.First, tc.wantPinned)
			}
		})
	}
}
