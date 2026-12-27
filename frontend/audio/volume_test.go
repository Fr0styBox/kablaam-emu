package audio_test

import (
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

// volumeSettle is more samples than a change of volume takes to come through.
const volumeSettle = 2 * audio.FadeSamples

// steadyVolume returns a Volume that has settled at volume.
func steadyVolume(volume int) *audio.Volume {
	v := audio.NewVolume()
	v.Set(volume)
	v.Process(make([]float32, volumeSettle))
	return v
}

func TestVolumeScalesTheOutput(t *testing.T) {
	// The gain is the square of the volume, so that each step sounds about as
	// large as the last.
	tests := []struct {
		volume int
		want   float64 // what a level of 0.5 comes out as
	}{
		{100, 0.5},
		{80, 0.32},
		{50, 0.125},
		{10, 0.005},
		{0, 0},
	}
	for _, tt := range tests {
		x := filled(10, 0.5)
		steadyVolume(tt.volume).Process(x)
		for _, got := range x {
			if math.Abs(float64(got)-tt.want) > 1e-6 {
				t.Errorf("volume %d turned 0.5 into %v, want %v", tt.volume, got, tt.want)
				break
			}
		}
	}
}

func TestVolumeStartsFull(t *testing.T) {
	x := filled(1, 0.5)
	audio.NewVolume().Process(x)
	if x[0] != 0.5 {
		t.Errorf("a new Volume turned 0.5 into %v, want it unchanged", x[0])
	}
}

func TestVolumeChangesWithoutAJump(t *testing.T) {
	const maxStep = 0.005 // of a level of 1: a jump of 1 is a loud click
	for _, change := range [][2]int{{100, 0}, {0, 100}, {80, 70}} {
		v := steadyVolume(change[0])
		x := filled(volumeSettle, 1)
		last := float64(change[0]*change[0]) / (100 * 100)
		v.Set(change[1])
		v.Process(x)
		for i, got := range x {
			if step := math.Abs(float64(got) - last); step > maxStep {
				t.Fatalf("volume %d to %d: sample %d jumps %v, want at most %v", change[0], change[1], i, step, maxStep)
			}
			last = float64(got)
		}
	}
}

func TestPipelineObeysTheVolume(t *testing.T) {
	peak := func(volume int) float64 {
		p := audio.NewPipeline()
		p.SetVolume(volume)
		heard, _ := simulate(p, audio.NewTone(1000, 0.5), 20, audio.SampleRate)
		var most float64
		for _, v := range heard[len(heard)/2:] {
			most = max(most, math.Abs(float64(v)))
		}
		return most
	}
	full := peak(100)
	if full < 0.4 {
		t.Fatalf("the tone's peak at volume 100 = %v, want about 0.5", full)
	}
	if got, want := peak(50), full/4; math.Abs(got-want) > 0.001 {
		t.Errorf("the tone's peak at volume 50 = %v, want %v, a quarter of it at 100", got, want)
	}
	if got := peak(0); got != 0 {
		t.Errorf("the tone's peak at volume 0 = %v, want silence", got)
	}
}
