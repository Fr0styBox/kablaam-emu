package audio_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

// resampleAll runs x through a fresh resampler at the nominal ratio, in
// Frame-sized pieces as the pipeline does.
func resampleAll(x []float32) []float32 {
	r := audio.NewResampler(audio.CPURate, audio.SampleRate)
	var out []float32
	for len(x) > 0 {
		n := min(audio.CyclesPerFrame, len(x))
		out = r.Process(x[:n], out)
		x = x[n:]
	}
	return out
}

func TestResamplerOutputCount(t *testing.T) {
	const seconds = 2
	x := make([]float32, audio.CPURate*seconds)
	got := len(resampleAll(x))
	want := audio.SampleRate * seconds
	// The last few outputs wait for input that hasn't arrived.
	if got < want-32 || got > want {
		t.Errorf("%d CPU cycles gave %d samples, want about %d", len(x), got, want)
	}
}

func TestResamplerKeepsFrequency(t *testing.T) {
	const (
		settle = 200 // output samples skipped at the start
		secs   = 1
	)
	for _, freq := range []float64{440, 1000, 5000, 15000} {
		t.Run(fmt.Sprintf("%v Hz", freq), func(t *testing.T) {
			x := sine(freq, 1, audio.CPURate, audio.CPURate*secs)
			out := resampleAll(x)[settle:]
			// The tone is at freq in the output, and nowhere else matters:
			// compare it with a nearby frequency it must not be.
			at := amplitudeAt(out, freq, audio.SampleRate)
			off := amplitudeAt(out, freq*1.05, audio.SampleRate)
			if at < 0.95 || at > 1.05 {
				t.Errorf("%v Hz came out with amplitude %.3f, want about 1", freq, at)
			}
			if off > 0.05 {
				t.Errorf("%v Hz tone leaks %.3f at 5%% higher: its frequency moved", freq, off)
			}
		})
	}
}

// A tone above the output's Nyquist frequency (24 kHz) would fold back into
// the audible band if the resampler didn't filter it first.
func TestResamplerAliasingStaysBelowThreshold(t *testing.T) {
	const (
		settle       = 200
		maxAliasGain = 0.01 // -40 dB
	)
	cases := []struct {
		freq  float64 // Hz, above 24 kHz
		alias float64 // Hz, where it would fold to
	}{
		{30_000, 18_000},
		{36_000, 12_000},
		{47_000, 1_000},
		{100_000, 4_000},  // 100000 mod 48000
		{500_000, 20_000}, // 500000 mod 48000 = 20000
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%v Hz folding to %v Hz", tc.freq, tc.alias), func(t *testing.T) {
			x := sine(tc.freq, 1, audio.CPURate, audio.CPURate)
			out := resampleAll(x)[settle:]
			got := amplitudeAt(out, tc.alias, audio.SampleRate)
			if got > maxAliasGain {
				t.Errorf("%v Hz aliased to %v Hz at %.4f, want at most %v", tc.freq, tc.alias, got, maxAliasGain)
			}
		})
	}
}

func TestResamplerKeepsDC(t *testing.T) {
	x := make([]float32, audio.CPURate/2)
	for i := range x {
		x[i] = 0.5
	}
	out := resampleAll(x)
	if got := mean(out[1000:]); math.Abs(got-0.5) > 0.001 {
		t.Errorf("DC 0.5 came out as %v", got)
	}
}

// The same signal in different piece sizes gives the same samples.
func TestResamplerIsIndependentOfPieceSize(t *testing.T) {
	x := sine(1000, 1, audio.CPURate, 200_000)
	want := audio.NewResampler(audio.CPURate, audio.SampleRate).Process(x, nil)

	r := audio.NewResampler(audio.CPURate, audio.SampleRate)
	var got []float32
	rest := x
	for _, n := range []int{1, 999, 12_345, 50_000, 136_655} {
		got = r.Process(rest[:n], got)
		rest = rest[n:]
	}
	if len(got) != len(want) {
		t.Fatalf("pieces gave %d samples, whole gave %d", len(got), len(want))
	}
	for i := range want {
		// Trimming the input shifts the position by whole samples, which
		// rounds a little differently.
		if math.Abs(float64(got[i]-want[i])) > 1e-6 {
			t.Fatalf("sample %d: pieces %v, whole %v", i, got[i], want[i])
		}
	}
}

func TestResamplerRatio(t *testing.T) {
	r := audio.NewResampler(audio.CPURate, audio.SampleRate)
	if got, want := r.NominalRatio(), float64(audio.CPURate)/audio.SampleRate; got != want {
		t.Errorf("nominal ratio = %v, want %v", got, want)
	}
	x := make([]float32, audio.CPURate)
	base := len(r.Process(x, nil))

	slow := audio.NewResampler(audio.CPURate, audio.SampleRate)
	slow.SetRatio(slow.NominalRatio() * 1.005)
	fewer := len(slow.Process(x, nil))
	if fewer >= base {
		t.Errorf("a ratio 0.5%% higher gave %d samples, want fewer than %d", fewer, base)
	}
}

// BenchmarkResamplerFrame is the cost of resampling one Frame: it must stay
// far under a Frame's 16.7 ms.
func BenchmarkResamplerFrame(b *testing.B) {
	r := audio.NewResampler(audio.CPURate, audio.SampleRate)
	x := sine(1000, 1, audio.CPURate, audio.CyclesPerFrame)
	var out []float32
	for b.Loop() {
		out = r.Process(x, out[:0])
	}
}
