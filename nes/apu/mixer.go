package apu

// The mixer formulas' constants (nesdev wiki, APU Mixer). The wiki doesn't
// say where they come from.
const (
	mixPulseScale = 95.88
	mixTNDScale   = 159.79

	mixPulseDivisor    = 8128
	mixTriangleDivisor = 8227
	mixNoiseDivisor    = 12241
	mixDMCDivisor      = 22638

	mixGroupOffset = 100 // added in both groups' denominators
)

type Outputs struct {
	Pulse1   byte
	Pulse2   byte
	Triangle byte
	Noise    byte
	DMC      byte
}

func Mix(o Outputs) float32 {
	pulse := mixPulseScale / (mixPulseDivisor/(float32(o.Pulse1)+float32(o.Pulse2)) + mixGroupOffset)
	tnd := mixTNDScale / (1/(float32(o.Triangle)/mixTriangleDivisor+float32(o.Noise)/mixNoiseDivisor+float32(o.DMC)/mixDMCDivisor) + mixGroupOffset)
	return pulse + tnd
}

func (a *APU) Outputs() Outputs {
	return Outputs{
		Pulse1:   a.Pulse1Output(),
		Pulse2:   a.Pulse2Output(),
		Triangle: a.TriangleOutput(),
		Noise:    a.NoiseOutput(),
		DMC:      a.DMCOutput(),
	}
}
