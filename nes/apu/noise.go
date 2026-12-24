package apu

const (
	noisePeriodIndexBits = 0x0F
	noiseModeBit         = 0x80
)

type Noise struct {
	Mode          bool
	PeriodIndex   byte
	Timer         int
	ShiftRegister uint16
}

func (n *Noise) writePeriod(v byte) {
	n.Mode = v&noiseModeBit != 0
	n.PeriodIndex = v & noisePeriodIndexBits
}
