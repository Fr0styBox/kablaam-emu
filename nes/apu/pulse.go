package apu

const (
	pulseDutyShift      = 6
	pulsePeriodHighBits = 0x7
	pulsePeriodShift    = 8
	pulsePeriodLowMask  = 0xFF
	pulsePeriodHighMask = pulsePeriodLowMask << pulsePeriodShift

	pulseCPUCyclesPerTimerClock = 2
	pulseWaveformLastStep       = 7
)

var pulseDutyOutputs = [4][8]byte{
	0: {0, 1, 0, 0, 0, 0, 0, 0},
	1: {0, 1, 1, 0, 0, 0, 0, 0},
	2: {0, 1, 1, 1, 1, 0, 0, 0},
	3: {1, 0, 0, 1, 1, 1, 1, 1},
}

type Pulse struct {
	Duty   byte
	Period uint16
	Timer  int
	Step   byte
}

func (p *Pulse) writeDuty(v byte) {
	p.Duty = v >> pulseDutyShift
}

func (p *Pulse) writePeriodLow(v byte) {
	p.Period &= pulsePeriodHighMask
	p.Period |= uint16(v)
}

func (p *Pulse) writePeriodHigh(v byte) {
	p.Period &= pulsePeriodLowMask
	p.Period |= uint16(v&pulsePeriodHighBits) << pulsePeriodShift
}

func (p *Pulse) restartWaveform() {
	p.Step = 0
}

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

func (p *Pulse) output(count, volume byte) byte {
	if count == 0 {
		return 0
	}
	return pulseDutyOutputs[p.Duty][p.Step] * volume
}
