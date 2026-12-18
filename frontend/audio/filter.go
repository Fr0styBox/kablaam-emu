package audio

import "math"

// A Filter changes a run of samples in place. It keeps its state between
// calls, so a signal can be fed to it in pieces, one Frame at a time.
type Filter interface {
	Process(samples []float32)
}

// HighPass is a first-order high-pass filter: it removes a steady level and
// the lowest frequencies, as the NES's output stage does.
type HighPass struct {
	alpha        float64
	prevIn, prev float64 // the last input and output
}

// NewHighPass returns a high-pass filter with its corner at cutoff Hz, for
// samples arriving at sampleRate Hz.
func NewHighPass(cutoff, sampleRate float64) *HighPass {
	rc := 1 / (2 * math.Pi * cutoff)
	dt := 1 / sampleRate
	return &HighPass{alpha: rc / (rc + dt)}
}

// Process filters samples in place.
func (f *HighPass) Process(samples []float32) {
	for i, x := range samples {
		in := float64(x)
		f.prev = f.alpha * (f.prev + in - f.prevIn)
		f.prevIn = in
		samples[i] = float32(f.prev)
	}
}

// LowPass is a first-order low-pass filter: it softens the highest
// frequencies, as the NES's output stage does.
type LowPass struct {
	alpha float64
	prev  float64 // the last output
}

// NewLowPass returns a low-pass filter with its corner at cutoff Hz, for
// samples arriving at sampleRate Hz.
func NewLowPass(cutoff, sampleRate float64) *LowPass {
	rc := 1 / (2 * math.Pi * cutoff)
	dt := 1 / sampleRate
	return &LowPass{alpha: dt / (rc + dt)}
}

// Process filters samples in place.
func (f *LowPass) Process(samples []float32) {
	for i, x := range samples {
		f.prev += f.alpha * (float64(x) - f.prev)
		samples[i] = float32(f.prev)
	}
}
