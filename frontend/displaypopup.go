package frontend

// This file is the Display settings popup, over the control strip's Display button
// (docs/design/ui.md, 4.6): what opens and shuts it, its input, and drawing it.
// displaycontrols.go has what is on it.

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// displayPopup is the Display settings popup. The zero displayPopup is shut.
type displayPopup struct {
	open bool // whether it is showing or fading in, rather than gone or fading out
	fade int  // how far it has faded in, up to stripFadeTicks

	focus   widget.Focus   // keyboard focus among its controls
	held    widget.Press   // the control the mouse is holding down
	sliding widget.Sliding // the slider being moved
	cursor  image.Point    // where the mouse was last tick
	byKeys  bool           // whether the keyboard pointed at a control last, not the mouse
	pointed displayControl // the control pointed at last tick, or none

	canvas *ebiten.Image // the popup drawn whole, to be faded; made by the first Draw that shows it
}

// alpha is how far the popup has faded in, from 0 (unseen) to 1.
func (p *displayPopup) alpha() float32 { return float32(p.fade) / stripFadeTicks }

// toggleDisplayPopup opens the popup, or shuts it. Opened from the keyboard, it
// has focus on its first control.
func (g *Game) toggleDisplayPopup() {
	p := &g.displayPopup
	if p.open {
		g.closeDisplayPopup()
		return
	}
	*p = displayPopup{open: true, fade: p.fade, cursor: g.strip.cursor, canvas: p.canvas}
	if g.strip.held == (widget.Press{}) { // the mouse would be holding the button
		p.focus.Handle(g.layoutDisplayPopup().regions(), widget.Input{Tab: true})
		p.byKeys = true
	}
}

// closeDisplayPopup shuts the popup.
func (g *Game) closeDisplayPopup() { g.displayPopup.open = false }

// displayPopupAt is where the popup is on the screen: centred over the strip's
// Display button, moved in from the window's edge if it has to be, and shrunk
// where the window has no room for its own size.
func (g *Game) displayPopupAt() image.Rectangle {
	l := g.strip.layout
	if l.window == (image.Point{}) {
		return image.Rectangle{}
	}
	bar := l.onScreen(l.bar)
	gap := max(widget.Unit*l.window.X/l.size.X, 1) // shrunk with the strip
	size := displayPopupSize
	scale := min(1,
		float64(bar.Min.Y-2*gap)/float64(size.Y),
		float64(bar.Dx()-2*gap)/float64(size.X))
	size = image.Pt(along(0, size.X, scale), along(0, size.Y, scale))

	x := 0
	for _, c := range l.controls {
		if c.label == displayLabel {
			button := l.onScreen(c.rect)
			x = (button.Min.X + button.Max.X - size.X) / 2
		}
	}
	x = max(min(x, bar.Max.X-gap-size.X), gap)
	return image.Rectangle{Max: size}.Add(image.Pt(x, bar.Min.Y-gap-size.Y))
}

// updateDisplayPopup runs a tick of the popup on in, and returns the input it
// leaves for the prompt and the strip. Open, it has the keyboard, and the mouse
// but for the strip's buttons; a click on the TV shuts it. Away from the strip it
// is gone at once.
func (g *Game) updateDisplayPopup(in widget.Input) widget.Input {
	p := &g.displayPopup
	if !g.stripShows() {
		*p = displayPopup{canvas: p.canvas}
		return in
	}
	left := in
	if p.open && p.fade > 0 {
		left = g.useDisplayPopup(g.withoutRealInput(in))
	}

	step := 1
	if g.Display.ReduceMotion {
		step = stripFadeTicks
	}
	if p.open {
		p.fade = min(p.fade+step, stripFadeTicks)
	} else {
		p.fade = max(p.fade-step, 0)
	}
	return left
}

// useDisplayPopup is updateDisplayPopup's input, with the popup open.
func (g *Game) useDisplayPopup(in widget.Input) widget.Input {
	p := &g.displayPopup
	left := widget.Input{Cursor: in.Cursor}
	at, bar := g.displayPopupAt(), g.strip.layout.onScreen(g.strip.layout.bar)
	onStrip := in.Cursor.In(bar)
	if in.Escape || in.Click && !onStrip && !in.Cursor.In(at) {
		g.closeDisplayPopup()
		return left
	}
	if onStrip {
		left.Click, left.Held = in.Click, in.Held
	}

	if in.Tab || in.Cursor != p.cursor || in.Click {
		p.byKeys = in.Tab
	}
	p.cursor = in.Cursor
	in.Cursor = in.Cursor.Sub(at.Min)
	in.Cursor.X = in.Cursor.X * displayPopupSize.X / at.Dx()
	in.Cursor.Y = in.Cursor.Y * displayPopupSize.Y / at.Dy()

	l := g.layoutDisplayPopup()
	regions := l.regions()
	p.held.Handle(regions, in)
	if r, ok := regions.At(in.Cursor); ok && in.Click && r.Click != nil {
		r.Click()
	}
	p.focus.Handle(regions, in)
	focused, _ := p.focused(l)
	sliders, values := l.sliders()
	if i, value, ok := p.sliding.Handle(sliders, focused.rect, in); ok {
		*values[i] = value
	}

	l = g.layoutDisplayPopup() // a press can change what every control says
	pointed, onOne := displayControl{}, false
	if r, ok := l.regions().At(in.Cursor); ok {
		pointed, onOne = l.at(r.Rect)
	}
	if p.focus.Visible() && (p.byKeys || !onOne) {
		pointed, _ = p.focused(l)
	}
	p.pointed = pointed
	return left
}

// focused is the control in l with keyboard focus, if any.
func (p *displayPopup) focused(l displayLayout) (displayControl, bool) {
	r, ok := p.focus.Focused(l.regions())
	if !ok {
		return displayControl{}, false
	}
	return l.at(r.Rect)
}

// footLine is the line at the popup's foot: why the control pointed at is dim, or
// the keys that do something now.
func (p *displayPopup) footLine() string {
	switch {
	case !p.pointed.enabled():
		return p.pointed.why.First
	case p.focus.Visible() && p.pointed.value != nil:
		return "Left/Right to move it.   Esc closes."
	default:
		return "Esc closes."
	}
}

// drawDisplayPopup draws the popup over the Console view, as far as it has faded
// in.
func (g *Game) drawDisplayPopup(screen *ebiten.Image) {
	p := &g.displayPopup
	at := g.displayPopupAt()
	if p.fade == 0 || at.Empty() {
		return
	}
	plate := image.Rectangle{Max: displayPopupSize}
	if p.canvas == nil {
		// With room round the plate for its shadow, as the prompt has.
		p.canvas = ebiten.NewImageWithOptions(plate.Inset(-widget.TrayShadow), nil)
	}
	p.canvas.Clear()
	g.drawDisplayPlate(p.canvas, plate)

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-widget.TrayShadow, -widget.TrayShadow)
	op.GeoM.Scale(float64(at.Dx())/float64(plate.Dx()), float64(at.Dy())/float64(plate.Dy()))
	op.GeoM.Translate(float64(at.Min.X), float64(at.Min.Y))
	op.ColorScale.ScaleAlpha(p.alpha())
	if at.Size() != plate.Size() {
		op.Filter = ebiten.FilterLinear
	}
	screen.DrawImage(p.canvas, &op)
}

// drawDisplayPlate draws the popup whole on dst, over plate, at its own size.
func (g *Game) drawDisplayPlate(dst *ebiten.Image, plate image.Rectangle) {
	p := &g.displayPopup
	l := g.layoutDisplayPopup()
	widget.Tray(dst, plate)
	for _, t := range l.texts {
		colour := widget.Silk
		if t.dim {
			colour = widget.Dim
		}
		widget.Text(dst, t.text, t.role, float64(t.at.X), float64(t.at.Y), colour)
	}
	for _, y := range l.grooves {
		widget.HRule(dst, plate.Min.X, plate.Max.X, y)
	}
	for _, c := range l.controls {
		p.drawControl(dst, c)
	}
	widget.Text(dst, p.footLine(), widget.Label, float64(displayPopupContent.Min.X), float64(displayFootY), widget.Dim)
	if c, ok := p.focused(l); ok && p.focus.Visible() {
		widget.FocusRing(dst, c.rect)
	}
}

// drawControl draws c on dst.
func (p *displayPopup) drawControl(dst *ebiten.Image, c displayControl) {
	state, colour := widget.ButtonNormal, widget.Silk
	if !c.enabled() {
		state, colour = widget.ButtonDisabled, widget.Dim
	}
	y := float64(c.rect.Min.Y)
	switch {
	case c.value != nil:
		s := c.slider()
		s.Draw(dst, p.sliding.Look(s))
		widget.TextRight(dst, strconv.Itoa(*c.value), widget.Value, float64(displayPopupContent.Max.X), y, colour)
	case c.check:
		widget.Text(dst, c.label, widget.Label, float64(c.rect.Min.X), y, colour)
		box := image.Pt(c.rect.Max.X-widget.CheckboxSize, c.rect.Min.Y+(c.rect.Dy()-widget.CheckboxSize)/2)
		widget.Checkbox(dst, box, c.on, p.held.Look(c.rect, state))
	default:
		if c.on {
			state = widget.ButtonSelected
		}
		widget.Button(dst, c.rect, widget.NoIcon, c.label, p.held.Look(c.rect, state))
	}
}
