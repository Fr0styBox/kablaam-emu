package tv

import (
	"image"
	"math"

	"github.com/seanscott00/kablaam-emu/internal/palette"
)

// The framing (docs/design/ui.md, 4.2). The TV sits framedIn of the way from
// the whole set to a crop on its screen, in both scale and centre. The whole
// set is wholeFit of the largest scale the art fits at, and the crop has the
// opening at cropFit of the largest it fits at.
const (
	framedIn = 1.0 / 3
	wholeFit = 0.97
	cropFit  = 0.86
)

// tuck is how far the glass runs under the frame on each side, in screen
// pixels, so that no gap shows round it.
const tuck = 2

// The shapes, width over height. The NES's pixels are 8 wide to 7 high.
const (
	glassAspect = 4.0 / 3
	nesAspect   = palette.Width * 8.0 / 7 / palette.Height
)

// Placement is where the Console view's parts go on the screen.
type Placement struct {
	Glass   image.Rectangle // the TV's screen, or with no frame the picture's
	Picture image.Rectangle // the part of Glass the picture takes, before any curve

	// The art's scale, and where its top-left corner goes; zero with no frame.
	Scale float64
	X, Y  float64
}

// Place lays out the Console view on a screen of the given size.
func Place(screen image.Point, s Settings) Placement {
	w, h := float64(screen.X), float64(screen.Y)
	if s.Frame == FrameNone {
		aspect := glassAspect
		if s.Shape == NESShape {
			aspect = nesAspect // no black at the sides when there is no glass to fill
		}
		gw, gh := min(w, h*aspect), min(h, w/aspect)
		glass := rect((w-gw)/2, (h-gh)/2, (w+gw)/2, (h+gh)/2)
		return Placement{Glass: glass, Picture: glass}
	}

	fit := func(size image.Point) float64 { return min(w/float64(size.X), h/float64(size.Y)) }
	in := func(whole, crop float64) float64 { return whole + (crop-whole)*framedIn }
	middle := opening.Min.Add(opening.Max) // twice the opening's centre
	p := Placement{Scale: in(fit(artSize)*wholeFit, fit(opening.Size())*cropFit)}
	p.X = w/2 - in(float64(artSize.X), float64(middle.X))/2*p.Scale
	p.Y = h/2 - in(float64(artSize.Y), float64(middle.Y))/2*p.Scale
	p.Glass = rect(
		p.X+float64(opening.Min.X)*p.Scale, p.Y+float64(opening.Min.Y)*p.Scale,
		p.X+float64(opening.Max.X)*p.Scale, p.Y+float64(opening.Max.Y)*p.Scale,
	).Inset(-tuck)
	p.Picture = p.Glass
	if s.Shape == NESShape {
		p.Picture = narrowed(p.Glass, nesAspect)
	}
	return p
}

// narrowed is r cut down at the sides, evenly, to the given aspect, or r if it
// is no wider than that.
func narrowed(r image.Rectangle, aspect float64) image.Rectangle {
	width := min(float64(r.Dx()), float64(r.Dy())*aspect)
	left := float64(r.Min.X) + (float64(r.Dx())-width)/2
	return rect(left, float64(r.Min.Y), left+width, float64(r.Max.Y))
}

// rect is the rectangle with these edges, each to the nearest pixel.
func rect(x0, y0, x1, y1 float64) image.Rectangle {
	round := func(v float64) int { return int(math.Round(v)) }
	return image.Rect(round(x0), round(y0), round(x1), round(y1))
}
