package audio_test

import "math"

// sine returns n samples of a sine wave of the given amplitude and frequency
// at sampleRate, starting at phase 0.
func sine(freq, amp, sampleRate float64, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(amp * math.Sin(2*math.Pi*freq*float64(i)/sampleRate))
	}
	return out
}

// amplitudeAt measures how big the sine of the given frequency is in x, by
// correlating x with a sine and a cosine of that frequency (one DFT bin).
// It is exact when x holds a whole number of cycles, and close for a long x.
func amplitudeAt(x []float32, freq, sampleRate float64) float64 {
	var re, im float64
	for i, v := range x {
		phase := 2 * math.Pi * freq * float64(i) / sampleRate
		re += float64(v) * math.Cos(phase)
		im += float64(v) * math.Sin(phase)
	}
	return 2 * math.Hypot(re, im) / float64(len(x))
}

// mean returns the average of x.
func mean(x []float32) float64 {
	var sum float64
	for _, v := range x {
		sum += float64(v)
	}
	return sum / float64(len(x))
}
