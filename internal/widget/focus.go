package widget

import "image"

// Focus is keyboard focus (docs/design/ui.md, 2, Shape): which of the
// controls the keyboard acts on, the regions that can be clicked or are
// disabled. Tab moves it through them in the order they were added, and
// Enter or Space presses the focused one. The zero Focus focuses nothing.
//
// Regions are laid out afresh each tick, so Focus keeps where the focused
// region was, and finds it again by that. When it has gone, as a button
// does when the trays lay out something else, focus falls to whatever is
// now at its position among the controls, or the last of them.
type Focus struct {
	rect    image.Rectangle // where the focused region was
	index   int             // its position among the controls
	set     bool
	visible bool // focus came from the keyboard, so its outline shows
}

// controls returns the regions focus moves through, in order: those that
// can be clicked, and those disabled for now.
func controls(regions Regions) Regions {
	var out Regions
	for _, r := range regions {
		if r.Click != nil || r.Disabled {
			out = append(out, r)
		}
	}
	return out
}

// Handle runs a tick's input against regions. A click focuses the control
// under the cursor, or nothing if there is none, without the outline; Tab
// and Shift+Tab move focus, wrapping at either end, and show the outline;
// Esc clears focus. Then Enter or Space presses the focused control, which
// does nothing if it is disabled. It reports whether a control had focus
// to press, so the caller can give an unhandled Enter to a default button.
func (f *Focus) Handle(regions Regions, in Input) bool {
	cs := controls(regions)
	if f.set && len(cs) > 0 {
		f.index = f.position(cs)
	}
	if in.Click {
		f.set, f.visible = false, false
		for i := len(cs) - 1; i >= 0; i-- {
			if in.Cursor.In(cs[i].Rect) {
				f.index, f.set = i, true
				break
			}
		}
	}
	if in.Escape {
		f.set, f.visible = false, false
	}
	if in.Tab && len(cs) > 0 {
		f.move(len(cs), in.Shift)
	}
	if f.set && len(cs) > 0 {
		f.rect = cs[min(f.index, len(cs)-1)].Rect
	}
	r, ok := f.Focused(regions)
	if ok && (in.Enter || in.Space) {
		if r.Click != nil {
			r.Click()
		}
		return true
	}
	return false
}

// move moves focus on one of n controls, or back with back.
func (f *Focus) move(n int, back bool) {
	switch {
	case !f.set && back:
		f.index = n - 1
	case !f.set:
		f.index = 0
	case back:
		f.index = (min(f.index, n-1) + n - 1) % n
	default:
		f.index = (min(f.index, n-1) + 1) % n
	}
	f.set, f.visible = true, true
}

// Clear focuses nothing. Call it when the controls all move at once, as they
// do when the window is resized: the focused one can't be found again by where
// it was, and focus would fall to another.
func (f *Focus) Clear() { f.set, f.visible = false, false }

// Focused returns the focused region among regions, if any.
func (f *Focus) Focused(regions Regions) (Region, bool) {
	cs := controls(regions)
	if !f.set || len(cs) == 0 {
		return Region{}, false
	}
	return cs[f.position(cs)], true
}

// position is where the focused region is among cs, the controls:
// where its rectangle is, or if that has gone, its old position, or the
// last.
func (f *Focus) position(cs Regions) int {
	for i, r := range cs {
		if r.Rect == f.rect {
			return i
		}
	}
	return min(f.index, len(cs)-1)
}

// Visible reports whether focus came from the keyboard, so its outline
// shows. A click focuses without it, as a browser's :focus-visible does.
func (f *Focus) Visible() bool { return f.set && f.visible }
