package tv_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// The values here are the design's table (docs/design/ui.md, 4.6).

func TestPresets(t *testing.T) {
	tests := []struct {
		preset tv.Preset
		want   tv.Settings
	}{
		{tv.Light, tv.Settings{Effects: 100, Curve: 25, Scanlines: 20, Glow: 25, Shimmer: 15, Phosphor: 0, Glass: 25, RoomLight: 70, Overscan: 25}},
		{tv.Medium, tv.Settings{Effects: 100, Curve: 55, Scanlines: 45, Glow: 50, Shimmer: 35, Phosphor: 20, Glass: 50, RoomLight: 70, Overscan: 25}},
		{tv.Heavy, tv.Settings{Effects: 100, Curve: 100, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90, RoomLight: 70, Overscan: 25}},
	}
	for _, tt := range tests {
		t.Run(tt.preset.String(), func(t *testing.T) {
			got := tv.Default().With(tt.preset)
			if got != tt.want {
				t.Errorf("Default().With(%v) = %+v, want %+v", tt.preset, got, tt.want)
			}
			if p, ok := got.Preset(); !ok || p != tt.preset {
				t.Errorf("Preset() = %v, %t, want %v, true", p, ok, tt.preset)
			}
		})
	}
}

func TestDefaultIsMediumOnTheTVFillingTheGlass(t *testing.T) {
	want := tv.Settings{Effects: 100, Curve: 55, Scanlines: 45, Glow: 50, Shimmer: 35, Phosphor: 20, Glass: 50,
		RoomLight: 70, Overscan: 25, Shape: tv.FillGlass, Frame: tv.FrameTV, ReduceMotion: false}
	if got := tv.Default(); got != want {
		t.Errorf("Default() = %+v, want %+v", got, want)
	}
}

func TestPresetLeavesTheOtherSettings(t *testing.T) {
	// A preset sets Effects and the six it scales, and nothing else.
	s := tv.Settings{RoomLight: 10, Overscan: 90, Shape: tv.NESShape, Frame: tv.FrameNone, ReduceMotion: true}
	got := s.With(tv.Heavy)

	want := tv.Settings{Effects: 100, Curve: 100, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90,
		RoomLight: 10, Overscan: 90, Shape: tv.NESShape, Frame: tv.FrameNone, ReduceMotion: true}
	if got != want {
		t.Errorf("With(Heavy) = %+v, want %+v", got, want)
	}
	if p, ok := got.Preset(); !ok || p != tv.Heavy {
		t.Errorf("Preset() = %v, %t, want Heavy whatever the other settings", p, ok)
	}
}

func TestNoPresetOnceASliderMoves(t *testing.T) {
	tests := []struct {
		name string
		move func(*tv.Settings)
	}{
		{"Effects", func(s *tv.Settings) { s.Effects-- }},
		{"Glass", func(s *tv.Settings) { s.Glass++ }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tv.Default()
			tt.move(&s)
			if p, ok := s.Preset(); ok {
				t.Errorf("Preset() = %v, true, want none", p)
			}
		})
	}
}
