package widget

import (
	"bytes"
	_ "embed" // for the //go:embed fonts
	"fmt"
	"image/color"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// The fonts, all SIL OFL, with their licences beside them in fonts/. The two
// Atkinson Hyperlegibles are variable fonts: one file holds every weight.
var (
	//go:embed fonts/AtkinsonHyperlegibleNext-wght.ttf
	nextTTF []byte
	//go:embed fonts/AtkinsonHyperlegibleMono-wght.ttf
	monoTTF []byte
	//go:embed fonts/DepartureMono-Regular.otf
	departureOTF []byte
)

// Role is a type role from the design's type table.
type Role int

const (
	Heading Role = iota // tray titles: Next SemiBold 19/24
	Label               // panel and field names, buttons: Next Regular 15/24
	Value               // anything read in columns: Mono Regular 15/24
	Caption             // units, the explain line's second sentence: Next Regular 12/16
	OSD                 // the TV's on-screen display, drawn by DrawOSD: Departure Mono 33/42
	roles
)

// String names r, as the constant does.
func (r Role) String() string {
	switch r {
	case Heading:
		return "Heading"
	case Label:
		return "Label"
	case Value:
		return "Value"
	case Caption:
		return "Caption"
	case OSD:
		return "OSD"
	default:
		return fmt.Sprintf("Role(%d)", int(r))
	}
}

// The type roles' line heights: every role's but Caption's and OSD's is
// lineHeight.
const (
	lineHeight        = 3 * Unit
	captionLineHeight = 2 * Unit
	osdLineHeight     = 14 * OSDPixel // the font's own, its ascent and descent
)

// LineHeight is the height of r's line box. Text sits on the 8 px grid by
// its line box, not its baseline. OSD text is off the grid: DrawOSD places it
// by its capitals.
func (r Role) LineHeight() float64 {
	switch r {
	case Caption:
		return captionLineHeight
	case OSD:
		return osdLineHeight
	default:
		return lineHeight
	}
}

// The weights picked from the variable fonts' wght axis.
const (
	regular  = 400
	semiBold = 600
)

// faces loads the fonts once, on first use. sync.OnceValue wraps a function
// so that it runs only the first time it is called, and every later call
// returns that first result; it is safe from several goroutines at once.
var faces = sync.OnceValue(func() [roles]*text.GoTextFace {
	next, mono := mustSource(nextTTF), mustSource(monoTTF)
	wght := text.MustParseTag("wght")
	face := func(src *text.GoTextFaceSource, size float64, weight float32) *text.GoTextFace {
		f := &text.GoTextFace{Source: src, Size: size}
		f.SetVariation(wght, weight)
		return f
	}
	return [roles]*text.GoTextFace{
		Heading: face(next, 19, semiBold),
		Label:   face(next, 15, regular),
		Value:   face(mono, 15, regular),
		Caption: face(next, 12, regular),
		OSD:     {Source: mustSource(departureOTF), Size: osdSize},
	}
})

// mustSource parses an embedded font. The fonts are part of the binary, so
// one that doesn't parse is a build mistake, not a run-time condition.
func mustSource(font []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(font))
	if err != nil {
		panic(fmt.Sprintf("widget: embedded font: %v", err))
	}
	return src
}

// Face is r's font face.
func Face(r Role) *text.GoTextFace { return faces()[r] }

// Width is how wide s is in r, in window pixels.
func Width(s string, r Role) float64 {
	w, _ := text.Measure(s, Face(r), 0)
	return w
}

// Text draws s in r with its line box's top-left corner at (x, y).
func Text(dst *ebiten.Image, s string, r Role, x, y float64, c color.Color) {
	f := Face(r)
	m := f.Metrics()
	// Centre the font's ascent and descent in the line box.
	pad := (r.LineHeight() - (m.HAscent + m.HDescent)) / 2
	var op text.DrawOptions
	op.GeoM.Translate(x, y+pad)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, &op)
}

// TextRight draws s in r ending at x, for counters, whose changing digits
// stay in one place.
func TextRight(dst *ebiten.Image, s string, r Role, x, y float64, c color.Color) {
	Text(dst, s, r, x-Width(s, r), y, c)
}

// Wrap breaks s into lines no wider than width in r, at its spaces. A word
// wider than width has a line to itself and runs past it.
func Wrap(s string, r Role, width float64) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		switch {
		case line == "":
			line = word
		case Width(line+" "+word, r) <= width:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
