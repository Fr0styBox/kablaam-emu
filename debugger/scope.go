package debugger

// This file is the Audio tab's traces: what run control keeps of the sound,
// which part of it a trace shows, and how that is reduced to columns and
// drawn. audiotab.go lays the tab out.

import (
	"image"
	"image/color"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// AudioChannel is one of the APU's five channels, in the order the Audio
// tab lists them.
type AudioChannel int

// The APU's channels.
const (
	ChannelPulse1 AudioChannel = iota
	ChannelPulse2
	ChannelTriangle
	ChannelNoise
	ChannelDMC
	AudioChannels // how many there are
)

// level is the channel's level in o.
func (ch AudioChannel) level(o apu.Outputs) int {
	switch ch {
	case ChannelPulse1:
		return int(o.Pulse1)
	case ChannelPulse2:
		return int(o.Pulse2)
	case ChannelTriangle:
		return int(o.Triangle)
	case ChannelNoise:
		return int(o.Noise)
	default:
		return int(o.DMC)
	}
}

// maxLevel is the highest level the channel can output.
func (ch AudioChannel) maxLevel() int {
	if ch == ChannelDMC {
		return 127
	}
	return 15
}

// A trace's size in window pixels, and the time it spans: 320 columns of 93
// CPU cycles are 29,760 cycles, within 21 of a Frame.
const (
	traceWidth      = 320
	traceHeight     = 40
	cyclesPerColumn = 93

	traceBaseline = 35 // level 0's row, from the trace's top
	traceRise     = 30 // how far above it the channel's highest level is

	graticuleDivision = 32 // columns between the graticule's lines: ten divisions
	triggerColumn     = graticuleDivision
)

// The samples a trace that is held steady needs: its own, and before them as
// far back as its lock may have to look, which is one waveform of the lowest
// note any channel plays, the triangle's, and the sample before that.
const (
	longestWaveform = triangleSteps * maxTimerPeriod
	scopeSamples    = traceWidth*cyclesPerColumn + longestWaveform + 1

	triangleSteps  = 32
	pulseSteps     = 16 // a pulse waveform's 8 steps, each two timer periods long
	maxTimerPeriod = 0x800
)

// The level a trace that is held steady locks on, as its wave rises to it. A
// pulse rises from 0 to its volume, whatever that is; the triangle climbs a
// level at a time, so it locks halfway.
const (
	pulseLockLevel    = 1
	triangleLockLevel = 8
)

// Scope is run control's record of the sound: the channels' levels on each
// of the latest CPU cycles it ran, whether as Frames or as steps. The zero
// Scope records nothing until it is given a batch.
type Scope struct {
	batch   *[]apu.Outputs // the Console's batch, which the Frontend owns
	start   int            // the batch's length as the run being recorded began
	samples []apu.Outputs  // the latest cycles' levels, oldest first, at most scopeSamples
	cycles  int            // how many cycles have been recorded in all
}

// begin notes where in the batch the run about to start will add to.
func (s *Scope) begin() {
	if s.batch != nil {
		s.start = len(*s.batch)
	}
}

// end records what the run added to the batch.
func (s *Scope) end() {
	if s.batch != nil {
		s.record((*s.batch)[s.start:])
	}
}

// record adds the levels in added, dropping the oldest once it holds
// scopeSamples.
func (s *Scope) record(added []apu.Outputs) {
	s.cycles += len(added)
	if len(added) > scopeSamples {
		added = added[len(added)-scopeSamples:]
	}
	if over := len(s.samples) + len(added) - scopeSamples; over > 0 {
		s.samples = s.samples[:copy(s.samples, s.samples[over:])]
	}
	s.samples = append(s.samples, added...)
}

// traceColumn is one column of a trace: the lowest and highest level the
// channel had in the column's cycles and on the cycle before them, which
// joins it to the column on its left. A pulse one cycle wide so still shows.
type traceColumn struct {
	low, high int
	drawn     bool // false where there is nothing recorded
}

// latest is ch's trace ending now, at its right edge. The columns start at
// multiples of cyclesPerColumn since recording began, so a step slides the
// trace by whole columns and changes none already full.
func (s *Scope) latest(ch AudioChannel) [traceWidth]traceColumn {
	columns := (s.cycles + cyclesPerColumn - 1) / cyclesPerColumn // the last may be part full
	from := (columns - traceWidth) * cyclesPerColumn
	return s.columns(ch, from-(s.cycles-len(s.samples)))
}

// steady is ch's trace held still, as an oscilloscope's trigger holds it: it
// starts so that the wave rises to lock at triggerColumn, at the latest rise
// with a whole trace to show. It looks for one over waveform cycles, the
// length of one wave, where a held note always has one. With none, as when
// the channel has just fallen silent, it is the latest trace.
func (s *Scope) steady(ch AudioChannel, lock, waveform int) [traceWidth]traceColumn {
	const before = triggerColumn * cyclesPerColumn
	last := len(s.samples) - (traceWidth*cyclesPerColumn - before)
	for i := last; i > max(last-waveform, before); i-- {
		if ch.level(s.samples[i-1]) < lock && ch.level(s.samples[i]) >= lock {
			return s.columns(ch, i-before)
		}
	}
	return s.latest(ch)
}

// columns reduces the samples from index from on to a trace. from may be
// below 0, where nothing is recorded.
func (s *Scope) columns(ch AudioChannel, from int) [traceWidth]traceColumn {
	var out [traceWidth]traceColumn
	for x := range out {
		start := from + x*cyclesPerColumn
		end := min(start+cyclesPerColumn, len(s.samples))
		start = max(start, 0)
		if start >= end {
			continue
		}
		c := traceColumn{low: ch.level(s.samples[start]), drawn: true}
		c.high = c.low
		for _, o := range s.samples[max(start-1, 0):end] {
			level := ch.level(o)
			c.low, c.high = min(c.low, level), max(c.high, level)
		}
		out[x] = c
	}
	return out
}

// The traces' colours. A muted channel's trace is dimmed, but still moves:
// the Core still plays it.
var (
	graticuleColour  = widget.Mix(widget.Well, widget.Rule, 0.55)
	traceColour      = widget.Ch3
	mutedTraceColour = widget.Mix(widget.Well, widget.Ch3, 0.55)
)

// drawTrace draws columns into dst, which must be traceWidth by traceHeight
// from (0, 0), in c over the graticule. The scale is fixed, with maxLevel at
// the top, so a quiet channel looks quiet.
func drawTrace(dst *image.RGBA, columns [traceWidth]traceColumn, maxLevel int, c color.RGBA) {
	row := func(level int) int { return traceBaseline - (level*traceRise+maxLevel/2)/maxLevel }
	for x, column := range columns {
		for y := range traceHeight {
			switch {
			case column.drawn && y >= row(column.high) && y <= row(column.low):
				dst.SetRGBA(x, y, c)
			case y == traceBaseline || x > 0 && x%graticuleDivision == 0:
				dst.SetRGBA(x, y, graticuleColour)
			default:
				dst.SetRGBA(x, y, widget.Well)
			}
		}
	}
}
