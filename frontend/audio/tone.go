package audio

import "math"

// Tone is a test source: a sine wave at the CPU rate, standing in for the
// Core's mixed level until the Core's audio batch exists.
type Tone struct {
	freq, amp float64
	n         uint64 // how many samples have been made
}

// NewTone returns a sine wave of freq Hz and peak amplitude amp.
func NewTone(freq, amp float64) *Tone {
	return &Tone{freq: freq, amp: amp}
}

// Fill writes the next len(dst) samples of the tone, carrying on from where
// the last call stopped.
func (t *Tone) Fill(dst []float32) {
	for i := range dst {
		// Counting whole samples keeps the phase exact however long it runs.
		cycles := math.Mod(t.freq*float64(t.n)/CPURate, 1)
		dst[i] = float32(t.amp * math.Sin(2*math.Pi*cycles))
		t.n++
	}
}
