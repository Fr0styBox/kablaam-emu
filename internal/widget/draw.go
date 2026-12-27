package widget

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Fill fills r with c.
func Fill(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}

// MapRect is where r, in a layout of the given size, is on the screen once the
// layout is stretched or shrunk over at.
func MapRect(r image.Rectangle, size image.Point, at image.Rectangle) image.Rectangle {
	point := func(p image.Point) image.Point {
		return at.Min.Add(image.Pt(p.X*at.Dx()/size.X, p.Y*at.Dy()/size.Y))
	}
	return image.Rectangle{Min: point(r.Min), Max: point(r.Max)}
}

// HRule draws a 1 px rule across from x0 to x1 at y.
func HRule(dst *ebiten.Image, x0, x1, y int) {
	Fill(dst, image.Rect(x0, y, x1, y+1), Rule)
}

// Outline draws a 1 px outline just inside r, such as a highlight's in a
// memory view.
func Outline(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	Fill(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c)     // top
	Fill(dst, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c)     // bottom
	Fill(dst, image.Rect(r.Min.X, r.Min.Y+1, r.Min.X+1, r.Max.Y-1), c) // left
	Fill(dst, image.Rect(r.Max.X-1, r.Min.Y+1, r.Max.X, r.Max.Y-1), c) // right
}

// Spine draws a tray's channel spine down its left edge, and returns the
// rest of the tray.
func Spine(dst *ebiten.Image, tray image.Rectangle, ch color.RGBA) image.Rectangle {
	Fill(dst, image.Rect(tray.Min.X, tray.Min.Y, tray.Min.X+SpineWidth, tray.Max.Y), ch)
	tray.Min.X += SpineWidth
	return tray
}

// PanelName draws a panel's name at (x, y), with its channel's tick before
// it.
func PanelName(dst *ebiten.Image, x, y int, name string, ch color.RGBA) {
	Fill(dst, image.Rect(x, y+Unit, x+Unit, y+2*Unit), ch)
	Text(dst, name, Label, float64(x+2*Unit), float64(y), Silk)
}

// Icon is a mark a button can draw before its label, for the run controls.
type Icon int

const (
	NoIcon    Icon = iota
	IconRun        // ▶
	IconPause      // two bars, ‖
)

// The icons' size, and the gap between an icon and its label.
const (
	iconWidth      = 10
	iconHalfHeight = 6
	iconGap        = 6
	pauseBar       = 3 // the width of each of ‖'s bars
)

// ButtonWidth is how wide Button draws icon and label: the label, after the
// icon if there is one, with a unit of padding each side.
func ButtonWidth(icon Icon, label string) int {
	w := int(Width(label, Label)+0.5) + 2*Unit
	if icon != NoIcon {
		w += iconWidth + iconGap
	}
	return w
}

// ButtonState is how a button looks.
type ButtonState int

const (
	ButtonNormal   ButtonState = iota // a rule outline and silk label
	ButtonSelected                    // pressed or selected: filled silk, bezel label
	ButtonDisabled                    // can't be pressed now: a dim label
	ButtonPressed                     // pressed in and staying in: the outline thickened inward
)

// pressedOutline is how wide a pressed button's outline is. It grows inward
// from the usual 1 px, so the button stays the same size.
const pressedOutline = 3

// Button draws a thing you press in r, in state: rounded corners and a rule
// outline, or filled silk when selected, and icon, if any, before label.
func Button(dst *ebiten.Image, r image.Rectangle, icon Icon, label string, state ButtonState) {
	width := float32(1)
	if state == ButtonPressed {
		width = pressedOutline
	}
	// Half the stroke's width in, so it covers whole pixels just inside r.
	path := roundedRect(float32(r.Min.X)+width/2, float32(r.Min.Y)+width/2, float32(r.Dx())-width, float32(r.Dy())-width, Radius)
	var op vector.DrawPathOptions
	op.AntiAlias = true
	fg := Silk
	if state == ButtonSelected {
		op.ColorScale.ScaleWithColor(Silk)
		vector.FillPath(dst, path, nil, &op)
		fg = Bezel
	} else {
		op.ColorScale.ScaleWithColor(Rule)
		vector.StrokePath(dst, path, &vector.StrokeOptions{Width: width}, &op)
		if state == ButtonDisabled {
			fg = Dim
		}
	}
	x := r.Min.X + Unit
	if icon != NoIcon {
		mid := (r.Min.Y + r.Max.Y) / 2
		mark := image.Rect(x, mid-iconHalfHeight, x+iconWidth, mid+iconHalfHeight)
		switch icon {
		case IconRun:
			Arrow(dst, mark, fg)
		case IconPause:
			Fill(dst, image.Rect(mark.Min.X+1, mark.Min.Y, mark.Min.X+1+pauseBar, mark.Max.Y), fg)
			Fill(dst, image.Rect(mark.Max.X-1-pauseBar, mark.Min.Y, mark.Max.X-1, mark.Max.Y), fg)
		}
		x += iconWidth + iconGap
	}
	Text(dst, label, Label, float64(x), float64(r.Min.Y), fg)
}

// roundedRect is the outline of a rectangle with corners of radius rad.
func roundedRect(x, y, w, h, rad float32) *vector.Path {
	var p vector.Path
	p.MoveTo(x+rad, y)
	p.LineTo(x+w-rad, y)
	p.ArcTo(x+w, y, x+w, y+rad, rad)
	p.LineTo(x+w, y+h-rad)
	p.ArcTo(x+w, y+h, x+w-rad, y+h, rad)
	p.LineTo(x+rad, y+h)
	p.ArcTo(x, y+h, x, y+h-rad, rad)
	p.LineTo(x, y+rad)
	p.ArcTo(x, y, x+rad, y, rad)
	p.Close()
	return &p
}

// Align is where a value sits in its field.
type Align int

const (
	AlignLeft  Align = iota // most values
	AlignRight              // counters, so the digits that change stay put
)

// fieldInset is the space between a value field's edge and its text: half
// a unit.
const fieldInset = Unit / 2

// flashMix is how much of the channel colour a well takes at a flash's full
// strength: mostly the channel, but dark enough for silk text to read.
const flashMix = 0.65

// FieldWidth is how wide ValueField draws a field that fits s.
func FieldWidth(s string) int {
	return int(Width(s, Value)+0.5) + 2*fieldInset
}

// ValueField draws s in a well in r, a line high, flashing in ch by
// strength, from FlashStrength: 0 is no flash.
func ValueField(dst *ebiten.Image, r image.Rectangle, s string, align Align, ch color.RGBA, strength float64) {
	bg := Well
	if strength > 0 {
		bg = Mix(Well, ch, flashMix*strength)
	}
	Fill(dst, image.Rect(r.Min.X, r.Min.Y+1, r.Max.X, r.Max.Y-1), bg)
	y := float64(r.Min.Y)
	if align == AlignRight {
		TextRight(dst, s, Value, float64(r.Max.X-fieldInset), y, Silk)
		return
	}
	Text(dst, s, Value, float64(r.Min.X+fieldInset), y, Silk)
}

// caretWidth is the width of a text field's caret.
const caretWidth = 2

// TextField draws s in a well in r, a line high, as a field you type into,
// with a rule outline; and with the caret after s while it has focus.
func TextField(dst *ebiten.Image, r image.Rectangle, s string, focused bool) {
	Fill(dst, r, Well)
	Outline(dst, r, Rule)
	Text(dst, s, Value, float64(r.Min.X+fieldInset), float64(r.Min.Y), Silk)
	if focused {
		x := r.Min.X + fieldInset + int(Width(s, Value)+0.5) + 1
		Fill(dst, image.Rect(x, r.Min.Y+Unit/2+1, x+caretWidth, r.Max.Y-Unit/2-1), Silk)
	}
}

// LEDSize is how wide and high LED draws an indicator light.
const LEDSize = 10

// LED draws an indicator light with its top-left corner at (x, y): a round
// lens in c, lit or unlit, set in a dark rim.
func LED(dst *ebiten.Image, x, y int, c color.Color) {
	const radius = LEDSize / 2
	cx, cy := float32(x+radius), float32(y+radius)
	Dot(dst, cx, cy, radius, Well)
	Dot(dst, cx, cy, radius-1, c)
}

// SpeakerWidth is how wide Speaker draws its mark.
const SpeakerWidth = 14

// Speaker draws a loudspeaker in c, its left edge at x and centred on y: with
// sound coming out, or a cross in its place when muted.
func Speaker(dst *ebiten.Image, x, y int, c color.Color, muted bool) {
	Fill(dst, image.Rect(x, y-2, x+3, y+3), c) // the magnet
	for i := range 4 {                         // the cone, widening
		Fill(dst, image.Rect(x+3+i, y-3-i, x+4+i, y+4+i), c)
	}
	if muted {
		const cross = 6
		for i := range cross {
			Fill(dst, image.Rect(x+8+i, y-3+i, x+10+i, y-2+i), c)
			Fill(dst, image.Rect(x+8+i, y+2-i, x+10+i, y+3-i), c)
		}
		return
	}
	Fill(dst, image.Rect(x+9, y-1, x+10, y+2), c)  // the near wave
	Fill(dst, image.Rect(x+12, y-3, x+13, y+4), c) // the far one, and its ends
	Fill(dst, image.Rect(x+11, y-4, x+12, y-3), c)
	Fill(dst, image.Rect(x+11, y+4, x+12, y+5), c)
}

// Dot draws a filled circle of radius rad centred on (x, y), such as a
// breakpoint's mark.
func Dot(dst *ebiten.Image, x, y, rad float32, c color.Color) {
	vector.FillCircle(dst, x, y, rad, c, true)
}

// Arrow draws a right-pointing triangle in r, such as the mark at PC.
func Arrow(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	var p vector.Path
	p.MoveTo(float32(r.Min.X), float32(r.Min.Y))
	p.LineTo(float32(r.Max.X), float32(r.Min.Y+r.Max.Y)/2)
	p.LineTo(float32(r.Min.X), float32(r.Max.Y))
	p.Close()
	var op vector.DrawPathOptions
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, &p, nil, &op)
}

// ExplainHeight is the height of a tray's explain line: a rule, padding,
// a label line, a caption line, padding.
const ExplainHeight = 1 + Unit + lineHeight + captionLineHeight + Unit

// The pin before a pinned explanation: a round head on a needle.
const (
	pinHead       = 4  // the head's radius
	pinHeadY      = 9  // the head's centre, below the line's top
	pinNeedleTop  = 12 // the needle's top, below the line's top
	pinNeedleLen  = 8
	pinNeedleWide = 2
)

// DrawExplain draws the explain line l shows at the foot of tray, inset by
// x from its left edge, with a pin before it if it is pinned. Text too long
// for the tray is cut off at its edge.
func DrawExplain(dst *ebiten.Image, tray image.Rectangle, x int, l *ExplainLine) {
	// A sub-image keeps dst's coordinates, and clips what is drawn to it.
	dst = dst.SubImage(tray).(*ebiten.Image)
	top := tray.Max.Y - ExplainHeight
	HRule(dst, tray.Min.X, tray.Max.X, top)
	e, pinned := l.Shown()
	fx, y := float64(x), float64(top+1+Unit)
	if pinned {
		Dot(dst, float32(fx)+pinHead, float32(y)+pinHeadY, pinHead, Silk)
		needleX := x + pinHead - pinNeedleWide/2
		Fill(dst, image.Rect(needleX, int(y)+pinNeedleTop, needleX+pinNeedleWide, int(y)+pinNeedleTop+pinNeedleLen), Silk)
		fx += 2 * Unit
	}
	Text(dst, e.First, Label, fx, y, Silk)
	Text(dst, e.Second, Caption, fx, y+Label.LineHeight(), Dim)
}

// Focus ring's shape: a silk outline FocusWidth wide, FocusOffset outside
// what it marks.
const (
	FocusWidth  = 2
	FocusOffset = 2
)

// FocusRing draws the focus outline around r.
func FocusRing(dst *ebiten.Image, r image.Rectangle) {
	out := r.Inset(-(FocusOffset + FocusWidth))
	for i := range FocusWidth {
		Outline(dst, out.Inset(i), Silk)
	}
}
