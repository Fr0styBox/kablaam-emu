package apu

const pulseDutyShift = 6

type Pulse struct {
	Duty   byte
	Period uint16
	Timer  int
	Step   byte
}

func (p *Pulse) writeDuty(v byte) {
	p.Duty = v >> pulseDutyShift
}
