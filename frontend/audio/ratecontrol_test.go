package audio_test

import (
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

func TestAdjustRatio(t *testing.T) {
	const (
		nominal = 37.29
		target  = audio.TargetFill
		frame   = audio.SampleRate / audio.FrameRate // device samples in a Frame
	)
	cases := []struct {
		name string
		fill int
		// want says which side of nominal the ratio lands on: -1 below, 0
		// at, +1 above.
		want int
	}{
		{"at the target leaves the ratio alone", target, 0},
		{"a fuller buffer raises the ratio, so fewer samples are made", target + frame/2, +1},
		{"an emptier buffer lowers the ratio, so more samples are made", target - frame/2, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := audio.AdjustRatio(nominal, tc.fill, target)
			switch {
			case tc.want == 0 && got != nominal:
				t.Errorf("ratio = %v, want %v", got, nominal)
			case tc.want > 0 && got <= nominal:
				t.Errorf("ratio = %v, want above %v", got, nominal)
			case tc.want < 0 && got >= nominal:
				t.Errorf("ratio = %v, want below %v", got, nominal)
			}
		})
	}
}

func TestAdjustRatioNeverMovesMoreThanTheLimit(t *testing.T) {
	const nominal = 37.29
	for _, fill := range []int{0, 1, audio.TargetFill / 2, audio.TargetFill * 2, audio.TargetFill * 10, 1 << 30} {
		got := audio.AdjustRatio(nominal, fill, audio.TargetFill)
		if moved := math.Abs(got/nominal - 1); moved > audio.MaxRatioAdjust+1e-12 {
			t.Errorf("fill %d moved the ratio by %.4f%%, want at most %.1f%%", fill, moved*100, audio.MaxRatioAdjust*100)
		}
	}
}

// The further from the target, the bigger the correction, until the limit.
func TestAdjustRatioGrowsWithError(t *testing.T) {
	const nominal = 37.29
	prev := nominal
	for _, extra := range []int{1, 50, 200, 400} {
		got := audio.AdjustRatio(nominal, audio.TargetFill+extra, audio.TargetFill)
		if got <= prev {
			t.Errorf("%d samples over the target gave ratio %v, want above %v", extra, got, prev)
		}
		prev = got
	}
}
