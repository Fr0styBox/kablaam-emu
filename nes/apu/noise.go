package apu

// The bits of $400E. Bits 4-6 are unused.
const (
	noisePeriodIndexBits = 0x0F // bits 3-0: the index into noisePeriods
	noiseModeBit         = 0x80 // bit 7: the shift register's mode
)

// The shift register's 15 bits. Each clock shifts it right and feeds back bit 0
// XOR another bit, which the mode picks. Bit 0 is also the channel's output, the
// other way up.
const (
	noiseShiftRegisterPowerOn = 0x0001 // not 0, which feeds back only 0s, so the register would never leave it
	noiseFeedbackSourceBit    = 0x01   // bit 0: in the feedback in both modes
	noiseRandomBitShift       = 1      // bit 1: the other feedback bit in mode 0
	noisePeriodicBitShift     = 6      // bit 6: the other feedback bit in mode 1
	noiseFeedbackBitShift     = 14     // bit 14: where the feedback goes in
	noiseMuteBit              = 0x01   // bit 0: while set, the channel outputs 0
)

// noisePeriods is the timer's period in CPU cycles for each PeriodIndex, NTSC
// (nesdev wiki, APU Noise). The shift register clocks once every period.
var noisePeriods = [16]int{
	4, 8, 16, 32, 64, 96, 128, 160,
	202, 254, 380, 508, 762, 1016, 2034, 4068,
}

// Noise is the noise channel's waveform generator: a timer that clocks a shift
// register, whose bit 0 is the waveform. Its bits come out in a fixed order that
// repeats after 32767 clocks in mode 0, long enough to sound random, and after 93
// or 31 in mode 1, short enough to sound like a pitched buzz. The channel's volume
// is its Envelope, and its LengthCounter silences it. Its fields are state, so
// Tooling can save and inspect them (ADR 0003). A zero ShiftRegister stays 0;
// PowerOn starts it at 1.
type Noise struct {
	Mode          bool   // $400E bit 7: the short sequence, not the long one
	PeriodIndex   byte   // $400E bits 3-0: the index into noisePeriods
	Timer         int    // CPU cycles until the next clock; at 0 the next cycle clocks ShiftRegister and reloads the period minus 1
	ShiftRegister uint16 // 15 bits; the channel outputs its volume while bit 0 is clear
}

// writePeriod handles a $400E write. The new period takes effect at the timer's
// next reload, and the new mode at the shift register's next clock; neither
// restarts anything.
func (n *Noise) writePeriod(v byte) {
	n.Mode = v&noiseModeBit != 0
	n.PeriodIndex = v & noisePeriodIndexBits
}

// clockTimer runs the timer for one CPU cycle, whether or not the channel is
// sounding. At 0 it reloads and clocks the shift register.
func (n *Noise) clockTimer() {
	if n.Timer > 0 {
		n.Timer--
		return
	}
	n.Timer = noisePeriods[n.PeriodIndex] - 1
	n.clockShiftRegister()
}

// clockShiftRegister is one clock of the shift register: right by one, with the
// feedback, taken before the shift, going into bit 14.
func (n *Noise) clockShiftRegister() {
	otherBit := noiseRandomBitShift
	if n.Mode {
		otherBit = noisePeriodicBitShift
	}
	feedback := (n.ShiftRegister ^ n.ShiftRegister>>otherBit) & noiseFeedbackSourceBit
	n.ShiftRegister >>= 1
	n.ShiftRegister |= feedback << noiseFeedbackBitShift
}

// output returns the channel's level, 0-15, from its length counter's count and
// its envelope's volume: the volume while bit 0 of the shift register is clear, or
// 0 while it is set or once the count has run out.
func (n *Noise) output(count, volume byte) byte {
	if count == 0 || n.ShiftRegister&noiseMuteBit != 0 {
		return 0
	}
	return volume
}
