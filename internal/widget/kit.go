package widget

// This file is the bench's kit of parts (docs/design/ui.md, 2, Shape): images
// of modelled trays, wells and controls, which kit/build_kit.py renders, and
// how they are cut and scaled. A part is drawn at its own size, one of its
// pixels to one of the window's. To fill a larger space, its middle is
// stretched (nine-slice) or it is repeated (a texture). Every value and label
// is drawn live on top.

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed kit/*.png
var kitFiles embed.FS

// part is a modelled part: which image it is, and how it is fitted to what it
// draws.
type part struct {
	name   string
	margin int // how far the image reaches outside what it draws: a shadow, or a lip
	cut    int // how far in from the image's edges its corners go; 0 if it is never stretched
}

// How a key is cut: 4 px of shadow, or of the tray, round it, and corners that
// take in its rounded edge.
const (
	keyMargin = 4
	keyCut    = 10
)

// The parts that stretch.
var (
	partTray        = part{name: "module", margin: TrayShadow, cut: 32}
	partWell        = part{name: "well", margin: 1, cut: 7}
	partKeyUp       = part{name: "key-up", margin: keyMargin, cut: keyCut}
	partKeyDown     = part{name: "key-down", margin: keyMargin, cut: keyCut}
	partKeySelected = part{name: "key-selected", margin: keyMargin, cut: keyCut}
	partKeyDisabled = part{name: "key-disabled", margin: keyMargin, cut: keyCut}
	partKeyHeld     = part{name: "key-held", margin: keyMargin, cut: keyCut}
)

// The parts that are always one size.
var (
	partRoundUp   = part{name: "round-up"}
	partRoundHeld = part{name: "round-held"}
	partLEDLit    = part{name: "led-lit"}
	partLEDUnlit  = part{name: "led-unlit"}
)

// partTexture is the grain of a tray's face, which repeats.
var partTexture = part{name: "powder"}

// textureSize is a texture's width and height.
const textureSize = 256

// decode reads p's image from the files built into the program.
func (p part) decode() *image.NRGBA {
	f, err := kitFiles.Open("kit/" + p.name + ".png")
	if err != nil {
		panic("widget: " + err.Error()) // the build embeds it
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		panic("widget: " + p.name + ".png: " + err.Error())
	}
	img := image.NewNRGBA(src.Bounds())
	draw.Draw(img, img.Rect, src, src.Bounds().Min, draw.Src)
	return img
}

// partImages is each part's image on the GPU, made the first time it is drawn.
var partImages = map[string]*ebiten.Image{}

// image is p's image, to draw.
func (p part) image() *ebiten.Image {
	img := partImages[p.name]
	if img == nil {
		img = ebiten.NewImageFromImage(p.decode())
		partImages[p.name] = img
	}
	return img
}

// slice is a piece of a part, and where it is drawn, stretched to fit.
type slice struct{ from, to image.Rectangle }

// nineSlice cuts a part of the given size in nine, cut pixels in from its
// edges, to fill to. The corners keep their size, and what lies between them
// stretches. Where to has no room for the corners, they meet in its middle.
func nineSlice(size image.Point, cut int, to image.Rectangle) []slice {
	cx, cy := min(cut, to.Dx()/2), min(cut, to.Dy()/2)
	fromX, fromY := [4]int{0, cx, size.X - cx, size.X}, [4]int{0, cy, size.Y - cy, size.Y}
	toX := [4]int{to.Min.X, to.Min.X + cx, to.Max.X - cx, to.Max.X}
	toY := [4]int{to.Min.Y, to.Min.Y + cy, to.Max.Y - cy, to.Max.Y}
	var out []slice
	for row := range 3 {
		for col := range 3 {
			s := slice{
				from: image.Rect(fromX[col], fromY[row], fromX[col+1], fromY[row+1]),
				to:   image.Rect(toX[col], toY[row], toX[col+1], toY[row+1]),
			}
			if !s.to.Empty() {
				out = append(out, s)
			}
		}
	}
	return out
}

// stretch draws p round r: its margin outside r, and the rest stretched to
// fill it.
func (p part) stretch(dst *ebiten.Image, r image.Rectangle) {
	if r.Empty() {
		return
	}
	img := p.image()
	for _, s := range nineSlice(img.Bounds().Size(), p.cut, r.Inset(-p.margin)) {
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(float64(s.to.Dx())/float64(s.from.Dx()), float64(s.to.Dy())/float64(s.from.Dy()))
		op.GeoM.Translate(float64(s.to.Min.X), float64(s.to.Min.Y))
		dst.DrawImage(img.SubImage(s.from).(*ebiten.Image), &op)
	}
}

// stamp draws p at its own size, centred on c.
func (p part) stamp(dst *ebiten.Image, c image.Point) {
	img := p.image()
	at := c.Sub(img.Bounds().Size().Div(2))
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	dst.DrawImage(img, &op)
}

// tiles is where a square part of the given size goes, again and again, to
// cover r from its top-left corner.
func tiles(size int, r image.Rectangle) []image.Point {
	var out []image.Point
	for y := r.Min.Y; y < r.Max.Y; y += size {
		for x := r.Min.X; x < r.Max.X; x += size {
			out = append(out, image.Pt(x, y))
		}
	}
	return out
}

// repeat draws p, a texture, again and again over r. It starts from r's own
// corner, so the grain moves with what it is on.
func (p part) repeat(dst *ebiten.Image, r image.Rectangle) {
	clip := dst.SubImage(r).(*ebiten.Image)
	for _, at := range tiles(textureSize, r) {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(at.X), float64(at.Y))
		clip.DrawImage(p.image(), &op)
	}
}

// A tray's edge, in window pixels.
const (
	TrayShadow = 16 // how far its shadow reaches outside it
	TrayEdge   = 8  // how far in its rounded edge and corners come
)

// textureInset is how far in from a tray's edge its texture starts: on its
// face, past the edge's curve.
const textureInset = 6

// Tray draws a tray's body over r: a raised instrument with a textured face,
// and its shadow round it. A side that should run off the window is put
// TrayEdge outside it.
func Tray(dst *ebiten.Image, r image.Rectangle) {
	Shadow(dst, r)
	partTexture.repeat(dst, r.Inset(textureInset))
}

// Shadow draws the shadow round a tray at r. The part it is drawn from has the
// tray's body in it, without its texture, for TrayBody to cover.
func Shadow(dst *ebiten.Image, r image.Rectangle) { partTray.stretch(dst, r) }

// TrayBody draws a tray's body as Tray does, without the shadow outside r.
func TrayBody(dst *ebiten.Image, r image.Rectangle) { Tray(dst.SubImage(r).(*ebiten.Image), r) }

// WellPanel draws a well that fills r, sunk into the surface: for a value, or
// lines of them.
func WellPanel(dst *ebiten.Image, r image.Rectangle) { partWell.stretch(dst, r) }

// Recess sinks an image into the surface. Call it before drawing the image
// over r.
func Recess(dst *ebiten.Image, r image.Rectangle) { WellPanel(dst, r.Inset(-1)) }

// The groove a divider or an inlay is cut into: dark, with a lip that catches
// the light on its lower right.
var (
	grooveColour = hex(0x192127)
	lipColour    = hex(0x46555F)
)

// inlay draws a strip of a channel's colour, let into the surface.
func inlay(dst *ebiten.Image, r image.Rectangle, ch color.RGBA) {
	Fill(dst, r.Inset(-1), grooveColour)
	Fill(dst, image.Rect(r.Min.X, r.Max.Y, r.Max.X+1, r.Max.Y+1), lipColour)
	Fill(dst, r, ch)
}

// PadButton draws one of a controller's buttons in r, lit in ch4 while it is
// held: a round one, such as A, or a square or long one.
func PadButton(dst *ebiten.Image, r image.Rectangle, round, held bool) {
	switch {
	case round && held:
		partRoundHeld.stamp(dst, r.Min.Add(r.Max).Div(2))
	case round:
		partRoundUp.stamp(dst, r.Min.Add(r.Max).Div(2))
	case held:
		partKeyHeld.stretch(dst, r)
	default:
		partKeyUp.stretch(dst, r)
	}
}
