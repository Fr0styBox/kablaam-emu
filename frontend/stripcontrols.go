package frontend

// This file is what is on the control strip: its controls, why each is dim
// when it can't act, and where they go. strip.go shows and hides it.

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// stripControl is a button on the strip, or text between two of them.
type stripControl struct {
	label  string
	widest string             // the longest label it can have, which its width fits; "" for label
	why    widget.Explanation // why it is dim, when it is

	// press does what the button is for, and returns what to tell the player
	// if that fails, or nothing. It is nil while the button is dim.
	press func() widget.Explanation

	text bool // whether it is text, not a button
	on   bool // whether it is pushed in: what it opens is open

	left bool            // whether it is at the strip's left end, not its right
	gap  int             // the space before it, or after it at the right end
	rect image.Rectangle // where layoutStrip puts it
}

// The space between two buttons, and between two groups of them.
const (
	stripButtonGap = widget.Unit
	stripGroupGap  = 3 * widget.Unit
)

// notBuilt is why a control waits for a later issue.
func notBuilt(name string) widget.Explanation { return because(name, "not built yet") }

// because is why the control called name is dim.
func because(name, why string) widget.Explanation {
	return widget.Explanation{First: name + ": " + why + "."}
}

// stripControls is the strip's controls as the Game stands, from left to right,
// not yet laid out.
func (g *Game) stripControls() []stripControl {
	controls := []stripControl{
		g.chooseControl(),
		g.pauseControl(),
		g.resetControl(),
		g.powerOffControl(),
	}
	controls = append(controls, g.volumeControls()...)
	return append(controls,
		stripControl{label: displayLabel, press: done(g.toggleDisplayPopup), on: g.displayPopup.open, gap: stripButtonGap},
		g.debuggerControl(),
	)
}

// displayLabel is the button the Display settings popup is over.
const displayLabel = "Display"

// able makes c a control that can act, by doing press, unless why has a reason
// that it can't.
func (c stripControl) able(why widget.Explanation, press func() widget.Explanation) stripControl {
	c.why = why
	if why == (widget.Explanation{}) {
		c.press = press
	}
	return c
}

// done makes a press that can't fail of act.
func done(act func()) func() widget.Explanation {
	return func() widget.Explanation {
		act()
		return widget.Explanation{}
	}
}

// consoleBlocked is why the control called name can't act on the Console now:
// there is none, or a Replay is recording what happens to it. The zero
// Explanation is that it can.
func (g *Game) consoleBlocked(name string) widget.Explanation {
	switch {
	case g.cart == nil:
		return because(name, "no ROM loaded")
	case g.Console == nil:
		return because(name, "the power is still coming on")
	default:
		return g.recordingBlocks(name)
	}
}

// recordingBlocks is why the control called name can't act while a Replay
// records, or the zero Explanation if none does.
func (g *Game) recordingBlocks(name string) widget.Explanation {
	if g.recorder == nil {
		return widget.Explanation{}
	}
	why := because(name, "a Replay is recording, and can't reproduce it")
	why.Second = debugger.StopRecordingKey.String() + " stops the recording."
	return why
}

// chooseControl opens the ROM browser.
func (g *Game) chooseControl() stripControl {
	return stripControl{label: "Choose a ROM", left: true}.able(g.recordingBlocks("Choose a ROM"), done(g.openBrowser))
}

// pauseControl pauses, and while paused, resumes. It says Resume when the TV
// says PAUSED.
func (g *Game) pauseControl() stripControl {
	key := " " + debugger.PauseKey.String()
	c := stripControl{label: "Pause" + key, widest: "Resume" + key, left: true, gap: stripGroupGap}
	if g.pausedOSDShows() {
		c.label = "Resume" + key
	}
	why := g.consoleBlocked("Pause")
	if why == (widget.Explanation{}) && g.debugger.Run.State() == debugger.Stopped {
		why = because("Pause", "emulation stopped")
		why.Second = "Reset to run again."
	}
	return c.able(why, done(g.debugger.Run.TogglePause))
}

// resetControl resets the Console, and runs on whether or not it was paused or
// had stopped, as a NES does. The Debugger's Reset pauses instead.
func (g *Game) resetControl() stripControl {
	why := g.consoleBlocked("Reset")
	if why == (widget.Explanation{}) && g.player != nil {
		why = because("Reset", "a Replay is playing, and a reset would desync it")
	}
	return stripControl{label: "Reset", left: true, gap: stripButtonGap}.able(why, done(func() {
		g.debugger.Run.Reset(g.Console)
		g.debugger.Run.Resume()
	}))
}

// powerOffControl takes the power off, as PowerOff does.
func (g *Game) powerOffControl() stripControl {
	var why widget.Explanation
	if g.cart == nil {
		why = because("Power off", "no ROM loaded")
	}
	return stripControl{label: "Power off", left: true, gap: stripButtonGap}.able(why, func() widget.Explanation {
		if err := g.PowerOff(); err != nil {
			text := err.Error()
			return widget.Explanation{
				First:  strings.ToUpper(text[:1]) + text[1:],
				Second: "The recording is lost. Press Power off again to go on without it.",
			}
		}
		return widget.Explanation{}
	})
}

// debuggerControl opens the Debugger.
func (g *Game) debuggerControl() stripControl {
	return stripControl{label: "Debugger " + debugger.ToggleKey.String()}.able(g.recordingBlocks("Debugger"), done(g.ToggleDebugger))
}

// stripLayout is where the controls go. It is laid out on a screen of its own
// size, in the window's proportions: the window's size, or larger where the
// controls need more width, and shrunk to fit.
type stripLayout struct {
	size     image.Point
	window   image.Point // the size it is shrunk to
	bar      image.Rectangle
	controls []stripControl
}

// layoutStrip lays controls out along the bottom of a window of the given size:
// those at the left end from the left, and the rest from the right.
func layoutStrip(window image.Point, controls []stripControl) stripLayout {
	need := 2*widget.Unit + stripGroupGap // the padding, and the least space between the ends
	for i, c := range controls {
		widest := c.widest
		if widest == "" {
			widest = c.label
		}
		controls[i].rect = image.Rect(0, 0, widget.ButtonWidth(widget.NoIcon, widest), int(widget.Label.LineHeight()))
		need += controls[i].rect.Dx() + c.gap
	}
	l := stripLayout{size: window, window: window, controls: controls}
	if window.X < need {
		l.size = image.Pt(need, window.Y*need/window.X)
	}
	l.bar = image.Rect(0, l.size.Y-stripHeight, l.size.X, l.size.Y)

	y := l.bar.Min.Y + widget.Unit
	left := widget.Unit
	for i, c := range controls {
		if c.left {
			controls[i].rect = c.rect.Add(image.Pt(left+c.gap, y))
			left = controls[i].rect.Max.X
		}
	}
	right := l.size.X - widget.Unit
	for i := len(controls) - 1; i >= 0; i-- {
		if c := controls[i]; !c.left {
			controls[i].rect = c.rect.Add(image.Pt(right-c.gap-c.rect.Dx(), y))
			right = controls[i].rect.Min.X
		}
	}
	return l
}

// fromWindow is where the window's point p is in the layout.
func (l stripLayout) fromWindow(p image.Point) image.Point {
	return image.Pt(p.X*l.size.X/l.window.X, p.Y*l.size.Y/l.window.Y)
}

// onScreen is where the layout's r is in the window.
func (l stripLayout) onScreen(r image.Rectangle) image.Rectangle {
	return widget.MapRect(r, l.size, image.Rectangle{Max: l.window})
}

// regions is the controls as the widgets take them, with press for a click on
// one that can act.
func (l stripLayout) regions(press func(stripControl)) widget.Regions {
	var rs widget.Regions
	for _, c := range l.controls {
		switch {
		case c.text: // nothing to point at
		case c.press == nil:
			rs.AddDisabled(c.rect, c.why)
		default:
			rs.Add(c.rect, widget.Explanation{}, func() { press(c) })
		}
	}
	return rs
}

// stripNote is what the plate over the strip says, and the control it is about.
type stripNote struct {
	text widget.Explanation
	over image.Rectangle
}

// noteWidth is the widest the plate's text gets before it wraps.
const noteWidth = 60 * widget.Unit

// draw draws the plate on dst, above the bar and in line with its control, and
// moved in from the window's edge if it has to be. With no text it draws nothing.
func (n stripNote) draw(dst *ebiten.Image, bar image.Rectangle) {
	if n.text == (widget.Explanation{}) {
		return
	}
	most := float64(min(noteWidth, bar.Dx()-4*widget.Unit))
	first := widget.Wrap(n.text.First, widget.Label, most)
	second := widget.Wrap(n.text.Second, widget.Caption, most)
	var width float64
	for _, s := range first {
		width = max(width, widget.Width(s, widget.Label))
	}
	for _, s := range second {
		width = max(width, widget.Width(s, widget.Caption))
	}
	height := float64(len(first))*widget.Label.LineHeight() + float64(len(second))*widget.Caption.LineHeight()
	size := image.Pt(int(width)+1+2*widget.Unit, int(height)+2*widget.Unit)

	x := max(min(n.over.Min.X, bar.Max.X-widget.Unit-size.X), widget.Unit)
	plate := image.Rectangle{Max: size}.Add(image.Pt(x, bar.Min.Y-widget.Unit-size.Y))
	widget.Tray(dst, plate)
	tx, ty := float64(plate.Min.X+widget.Unit), float64(plate.Min.Y+widget.Unit)
	for _, s := range first {
		widget.Text(dst, s, widget.Label, tx, ty, widget.Silk)
		ty += widget.Label.LineHeight()
	}
	for _, s := range second {
		widget.Text(dst, s, widget.Caption, tx, ty, widget.Dim)
		ty += widget.Caption.LineHeight()
	}
}

// state is how c is drawn when the mouse isn't holding it.
func (c stripControl) state() widget.ButtonState {
	if c.press == nil {
		return widget.ButtonDisabled
	}
	if c.on {
		return widget.ButtonSelected
	}
	return widget.ButtonNormal
}

// draw draws the bar and its controls on dst, an image of the layout's size.
// look is how each control is drawn.
func (l stripLayout) draw(dst *ebiten.Image, look func(stripControl) widget.ButtonState) {
	// Only its top edge shows: the others run off the window.
	bar := l.bar.Inset(-widget.TrayEdge)
	bar.Min.Y = l.bar.Min.Y
	widget.Tray(dst, bar)
	for _, c := range l.controls {
		if c.text {
			widget.Text(dst, c.label, widget.Label, float64(c.rect.Min.X+widget.Unit), float64(c.rect.Min.Y), widget.Silk)
			continue
		}
		widget.Button(dst, c.rect, widget.NoIcon, c.label, look(c))
	}
}
