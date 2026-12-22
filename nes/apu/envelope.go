package apu

const (
	pulse12NoisePeriodBits        = 0x0F
	pulse12NoiseConstantVolumeBit = 0x10
)

const decayMaxValue = 15

type Envelope struct {
	ConstantVolume bool
	Period         byte
	Start          bool
	Divider        byte
	Decay          byte
}

func (e *Envelope) writeControl(v byte) {
	e.ConstantVolume = v&pulse12NoiseConstantVolumeBit != 0
	e.Period = v & pulse12NoisePeriodBits
}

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

func (e *Envelope) Volume() byte {
	if !e.ConstantVolume {
		return e.Decay
	}
	return e.Period
}
