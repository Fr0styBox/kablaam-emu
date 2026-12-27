package frontend

// This file is what is on the Display settings popup: its controls, why each is
// dim when it can't act, and where they go. displaypopup.go shows and hides it.

import (
	"image"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// displayControl is a control on the popup: a slider if it has a value, a box to
// tick if check is set, or else a button.
type displayControl struct {
	label string
	on    bool               // whether it is the choice made, or is ticked
	why   widget.Explanation // why it is dim, when it is
	press func()             // what a button or a box does

	value *int // the setting a slider moves
	check bool

	rect image.Rectangle // for a box, its label too, at the left
}

// enabled reports whether c can act.
func (c displayControl) enabled() bool { return c.why == widget.Explanation{} }

// slider is c, a slider, as the widgets take it.
func (c displayControl) slider() widget.Slider {
	return widget.Slider{Rect: c.rect, Value: *c.value, Disabled: !c.enabled()}
}

// displayText is a text on the popup that isn't on a control.
type displayText struct {
	text string
	role widget.Role
	dim  bool // secondary, or the label of a control that is dim
	at   image.Point
}

// displayLayout is where everything on the popup goes, from its top-left corner.
type displayLayout struct {
	controls []displayControl // in the order Tab takes
	texts    []displayText
	grooves  []int // the dividers' heights
}

// The popup's measures, in its own pixels.
const (
	displayLine      = 3 * widget.Unit // a control or a line of text
	displayPad       = 2 * widget.Unit
	displayGap       = widget.Unit      // between buttons
	displayLabelWide = 14 * widget.Unit // the labels' column
	displayValueWide = 5 * widget.Unit  // the sliders' values' column
	displayGroupGap  = 2 * widget.Unit
)

// displayPopupSize is the popup's own size, and displayPopupContent what is inside
// its padding. The line at its foot is the content's last.
var (
	displayPopupSize    = image.Pt(44*widget.Unit, 66*widget.Unit)
	displayPopupContent = image.Rectangle{Max: displayPopupSize}.Inset(displayPad)
	displayFootY        = displayPopupContent.Max.Y - displayLine
)

// displaySliders is the popup's sliders in s, and why each can't act, if it can't.
// scanlines is whether the picture is large enough for them to show.
func displaySliders(s *tv.Settings, scanlines bool) []displayControl {
	// effect is a slider that Effects scales.
	effect := func(label string, value *int) displayControl {
		c := displayControl{label: label, value: value}
		if s.Effects == 0 {
			c.why = because(label, "Effects is at 0")
		}
		return c
	}
	sliders := []displayControl{
		{label: "Effects", value: &s.Effects},
		effect("Curve", &s.Curve),
		effect("Scanlines", &s.Scanlines),
		effect("Glow", &s.Glow),
		effect("Shimmer", &s.Shimmer),
		effect("Phosphor", &s.Phosphor),
		effect("Glass", &s.Glass),
		{label: "Room light", value: &s.RoomLight},
		{label: "Overscan", value: &s.Overscan},
	}
	dim := func(value *int, reason string) {
		for i := range sliders {
			if c := &sliders[i]; c.value == value && c.enabled() {
				c.why = because(c.label, reason)
			}
		}
	}
	if !scanlines {
		dim(&s.Scanlines, "the picture is too small for them")
	}
	if s.ReduceMotion {
		dim(&s.Shimmer, "Reduce motion is on")
	}
	if s.Frame == tv.FrameNone {
		dim(&s.RoomLight, "Frame is None")
	}
	return sliders
}

// layoutDisplayPopup is the popup's controls as the Game stands, laid out.
func (g *Game) layoutDisplayPopup() displayLayout {
	s := &g.Display
	var l displayLayout
	in := displayPopupContent
	y := in.Min.Y

	// row lays buttons out from x, each as wide as its label needs.
	row := func(x int, buttons ...displayControl) {
		for _, b := range buttons {
			wide := widget.ButtonWidth(widget.NoIcon, b.label)
			b.rect = image.Rect(x, y, x+wide, y+displayLine)
			l.controls = append(l.controls, b)
			x = b.rect.Max.X + displayGap
		}
	}
	text := func(s string, role widget.Role, dim bool, x int) {
		l.texts = append(l.texts, displayText{s, role, dim, image.Pt(x, y)})
	}
	column := in.Min.X + displayLabelWide

	text("Display", widget.Heading, false, in.Min.X)
	row(in.Max.X-widget.ButtonWidth(widget.NoIcon, closeDisplayLabel),
		displayControl{label: closeDisplayLabel, press: g.closeDisplayPopup})
	y += displayLine + displayGap

	text("Start from", widget.Label, false, in.Min.X)
	y += displayLine
	chosen, matches := s.Preset()
	var presets []displayControl
	for _, p := range []tv.Preset{tv.Light, tv.Medium, tv.Heavy} {
		presets = append(presets, displayControl{
			label: p.String(), on: matches && p == chosen, press: func() { *s = s.With(p) },
		})
	}
	row(in.Min.X, presets...)
	y += displayLine + displayGroupGap

	scanlines := tv.Place(g.screen, *s).ShowsScanlines(*s)
	for _, c := range displaySliders(s, scanlines) {
		text(c.label, widget.Label, !c.enabled(), in.Min.X)
		c.rect = image.Rect(column, y, in.Max.X-displayValueWide, y+displayLine)
		l.controls = append(l.controls, c)
		y += displayLine
	}
	y += displayGroupGap

	text("Picture", widget.Label, false, in.Min.X)
	row(column,
		displayControl{label: "Fill the glass", on: s.Shape == tv.FillGlass, press: func() { s.Shape = tv.FillGlass }},
		displayControl{label: "NES shape", on: s.Shape == tv.NESShape, press: func() { s.Shape = tv.NESShape }})
	y += displayLine + displayGap
	text("Frame", widget.Label, false, in.Min.X)
	row(column,
		displayControl{label: "TV", on: s.Frame == tv.FrameTV, press: func() { s.Frame = tv.FrameTV }},
		displayControl{label: "None", on: s.Frame == tv.FrameNone, press: func() { s.Frame = tv.FrameNone }})
	y += displayLine + displayGap

	for _, c := range g.displayChecks() {
		c.check = true
		c.rect = image.Rect(in.Min.X, y, column+widget.CheckboxSize, y+displayLine)
		if c.label == fullscreenLabel {
			text(fullscreenKey, widget.Label, true, c.rect.Max.X+displayGap)
		}
		l.controls = append(l.controls, c)
		y += displayLine
	}
	l.grooves = []int{y + displayGap/2}
	return l
}

const (
	closeDisplayLabel = "Close"
	fullscreenLabel   = "Fullscreen"
	fullscreenKey     = "Alt+Enter"
)

// displayChecks is the popup's boxes to tick, from the top.
func (g *Game) displayChecks() []displayControl {
	s := &g.Display
	return []displayControl{
		{label: fullscreenLabel, on: g.window.IsFullscreen(), press: g.toggleFullscreen},
		{label: "Reduce motion", on: s.ReduceMotion, press: func() { s.ReduceMotion = !s.ReduceMotion }},
		// For #287: on is the setting, press turns it over, and why goes.
		{label: "TV sounds", why: notBuilt("TV sounds")},
	}
}

// regions is the popup's controls as the widgets take them. Pressing a slider does
// nothing: widget.Sliding moves it.
func (l displayLayout) regions() widget.Regions {
	var rs widget.Regions
	for _, c := range l.controls {
		switch {
		case !c.enabled():
			rs.AddDisabled(c.rect, c.why)
		case c.value != nil:
			rs.Add(c.rect, c.why, func() {})
		default:
			rs.Add(c.rect, c.why, c.press)
		}
	}
	return rs
}

// sliders is the popup's sliders as the widgets take them, and the settings they
// move, in the same order.
func (l displayLayout) sliders() (sliders []widget.Slider, values []*int) {
	for _, c := range l.controls {
		if c.value != nil {
			sliders, values = append(sliders, c.slider()), append(values, c.value)
		}
	}
	return sliders, values
}

// at is the control at r, if there is one.
func (l displayLayout) at(r image.Rectangle) (displayControl, bool) {
	for _, c := range l.controls {
		if c.rect == r {
			return c, true
		}
	}
	return displayControl{}, false
}
