package widget_test

import (
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

func TestTypeRoles(t *testing.T) {
	// docs/design/ui.md, 2, Type: each role's size and line height.
	tests := []struct {
		role       widget.Role
		size, line float64
	}{
		{widget.Heading, 19, 24},
		{widget.Label, 15, 24},
		{widget.Value, 15, 24},
		{widget.Caption, 12, 16},
		{widget.OSD, 33, 42},
	}
	for _, tc := range tests {
		t.Run(tc.role.String(), func(t *testing.T) {
			if got := widget.Face(tc.role).Size; got != tc.size {
				t.Errorf("Face(%v).Size = %v, want %v", tc.role, got, tc.size)
			}
			if got := tc.role.LineHeight(); got != tc.line {
				t.Errorf("%v.LineHeight() = %v, want %v", tc.role, got, tc.line)
			}
		})
	}
}

func TestValueIsMonospaced(t *testing.T) {
	// Values line up in columns, so every character is as wide as every
	// other; labels are proportional.
	if a, b := widget.Width("1111", widget.Value), widget.Width("WWWW", widget.Value); a != b {
		t.Errorf("Value: Width(1111) = %v, Width(WWWW) = %v, want equal", a, b)
	}
	if a, b := widget.Width("1111", widget.Label), widget.Width("WWWW", widget.Label); a == b {
		t.Errorf("Label: Width(1111) = Width(WWWW) = %v, want them to differ", a)
	}
}

func TestWrap(t *testing.T) {
	// The widths are measured from the text itself, so each case's lines
	// are whatever fits: Wrap breaks at spaces only.
	oneWord := widget.Width("Paused:", widget.Label)
	twoWords := widget.Width("Paused: breakpoint", widget.Label)
	tests := []struct {
		name  string
		s     string
		width float64
		want  []string
	}{
		{"fits on one line", "Paused by you.", 1000, []string{"Paused by you."}},
		{"breaks before the word that doesn't fit", "Paused: breakpoint at $C7A9.", twoWords,
			[]string{"Paused: breakpoint", "at $C7A9."}},
		{"a word too long for a line has one to itself", "Paused: breakpoint", oneWord,
			[]string{"Paused:", "breakpoint"}},
		{"empty", "", 100, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := widget.Wrap(tc.s, widget.Label, tc.width)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Wrap(%q, %v) = %q, want %q", tc.s, tc.width, got, tc.want)
			}
		})
	}
}
