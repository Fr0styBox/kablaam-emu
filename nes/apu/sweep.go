package apu

// The bits of a sweep register, $4001 or $4005.
const (
	sweepShiftBits   = 0x07 // bits 2-0: how far the period is shifted to make the change
	sweepNegateBit   = 0x08 // bit 3: the change is subtracted, not added
	sweepPeriodBits  = 0x70 // bits 6-4: the divider's period
	sweepPeriodShift = 4    // the divider period's lowest bit
	sweepEnabledBit  = 0x80 // bit 7: the sweep may update the pulse's period
)

// Sweep is the unit that slides a pulse channel's pitch. Its divider, run by the
// frame counter's half-frame clocks, sets how often the pulse's Period moves to
// a target worked out from that Period, Negate and Shift. The target isn't a
// field, since it follows from those three: Pulse.targetPeriod returns it, and
// Pulse.updatePeriod makes the move. Its fields are state, so Tooling can save
// and inspect them (ADR 0003).
type Sweep struct {
	Enabled bool // register bit 7: updates happen; muting doesn't depend on it
	Period  byte // register bits 6-4: the divider's reload value, so updates come every Period+1 half-frames; not the pulse's own Period
	Negate  bool // register bit 3: subtract the change, raising the pitch
	Shift   byte // register bits 2-0: the change is the pulse's Period shifted right by this; 0 stops updates
	Reload  bool // set by a register write; the next half-frame clock reloads Divider and clears it
	Divider byte // half-frame clocks until the one that can update the pulse; a clock at 0 does so and reloads from Period
}

// writeControl handles a write to the channel's sweep register. Divider waits
// for the next half-frame clock, which Reload makes restart it.
func (s *Sweep) writeControl(v byte) {
	s.Shift = v & sweepShiftBits
	s.Negate = v&sweepNegateBit != 0
	s.Period = (v & sweepPeriodBits) >> sweepPeriodShift
	s.Enabled = v&sweepEnabledBit != 0
	s.Reload = true
}

// clockDivider is a half-frame clock: Divider reloads from Period at 0 or when
// Reload is set, and otherwise counts down. It runs even while the sweep is
// disabled or muting its pulse.
func (s *Sweep) clockDivider() {
	if s.Reload || s.Divider == 0 {
		s.Divider = s.Period
		s.Reload = false
		return
	}
	s.Divider--
}
