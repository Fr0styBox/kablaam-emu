package apu

// The register bits a pulse channel's waveform reads, and the sequencer's
// timing. The 11-bit period is split over two registers: its low 8 bits are the
// whole of $4002 or $4006, and its high 3 are bits 2-0 of $4003 or $4007.
const (
	pulseDutyShift      = 6                                      // $4000 and $4004 bits 7-6: the duty
	pulsePeriodHighBits = 0x7                                    // $4003 and $4007 bits 2-0: the period's high bits
	pulsePeriodShift    = 8                                      // where the high bits sit in Period
	pulsePeriodLowMask  = 0xFF                                   // Period's low byte
	pulsePeriodHighMask = pulsePeriodLowMask << pulsePeriodShift // Period's high byte

	pulseCPUCyclesPerTimerClock = 2 // hardware clocks the timer every other CPU cycle
	pulseWaveformLastStep       = 7 // the step the waveform wraps to 0 after

	// The periods a pulse sounds at. The sweep mutes it while Period is below
	// the first or the target period is above the second.
	pulseMinPeriod = 8     // fixed in hardware; it plays about 12.4 kHz
	pulseMaxPeriod = 0x7FF // the largest value 11 bits hold

	// How each channel's sweep negates its change, a wiring difference no
	// register controls: pulse 1 adds the ones' complement, -change-1, and
	// pulse 2 the two's complement, -change (nesdev wiki, APU Sweep).
	pulse1OnesComplement = true
	pulse2OnesComplement = false
)

// pulseDutyOutputs is the waveform of each duty, by step in the order they are
// heard: 1 where the channel outputs its volume, 0 where it is low. The duties
// are high for 1/8, 1/4, 1/2 and 3/4 of the waveform; duty 3 is duty 1 inverted.
// Hardware counts its steps down through a mirrored table, which plays the same
// (nesdev wiki, APU Pulse).
var pulseDutyOutputs = [4][8]byte{
	0: {0, 1, 0, 0, 0, 0, 0, 0},
	1: {0, 1, 1, 0, 0, 0, 0, 0},
	2: {0, 1, 1, 1, 1, 0, 0, 0},
	3: {1, 0, 0, 1, 1, 1, 1, 1},
}

// Pulse is a pulse channel's waveform generator: a timer that clocks a
// sequencer through the 8 steps of a duty pattern. A waveform lasts
// 16*(Period+1) CPU cycles, which sets the note's pitch. The channel's volume
// is its Envelope, its LengthCounter silences it, and its Sweep moves Period and
// mutes it. Its fields are state, so Tooling can save and inspect them (ADR
// 0003).
type Pulse struct {
	Duty   byte   // control register bits 7-6: which waveform plays, an index into pulseDutyOutputs
	Period uint16 // the 11-bit timer period from the timer and length registers; a step lasts 2*(Period+1) CPU cycles
	Timer  int    // CPU cycles until the next step; at 0 the next cycle moves Step and reloads 2*(Period+1)-1
	Step   byte   // the waveform's current step, 0-7, counting up
}

// writeDuty handles the duty bits of a control register write. The new waveform
// plays at once, from the current step.
func (p *Pulse) writeDuty(v byte) {
	p.Duty = v >> pulseDutyShift
}

// writePeriodLow handles a timer register write, the period's low 8 bits. Like
// writePeriodHigh, it leaves Timer alone: a new period takes effect at the next
// reload.
func (p *Pulse) writePeriodLow(v byte) {
	p.Period &= pulsePeriodHighMask
	p.Period |= uint16(v)
}

// writePeriodHigh handles the period's high 3 bits in a length register write.
// The rest of the byte is the length counter load.
func (p *Pulse) writePeriodHigh(v byte) {
	p.Period &= pulsePeriodLowMask
	p.Period |= uint16(v&pulsePeriodHighBits) << pulsePeriodShift
}

// restartWaveform goes back to the waveform's first step. A length register
// write calls it, whether or not the channel is enabled, and so does the wrap
// after the last step. Timer keeps counting.
func (p *Pulse) restartWaveform() {
	p.Step = 0
}

// clockTimer runs the timer for one CPU cycle, whether or not the channel is
// sounding. At 0 it moves to the next step and reloads. Timer counts CPU
// cycles, so the reload is the hardware period doubled, less this cycle; that
// spares the APU from tracking odd and even cycles.
func (p *Pulse) clockTimer() {
	if p.Timer > 0 {
		p.Timer--
		return
	}
	if p.Step == pulseWaveformLastStep {
		p.restartWaveform()
	} else {
		p.Step++
	}
	p.Timer = pulseCPUCyclesPerTimerClock*(int(p.Period)+1) - 1
}

// output returns the channel's level, 0-15, from its length counter's count and
// its envelope's volume: the volume on a high step, or 0 on a low one, once the
// count has run out, or while the sweep mutes the channel.
func (p *Pulse) output(count, volume byte, sweep Sweep, onesComplement bool) byte {
	target := p.targetPeriod(sweep, onesComplement)
	if count == 0 || p.muted(target) {
		return 0
	}
	return pulseDutyOutputs[p.Duty][p.Step] * volume
}

// muted reports whether the sweep silences the channel, given its target
// period. It holds even while the sweep is disabled or its shift is 0. The
// length counter is left out: it silences the output too, but unlike this it
// doesn't stop the sweep from updating Period.
func (p *Pulse) muted(target uint16) bool {
	return p.Period < pulseMinPeriod || target > pulseMaxPeriod
}

// targetPeriod returns the period the sweep would move to next: Period plus
// itself shifted right, or less that if Negate is set. onesComplement, true for
// pulse 1, subtracts one more. A target below zero is 0; without that check it
// would wrap to $FFFF, and muted would silence the channel.
func (p *Pulse) targetPeriod(sweep Sweep, onesComplement bool) uint16 {
	change := p.Period >> sweep.Shift
	target := p.Period + change
	if sweep.Negate {
		target = p.Period - change
		if onesComplement && target > 0 {
			target--
		}
	}
	return target
}

// updatePeriod is a half-frame clock: it moves Period to the sweep's target if
// the divider is at 0, the sweep is enabled with a non-zero shift, and it isn't
// muting the channel. It must run before the same clock's clockDivider. Timer
// is left alone, as in writePeriodLow.
func (p *Pulse) updatePeriod(sweep Sweep, onesComplement bool) {
	target := p.targetPeriod(sweep, onesComplement)
	if sweep.Divider == 0 && sweep.Enabled && sweep.Shift != 0 && !p.muted(target) {
		p.Period = target
	}
}
