package widget

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// CheckboxSize is how wide and high Checkbox draws its box.
const CheckboxSize = 20

// Checkbox draws a box to tick, CheckboxSize square with its top-left corner at
// at: a key that stays pushed in, with a tick on it, while it is on. state is how
// it is drawn when it is off, or can't be pressed.
func Checkbox(dst *ebiten.Image, at image.Point, on bool, state ButtonState) {
	if on && state == ButtonNormal {
		state = ButtonSelected
	}
	r := image.Rectangle{Max: image.Pt(CheckboxSize, CheckboxSize)}.Add(at)
	state.part().stretch(dst, r)
	if on {
		check(dst, r, state.LabelColour())
	}
}

// check draws a tick mark in the middle of r.
func check(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	const thickness = 2.5
	x, y := float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2
	var p vector.Path
	p.MoveTo(x-5, y)
	p.LineTo(x-1.5, y+3.5)
	p.LineTo(x+5, y-4)
	var op vector.DrawPathOptions
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: thickness, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, &op)
}
