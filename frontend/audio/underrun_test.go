package audio_test

import (
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

// audioRingOf returns a Ring holding n samples of the level.
func audioRingOf(n int, level float32) *audio.Ring {
	r := audio.NewRing(audio.TargetFill * 4)
	s := make([]float32, n)
	for i := range s {
		s[i] = level
	}
	r.Write(s)
	return r
}

func TestUnderrunPassesSamplesThroughWhenFull(t *testing.T) {
	r := audioRingOf(audio.TargetFill, 0.5)
	u := audio.NewUnderrun(audio.TargetFill)
	// First pull starts silent until the target fill is reached, which it
	// has been.
	dst := make([]float32, 480)
	u.Pull(dst, r)
	// The fade-in ramps up from silence, then holds the level.
	if got := dst[len(dst)-1]; got != 0.5 {
		t.Errorf("after the fade-in the level is %v, want 0.5", got)
	}
}

func TestUnderrunWaitsForTargetFillToStart(t *testing.T) {
	r := audioRingOf(audio.TargetFill-1, 0.5)
	u := audio.NewUnderrun(audio.TargetFill)
	dst := make([]float32, 480)
	u.Pull(dst, r)
	for i, v := range dst {
		if v != 0 {
			t.Fatalf("sample %d = %v with the buffer under target, want silence", i, v)
		}
	}
	if r.Len() != audio.TargetFill-1 {
		t.Errorf("waiting took samples from the buffer: %d left, want %d", r.Len(), audio.TargetFill-1)
	}
	// One more sample reaches the target, and playing starts.
	r.Write([]float32{0.5})
	u.Pull(dst, r)
	if dst[len(dst)-1] != 0.5 {
		t.Errorf("at the target fill it still output %v, want 0.5", dst[len(dst)-1])
	}
}

func TestUnderrunFadesToSilenceWhenDry(t *testing.T) {
	r := audioRingOf(audio.TargetFill, 0.5)
	u := audio.NewUnderrun(audio.TargetFill)
	drain := make([]float32, audio.TargetFill)
	u.Pull(drain, r) // plays everything there is
	// The next pull finds the buffer dry.
	dst := make([]float32, audio.FadeSamples*2)
	u.Pull(dst, r)

	if dst[0] <= 0 || dst[0] > 0.5 {
		t.Errorf("first dry sample = %v, want near the last level 0.5 and not above it", dst[0])
	}
	for i := 1; i < len(dst); i++ {
		if dst[i] > dst[i-1] {
			t.Fatalf("sample %d = %v rose from %v: a fade only falls", i, dst[i], dst[i-1])
		}
		if step := math.Abs(float64(dst[i] - dst[i-1])); step > 0.5/float64(audio.FadeSamples)*2 {
			t.Fatalf("step %d is %v, too big a jump for a fade over %d samples", i, step, audio.FadeSamples)
		}
	}
	if got := dst[audio.FadeSamples]; got != 0 {
		t.Errorf("%d samples into the fade the level is %v, want silence", audio.FadeSamples, got)
	}
	if got := dst[len(dst)-1]; got != 0 {
		t.Errorf("after the fade the level is %v, want silence", got)
	}
}

// A buffer that runs dry partway through a pull fades from where it ended,
// with no jump.
func TestUnderrunFadesFromTheLastRealSample(t *testing.T) {
	r := audioRingOf(audio.TargetFill, 0.5)
	u := audio.NewUnderrun(audio.TargetFill)
	dst := make([]float32, audio.TargetFill+100) // 100 more than there is
	u.Pull(dst, r)
	if dst[audio.TargetFill-1] != 0.5 {
		t.Fatalf("last real sample = %v, want 0.5", dst[audio.TargetFill-1])
	}
	if got := dst[audio.TargetFill]; got <= 0.4 || got > 0.5 {
		t.Errorf("first faded sample = %v, want just under 0.5", got)
	}
}

func TestUnderrunResumeWaitsForTargetFill(t *testing.T) {
	r := audioRingOf(audio.TargetFill, 0.5)
	u := audio.NewUnderrun(audio.TargetFill)
	dst := make([]float32, audio.TargetFill+audio.FadeSamples*2)
	u.Pull(dst, r) // dry, fades, goes silent

	// New samples arrive, but fewer than the target: still silent.
	r.Write(filled(audio.TargetFill-10, 0.5))
	out := make([]float32, 100)
	u.Pull(out, r)
	for i, v := range out {
		if v != 0 {
			t.Fatalf("sample %d = %v before the target fill was reached, want silence", i, v)
		}
	}
	r.Write(filled(10, 0.5))
	long := make([]float32, audio.FadeSamples*2)
	u.Pull(long, r)
	if long[len(long)-1] != 0.5 {
		t.Errorf("after the target fill it plays %v, want 0.5", long[len(long)-1])
	}
}

// Resuming ramps up from silence rather than starting at full level.
func TestUnderrunResumeFadesIn(t *testing.T) {
	r := audioRingOf(audio.TargetFill, 0.5)
	u := audio.NewUnderrun(audio.TargetFill)
	dst := make([]float32, audio.FadeSamples*2)
	u.Pull(dst, r)
	if dst[0] > 0.5/float32(audio.FadeSamples)*2 {
		t.Errorf("first sample = %v, want a ramp starting near silence", dst[0])
	}
	for i := 1; i <= audio.FadeSamples; i++ {
		if dst[i] < dst[i-1] {
			t.Fatalf("sample %d = %v fell from %v during the fade-in", i, dst[i], dst[i-1])
		}
	}
}

func filled(n int, level float32) []float32 {
	s := make([]float32, n)
	for i := range s {
		s[i] = level
	}
	return s
}
