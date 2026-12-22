package apu

// The envelope's bits of a control register, in the layout $4000, $4004 and
// $400C share. Bit 5, the loop flag, is also the length counter's halt bit,
// pulse12NoiseHaltBit.
const (
	pulse12NoisePeriodBits        = 0x0F // bits 3-0: the constant volume, or the divider's period
	pulse12NoiseConstantVolumeBit = 0x10 // bit 4: the volume is bits 3-0, not the decay level
)

// decayMaxValue is the decay level a start or a loop sets, the loudest volume.
const decayMaxValue = 15

// Envelope is the volume unit of a pulse or noise channel. Its divider, run by
// the frame counter's quarter-frame clocks, steps a decay level from 15 down to
// 0, a fade-out that can loop; the volume is that level, or a constant. The loop
// flag isn't a field: it is the Halt bit of the channel's LengthCounter. Its
// fields are state, so Tooling can save and inspect them (ADR 0003).
type Envelope struct {
	ConstantVolume bool // control register bit 4: Volume is Period, not Decay
	Period         byte // control register bits 3-0: the constant volume, and the divider's reload value either way
	Start          bool // set by a length register write; the next quarter-frame clock restarts the envelope and clears it
	Divider        byte // quarter-frame clocks until the one that steps Decay; a clock at 0 steps it and reloads Period, so Decay steps every Period+1 clocks
	Decay          byte // the decay level, 15 down to 0; it runs even while ConstantVolume hides it
}

// writeControl handles a write to the channel's control register. A new Period
// reaches the divider at its next reload, but a constant volume at once.
func (e *Envelope) writeControl(v byte) {
	e.ConstantVolume = v&pulse12NoiseConstantVolumeBit != 0
	e.Period = v & pulse12NoisePeriodBits
}

// clockQuarterFrame is a quarter-frame clock. A pending start takes the whole
// clock: Decay goes to 15 and Divider reloads. Otherwise Divider counts down,
// and a clock at 0 reloads it and steps Decay, which at 0 goes back to 15 if
// looping is set, or else stays there.
func (e *Envelope) clockQuarterFrame(looping bool) {
	if e.Start {
		e.Start = false
		e.Decay = decayMaxValue
		e.Divider = e.Period
		return
	}
	if e.Divider > 0 {
		e.Divider--
		return
	}
	e.Divider = e.Period
	if e.Decay > 0 {
		e.Decay--
		return
	}
	if looping {
		e.Decay = decayMaxValue
	}
}

// Volume returns the envelope's output, 0-15. It ignores the length counter:
// silencing a channel whose count is 0 is the channel's job.
func (e *Envelope) Volume() byte {
	if e.ConstantVolume {
		return e.Period
	}
	return e.Decay
}
