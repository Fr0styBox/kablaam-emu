package widget

import "image"

// Press is the key the mouse is holding down, so that it looks pushed in
// until it is let go. The zero Press is holding nothing.
type Press struct {
	key image.Rectangle // where the key is; empty when none is held
}

// Handle runs a tick's input against regions, as they were when the player
// last saw them: before a click on one changes them. A click takes hold of the
// control under the cursor, if it can be pressed. Releasing the button or
// sliding off lets go, and sliding back doesn't take hold again.
func (p *Press) Handle(regions Regions, in Input) {
	if in.Click {
		*p = Press{}
		if r, ok := regions.At(in.Cursor); ok && r.Click != nil {
			p.key = r.Rect
		}
		return
	}
	if !in.Held || !in.Cursor.In(p.key) {
		*p = Press{}
	}
}

// Look is how the button at r looks, given its state: pressed while it is
// held, even when its click has just disabled it. A selected one is pushed in
// already.
func (p Press) Look(r image.Rectangle, state ButtonState) ButtonState {
	if r == p.key && !r.Empty() && state != ButtonSelected {
		return ButtonPressed
	}
	return state
}
