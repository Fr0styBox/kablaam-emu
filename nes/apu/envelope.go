package apu

const (
	pulse12NoisePeriodBits        = 0x0F
	pulse12NoiseConstantVolumeBit = 0x10
)

type Envelope struct {
	ConstantVolume bool
	Period         byte
	Start          bool
	Divider        byte
	Decay          byte
}

func (e *Envelope) envelopeControl(v byte) {
	e.ConstantVolume = v&pulse12NoiseConstantVolumeBit != 0
	e.Period = v & pulse12NoisePeriodBits
}
