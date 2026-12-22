package apu

const (
	sweepShiftBits   = 0x07
	sweepNegateBit   = 0x08
	sweepPeriodBits  = 0x70
	sweepPeriodShift = 4
	sweepEnabledBit  = 0x80
)

type Sweep struct {
	Enabled bool
	Period  byte
	Negate  bool
	Shift   byte
	Reload  bool
	Divider byte
}

func (s *Sweep) writeControl(v byte) {
	s.Shift = v & sweepShiftBits
	s.Negate = v&sweepNegateBit != 0
	s.Period = (v & sweepPeriodBits) >> sweepPeriodShift
	s.Enabled = v&sweepEnabledBit != 0
	s.Reload = true
}

func (s *Sweep) clockDivider() {
	if s.Reload {
		s.Divider = s.Period
		s.Reload = false
		return
	}
	if s.Divider > 0 {
		s.Divider--
		return
	}
	s.Divider = s.Period
}
