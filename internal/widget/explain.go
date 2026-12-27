package widget

import "image"

// Input is the mouse and keyboard for one tick, as the widgets need it.
// Cursor is in the same coordinates the widgets are drawn in. Held, Shift, Left
// and Right are true while their button or key is down, Chars holds the characters
// typed this tick, and each other field is true on the tick its button or
// key went down.
type Input struct {
	Cursor     image.Point
	Click      bool // the left button
	Held       bool // the left button too, for as long as it is down
	RightClick bool // the right button: pins the explain line
	Escape     bool // Esc: unpins it, and clears keyboard focus

	Tab       bool // moves keyboard focus on, or back with Shift
	Shift     bool
	Enter     bool // presses the focused control
	Space     bool // presses the focused control too
	Backspace bool // deletes the last character in a text field
	Left      bool // moves the focused slider down, for as long as the key is down
	Right     bool // the same, up
	Chars     []rune
}

// Explanation is one explain line: a first sentence in a label, and a
// second in a caption under it. The zero Explanation explains nothing.
type Explanation struct {
	First, Second string
}

// Region is a part of a tray the mouse can point at: what it explains, and
// what a click on it does. Either may be empty. Disabled marks a control
// that can't be pressed now: it has no Click, but still takes keyboard
// focus, so focus stays on a button that turns itself off.
type Region struct {
	Rect     image.Rectangle
	Explain  Explanation
	Click    func()
	Disabled bool
}

// Regions are the regions drawn last frame, in the order they were drawn.
type Regions []Region

// Add adds a region on top of those already added.
func (rs *Regions) Add(r image.Rectangle, explain Explanation, click func()) {
	*rs = append(*rs, Region{Rect: r, Explain: explain, Click: click})
}

// AddDisabled adds a control that can't be pressed now on top of those
// already added. Its explanation should say why.
func (rs *Regions) AddDisabled(r image.Rectangle, explain Explanation) {
	*rs = append(*rs, Region{Rect: r, Explain: explain, Disabled: true})
}

// At returns the region under p: the last added, since it was drawn on top.
func (rs Regions) At(p image.Point) (Region, bool) {
	for i := len(rs) - 1; i >= 0; i-- {
		if p.In(rs[i].Rect) {
			return rs[i], true
		}
	}
	return Region{}, false
}

// ExplainLine is a tray's explain line: what the thing the mouse is over is,
// or what was pinned. Hint is what it shows over nothing. The zero
// ExplainLine shows an empty Hint.
type ExplainLine struct {
	Hint   Explanation
	hover  Explanation
	pinned Explanation
}

// Handle runs a tick's input against regions: a click runs the click of the
// region under the cursor, hovering explains it, and a right-click pins its
// explanation. A right-click on what explains nothing, or Esc, unpins.
func (l *ExplainLine) Handle(regions Regions, in Input) {
	r, _ := regions.At(in.Cursor)
	l.hover = r.Explain
	if in.Click && r.Click != nil {
		r.Click()
	}
	if in.RightClick {
		l.pinned = r.Explain
	}
	if in.Escape {
		l.pinned = Explanation{}
	}
}

// Shown is what the line shows, and whether it is pinned: the pin, or what
// the mouse is over, or the hint.
func (l *ExplainLine) Shown() (Explanation, bool) {
	switch {
	case l.pinned != Explanation{}:
		return l.pinned, true
	case l.hover != Explanation{}:
		return l.hover, false
	default:
		return l.Hint, false
	}
}
