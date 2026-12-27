package frontend

// This file is the plate that says what went wrong, over the top of the picture
// (docs/design/ui.md, 4.11): what happened, what it means, and what can be done
// about it, as buttons. It has the idle TV's prompt's face (prompt.go).

import (
	"errors"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// plate is what the plate says, and its buttons.
type plate struct {
	text     string
	note     string // under the text, smaller; "" for none
	controls []stripControl
}

// plate is the plate to show now, if there is one. A file that was just dropped
// comes before what was wrong already.
func (g *Game) plate() (plate, bool) {
	switch {
	case g.refused != refusal{}:
		return g.refusedPlate(), true
	case g.loadErr != nil:
		return plate{text: rombrowser.LoadError("", g.loadErr), controls: []stripControl{g.chooseControl()}}, true
	case g.debugger.Run.State() == debugger.Stopped && !g.drawer.showing():
		return g.stoppedPlate(), true
	default:
		return plate{}, false
	}
}

// stoppedPlate is the plate for the error that stopped emulation. In the
// Debugger, the state message says it instead.
func (g *Game) stoppedPlate() plate {
	err := g.debugger.Run.Err()
	p := plate{text: "The game stopped: " + err.Error() + "."}
	if op, ok := errors.AsType[*cpu.UnknownOpcodeError](err); ok {
		p.text = fmt.Sprintf("The game stopped: it used an instruction this emulator doesn't run (opcode $%02X at $%04X).", op.Opcode, op.PC)
	}
	open := g.debuggerControl()
	open.label = "Open the Debugger"
	p.controls = []stripControl{g.resetControl(), g.chooseControl(), open}
	for _, c := range p.controls {
		if c.press == nil {
			p.note = c.why.First
			if c.why.Second != "" {
				p.note += " " + c.why.Second
			}
			break // the others are dim for the same reason
		}
	}
	return p
}

// plateLayout is where a plate's parts go on it, from its top-left corner.
type plateLayout struct {
	size     image.Point
	mark     image.Rectangle // the fault mark, down the left of the rest
	text     []textLine
	controls []stripControl
}

// textLine is a line of text on a plate.
type textLine struct {
	text string
	at   image.Point
	role widget.Role
}

// layoutPlate lays p out with its text no wider than width, or than its
// buttons if they are wider.
func layoutPlate(p plate, width int) plateLayout {
	const gap = widget.Unit // between the mark and the text, two buttons, and the text and the buttons
	line := int(widget.Label.LineHeight())
	left, top := platePadding+widget.SpineWidth+gap, platePadding

	l := plateLayout{controls: p.controls}
	x := left
	for i, c := range l.controls {
		w := widget.ButtonWidth(widget.NoIcon, c.label)
		l.controls[i].rect = image.Rect(x, 0, x+w, line)
		x += w + gap
	}
	right := x - gap

	most := float64(max(width-left-platePadding, right-left))
	y := top
	add := func(s string, r widget.Role) {
		for _, t := range widget.Wrap(s, r, most) {
			l.text = append(l.text, textLine{t, image.Pt(left, y), r})
			right = max(right, left+int(widget.Width(t, r))+1)
			y += int(r.LineHeight())
		}
	}
	add(p.text, widget.Label)
	add(p.note, widget.Caption)
	y += gap
	for i := range l.controls {
		l.controls[i].rect = l.controls[i].rect.Add(image.Pt(0, y))
	}
	y += line
	l.mark = image.Rect(platePadding, top, platePadding+widget.SpineWidth, y)
	l.size = image.Pt(right+platePadding, y+platePadding)
	return l
}

// onScreen is where the layout's r is with the plate at at.
func (l plateLayout) onScreen(r, at image.Rectangle) image.Rectangle {
	return widget.MapRect(r, l.size, at)
}

// plateWidth is the widest a plate gets for its text.
const plateWidth = noteWidth + 2*platePadding

// placePlate lays p out over picture, and says where it goes on the screen:
// in the middle at the top of the picture, in from the corners, which the TV's
// frame rounds off.
func placePlate(p plate, picture image.Rectangle) (plateLayout, image.Rectangle) {
	const insets = 12 // how many times the space above it goes into the picture's height
	l := layoutPlate(p, min(plateWidth, picture.Dx()*9/10))
	at := placeIn(picture, l.size)
	top := min(at.Min.Y, picture.Min.Y+picture.Dy()/insets)
	return l, at.Add(image.Pt(0, top-at.Min.Y))
}

// updatePlate runs a tick of the plate on in: its buttons, and Esc to close one
// that can be. The control strip is over it, and a Shot's window takes no input.
func (g *Game) updatePlate(in widget.Input) {
	p, ok := g.plate()
	if !ok || g.browser.Showing() || g.stripMode != stripAuto {
		g.plateHeld = widget.Press{}
		return
	}
	if in.Escape {
		g.refused = refusal{}
	}
	if in.Click && g.onStrip(in.Cursor) {
		return
	}
	l, at := placePlate(p, g.view().Picture)
	var regions widget.Regions
	for _, c := range l.controls {
		if c.press != nil {
			regions.Add(l.onScreen(c.rect, at), widget.Explanation{}, func() { c.press() })
		}
	}
	g.plateHeld.Handle(regions, in)
	if r, ok := regions.At(in.Cursor); ok && in.Click {
		r.Click()
	}
}

// drawPlate draws the plate over picture, if there is one.
func (g *Game) drawPlate(screen *ebiten.Image, picture image.Rectangle) {
	p, ok := g.plate()
	if !ok {
		return
	}
	l, at := placePlate(p, picture)
	shadow := image.Pt(widget.TrayShadow, widget.TrayShadow)
	size := l.size.Add(shadow.Mul(2))
	if g.plateCanvas != nil && g.plateCanvas.Bounds().Size() != size {
		g.plateCanvas.Deallocate()
		g.plateCanvas = nil
	}
	if g.plateCanvas == nil {
		g.plateCanvas = ebiten.NewImage(size.X, size.Y)
	}
	g.plateCanvas.Clear()
	l.draw(g.plateCanvas, shadow, func(c stripControl) widget.ButtonState {
		return g.plateHeld.Look(l.onScreen(c.rect, at), c.state())
	})
	drawPlateImage(screen, g.plateCanvas, l.size, at)
}

// draw draws the plate on dst with its top-left corner at at. look is how each
// button is drawn.
func (l plateLayout) draw(dst *ebiten.Image, at image.Point, look func(stripControl) widget.ButtonState) {
	widget.Tray(dst, image.Rectangle{Max: l.size}.Add(at))
	widget.Fill(dst, l.mark.Add(at), widget.Fault)
	for _, t := range l.text {
		colour := widget.Silk
		if t.role == widget.Caption {
			colour = widget.Dim
		}
		p := t.at.Add(at)
		widget.Text(dst, t.text, t.role, float64(p.X), float64(p.Y), colour)
	}
	for _, c := range l.controls {
		widget.Button(dst, c.rect.Add(at), widget.NoIcon, c.label, look(c))
	}
}
