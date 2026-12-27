package widget

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// SliderMax is a slider's highest value; its lowest is 0.
const SliderMax = 100

// How the arrow keys move a slider, in values and 60 Hz ticks.
const (
	sliderStep  = 5
	sliderDelay = 24 // 400 ms: how long a key is held before it repeats
	sliderEvery = 4  // then a step each this many ticks
)

// A slider's shape: the thumb, and the well it runs along.
const (
	thumbWidth  = 12
	thumbHeight = 20
	trackHeight = 6
	trackLine   = 2 // the line in the well, up to the thumb
)

// Slider is a slider at a value from 0 to SliderMax, in Rect: its thumb's edges
// reach Rect's sides at the ends. Disabled is for one that can't act now.
type Slider struct {
	Rect     image.Rectangle
	Value    int
	Disabled bool
}

// travel is how far the thumb moves from 0 to SliderMax, in pixels.
func (s Slider) travel() int { return max(s.Rect.Dx()-thumbWidth, 1) }

// Thumb is where the slider's thumb is.
func (s Slider) Thumb() image.Rectangle {
	x := s.Rect.Min.X + int(math.Round(float64(s.Value*s.travel())/SliderMax))
	y := s.Rect.Min.Y + (s.Rect.Dy()-thumbHeight)/2
	return image.Rect(x, y, x+thumbWidth, y+thumbHeight)
}

// moved is the value dx pixels right of value, as far as the slider goes.
func (s Slider) moved(value, dx int) int {
	return clampSlider(value + int(math.Round(float64(dx*SliderMax)/float64(s.travel()))))
}

// clampSlider is the value nearest v that a slider has.
func clampSlider(v int) int { return min(max(v, 0), SliderMax) }

// Sliding is the slider being moved, among those on a panel: the one whose thumb
// the mouse holds, and how long an arrow key has moved the focused one. The zero
// Sliding is moving none.
type Sliding struct {
	drag  image.Rectangle // where the dragged slider is; empty for none
	from  int             // its value when it was taken hold of
	fromX int             // where the mouse was then

	key      int             // the arrow key held: -1 for Left, 1 for Right, 0 for neither, or both
	keyTicks int             // ticks it has been held
	keyFocus image.Rectangle // what had focus when it went down
}

// Handle runs a tick's input against sliders, as they were when the player last
// saw them. focus is where the control with keyboard focus is, or empty. It
// returns the index of the slider that moved and its new value, and false if none
// did.
//
// A click on a thumb takes hold of it, and one beside it brings it there first.
// It then follows the mouse, off the slider too, until the button is let go. Left
// and Right move the focused slider a step, and repeat while they are held, but
// not while the mouse holds a thumb.
func (h *Sliding) Handle(sliders []Slider, focus image.Rectangle, in Input) (i, value int, ok bool) {
	if i, value, ok = h.dragged(sliders, in); ok || !h.drag.Empty() {
		return i, value, ok
	}
	return h.keyed(sliders, focus, in)
}

// dragged is Handle for the mouse.
func (h *Sliding) dragged(sliders []Slider, in Input) (i, value int, ok bool) {
	if !in.Click && !in.Held {
		h.drag = image.Rectangle{}
	}
	if in.Click {
		h.drag = image.Rectangle{}
		for _, s := range sliders {
			if s.Disabled || !in.Cursor.In(s.Rect) {
				continue
			}
			h.drag, h.from, h.fromX = s.Rect, s.Value, in.Cursor.X
			if !in.Cursor.In(s.Thumb()) {
				h.from = s.moved(0, in.Cursor.X-s.Rect.Min.X-thumbWidth/2)
			}
		}
	}
	for i, s := range sliders {
		if s.Rect != h.drag || s.Rect.Empty() {
			continue
		}
		if s.Disabled {
			h.drag = image.Rectangle{}
			break
		}
		value := s.moved(h.from, in.Cursor.X-h.fromX)
		return i, value, value != s.Value
	}
	return 0, 0, false
}

// keyed is Handle for the arrow keys.
func (h *Sliding) keyed(sliders []Slider, focus image.Rectangle, in Input) (i, value int, ok bool) {
	key := 0
	switch {
	case in.Left == in.Right:
	case in.Left:
		key = -1
	default:
		key = 1
	}
	if key != h.key {
		h.key, h.keyTicks, h.keyFocus = key, 0, focus
	}
	h.keyTicks++
	repeats := h.keyTicks > sliderDelay && (h.keyTicks-sliderDelay-1)%sliderEvery == 0
	// A key still down as focus moves on doesn't move the next slider.
	if key == 0 || focus != h.keyFocus || h.keyTicks > 1 && !repeats {
		return 0, 0, false
	}
	for i, s := range sliders {
		if s.Rect == focus && !s.Disabled {
			value := clampSlider(s.Value + key*sliderStep)
			return i, value, value != s.Value
		}
	}
	return 0, 0, false
}

// Look is how s's thumb looks: pushed in while the mouse holds it.
func (h *Sliding) Look(s Slider) ButtonState {
	switch {
	case s.Disabled:
		return ButtonDisabled
	case s.Rect == h.drag:
		return ButtonPressed
	default:
		return ButtonNormal
	}
}

// Draw draws s, with its thumb in state.
func (s Slider) Draw(dst *ebiten.Image, state ButtonState) {
	thumb := s.Thumb()
	middle := (s.Rect.Min.Y + s.Rect.Max.Y) / 2
	track := image.Rect(s.Rect.Min.X, middle-trackHeight/2, s.Rect.Max.X, middle+trackHeight/2)
	WellPanel(dst, track)
	line := image.Rect(track.Min.X+trackLine, middle-trackLine/2, thumb.Min.X, middle+trackLine/2)
	if !line.Empty() {
		c := Silk
		if s.Disabled {
			c = Dim
		}
		Fill(dst, line, c)
	}
	state.part().stretch(dst, thumb)
}
