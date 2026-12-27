package widget_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

func TestPress(t *testing.T) {
	key, other, off := image.Rect(0, 0, 40, 24), image.Rect(50, 0, 90, 24), image.Rect(100, 0, 140, 24)
	var regions widget.Regions
	regions.Add(key, widget.Explanation{}, func() {})
	regions.Add(other, widget.Explanation{}, func() {})
	regions.AddDisabled(off, widget.Explanation{})
	on, onOther, onOff := image.Pt(10, 10), image.Pt(60, 10), image.Pt(110, 10)

	click := func(at image.Point) widget.Input { return widget.Input{Cursor: at, Click: true, Held: true} }
	hold := func(at image.Point) widget.Input { return widget.Input{Cursor: at, Held: true} }
	tests := []struct {
		name string
		in   []widget.Input
		rect image.Rectangle
		was  widget.ButtonState
		want widget.ButtonState
	}{
		{"nothing pressed", nil, key, widget.ButtonNormal, widget.ButtonNormal},
		{"goes down at once", []widget.Input{click(on)}, key, widget.ButtonNormal, widget.ButtonPressed},
		{"only the one pressed", []widget.Input{click(on)}, other, widget.ButtonNormal, widget.ButtonNormal},
		{"stays down while held", []widget.Input{click(on), hold(on)}, key, widget.ButtonNormal, widget.ButtonPressed},
		{"stays down though its click disabled it", []widget.Input{click(on), hold(on)}, key, widget.ButtonDisabled, widget.ButtonPressed},
		{"comes up when let go", []widget.Input{click(on), {Cursor: on}}, key, widget.ButtonNormal, widget.ButtonNormal},
		{"comes up when the mouse slides off", []widget.Input{click(on), hold(onOther)}, key, widget.ButtonNormal, widget.ButtonNormal},
		{"stays up when the mouse slides back", []widget.Input{click(on), hold(onOther), hold(on)}, key, widget.ButtonNormal, widget.ButtonNormal},
		{"sliding onto a key isn't a press", []widget.Input{click(on), hold(onOther)}, other, widget.ButtonNormal, widget.ButtonNormal},
		{"a disabled key doesn't go down", []widget.Input{click(onOff), hold(onOff)}, off, widget.ButtonDisabled, widget.ButtonDisabled},
		{"a selected key looks selected", []widget.Input{click(on), hold(on)}, key, widget.ButtonSelected, widget.ButtonSelected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p widget.Press
			for _, in := range tt.in {
				p.Handle(regions, in)
			}
			if got := p.Look(tt.rect, tt.was); got != tt.want {
				t.Errorf("Look = %v, want %v", got, tt.want)
			}
		})
	}
}
