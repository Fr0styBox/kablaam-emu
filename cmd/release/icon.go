package main

import (
	"image"
	"image/color"
)

// iconSizes are the sizes the .exe has the icon at, in pixels: those Windows shows,
// from a title bar to Explorer's largest, at the usual display scales.
var iconSizes = []int{16, 24, 32, 48, 64, 128, 256}

// iconSamples is how many samples across and down each pixel of the icon averages,
// which smooths its edges.
const iconSamples = 8

// The icon's colours: the Console view's wood TV, simplified, on channel 3.
var (
	iconWood   = color.RGBA{168, 92, 48, 255}
	iconFeet   = color.RGBA{70, 38, 22, 255}
	iconBezel  = color.RGBA{34, 33, 33, 255}
	iconGlass  = color.RGBA{14, 20, 24, 255}
	iconPanel  = color.RGBA{150, 150, 150, 255}
	iconKnob   = color.RGBA{30, 32, 36, 255}
	iconLight  = color.RGBA{255, 110, 90, 255}
	iconDigits = color.RGBA{60, 235, 90, 255}
)

// iconUnits is the icon's width and height in the units its parts are placed in,
// whatever size it is drawn at.
const iconUnits = 1000

// iconPart is a rectangle of the icon with rounded corners, in iconUnits.
type iconPart struct {
	x0, y0, x1, y1 int
	radius         int
	colour         color.RGBA
}

// iconParts are the TV's parts, from back to front, but for the 3.
var iconParts = []iconPart{
	{160, 860, 280, 950, 20, iconFeet},
	{720, 860, 840, 950, 20, iconFeet},
	{20, 100, 980, 890, 70, iconWood},
	{80, 170, 920, 820, 40, iconBezel},
	{120, 210, 740, 780, 90, iconGlass},
	{780, 210, 890, 780, 15, iconPanel},
	{800, 260, 870, 330, 35, iconKnob},
	{800, 380, 870, 450, 35, iconKnob},
	{820, 690, 850, 720, 15, iconLight},
}

// iconThree is the channel number, and where its top-left corner and how large its
// cells are, in iconUnits.
var iconThree = [...]string{
	"####.",
	"....#",
	"....#",
	".###.",
	"....#",
	"....#",
	"####.",
}

const (
	threeX, threeY = 275, 285
	threeCell      = 62
)

// covers reports whether the part covers (x, y).
func (p iconPart) covers(x, y int) bool {
	if x < p.x0 || x >= p.x1 || y < p.y0 || y >= p.y1 {
		return false
	}
	// How far past the corner's centre the point is, each way.
	dx := max(p.x0+p.radius-x, x-(p.x1-p.radius), 0)
	dy := max(p.y0+p.radius-y, y-(p.y1-p.radius), 0)
	return dx*dx+dy*dy <= p.radius*p.radius
}

// iconAt is the icon's colour at (x, y), in iconUnits. Round the TV it is
// transparent.
func iconAt(x, y int) color.RGBA {
	if x >= threeX && y >= threeY {
		col, row := (x-threeX)/threeCell, (y-threeY)/threeCell
		if row < len(iconThree) && col < len(iconThree[row]) && iconThree[row][col] == '#' {
			return iconDigits
		}
	}
	for i := len(iconParts) - 1; i >= 0; i-- {
		if iconParts[i].covers(x, y) {
			return iconParts[i].colour
		}
	}
	return color.RGBA{}
}

// drawIcon draws the icon size pixels square.
func drawIcon(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	across := size * iconSamples
	for y := range size {
		for x := range size {
			var r, g, b, a int
			for i := range iconSamples * iconSamples {
				sx, sy := x*iconSamples+i%iconSamples, y*iconSamples+i/iconSamples
				c := iconAt((2*sx+1)*iconUnits/(2*across), (2*sy+1)*iconUnits/(2*across)) // the sample's middle
				r, g, b, a = r+int(c.R), g+int(c.G), b+int(c.B), a+int(c.A)
			}
			const n = iconSamples * iconSamples
			img.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(a / n)})
		}
	}
	return img
}
