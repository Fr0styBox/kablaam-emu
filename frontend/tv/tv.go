// Package tv draws the Console view's picture for the NES (docs/design/ui.md,
// 4.2, 4.5 and 4.6): the game on a CRT, through a Kage shader (ADR 0007), inside
// a TV of the time.
//
// Settings says how it looks, Place where its parts go, and a TV draws it. It
// is all presentation: it is given a finished picture, and knows nothing of the
// Core or the Frontend.
package tv

import (
	_ "embed" // for the shader
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

//go:embed crt.kage
var shaderSource []byte

// room is the dark of a room with the TV on. Nothing else uses it.
var room = color.RGBA{0x12, 0x14, 0x17, 0xFF}

// The picture the shader reads is the NES's at sourceScale, so that smoothing
// between its pixels stays sharp, and the OSD can be written on it.
const (
	sourceScale  = 3 // rowHeight in crt.kage
	sourceWidth  = palette.Width * sourceScale
	sourceHeight = palette.Height * sourceScale
)

// The source is shrunk to these fractions of its size, one after the other, and
// enlarged again to blur it.
const (
	quarterDivisor = 4
	eighthDivisor  = 8
)

// osdInset is how far in from the visible picture's top and right edges the
// on-screen display sits, in NES pixels: about the 5% a TV's own display keeps
// clear of the screen's edge.
const osdInset = 12

// maxOverscan is the share of the picture lost off each edge at Overscan 100.
const maxOverscan = 0.08

// The shimmer runs over ticks of a 60 Hz clock, and starts again, without a
// jump, after shimmerTicks: 14 s.
const (
	ticksPerSecond = 60
	shimmerTicks   = 14 * ticksPerSecond // shimmerSeconds in crt.kage
)

// levels is what crt.kage's uniforms of the same names are set to.
type levels struct {
	Curve, Scanlines, Glow, Shimmer, Phosphor, Glass float32

	Overscan, Width, Fill, Rows, Time float32
}

// levelsFor is the shader's levels for s, on the glass p has, at tick of the
// shimmer's clock.
func levelsFor(p Placement, s Settings, tick uint64) levels {
	effect := func(slider int) float32 { return float32(slider*s.Effects) / (100 * 100) }
	over := overscan(s)
	l := levels{
		Curve:     effect(s.Curve),
		Scanlines: effect(s.Scanlines),
		Glow:      effect(s.Glow),
		Shimmer:   effect(s.Shimmer),
		Phosphor:  effect(s.Phosphor),
		Glass:     effect(s.Glass),
		Overscan:  float32(over),
		Width:     float32(p.Picture.Dx()) / float32(max(p.Glass.Dx(), 1)),
		Rows:      float32(p.rows(s)),
		Time:      float32(tick%shimmerTicks) / ticksPerSecond,
	}
	if s.Shape == FillGlass {
		l.Fill = 1
	}
	if s.ReduceMotion {
		l.Shimmer = 0
	}
	return l
}

// rows is how many screen pixels p gives an NES row.
func (p Placement) rows(s Settings) float64 {
	return float64(p.Glass.Dy()) / (palette.Height * (1 - 2*overscan(s)))
}

// ShowsScanlines reports whether p's picture is large enough for the shader to
// draw scanlines on, however faint. crt.kage fades them out from 3 screen pixels
// to an NES row down to 2.
func (p Placement) ShowsScanlines(s Settings) bool { return p.rows(s) > 2 }

// overscan is the share of the picture s loses off each edge.
func overscan(s Settings) float64 { return float64(s.Overscan) / 100 * maxOverscan }

// osdCorner is the on-screen display's top-right corner on the source picture.
// A real TV writes it over the signal, so it bends and glows with the picture,
// but the overscan never hides it.
func osdCorner(s Settings) image.Point {
	inset := func(size int) int { return osdInset*sourceScale + int(math.Round(overscan(s)*float64(size))) }
	return image.Pt(sourceWidth-inset(sourceWidth), inset(sourceHeight))
}

// TV draws the Console view. The zero TV is ready to use: its first Draw
// makes what it needs on the GPU.
type TV struct {
	shader *ebiten.Shader
	art    *ebiten.Image

	source          *ebiten.Image // the picture at sourceScale, with the OSD on it
	quarter, eighth *ebiten.Image // the source at 1/4 and 1/8 size, on the way to blur
	blur            *ebiten.Image // the source blurred, by shrinking it and enlarging it again

	snow       *ebiten.Image // the snow, made by the first Snow (snow.go)
	snowPixels []byte        // the snow's pixels, reused from call to call
}

// load makes the TV's images and shader. They are built into the program, so
// failing is a bug in it, which the package's tests would catch, and panics.
func (t *TV) load() {
	var err error
	if t.shader, err = ebiten.NewShader(shaderSource); err != nil {
		panic(fmt.Sprintf("tv: compile crt.kage: %v", err))
	}
	if t.art, err = loadArt(); err != nil {
		panic(fmt.Sprintf("tv: decode the TV's art: %v", err))
	}
	t.source = ebiten.NewImage(sourceWidth, sourceHeight)
	t.quarter = ebiten.NewImage(sourceWidth/quarterDivisor, sourceHeight/quarterDivisor)
	t.eighth = ebiten.NewImage(sourceWidth/eighthDivisor, sourceHeight/eighthDivisor)
	t.blur = ebiten.NewImage(sourceWidth, sourceHeight)
}

// Draw draws the Console view over the whole of screen: picture, the NES's at
// 1x, or black if it is nil, with osd written on it unless that is empty. tick
// counts 60 Hz ticks, and moves the shimmer.
func (t *TV) Draw(screen, picture *ebiten.Image, osd string, s Settings, tick uint64) {
	t.receive(picture, osd, s)
	screen.Fill(room)
	p := Place(screen.Bounds().Size(), s)
	t.drawGlass(screen, p.Glass, levelsFor(p, s, tick), 1)
	if s.Frame == FrameTV {
		t.drawArt(screen, p.Scale, p.X, p.Y, s, 1)
	}
}

// receive makes the shader's images: picture, or black if it is nil, with osd
// written on it, and the same blurred.
func (t *TV) receive(picture *ebiten.Image, osd string, s Settings) {
	if t.shader == nil {
		t.load()
	}
	t.source.Fill(color.Black)
	if picture != nil {
		stretch(t.source, picture, ebiten.FilterNearest)
	}
	if osd != "" {
		at := osdCorner(s)
		widget.DrawOSD(t.source, osd, at.X, at.Y)
	}
	stretch(t.quarter, t.source, ebiten.FilterLinear)
	stretch(t.eighth, t.quarter, ebiten.FilterLinear)
	stretch(t.blur, t.eighth, ebiten.FilterLinear)
}

// drawArt draws the art at scale with its top-left corner at (x, y), in s's room
// light, faded by alpha, from 0 (unseen) to 1.
func (t *TV) drawArt(screen *ebiten.Image, scale, x, y float64, s Settings, alpha float32) {
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	light := float32(s.RoomLight) / 100
	op.ColorScale.Scale(light, light, light, 1)
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(t.art, &op)
}

// drawGlass draws the source through the shader, stretched over glass, faded by
// alpha, from 0 (unseen) to 1.
func (t *TV) drawGlass(screen *ebiten.Image, glass image.Rectangle, l levels, alpha float32) {
	corner := func(x, y int, srcX, srcY float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: srcX, SrcY: srcY,
			ColorR: alpha, ColorG: alpha, ColorB: alpha, ColorA: alpha}
	}
	var op ebiten.DrawTrianglesShaderOptions
	op.Images[0], op.Images[1] = t.source, t.blur
	op.Uniforms = map[string]any{
		"Curve": l.Curve, "Scanlines": l.Scanlines, "Glow": l.Glow, "Shimmer": l.Shimmer,
		"Phosphor": l.Phosphor, "Glass": l.Glass,
		"Overscan": l.Overscan, "Width": l.Width, "Fill": l.Fill, "Rows": l.Rows, "Time": l.Time,
	}
	screen.DrawTrianglesShader([]ebiten.Vertex{
		corner(glass.Min.X, glass.Min.Y, 0, 0),
		corner(glass.Max.X, glass.Min.Y, sourceWidth, 0),
		corner(glass.Min.X, glass.Max.Y, 0, sourceHeight),
		corner(glass.Max.X, glass.Max.Y, sourceWidth, sourceHeight),
	}, []uint16{0, 1, 2, 1, 2, 3}, t.shader, &op)
}

// stretch draws all of src over all of dst.
func stretch(dst, src *ebiten.Image, filter ebiten.Filter) {
	from, to := src.Bounds().Size(), dst.Bounds().Size()
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(to.X)/float64(from.X), float64(to.Y)/float64(from.Y))
	op.Filter = filter
	op.Blend = ebiten.BlendCopy
	dst.DrawImage(src, &op)
}
