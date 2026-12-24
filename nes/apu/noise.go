package apu

const (
	noisePeriodIndexBits   = 0x0F
	noiseModeBit           = 0x80
	noiseFeedbackSourceBit = 0x01
	noiseRandomBitShift    = 1
	noisePeriodicBitShift  = 6
	noiseFeedbackShift     = 1
	noiseFeedbackBitShift  = 14
)

var noisePeriods = [16]int{
	4, 8, 16, 32, 64, 96, 128, 160,
	202, 254, 380, 508, 762, 1016, 2034, 4068,
}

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

func (n *Noise) clockTimer() {
	if n.Timer > 0 {
		n.Timer--
		return
	}
	n.Timer = noisePeriods[n.PeriodIndex] - 1
	n.clockShiftRegister()
}

func (n *Noise) clockShiftRegister() {
	feedbackBit := (n.ShiftRegister >> noiseRandomBitShift) & 0x01
	if n.Mode {
		feedbackBit = (n.ShiftRegister >> noisePeriodicBitShift) & 0x01
	}
	feedback := n.ShiftRegister&noiseFeedbackSourceBit ^ feedbackBit
	n.ShiftRegister >>= noiseFeedbackShift
	n.ShiftRegister |= feedback << noiseFeedbackBitShift
}
