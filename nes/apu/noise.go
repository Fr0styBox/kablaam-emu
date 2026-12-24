package apu

const (
	noisePeriodBits = 0x0F
	noiseModeBit    = 0x80
)

type Noise struct {
	Mode          bool
	PeriodIndex   byte
	Timer         int
	ShiftRegister uint16
}

func (n *Noise) writeControl(v byte) {
	n.Mode = v&noiseModeBit != 0
	n.PeriodIndex = v & noisePeriodBits
}
