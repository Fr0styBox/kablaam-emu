package frontend

import (
	"image"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// DisplayPopupAlpha returns how far the Display settings popup has faded in, from
// 0 to 1.
func (g *Game) DisplayPopupAlpha() float32 { return g.displayPopup.alpha() }

// DisplayPopupAt returns where the Display settings popup is on the screen.
func (g *Game) DisplayPopupAt() image.Rectangle { return g.displayPopupAt() }

// DisplayPopupControl is one of the Display settings popup's controls.
type DisplayPopupControl struct {
	Label   string
	Rect    image.Rectangle // in the popup
	Slider  bool
	Value   int  // a slider's
	On      bool // whether it is the choice made, or is ticked
	Enabled bool
}

// DisplayPopupControls returns the popup's controls, in the order Tab takes.
func (g *Game) DisplayPopupControls() []DisplayPopupControl {
	var out []DisplayPopupControl
	for _, c := range g.layoutDisplayPopup().controls {
		d := DisplayPopupControl{Label: c.label, Rect: c.rect, On: c.on, Enabled: c.why == widget.Explanation{}}
		if c.value != nil {
			d.Slider, d.Value = true, *c.value
		}
		out = append(out, d)
	}
	return out
}

// DisplayPopupParts returns where the popup's texts are, by what they say, and
// the popup's size.
func (g *Game) DisplayPopupParts() (map[string]image.Rectangle, image.Point) {
	parts := map[string]image.Rectangle{}
	for _, t := range g.layoutDisplayPopup().texts {
		size := image.Pt(int(widget.Width(t.text, t.role))+1, int(t.role.LineHeight()))
		parts[t.text] = image.Rectangle{Max: size}.Add(t.at)
	}
	return parts, displayPopupSize
}

// DisplayPopupNote returns the line at the popup's foot, and how much room it has.
func (g *Game) DisplayPopupNote() (text string, room int) {
	return g.displayPopup.footLine(), displayPopupContent.Dx()
}

// DisplayPopupFocus returns the label of the popup's control with the focus
// outline round it, or "" for none.
func (g *Game) DisplayPopupFocus() string {
	c, ok := g.displayPopup.focused(g.layoutDisplayPopup())
	if !ok || !g.displayPopup.focus.Visible() {
		return ""
	}
	return c.label
}
