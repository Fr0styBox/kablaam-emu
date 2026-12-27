package main

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

func TestParseDisplay(t *testing.T) {
	// The design's presets (docs/design/ui.md, 4.6), with the default room light
	// and overscan.
	light := tv.Settings{Effects: 100, Curve: 25, Scanlines: 20, Glow: 25, Shimmer: 15, Phosphor: 0, Glass: 25, RoomLight: 70, Overscan: 25}
	medium := tv.Settings{Effects: 100, Curve: 55, Scanlines: 45, Glow: 50, Shimmer: 35, Phosphor: 20, Glass: 50, RoomLight: 70, Overscan: 25}
	heavy := tv.Settings{Effects: 100, Curve: 100, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90, RoomLight: 70, Overscan: 25}
	effectsOff := medium
	effectsOff.Effects = 0

	tests := []struct {
		name string
		arg  string
		want tv.Settings
	}{
		{"the light preset", "light", light},
		{"the medium preset", "medium", medium},
		{"the heavy preset", "heavy", heavy},
		{"a slider changes the defaults, which are medium", "effects=0", effectsOff},
		{"every slider", "effects=9,curve=1,scanlines=2,glow=3,shimmer=4,phosphor=5,glass=6,room=7,overscan=100",
			tv.Settings{Effects: 9, Curve: 1, Scanlines: 2, Glow: 3, Shimmer: 4, Phosphor: 5, Glass: 6, RoomLight: 7, Overscan: 100}},
		{"every choice", "heavy,shape=nes,frame=none,motion=reduced",
			tv.Settings{Effects: 100, Curve: 100, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90, RoomLight: 70, Overscan: 25,
				Shape: tv.NESShape, Frame: tv.FrameNone, ReduceMotion: true}},
		{"the default choices, by name", "shape=fill,frame=tv,motion=full", medium},
		{"left to right, so a later preset wins", "glow=3,heavy", heavy},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDisplay(tt.arg)
			if err != nil {
				t.Fatalf("parseDisplay(%q) error = %v, want nil", tt.arg, err)
			}
			if got != tt.want {
				t.Errorf("parseDisplay(%q) = %+v, want %+v", tt.arg, got, tt.want)
			}
		})
	}
}

func TestParseDisplayRefuses(t *testing.T) {
	tests := []struct{ name, arg string }{
		{"nothing", ""},
		{"an unknown preset", "dark"},
		{"nothing after a comma", "medium,"},
		{"a slider with no value", "curve"},
		{"a slider with an empty value", "curve="},
		{"a slider past 100", "curve=101"},
		{"a slider under 0", "curve=-1"},
		{"a slider that isn't a number", "curve=half"},
		{"an unknown shape", "shape=wide"},
		{"an unknown frame", "frame=radio"},
		{"an unknown motion", "motion=slow"},
		{"an unknown setting", "blur=3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := parseDisplay(tt.arg); err == nil {
				t.Errorf("parseDisplay(%q) = %+v, nil; want an error", tt.arg, got)
			}
		})
	}
}
