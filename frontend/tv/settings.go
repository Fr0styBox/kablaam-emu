package tv

import "fmt"

// Settings is how the Console view looks: everything on the Display settings
// popup (docs/design/ui.md, 4.6) but fullscreen and the TV's sounds. The
// numbers are its sliders', 0 to 100. It is a plain value, so it can be
// compared with == and written to a file.
type Settings struct {
	Effects   int // scales the six below together; 0 is off, the plain picture
	Curve     int // bulges the picture like a tube's face
	Scanlines int // darkens the gaps between rows
	Glow      int // bright areas spill into their surroundings
	Shimmer   int // a faint band rolling down, and a slow drift between rows
	Phosphor  int // red, green and blue stripes
	Glass     int // darker corners, and a soft reflection near the top

	RoomLight int // how bright the TV's cabinet is
	Overscan  int // how much of the picture's edge is lost behind the frame

	Shape        Shape
	Frame        Frame
	ReduceMotion bool // stills the shimmer and the snow, and shows and hides things at once
}

// Shape is what the picture does with the TV's 4:3 screen.
type Shape int

const (
	FillGlass Shape = iota // stretches to fill it, as a real set does
	NESShape               // keeps the NES's 8:7 pixels, with black at the sides
)

// Frame is what is drawn round the picture.
type Frame int

const (
	FrameTV   Frame = iota // the TV
	FrameNone              // nothing: the picture is as large as fits
)

// Preset is a starting point for the effects' sliders.
type Preset int

const (
	Light Preset = iota
	Medium
	Heavy
)

// presets holds the sliders each Preset sets; the other settings are zero.
var presets = [...]Settings{
	Light:  {Effects: 100, Curve: 25, Scanlines: 20, Glow: 25, Shimmer: 15, Phosphor: 0, Glass: 25},
	Medium: {Effects: 100, Curve: 55, Scanlines: 45, Glow: 50, Shimmer: 35, Phosphor: 20, Glass: 50},
	Heavy:  {Effects: 100, Curve: 100, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90},
}

// String names p, as the popup does.
func (p Preset) String() string {
	switch p {
	case Light:
		return "Light"
	case Medium:
		return "Medium"
	case Heavy:
		return "Heavy"
	default:
		return fmt.Sprintf("Preset(%d)", int(p))
	}
}

// Default is the settings before the player changes any.
func Default() Settings { return Settings{RoomLight: 70, Overscan: 25}.With(Medium) }

// With is s with p's sliders. The settings a preset doesn't cover, RoomLight
// and those after it, stay as they are.
func (s Settings) With(p Preset) Settings {
	from := presets[p]
	s.Effects = from.Effects
	s.Curve, s.Scanlines, s.Glow = from.Curve, from.Scanlines, from.Glow
	s.Shimmer, s.Phosphor, s.Glass = from.Shimmer, from.Phosphor, from.Glass
	return s
}

// Preset is the preset whose sliders s has, and false if it has none's.
func (s Settings) Preset() (Preset, bool) {
	for i := range presets {
		if p := Preset(i); s.With(p) == s {
			return p, true
		}
	}
	return 0, false
}
