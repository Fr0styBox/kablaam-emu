package apu

const (
	noisePeriodIndexBits = 0x0F
	noiseModeBit         = 0x80
)

const (
	noiseShiftRegisterPowerOn = 0x0001
	noiseFeedbackSourceBit    = 0x01
	noiseRandomBitShift       = 1
	noisePeriodicBitShift     = 6
	noiseFeedbackBitShift     = 14
	noiseMuteBit              = 0x01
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
	otherBit := noiseRandomBitShift
	if n.Mode {
		otherBit = noisePeriodicBitShift
	}
	feedback := (n.ShiftRegister ^ n.ShiftRegister>>otherBit) & noiseFeedbackSourceBit
	n.ShiftRegister >>= 1
	n.ShiftRegister |= feedback << noiseFeedbackBitShift
}

func (n *Noise) output(count, volume byte) byte {
	if count == 0 || n.ShiftRegister&noiseMuteBit != 0 {
		return 0
	}
	return volume
}
