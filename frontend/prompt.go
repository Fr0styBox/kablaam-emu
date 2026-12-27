package frontend

// This file is the prompt to choose a ROM: a plate over the idle TV's snow, in
// the shared frame's material rather than the TV's, so it reads as the app
// talking (docs/design/ui.md, 4.2). In the Debugger it is in the picture's empty
// well, and adds what a ROM chosen there does (4.10).

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The prompt's text.
const (
	promptLead  = "Drop a ROM here, or"
	promptLabel = "Choose a ROM..."
	promptKey   = "Ctrl+O"
)

// promptNote is what the prompt adds in the Debugger, a line at a time.
var promptNote = [...]string{"It will power on and halt before its", "first instruction."}

// platePadding is the space round what is on the plate.
const platePadding = 2 * widget.Unit

// promptLayout is where the prompt's parts go on its plate, from the plate's
// top-left corner.
type promptLayout struct {
	size   image.Point
	lead   image.Point // the line above the button
	button image.Rectangle
	key    image.Point // the shortcut, after the button
	note   []textLine  // in the Debugger, that the ROM will halt
}

// layoutPrompt lays the prompt out: a line of text, then under it the button and
// its shortcut, and under those, if halts is set, that the ROM will halt.
func layoutPrompt(halts bool) promptLayout {
	line := int(widget.Label.LineHeight())
	buttonWidth := widget.ButtonWidth(widget.NoIcon, promptLabel)
	keyWidth := int(widget.Width(promptKey, widget.Label)) + 1

	leadWidth := int(widget.Width(promptLead, widget.Label)) + 1

	l := promptLayout{lead: image.Pt(platePadding, platePadding)}
	top := l.lead.Y + line + widget.Unit
	l.button = image.Rect(platePadding, top, platePadding+buttonWidth, top+line)
	l.key = image.Pt(l.button.Max.X+2*widget.Unit, l.button.Min.Y)
	right, bottom := max(l.key.X+keyWidth, l.lead.X+leadWidth), l.button.Max.Y
	if halts {
		bottom += widget.Unit
		for _, text := range promptNote {
			l.note = append(l.note, textLine{text, image.Pt(platePadding, bottom), widget.Label})
			right = max(right, platePadding+int(widget.Width(text, widget.Label))+1)
			bottom += line
		}
	}
	l.size = image.Pt(right, bottom).Add(image.Pt(platePadding, platePadding))
	return l
}

// promptHalts reports whether the prompt says that the ROM will halt at power-on:
// while the Debugger is open or opening, and until it has faded out.
func (g *Game) promptHalts() bool { return g.drawer.open || g.crossfading() }

// promptButton is where the prompt's button is on the screen.
func (g *Game) promptButton() image.Rectangle {
	l := layoutPrompt(g.promptHalts())
	return widget.MapRect(l.button, l.size, placeIn(g.view().Picture, l.size))
}

// updatePrompt opens the ROM browser on a click on the prompt's button, unless
// the control strip is over it. A Shot's window takes no clicks.
func (g *Game) updatePrompt(in widget.Input) {
	if !in.Click || !g.promptShows() || g.stripMode != stripAuto {
		return
	}
	if in.Cursor.In(g.promptButton()) && !g.onStrip(in.Cursor) {
		g.openBrowser()
	}
}

// onStrip reports whether cursor is on the control strip, which is over
// whatever else is there.
func (g *Game) onStrip(cursor image.Point) bool {
	return g.strip.fade > 0 && cursor.In(g.strip.layout.onScreen(g.strip.layout.bar))
}

// placeIn is where a plate of the given size goes over picture: in the middle,
// at its own size, or shrunk to leave a twentieth of the picture each side.
func placeIn(picture image.Rectangle, size image.Point) image.Rectangle {
	const share = 0.9 // the most of the picture's width or height it takes
	scale := min(1,
		share*float64(picture.Dx())/float64(size.X),
		share*float64(picture.Dy())/float64(size.Y))
	size = image.Pt(along(0, size.X, scale), along(0, size.Y, scale))
	at := picture.Min.Add(picture.Size().Sub(size).Div(2))
	return image.Rectangle{Min: at, Max: at.Add(size)}
}

// drawPrompt draws the prompt over picture, with its note if halts is set.
func (g *Game) drawPrompt(screen *ebiten.Image, picture image.Rectangle, halts bool) {
	prompt := &g.prompt
	if halts {
		prompt = &g.haltPrompt
	}
	if *prompt == nil {
		*prompt = newPrompt(halts)
	}
	size := layoutPrompt(halts).size
	drawPlateImage(screen, *prompt, size, placeIn(picture, size))
}

// drawPlateImage draws plate, an image of a plate of the given size with room
// round it for its shadow, over at.
func drawPlateImage(screen, plate *ebiten.Image, size image.Point, at image.Rectangle) {
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-widget.TrayShadow, -widget.TrayShadow)
	op.GeoM.Scale(float64(at.Dx())/float64(size.X), float64(at.Dy())/float64(size.Y))
	op.GeoM.Translate(float64(at.Min.X), float64(at.Min.Y))
	op.Filter = ebiten.FilterLinear
	screen.DrawImage(plate, &op)
}

// newPrompt is the prompt drawn at its own size, with room round the plate for
// its shadow. It never changes, so it is drawn once.
func newPrompt(halts bool) *ebiten.Image {
	l := layoutPrompt(halts)
	shadow := image.Pt(widget.TrayShadow, widget.TrayShadow)
	plate := image.Rectangle{Min: shadow, Max: shadow.Add(l.size)}
	img := ebiten.NewImage(plate.Max.X+shadow.X, plate.Max.Y+shadow.Y)
	widget.Tray(img, plate)
	lead := l.lead.Add(shadow)
	widget.Text(img, promptLead, widget.Label, float64(lead.X), float64(lead.Y), widget.Silk)
	widget.Button(img, l.button.Add(shadow), widget.NoIcon, promptLabel, widget.ButtonNormal)
	key := l.key.Add(shadow)
	widget.Text(img, promptKey, widget.Label, float64(key.X), float64(key.Y), widget.Dim)
	for _, n := range l.note {
		at := n.at.Add(shadow)
		widget.Text(img, n.text, n.role, float64(at.X), float64(at.Y), widget.Dim)
	}
	return img
}
