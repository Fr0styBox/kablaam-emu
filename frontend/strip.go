package frontend

// This file is the Console view's control strip: a bar along the window's
// bottom edge that shows when the mouse moves and fades once it stops
// (docs/design/ui.md, 4.2 and 4.5).

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The strip's times, in 60 Hz ticks.
const (
	stripFadeTicks  = 7                      // 120 ms: it fades in or out
	stripStillTicks = ticksPerSecond * 5 / 2 // 2.5 s: how long the mouse is still before it fades
)

// stripHeight is the bar's height: a line of buttons, padded.
const stripHeight = 5 * widget.Unit

// stripMode is whether the strip comes and goes.
type stripMode int

const (
	stripAuto stripMode = iota // with the mouse and keyboard focus
	stripHeld                  // it stays, for a Shot of it
	stripOff                   // it never shows, for any other Shot
)

// strip is the control strip. The zero strip is hidden.
type strip struct {
	cursor image.Point // where the mouse was last tick
	seen   bool        // cursor is set
	screen image.Point // the screen it was on
	open   bool        // whether it is showing or fading in, rather than hidden or fading out
	still  int         // ticks since the mouse moved
	fade   int         // how far it has faded in, up to stripFadeTicks

	focus  widget.Focus // keyboard focus among the controls
	held   widget.Press // the control the mouse is holding down
	byKeys bool         // whether the keyboard pointed at a control last, not the mouse

	layout  stripLayout   // where the controls are; empty while hidden
	note    stripNote     // what the plate over the strip says
	failure stripNote     // what went wrong with the last press, if anything did
	canvas  *ebiten.Image // the strip drawn whole, to be faded; made by the first Draw that shows it
}

// alpha is how far the strip has faded in, from 0 (unseen) to 1.
func (s *strip) alpha() float32 { return float32(s.fade) / stripFadeTicks }

// stripShows reports whether the window has a place for the strip: the TV is
// showing, the trays aren't about to open, and the ROM browser isn't over it.
func (g *Game) stripShows() bool {
	return g.consoleShows() && !g.debuggerInView() && !g.browser.Showing() && g.stripMode != stripOff
}

// updateStrip runs a tick of the strip on in, and hides the mouse pointer with it, so
// neither is over a game being played. Away from the Console view the strip is
// gone at once, and the pointer shows.
func (g *Game) updateStrip(in widget.Input) {
	if !g.stripShows() {
		g.strip = strip{canvas: g.strip.canvas}
		g.setPointerHidden(false)
		return
	}
	s := &g.strip
	in = g.withoutRealInput(in)
	if s.screen != g.screen {
		// The focused control can't be found again by where it was, and the
		// mouse is somewhere else in the window without having moved.
		s.focus.Clear()
		s.seen, s.screen = false, g.screen
	}
	s.layout = layoutStrip(g.screen, g.stripControls())
	seen := s.fade > 0
	s.update(in, g.displayPopup.open, g.Display.ReduceMotion)
	if g.stripMode == stripHeld {
		s.open, s.still, s.fade = true, 0, stripFadeTicks
	}
	g.setPointerHidden(s.fade == 0)
	if s.fade == 0 {
		s.focus.Clear()
		s.held = widget.Press{}
		s.layout, s.note, s.failure = stripLayout{}, stripNote{}, stripNote{}
		return
	}

	in.Cursor = s.layout.fromWindow(in.Cursor)
	if !seen {
		// Nothing could be seen to press, but Tab can start on it.
		in = widget.Input{Cursor: in.Cursor, Tab: in.Tab, Shift: in.Shift}
	}
	regions := s.layout.regions(s.press)
	s.held.Handle(regions, in)
	if in.Click {
		s.failure = stripNote{}
		if r, ok := regions.At(in.Cursor); ok && r.Click != nil {
			r.Click()
		}
	}
	s.focus.Handle(regions, in)
	// A press can change what every control says.
	s.layout = layoutStrip(g.screen, g.stripControls())
	s.note = s.noteAt(in.Cursor)
}

// withoutRealInput is in, or for a Shot only its own presses of Tab: the real
// mouse and keys would change it.
func (g *Game) withoutRealInput(in widget.Input) widget.Input {
	if g.stripMode == stripHeld {
		return widget.Input{Cursor: image.Pt(-1, -1), Tab: in.Tab, Shift: in.Shift}
	}
	return in
}

// noteAt is what the plate says with the mouse at cursor: why the control
// pointed at is dim, or what went wrong with the last press until another
// control is pointed at. The mouse and keyboard focus both point, and the last
// to move wins, but the mouse only while it is on a control.
func (s *strip) noteAt(cursor image.Point) stripNote {
	regions := s.layout.regions(nil)
	r, ok := regions.At(cursor)
	if s.focus.Visible() && (s.byKeys || !ok) {
		r, ok = s.focus.Focused(regions)
	}
	if ok && r.Rect != s.failure.over {
		s.failure = stripNote{}
	}
	if s.failure != (stripNote{}) {
		return s.failure
	}
	return stripNote{r.Explain, r.Rect}
}

// look is how c is drawn this tick.
func (s *strip) look(c stripControl) widget.ButtonState { return s.held.Look(c.rect, c.state()) }

// press presses c, and keeps what went wrong for the plate to say.
func (s *strip) press(c stripControl) {
	s.failure = stripNote{}
	if text := c.press(); text != (widget.Explanation{}) {
		s.failure = stripNote{text, c.rect}
	}
}

// drawStrip draws the strip over the Console view, as far as it has faded in.
func (g *Game) drawStrip(screen *ebiten.Image) {
	s := &g.strip
	if s.fade == 0 {
		return
	}
	size := s.layout.size
	if s.canvas != nil && s.canvas.Bounds().Size() != size {
		s.canvas.Deallocate()
		s.canvas = nil
	}
	if s.canvas == nil {
		s.canvas = ebiten.NewImage(size.X, size.Y)
	}
	s.canvas.Clear()
	s.layout.draw(s.canvas, s.look)
	s.note.draw(s.canvas, s.layout.bar)
	if r, ok := s.focus.Focused(s.layout.regions(nil)); ok && s.focus.Visible() && !g.displayPopup.open {
		widget.FocusRing(s.canvas, r.Rect)
	}

	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(s.layout.window.X)/float64(size.X), float64(s.layout.window.Y)/float64(size.Y))
	op.ColorScale.ScaleAlpha(s.alpha())
	if size != s.layout.window {
		op.Filter = ebiten.FilterLinear
	}
	screen.DrawImage(s.canvas, &op)
}

// setPointerHidden hides the mouse pointer over the window, or shows it, if that is
// a change.
func (g *Game) setPointerHidden(hide bool) {
	if hide != g.pointerHidden {
		g.window.SetPointerHidden(hide)
		g.pointerHidden = hide
	}
}

// update opens and shuts the strip on a tick's input, and moves its fade. A
// click or Tab opens it as moving the mouse does, and it stays open while the
// mouse is on it, or keyboard focus, or while hold is set.
func (s *strip) update(in widget.Input, hold, reduceMotion bool) {
	inWindow := in.Cursor.In(image.Rectangle{Max: s.layout.window})
	moved := inWindow && (in.Click || s.seen && in.Cursor != s.cursor)
	s.cursor, s.seen = in.Cursor, true
	if moved || in.Tab {
		s.byKeys = in.Tab
	}
	switch {
	case moved, in.Tab:
		s.open, s.still = true, 0
	case hold, s.focus.Visible(), s.open && in.Cursor.In(s.layout.onScreen(s.layout.bar)):
		s.still = 0
	default:
		s.still++
	}
	if s.still >= stripStillTicks {
		s.open = false
	}

	step := 1
	if reduceMotion {
		step = stripFadeTicks
	}
	if s.open {
		s.fade = min(s.fade+step, stripFadeTicks)
	} else {
		s.fade = max(s.fade-step, 0)
	}
}
