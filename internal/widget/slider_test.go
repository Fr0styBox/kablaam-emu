package widget_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// sliderPlayer moves two sliders, one above the other, as a panel with them does.
type sliderPlayer struct {
	sliders []widget.Slider
	sliding widget.Sliding
	focus   image.Rectangle
}

// newSliderPlayer has a slider at 50 and one at 20. Each is 112 px wide, so that
// its 12 px thumb has 100 px to move along, one for each value.
func newSliderPlayer() *sliderPlayer {
	return &sliderPlayer{sliders: []widget.Slider{
		{Rect: image.Rect(100, 0, 212, 24), Value: 50},
		{Rect: image.Rect(100, 24, 212, 48), Value: 20},
	}}
}

// do runs a tick with in, and keeps what it moves.
func (p *sliderPlayer) do(in widget.Input) {
	if i, value, ok := p.sliding.Handle(p.sliders, p.focus, in); ok {
		p.sliders[i].Value = value
	}
}

// drag runs a tick with the button held at (x, y).
func (p *sliderPlayer) drag(x, y int) { p.do(widget.Input{Cursor: image.Pt(x, y), Held: true}) }

// click runs the tick the button goes down at (x, y).
func (p *sliderPlayer) click(x, y int) {
	p.do(widget.Input{Cursor: image.Pt(x, y), Click: true, Held: true})
}

// check fails the test unless the sliders have these values.
func (p *sliderPlayer) check(t *testing.T, when string, first, second int) {
	t.Helper()
	if a, b := p.sliders[0].Value, p.sliders[1].Value; a != first || b != second {
		t.Errorf("%s: the sliders are at %d and %d, want %d and %d", when, a, b, first, second)
	}
}

func TestSliderThumbIsWhereItsValueIs(t *testing.T) {
	tests := []struct {
		value int
		want  image.Rectangle
	}{
		{0, image.Rect(100, 2, 112, 22)},
		{50, image.Rect(150, 2, 162, 22)},
		{100, image.Rect(200, 2, 212, 22)},
	}
	for _, tt := range tests {
		s := widget.Slider{Rect: image.Rect(100, 0, 212, 24), Value: tt.value}
		if got := s.Thumb(); got != tt.want {
			t.Errorf("at %d: Thumb() = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestSliderJumpsToAClickOnItsTrack(t *testing.T) {
	p := newSliderPlayer()
	p.click(186, 12) // 80 px past where the thumb's middle is at 0
	p.check(t, "after the click", 80, 20)
}

func TestSliderFollowsADragPastItsEnds(t *testing.T) {
	p := newSliderPlayer()
	p.click(156, 12)
	p.drag(166, 12)
	p.check(t, "10 px along", 60, 20)
	p.drag(176, 40)
	p.check(t, "20 px along, over the other slider", 70, 20)
	p.drag(900, -50)
	p.check(t, "past the right end", 100, 20)
	p.drag(-900, 12)
	p.check(t, "past the left end", 0, 20)

	p.do(widget.Input{Cursor: image.Pt(150, 12)})
	p.drag(180, 12)
	p.check(t, "back over it after letting go", 0, 20)
}

func TestSliderDoesNotJumpWhenItsThumbIsGrabbedOffCentre(t *testing.T) {
	p := newSliderPlayer()
	p.click(152, 12) // 4 px left of the thumb's middle
	p.check(t, "on the click", 50, 20)
	p.drag(153, 12)
	p.check(t, "1 px along", 51, 20)
}

func TestSliderMovesOnTheArrowKeysWhenFocused(t *testing.T) {
	const (
		repeatDelay = 24 // 400 ms
		repeatEvery = 4
	)
	left, right := widget.Input{Left: true}, widget.Input{Right: true}
	p := newSliderPlayer()
	p.do(right)
	p.check(t, "with no focus", 50, 20)

	p.do(widget.Input{})
	p.focus = p.sliders[1].Rect
	p.do(right)
	p.check(t, "on the press", 50, 25)
	for range repeatDelay - 1 {
		p.do(right)
	}
	p.check(t, "a tick before it repeats", 50, 25)
	p.do(right)
	p.check(t, "held for 400 ms", 50, 30)
	for range repeatEvery {
		p.do(right)
	}
	p.check(t, "held for a repeat more", 50, 35)

	p.do(left)
	p.check(t, "turned back", 50, 30)
	p.do(widget.Input{Left: true, Right: true})
	p.check(t, "with both down", 50, 30)

	p.focus = p.sliders[0].Rect
	p.do(left)
	p.check(t, "pressed on the other", 45, 30)
	p.focus = p.sliders[1].Rect
	p.do(left)
	p.check(t, "still held as focus moves on", 45, 30)
}

func TestSliderIgnoresTheArrowKeysWhileDragged(t *testing.T) {
	p := newSliderPlayer()
	p.focus = p.sliders[1].Rect
	p.click(156, 12)
	p.do(widget.Input{Cursor: image.Pt(156, 12), Held: true, Right: true})
	p.check(t, "with Right and a thumb held", 50, 20)
}

func TestSliderArrowKeysStopAtItsEnds(t *testing.T) {
	p := newSliderPlayer()
	p.focus = p.sliders[0].Rect
	p.sliders[0].Value = 98
	p.do(widget.Input{Right: true})
	p.check(t, "right from 98", 100, 20)
	p.sliders[0].Value = 3
	p.do(widget.Input{Left: true})
	p.check(t, "left from 3", 0, 20)
}

func TestSliderDisabledDoesNotMove(t *testing.T) {
	p := newSliderPlayer()
	p.click(156, 12)
	p.sliders[0].Disabled = true
	p.drag(170, 12)
	p.check(t, "disabled in mid-drag", 50, 20)
	p.click(170, 12)
	p.check(t, "clicked", 50, 20)
	p.focus = p.sliders[0].Rect
	p.do(widget.Input{Right: true})
	p.check(t, "with an arrow key", 50, 20)
}

func TestSliderThumbIsDownWhileDragged(t *testing.T) {
	p := newSliderPlayer()
	look := func(want widget.ButtonState) {
		t.Helper()
		if got := p.sliding.Look(p.sliders[0]); got != want {
			t.Errorf("Look() = %v, want %v", got, want)
		}
	}
	look(widget.ButtonNormal)
	p.click(156, 12)
	look(widget.ButtonPressed)
	p.drag(500, 500)
	look(widget.ButtonPressed)
	p.do(widget.Input{})
	look(widget.ButtonNormal)
	p.sliders[0].Disabled = true
	look(widget.ButtonDisabled)
}
