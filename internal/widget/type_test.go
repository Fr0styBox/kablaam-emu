package widget_test

import (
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
