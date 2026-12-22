package apu

const pulseDutyShift = 6

const pulsePeriodUpperBits = 0x7

type Pulse struct {
	Duty   byte
	Period uint16
	Timer  int
	Step   byte
}

func (p *Pulse) writeDuty(v byte) {
	p.Duty = v >> pulseDutyShift
}

func (p *Pulse) writeTimerLow(v byte) {
	p.Period &= 0xFF00 // clear only the lower byte
	p.Period |= uint16(v)
}

func (p *Pulse) writeTimerHigh(v byte) {
	p.Period &= 0x00FF                              // clear only the upper byte
	p.Period |= uint16(v&pulsePeriodUpperBits) << 8 // shift bits a whole byte for load
}
