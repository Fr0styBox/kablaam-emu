package apu

// The mixer formulas' constants (nesdev wiki, APU Mixer). The wiki doesn't
// say where they come from. A smaller divisor makes a channel's step louder.
// The scales make the two groups add up to about 1 with every channel at its
// highest.
const (
	mixPulseScale = 95.88
	mixTNDScale   = 159.79

	mixPulseDivisor    = 8128
	mixTriangleDivisor = 8227
	mixNoiseDivisor    = 12241
	mixDMCDivisor      = 22638

	mixGroupOffset = 100 // added in both groups' denominators
)

// Outputs is the five channels' levels on one CPU cycle, before mixing. A
// channel set to 0 is silent to Mix, which is how the Frontend mutes one.
type Outputs struct {
	Pulse1   byte // 0-15
	Pulse2   byte // 0-15
	Triangle byte // 0-15
	Noise    byte // 0-15
	DMC      byte // 0-127
}

// Mix returns the mono level the channels make together, from 0 to about 1. As
// on hardware, it isn't a plain sum: the pulses are one group and the triangle,
// noise and DMC another, and within a group each channel adds less the louder
// the others are. So a high DMC level quietens the triangle and noise.
//
// A group whose channels are all 0 needs no special case: its inner division by
// 0 is +Inf in floating point, and the scale over +Inf is 0.
func Mix(o Outputs) float32 {
	pulse := mixPulseScale / (mixPulseDivisor/(float32(o.Pulse1)+float32(o.Pulse2)) + mixGroupOffset)
	tnd := mixTNDScale / (1/(float32(o.Triangle)/mixTriangleDivisor+float32(o.Noise)/mixNoiseDivisor+float32(o.DMC)/mixDMCDivisor) + mixGroupOffset)
	return pulse + tnd
}

// Outputs returns every channel's current level, for the Console to collect each
// CPU cycle (ADR 0006). Reading it changes nothing.
func (a *APU) Outputs() Outputs {
	return Outputs{
		Pulse1:   a.Pulse1Output(),
		Pulse2:   a.Pulse2Output(),
		Triangle: a.TriangleOutput(),
		Noise:    a.NoiseOutput(),
		DMC:      a.DMCOutput(),
	}
}
