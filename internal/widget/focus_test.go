package widget_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// focusRegions is three buttons, a, b and c, left to right, with a label
// between a and b that can't be clicked, so focus skips it. pressed
// records which button was last pressed.
func focusRegions(pressed *string) widget.Regions {
	var rs widget.Regions
	press := func(name string) func() { return func() { *pressed = name } }
	rs.Add(image.Rect(0, 0, 10, 10), widget.Explanation{First: "a"}, press("a"))
	rs.Add(image.Rect(10, 0, 20, 10), widget.Explanation{First: "label"}, nil)
	rs.Add(image.Rect(20, 0, 30, 10), widget.Explanation{First: "b"}, press("b"))
	rs.Add(image.Rect(30, 0, 40, 10), widget.Explanation{First: "c"}, press("c"))
	return rs
}

func TestFocusMoves(t *testing.T) {
	tab := widget.Input{Tab: true}
	back := widget.Input{Tab: true, Shift: true}
	overB := image.Pt(25, 5)
	overLabel := image.Pt(15, 5)

	// Each case is a sequence of ticks' input, and the button focused after
	// the last: "" for none.
	tests := []struct {
		name        string
		ticks       []widget.Input
		want        string
		wantVisible bool
	}{
		{"nothing at first", nil, "", false},
		{"Tab focuses the first", []widget.Input{tab}, "a", true},
		{"Tab skips what can't be clicked", []widget.Input{tab, tab}, "b", true},
		{"Tab wraps from the last to the first", []widget.Input{tab, tab, tab, tab}, "a", true},
		{"Shift+Tab focuses the last", []widget.Input{back}, "c", true},
		{"Shift+Tab goes back", []widget.Input{tab, tab, back}, "a", true},
		{"Shift+Tab wraps from the first to the last", []widget.Input{tab, back}, "c", true},
		{"Esc clears", []widget.Input{tab, {Escape: true}}, "", false},
		// A click focuses what it clicks, but the outline is for the
		// keyboard: it shows only once Tab moves focus.
		{"a click focuses, without the outline", []widget.Input{{Cursor: overB, Click: true}}, "b", false},
		{"Tab after a click moves on from it", []widget.Input{{Cursor: overB, Click: true}, tab}, "c", true},
		{"a click on what can't be clicked clears", []widget.Input{tab, {Cursor: overLabel, Click: true}}, "", false},
		{"hover doesn't focus", []widget.Input{{Cursor: overB}}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var pressed string
			regions := focusRegions(&pressed)
			var f widget.Focus
			for _, in := range tc.ticks {
				f.Handle(regions, in)
			}
			r, ok := f.Focused(regions)
			got := ""
			if ok {
				got = r.Explain.First
			}
			if got != tc.want {
				t.Errorf("Focused() = %q, want %q", got, tc.want)
			}
			if f.Visible() != tc.wantVisible {
				t.Errorf("Visible() = %t, want %t", f.Visible(), tc.wantVisible)
			}
			if pressed != "" {
				t.Errorf("pressed %q, want nothing pressed", pressed)
			}
		})
	}
}

func TestFocusPresses(t *testing.T) {
	tests := []struct {
		name        string
		in          widget.Input
		want        string // the button pressed; "" for none
		wantHandled bool
	}{
		{"Enter presses the focused", widget.Input{Enter: true}, "b", true},
		{"Space presses the focused", widget.Input{Space: true}, "b", true},
		{"no key presses nothing", widget.Input{}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var pressed string
			regions := focusRegions(&pressed)
			var f widget.Focus
			f.Handle(regions, widget.Input{Tab: true})
			f.Handle(regions, widget.Input{Tab: true}) // b

			handled := f.Handle(regions, tc.in)

			if pressed != tc.want {
				t.Errorf("pressed %q, want %q", pressed, tc.want)
			}
			if handled != tc.wantHandled {
				t.Errorf("Handle() = %t, want %t", handled, tc.wantHandled)
			}
		})
	}
}

func TestFocusWithNothingFocusedPressesNothing(t *testing.T) {
	// Enter with nothing focused is left to the caller, which may have a
	// default button.
	var pressed string
	regions := focusRegions(&pressed)
	var f widget.Focus

	if f.Handle(regions, widget.Input{Enter: true}) {
		t.Errorf("Handle(Enter) = true, want false with nothing focused")
	}
	if pressed != "" {
		t.Errorf("pressed %q, want nothing", pressed)
	}
}

func TestFocusStaysInRangeWhenRegionsShrink(t *testing.T) {
	// A step can leave fewer things to click, such as a breakpoint cleared
	// from the list: focus moves back to what is now last.
	var pressed string
	var f widget.Focus
	regions := focusRegions(&pressed)
	f.Handle(regions, widget.Input{Tab: true, Shift: true}) // c, the last

	fewer := regions[:3] // a, the label, b
	r, ok := f.Focused(fewer)
	if !ok || r.Explain.First != "b" {
		t.Errorf("Focused() = %q, %t, want b, true", r.Explain.First, ok)
	}

	if r, ok := f.Focused(nil); ok {
		t.Errorf("Focused(nil) = %q, true, want nothing", r.Explain.First)
	}
}

func TestFocusFollowsItsControlWhenOthersComeAndGo(t *testing.T) {
	// A control added before the focused one, such as a breakpoint added to
	// a list, doesn't move focus off it: focus stays on the control where it
	// was.
	var pressed string
	regions := focusRegions(&pressed)
	var f widget.Focus
	f.Handle(regions, widget.Input{Tab: true})
	f.Handle(regions, widget.Input{Tab: true}) // b

	var more widget.Regions
	more.Add(image.Rect(0, 20, 10, 30), widget.Explanation{First: "new"}, func() {})
	more = append(more, regions...)
	r, ok := f.Focused(more)
	if !ok || r.Explain.First != "b" {
		t.Errorf("Focused() = %q, %t, want b, true", r.Explain.First, ok)
	}

	// Tab moves on from where it is now.
	f.Handle(more, widget.Input{Tab: true})
	if r, _ := f.Focused(more); r.Explain.First != "c" {
		t.Errorf("after Tab, Focused() = %q, want c", r.Explain.First)
	}
}

func TestFocusStaysOnAControlThatCantBePressedNow(t *testing.T) {
	// A control that can't work now, such as Run while running, still takes
	// focus, so pressing a button that turns itself off leaves focus on it.
	// Enter on it does nothing, but counts as handled, so it doesn't fall
	// through to a default button.
	pressed := ""
	var on, off widget.Regions
	on.Add(image.Rect(0, 0, 10, 10), widget.Explanation{First: "run"}, func() { pressed = "run" })
	off.AddDisabled(image.Rect(0, 0, 10, 10), widget.Explanation{First: "run: running already"})
	var f widget.Focus
	f.Handle(on, widget.Input{Tab: true})

	r, ok := f.Focused(off)
	if !ok || r.Explain.First != "run: running already" {
		t.Fatalf("Focused() = %q, %t, want the disabled run, true", r.Explain.First, ok)
	}
	if !f.Handle(off, widget.Input{Enter: true}) {
		t.Errorf("Handle(Enter) on a disabled control = false, want true")
	}
	if pressed != "" {
		t.Errorf("pressed %q, want nothing", pressed)
	}
}
