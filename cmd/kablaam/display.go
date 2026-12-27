package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// parseDisplay reads -display's value: presets and name=value settings, with
// commas between, each applied in turn to the defaults, such as
// heavy,curve=20,frame=none.
func parseDisplay(arg string) (tv.Settings, error) {
	s := tv.Default()
	for item := range strings.SplitSeq(arg, ",") {
		if err := applyDisplay(&s, item); err != nil {
			return tv.Settings{}, err
		}
	}
	return s, nil
}

// applyDisplay changes s by one item of -display's value.
func applyDisplay(s *tv.Settings, item string) error {
	name, value, _ := strings.Cut(item, "=")
	sliders := map[string]*int{
		"effects": &s.Effects, "curve": &s.Curve, "scanlines": &s.Scanlines, "glow": &s.Glow,
		"shimmer": &s.Shimmer, "phosphor": &s.Phosphor, "glass": &s.Glass,
		"room": &s.RoomLight, "overscan": &s.Overscan,
	}
	if slider, ok := sliders[name]; ok {
		v, err := strconv.Atoi(value)
		if err != nil || v < 0 || v > 100 {
			return fmt.Errorf("want %s from 0 to 100, not %q", name, value)
		}
		*slider = v
		return nil
	}
	switch item {
	case "light":
		*s = s.With(tv.Light)
	case "medium":
		*s = s.With(tv.Medium)
	case "heavy":
		*s = s.With(tv.Heavy)
	case "shape=fill":
		s.Shape = tv.FillGlass
	case "shape=nes":
		s.Shape = tv.NESShape
	case "frame=tv":
		s.Frame = tv.FrameTV
	case "frame=none":
		s.Frame = tv.FrameNone
	case "motion=full":
		s.ReduceMotion = false
	case "motion=reduced":
		s.ReduceMotion = true
	default:
		return fmt.Errorf("want light, medium or heavy, a slider such as curve=20, shape=fill or nes, "+
			"frame=tv or none, or motion=full or reduced, not %q", item)
	}
	return nil
}
