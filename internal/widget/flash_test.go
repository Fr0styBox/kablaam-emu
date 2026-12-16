package widget_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

func TestFlashTicksIs600ms(t *testing.T) {
	// docs/design/ui.md, 2, Motion: the flash fades over 600 ms, which is
	// 36 ticks at 60 Hz.
	if widget.FlashTicks != 36 {
		t.Errorf("FlashTicks = %d, want 36", widget.FlashTicks)
	}
}

func TestFlashStrength(t *testing.T) {
	// The flash eases out: it fades fast at first and slowly at the end,
	// as (1 - t)^2 of the way through its ticks.
	tests := []struct {
		name  string
		ticks int // since the value changed
		want  float64
	}{
		{"just changed", 0, 1},
		{"a quarter of the way", 9, 0.5625},
		{"half way", 18, 0.25},
		{"three quarters", 27, 0.0625},
		{"done", 36, 0},
		{"long after", 1000, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := widget.FlashStrength(tc.ticks); got != tc.want {
				t.Errorf("FlashStrength(%d) = %v, want %v", tc.ticks, got, tc.want)
			}
		})
	}
}
