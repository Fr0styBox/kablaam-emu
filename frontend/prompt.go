package frontend

// This file is the idle TV's prompt: a plate over the snow, in the shared
// frame's material rather than the TV's, so it reads as the app talking
// (docs/design/ui.md, 4.2).

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The prompt's text. There is no ROM browser (#284) and dropping a file does
// nothing (#285) yet, so its button is dim, and it says what works instead.
const (
	promptButton  = "Choose a ROM..."
	promptKey     = "Ctrl+O"
	promptNote    = "Not built yet. To play one now, run:"
	promptCommand = "kablaam game.nes"
)

// platePadding is the space round what is on the plate.
const platePadding = 2 * widget.Unit

// promptLayout is where the prompt's parts go on its plate, from the plate's
// top-left corner.
type promptLayout struct {
	size    image.Point
	button  image.Rectangle
	key     image.Point // the shortcut, against the right edge
	note    image.Point
	command image.Point
}

// layoutPrompt lays the prompt out: the button and its shortcut, then the two
// lines under them.
func layoutPrompt() promptLayout {
	width := func(s string, r widget.Role) int { return int(widget.Width(s, r)) + 1 }
	line := int(widget.Label.LineHeight())
	buttonWidth := widget.ButtonWidth(widget.NoIcon, promptButton)
	keyWidth := width(promptKey, widget.Label)
	inner := max(buttonWidth+2*widget.Unit+keyWidth, width(promptNote, widget.Label), width(promptCommand, widget.Value))

	l := promptLayout{button: image.Rect(platePadding, platePadding, platePadding+buttonWidth, platePadding+line)}
	l.key = image.Pt(platePadding+inner-keyWidth, l.button.Min.Y)
	l.note = image.Pt(platePadding, l.button.Max.Y+widget.Unit)
	l.command = l.note.Add(image.Pt(0, line))
	l.size = image.Pt(inner+2*platePadding, l.command.Y+line+platePadding)
	return l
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

// drawPrompt draws the prompt over picture, the TV's screen.
func (g *Game) drawPrompt(screen *ebiten.Image, picture image.Rectangle) {
	if g.prompt == nil {
		g.prompt = newPrompt()
	}
	size := layoutPrompt().size
	at := placeIn(picture, size)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-widget.TrayShadow, -widget.TrayShadow)
	op.GeoM.Scale(float64(at.Dx())/float64(size.X), float64(at.Dy())/float64(size.Y))
	op.GeoM.Translate(float64(at.Min.X), float64(at.Min.Y))
	op.Filter = ebiten.FilterLinear
	screen.DrawImage(g.prompt, &op)
}

// newPrompt is the prompt drawn at its own size, with room round the plate for
// its shadow. It never changes, so it is drawn once.
func newPrompt() *ebiten.Image {
	l := layoutPrompt()
	shadow := image.Pt(widget.TrayShadow, widget.TrayShadow)
	plate := image.Rectangle{Min: shadow, Max: shadow.Add(l.size)}
	img := ebiten.NewImage(plate.Max.X+shadow.X, plate.Max.Y+shadow.Y)
	widget.Tray(img, plate)
	text := func(s string, r widget.Role, at image.Point, c color.Color) {
		widget.Text(img, s, r, float64(plate.Min.X+at.X), float64(plate.Min.Y+at.Y), c)
	}
	widget.Button(img, l.button.Add(shadow), widget.NoIcon, promptButton, widget.ButtonDisabled)
	text(promptKey, widget.Label, l.key, widget.Dim)
	text(promptNote, widget.Label, l.note, widget.Silk)
	text(promptCommand, widget.Value, l.command, widget.Silk)
	return img
}
