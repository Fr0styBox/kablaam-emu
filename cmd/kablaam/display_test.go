package main

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

func TestParseDisplay(t *testing.T) {
	// Each row's want is the default settings, changed.
	tests := []struct {
		arg  string
		want func(*tv.Settings)
	}{
		{"medium", func(*tv.Settings) {}},
		{"light", func(s *tv.Settings) { *s = s.With(tv.Light) }},
		{"heavy", func(s *tv.Settings) { *s = s.With(tv.Heavy) }},
		{"effects=0", func(s *tv.Settings) { s.Effects = 0 }},
		{"curve=1,scanlines=2,glow=3,shimmer=4,phosphor=5,glass=6,room=7,overscan=100", func(s *tv.Settings) {
			s.Curve, s.Scanlines, s.Glow, s.Shimmer, s.Phosphor, s.Glass = 1, 2, 3, 4, 5, 6
			s.RoomLight, s.Overscan = 7, 100
		}},
		{"shape=nes,frame=none,motion=reduced", func(s *tv.Settings) {
			s.Shape, s.Frame, s.ReduceMotion = tv.NESShape, tv.FrameNone, true
		}},
		{"shape=fill,frame=tv,motion=full", func(*tv.Settings) {}},
		{"glow=3,heavy", func(s *tv.Settings) { *s = s.With(tv.Heavy) }}, // left to right, so the preset wins
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			want := tv.Default()
			tt.want(&want)
			got, err := parseDisplay(tt.arg)
			if err != nil {
				t.Fatalf("parseDisplay(%q) error = %v, want nil", tt.arg, err)
			}
			if got != want {
				t.Errorf("parseDisplay(%q) = %+v, want %+v", tt.arg, got, want)
			}
		})
	}
}

func TestParseDisplayRefuses(t *testing.T) {
	for _, arg := range []string{
		"", "dark", "medium,", "curve", "curve=", "curve=101", "curve=-1", "curve=half",
		"shape=wide", "frame=radio", "motion=slow", "blur=3",
	} {
		t.Run(arg, func(t *testing.T) {
			if got, err := parseDisplay(arg); err == nil {
				t.Errorf("parseDisplay(%q) = %+v, nil; want an error", arg, got)
			}
		})
	}
}
