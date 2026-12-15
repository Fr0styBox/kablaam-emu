package debugger

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// scanlinesPerFrame is how many Scanlines the PPU runs each Frame: the 240
// it draws, then vblank and the pre-render Scanline. It mirrors the PPU's
// own constant, which the PPU doesn't export.
const scanlinesPerFrame = 262

// RulerWidth is the raster ruler's width in window pixels: a strip down the
// picture's left edge (docs/design/ui.md, 4.8).
const RulerWidth = 24

// rulerHeight returns the raster ruler's height in window pixels with the
// picture at scale: a row for every Scanline, so the picture's 240 and then
// vblank's band below them.
func rulerHeight(scale int) int { return scanlinesPerFrame * scale }

// RulerRow returns where scanline's row sits in the raster ruler, from the
// ruler's top-left corner, with the picture drawn at scale: as tall as the
// picture's pixel rows, so the first 240 line up with the picture's rows
// and vblank's carry straight on below them.
func RulerRow(scale, scanline int) image.Rectangle {
	return image.Rect(0, scanline*scale, RulerWidth, (scanline+1)*scale)
}

// The ruler's marks, in window pixels from its left edge. A breakpoint tick
// sits in the CPU's lane at the left, then the PPU's two lanes: register
// writes, and a narrower one for sprite 0 hits. The beam runs across the
// whole strip and ends in a point at the picture.
const (
	ch1LaneX       = 2  // where the CPU's lane starts
	ch1LaneWidth   = 6  // how wide a tick in it is
	writeLaneX     = 10 // where the PPU's register write lane starts
	writeLaneWidth = 5  // how wide a tick in it is
	hitLaneX       = 17 // where the PPU's sprite 0 hit lane starts
	hitLaneWidth   = 4  // how wide a tick in it is
	beamPoint      = 6  // how long the beam's point is
	nmiLabelX      = 3  // where the NMI label starts; it is 18 pixels wide
	nmiLabelHeight = 16 // how tall ebitenutil's debug font draws it
)

// rulerView draws the raster ruler. It draws into an image of its own,
// made once, then draws that faded onto the screen, since
// ebitenutil.DebugPrintAt, which writes the NMI label, has no alpha.
type rulerView struct {
	image *ebiten.Image
}

// draw draws ruler's ticks with the beam at Scanline beam, the ruler's
// top-left corner at at, for the picture drawn at scale. alpha fades it,
// from 0 (unseen) to 1.
//
// The NMI label goes first and the ticks last: the label is taller than a
// row and crosses the lanes, and a tick can land on the beam's own
// Scanline, so the ticks must go over both.
func (v *rulerView) draw(screen *ebiten.Image, ruler *Ruler, beam int, at image.Point, scale int, alpha float32) {
	height := rulerHeight(scale)
	if v.image == nil || v.image.Bounds().Dy() != height {
		v.image = ebiten.NewImage(RulerWidth, height)
	}
	img := v.image
	img.Fill(wellColour)
	vblankTop := float32(palette.Height * scale)
	vector.FillRect(img, 0, vblankTop, RulerWidth, 1, ruleColour, false)

	ticks := ruler.Ticks(beam)
	for _, tick := range ticks {
		if tick.Events&NMITick != 0 {
			// Kept clear of the ruler's bottom edge, should the NMI rise
			// on vblank's last Scanlines.
			y := min(RulerRow(scale, tick.Scanline).Min.Y, height-nmiLabelHeight)
			ebitenutil.DebugPrintAt(img, "NMI", nmiLabelX, y)
		}
	}

	drawBeam(img, RulerRow(scale, beam))

	for _, tick := range ticks {
		row := RulerRow(scale, tick.Scanline)
		for _, lane := range [...]struct {
			event  Event
			x, w   float32
			colour color.Color
		}{
			{BreakpointTick, ch1LaneX, ch1LaneWidth, ch1Colour},
			{RegisterWriteTick, writeLaneX, writeLaneWidth, ch2Colour},
			{SpriteZeroHitTick, hitLaneX, hitLaneWidth, ch2Colour},
		} {
			if tick.Events&lane.event != 0 {
				vector.FillRect(img, lane.x, float32(row.Min.Y), lane.w, float32(row.Dy()), lane.colour, false)
			}
		}
	}

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(img, &op)
}

// drawBeam draws the beam marker across row, in ch2 cyan, ending in a
// point at the picture.
func drawBeam(img *ebiten.Image, row image.Rectangle) {
	top, bottom := float32(row.Min.Y), float32(row.Max.Y)
	middle := (top + bottom) / 2
	vector.FillRect(img, 0, top, RulerWidth-beamPoint, bottom-top, ch2Colour, false)
	var point vector.Path
	point.MoveTo(RulerWidth-beamPoint, middle-beamPoint/2)
	point.LineTo(RulerWidth, middle)
	point.LineTo(RulerWidth-beamPoint, middle+beamPoint/2)
	point.Close()
	var op vector.DrawPathOptions
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(ch2Colour)
	vector.FillPath(img, &point, nil, &op)
}

// Event is a set of things that happened on one Scanline, one bit each.
type Event uint8

const (
	NMITick           Event = 1 << iota // the PPU's NMI output went high
	BreakpointTick                      // run control paused at a breakpoint
	RegisterWriteTick                   // the CPU wrote a PPU register; Tick.Writes counts them
	SpriteZeroHitTick                   // the PPU's sprite 0 hit flag was first seen set
)

// String names e's events as the constants do, joined by |, with any
// unnamed bits left over as a hex Event, and "none" for no events.
func (e Event) String() string {
	if e == 0 {
		return "none"
	}
	var names []string
	for _, n := range [...]struct {
		event Event
		name  string
	}{{NMITick, "NMITick"}, {BreakpointTick, "BreakpointTick"}, {RegisterWriteTick, "RegisterWriteTick"}, {SpriteZeroHitTick, "SpriteZeroHitTick"}} {
		if e&n.event != 0 {
			names = append(names, n.name)
			e &^= n.event
		}
	}
	if e != 0 {
		names = append(names, fmt.Sprintf("Event(%#x)", uint8(e)))
	}
	return strings.Join(names, "|")
}

// RegisterWrites counts the writes to each of the PPU's eight registers,
// indexed by ppu.Register.
type RegisterWrites [8]int

// Tick is what happened on one Scanline.
type Tick struct {
	Scanline int
	Events   Event
	Writes   RegisterWrites // the PPU register writes, when Events has RegisterWriteTick
}

// line is what the Ruler keeps of one Scanline: a Tick, less the Scanline
// its index in the Frame gives.
type line struct {
	events Event
	writes RegisterWrites
}

// Ruler is the raster ruler's record of what happened on each Scanline, as
// run control saw it between Steps (ADR 0009): accurate to one instruction.
// Register writes come instead from the PPU's observer, at the Scanline
// each takes effect on.
// It keeps the Frame the PPU is in and the one before, so that it can show
// what the picture shows: this Frame's Scanlines above the beam, and last
// Frame's from the beam down. The zero Ruler is empty.
type Ruler struct {
	frame     uint64                  // the Frame now holds
	now, last [scanlinesPerFrame]line // this Frame's events, and the one before's
	nmi       bool                    // the PPU's NMI output before the Step running
	spriteHit bool                    // the PPU's sprite 0 hit flag before the Step running
}

// Ticks returns the Scanlines with something on them, top first, with the
// beam at Scanline beam: this Frame's down to the beam's own Scanline, and
// last Frame's below it.
func (r *Ruler) Ticks(beam int) []Tick {
	var ticks []Tick
	for scanline := range scanlinesPerFrame {
		l := r.last[scanline]
		if scanline <= beam {
			l = r.now[scanline]
		}
		if l.events != 0 {
			ticks = append(ticks, Tick{Scanline: scanline, Events: l.events, Writes: l.writes})
		}
	}
	return ticks
}

// before notes the state the next Step starts from, with the record moved
// on to the PPU's Frame, so the writes the Step makes land in it even when
// the Frame changed between Steps, as loading a Save state can.
func (r *Ruler) before(c *nes.Console) {
	r.turnFrame(c.PPU.Frame)
	r.nmi = c.PPU.NMI()
	r.spriteHit = c.PPU.SpriteZeroHit
}

// after records what the Step just run did, on the Scanline the PPU is on
// now. The first Step of a new Frame moves this Frame's events to last.
func (r *Ruler) after(c *nes.Console) {
	r.turnFrame(c.PPU.Frame)
	if !r.nmi && c.PPU.NMI() {
		r.mark(c, NMITick)
	}
	if !r.spriteHit && c.PPU.SpriteZeroHit {
		r.mark(c, SpriteZeroHitTick)
	}
}

// mark records event on the Scanline the PPU is on now. Call it once after
// has run, so the record has moved on to the PPU's Frame.
func (r *Ruler) mark(c *nes.Console, event Event) {
	r.now[c.PPU.Scanline].events |= event
}

// write records a write to reg on scanline. The write comes during a Step,
// once before has moved the record on to the PPU's Frame, so scanline is
// one of the Frame now holds.
func (r *Ruler) write(reg ppu.Register, scanline int) {
	l := &r.now[scanline]
	l.events |= RegisterWriteTick
	l.writes[reg]++
}

// rulerObserver is the PPU observer that tells the Ruler of the register
// writes a Step makes (ADR 0009). Run control attaches it before it Steps.
type rulerObserver struct {
	ruler *Ruler
}

// RegisterWritten records the write on the Scanline it takes effect on.
func (o rulerObserver) RegisterWritten(reg ppu.Register, _ byte, scanline, _ int) {
	o.ruler.write(reg, scanline)
}

// ScanlineDrawn does nothing: the ruler ticks only on events.
func (rulerObserver) ScanlineDrawn(int, uint16, byte) {}

// turnFrame moves the record on to frame, if the PPU has moved on to it.
// A gap of more than one Frame, which run control never makes, leaves last
// empty.
func (r *Ruler) turnFrame(frame uint64) {
	switch frame {
	case r.frame:
		return
	case r.frame + 1:
		r.last = r.now
	default:
		r.last = [scanlinesPerFrame]line{}
	}
	r.now = [scanlinesPerFrame]line{}
	r.frame = frame
}
