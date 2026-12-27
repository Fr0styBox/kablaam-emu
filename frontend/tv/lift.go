package tv

// This file is the TV lifting away as the Debugger opens the case
// (docs/design/ui.md, 4.7).

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// liftGrowth is how much larger the art has grown once it is gone.
const liftGrowth = 0.06

// Lift is the TV part way to being lifted off the Debugger view.
type Lift struct {
	Amount float64 // from 0, in place, to 1, gone

	// Glass and Picture are where those have got to on their way out of the TV,
	// in place of Place's.
	Glass, Picture image.Rectangle

	// FadePicture fades the picture with the TV, as for snow, which the Debugger
	// view doesn't have. Otherwise it stays, plain once the TV has gone.
	FadePicture bool
}

// settings is s with the effects as far off as the TV is lifted, and none of the
// picture's edge lost once it is gone.
func (l Lift) settings(s Settings) Settings {
	left := func(slider int) int { return int(math.Round(float64(slider) * (1 - l.Amount))) }
	s.Effects, s.Overscan = left(s.Effects), left(s.Overscan)
	return s
}

// art is the art's scale, and where its top-left corner goes, for p's. It grows
// about the middle of its screen.
func (l Lift) art(p Placement) (scale, x, y float64) {
	scale = p.Scale * (1 + liftGrowth*l.Amount)
	middle := opening.Min.Add(opening.Max) // twice the opening's centre
	x = p.X - float64(middle.X)/2*(scale-p.Scale)
	y = p.Y - float64(middle.Y)/2*(scale-p.Scale)
	return scale, x, y
}

// DrawLifting draws what is left of the Console view, part way through l, over
// the Debugger view's background on screen. The rest is as for Draw.
func (t *TV) DrawLifting(screen, picture *ebiten.Image, osd string, s Settings, tick uint64, l Lift) {
	p := Place(screen.Bounds().Size(), s) // the art's, which the picture leaves
	eased := l.settings(s)
	t.receive(picture, osd, eased)

	left := float32(1 - l.Amount)
	dark := room
	for _, c := range []*uint8{&dark.R, &dark.G, &dark.B, &dark.A} { // premultiplied, so alpha scales them all
		*c = uint8(math.Round(float64(*c) * (1 - l.Amount)))
	}
	widget.Fill(screen, screen.Bounds(), dark)

	moved := Placement{Glass: l.Glass, Picture: l.Picture}
	alpha := float32(1)
	if l.FadePicture {
		alpha = left
	}
	t.drawGlass(screen, moved.Glass, levelsFor(moved, eased, tick), alpha)
	if s.Frame == FrameTV {
		scale, x, y := l.art(p)
		t.drawArt(screen, scale, x, y, s, left)
	}
}
