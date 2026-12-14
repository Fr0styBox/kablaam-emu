package debugger

import (
	"github.com/seanscott00/kablaam-emu/nes"
)

// scanlinesPerFrame is how many Scanlines the PPU runs each Frame: the 240
// it draws, then vblank and the pre-render line.
const scanlinesPerFrame = 262

// Event is a set of things that happened on one Scanline, one bit each.
type Event uint8

const (
	NMITick        Event = 1 << iota // the PPU's NMI output went high
	BreakpointTick                   // run control paused at a breakpoint
)

// Tick is what happened on one Scanline.
type Tick struct {
	Scanline int
	Events   Event
}

// Ruler is the raster ruler's record of what happened on each Scanline, as
// run control saw it between Steps (ADR 0009): accurate to one instruction.
// It keeps the Frame the PPU is in and the one before, so that it can show
// what the picture shows: this Frame's Scanlines above the beam, and last
// Frame's from the beam down. The zero Ruler is empty.
type Ruler struct {
	frame     uint64                   // the Frame now holds
	now, last [scanlinesPerFrame]Event // this Frame's events, and the one before's
	nmi       bool                     // the PPU's NMI output after the last Step
}

// Ticks returns the Scanlines with something on them, top first, with the
// beam at Scanline beam: this Frame's down to the beam's own Scanline, and
// last Frame's below it.
func (r *Ruler) Ticks(beam int) []Tick {
	var ticks []Tick
	for scanline := range scanlinesPerFrame {
		events := r.last[scanline]
		if scanline <= beam {
			events = r.now[scanline]
		}
		if events != 0 {
			ticks = append(ticks, Tick{scanline, events})
		}
	}
	return ticks
}

// before notes the state the next Step starts from.
func (r *Ruler) before(c *nes.Console) {
	r.nmi = c.PPU.NMI()
}

// after records what the Step just run did, on the Scanline the PPU is on
// now. The first Step of a new Frame moves this Frame's events to last.
func (r *Ruler) after(c *nes.Console) {
	r.turnFrame(c.PPU.Frame)
	if !r.nmi && c.PPU.NMI() {
		r.mark(c, NMITick)
	}
}

// mark records event on the Scanline the PPU is on now. Call it after after,
// which has moved the record on to the PPU's Frame.
func (r *Ruler) mark(c *nes.Console, event Event) {
	r.now[c.PPU.Scanline] |= event
}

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
		r.last = [scanlinesPerFrame]Event{}
	}
	r.now = [scanlinesPerFrame]Event{}
	r.frame = frame
}
