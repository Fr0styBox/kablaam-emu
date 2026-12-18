package audio_test

import (
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

// A filter is judged by what it does to a sine wave at the CPU rate: how much
// of it comes out, the gain, once the filter has settled.
func TestFilterGain(t *testing.T) {
	const (
		settle  = 200_000 // input samples skipped while the filter settles
		measure = 400_000 // input samples measured
	)
	cases := []struct {
		name    string
		filter  func() audio.Filter
		freq    float64 // Hz
		minGain float64
		maxGain float64
	}{
		{"90 Hz high-pass passes 1 kHz", func() audio.Filter { return audio.NewHighPass(audio.HighPass1Hz, audio.CPURate) }, 1000, 0.99, 1.01},
		{"90 Hz high-pass cuts 20 Hz", func() audio.Filter { return audio.NewHighPass(audio.HighPass1Hz, audio.CPURate) }, 20, 0, 0.25},
		{"90 Hz high-pass is 3 dB down at its corner", func() audio.Filter { return audio.NewHighPass(audio.HighPass1Hz, audio.CPURate) }, audio.HighPass1Hz, 0.70, 0.72},
		{"440 Hz high-pass is 3 dB down at its corner", func() audio.Filter { return audio.NewHighPass(audio.HighPass2Hz, audio.CPURate) }, audio.HighPass2Hz, 0.70, 0.72},
		{"440 Hz high-pass cuts 90 Hz", func() audio.Filter { return audio.NewHighPass(audio.HighPass2Hz, audio.CPURate) }, 90, 0, 0.25},
		{"14 kHz low-pass passes 1 kHz", func() audio.Filter { return audio.NewLowPass(audio.LowPassHz, audio.CPURate) }, 1000, 0.99, 1.01},
		{"14 kHz low-pass is 3 dB down at its corner", func() audio.Filter { return audio.NewLowPass(audio.LowPassHz, audio.CPURate) }, audio.LowPassHz, 0.69, 0.72},
		{"14 kHz low-pass attenuates 100 kHz", func() audio.Filter { return audio.NewLowPass(audio.LowPassHz, audio.CPURate) }, 100_000, 0, 0.2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x := sine(tc.freq, 1, audio.CPURate, settle+measure)
			tc.filter().Process(x)
			got := amplitudeAt(x[settle:], tc.freq, audio.CPURate)
			if got < tc.minGain || got > tc.maxGain {
				t.Errorf("gain at %v Hz = %.4f, want %.2f to %.2f", tc.freq, got, tc.minGain, tc.maxGain)
			}
		})
	}
}

func TestHighPassRemovesDC(t *testing.T) {
	const level = 0.8
	for _, cutoff := range []float64{audio.HighPass1Hz, audio.HighPass2Hz} {
		x := make([]float32, 600_000)
		for i := range x {
			x[i] = level
		}
		audio.NewHighPass(cutoff, audio.CPURate).Process(x)
		if got := math.Abs(float64(x[len(x)-1])); got > 0.001 {
			t.Errorf("%v Hz high-pass: DC of %v left %v at the end, want about 0", cutoff, level, got)
		}
	}
}

func TestLowPassKeepsDC(t *testing.T) {
	const level = 0.8
	x := make([]float32, 100_000)
	for i := range x {
		x[i] = level
	}
	audio.NewLowPass(audio.LowPassHz, audio.CPURate).Process(x)
	if got := float64(x[len(x)-1]); math.Abs(got-level) > 0.001 {
		t.Errorf("low-pass turned DC %v into %v", level, got)
	}
}

// Process called twice on halves of a signal equals one call on the whole:
// the filter keeps its state between calls, as it must between Frames.
func TestFilterKeepsStateBetweenCalls(t *testing.T) {
	x := sine(300, 1, audio.CPURate, 20_000)
	whole := append([]float32(nil), x...)
	audio.NewHighPass(audio.HighPass2Hz, audio.CPURate).Process(whole)

	split := append([]float32(nil), x...)
	f := audio.NewHighPass(audio.HighPass2Hz, audio.CPURate)
	f.Process(split[:7_000])
	f.Process(split[7_000:])
	for i := range whole {
		if whole[i] != split[i] {
			t.Fatalf("sample %d: whole %v, split %v", i, whole[i], split[i])
		}
	}
}
