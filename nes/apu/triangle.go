package apu

// The bits of $4008, and the sequencer's length.
const (
	triangleReloadValueBits = 0x7F // bits 6-0: the linear counter's reload value
	triangleHaltBit         = 0x80 // bit 7: the length counter's halt bit, also the linear counter's control flag

	triangleWaveformLastStep = 31 // the step the waveform wraps to 0 after
)

// triangleOutputs is the waveform, the channel's level by step: down from 15 to
// 0 and back up, with 0 and 15 each held for two steps where it turns round
// (nesdev wiki, APU Triangle).
var triangleOutputs = [32]byte{
	15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0,
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
}

// Triangle is the triangle channel's waveform generator: a timer that clocks a
// sequencer through 32 steps. A waveform lasts 32*(Period+1) CPU cycles, which
// sets the note's pitch. The channel has no volume; its LengthCounter and its
// LinearCounter silence it by stopping the sequencer. Its fields are state, so
// Tooling can save and inspect them (ADR 0003).
type Triangle struct {
	Period uint16 // the 11-bit timer period from $400A and $400B; a step lasts Period+1 CPU cycles
	Timer  int    // CPU cycles until the next clock; at 0 the next cycle reloads Period and, while the channel sounds, moves Step
	Step   byte   // the waveform's current step, 0-31, an index into triangleOutputs
}

// writePeriodLow handles a $400A write, the period's low 8 bits. Like
// writePeriodHigh, it leaves Timer alone: a new period takes effect at the next
// reload.
func (t *Triangle) writePeriodLow(v byte) {
	t.Period &= timerPeriodHighMask
	t.Period |= uint16(v)
}

// writePeriodHigh handles the period's high 3 bits in a $400B write. The rest of
// the byte is the length counter load.
func (t *Triangle) writePeriodHigh(v byte) {
	t.Period &= timerPeriodLowMask
	t.Period |= uint16(v&timerPeriodHighBits) << timerPeriodShift
}

// clockTimer runs the timer for one CPU cycle: on hardware too it is clocked
// every cycle, not every other one as the pulses' are. At 0 it reloads and moves
// to the next step. While either counter's count is 0 the timer runs on but Step
// stays put. Period 0 isn't special: it moves Step every cycle, far above
// hearing.
func (t *Triangle) clockTimer(lengthCount, linearCount byte) {
	if t.Timer > 0 {
		t.Timer--
		return
	}
	t.Timer = int(t.Period)
	if lengthCount == 0 || linearCount == 0 {
		return
	}
	if t.Step == triangleWaveformLastStep {
		t.Step = 0
		return
	}
	t.Step++
}

// output returns the current step's level, 0-15. A silent channel's Step has only
// stopped, so its level holds instead of dropping to 0.
func (t *Triangle) output() byte {
	return triangleOutputs[t.Step]
}

// LinearCounter is the triangle's second counter, a finer one than its
// LengthCounter: the count of quarter-frame clocks before the channel falls
// silent. Its control flag isn't a field: it is the Halt bit of the channel's
// LengthCounter. Its fields are state, so Tooling can save and inspect them (ADR
// 0003).
type LinearCounter struct {
	ReloadValue byte // $4008 bits 6-0: what a reload sets Count to
	Reload      bool // set by a $400B write: the next quarter-frame clock reloads Count, and clears this unless Halt is set
	Count       byte // the counter itself; the waveform stops while it is 0
}

// writeControl handles the reload value in a $4008 write. It reaches Count at
// the next reload.
func (l *LinearCounter) writeControl(v byte) {
	l.ReloadValue = v & triangleReloadValueBits
}

// clockQuarterFrame is a quarter-frame clock: a reload takes the whole clock,
// otherwise Count goes down by one unless it is already 0. keepReload is the
// length counter's Halt. While it is set, Reload stays set and every clock
// reloads Count, so the note holds.
func (l *LinearCounter) clockQuarterFrame(keepReload bool) {
	if l.Reload {
		l.Count = l.ReloadValue
		l.Reload = keepReload
		return
	}
	if l.Count > 0 {
		l.Count--
	}
}
