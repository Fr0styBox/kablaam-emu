package apu_test

import (
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// mixTolerance is how far a mixed level may be from the wanted one. It is
// wider than float32 rounding, and narrower than the error of the nesdev
// wiki's linear and lookup-table approximations, so only the full formulas
// pass.
const mixTolerance = 0.00001

// The wanted levels are worked out from the formulas on the nesdev wiki's APU
// Mixer page, outside this package.
func TestMix(t *testing.T) {
	tests := []struct {
		name string
		in   apu.Outputs // channels left out are 0
		want float64
	}{
		{
			name: "pulse 1 at 15 mixes to 0.149377",
			in:   apu.Outputs{Pulse1: 15},
			want: 0.149377,
		},
		{
			name: "pulse 2 at 8 mixes to 0.085914",
			in:   apu.Outputs{Pulse2: 8},
			want: 0.085914,
		},
		{
			name: "both pulses at 15 mix to 0.258483, less than twice one pulse",
			in:   apu.Outputs{Pulse1: 15, Pulse2: 15},
			want: 0.258483,
		},
		{
			name: "triangle at 15 mixes to 0.246412",
			in:   apu.Outputs{Triangle: 15},
			want: 0.246412,
		},
		{
			name: "noise at 15 mixes to 0.174431",
			in:   apu.Outputs{Noise: 15},
			want: 0.174431,
		},
		{
			name: "DMC at 127 mixes to 0.574264",
			in:   apu.Outputs{DMC: 127},
			want: 0.574264,
		},
		{
			// Apart they are 0.246412 and 0.574264, so a mixer that gives each its
			// own group fails. Games use this: a high $4011 level quietens the
			// triangle and noise.
			name: "triangle at 15 with DMC at 127 mixes to 0.681321, less than the two apart",
			in:   apu.Outputs{Triangle: 15, DMC: 127},
			want: 0.681321,
		},
		{
			name: "pulses at 9 and 6, triangle 11, noise 5 and DMC 90 mix to 0.730875",
			in:   apu.Outputs{Pulse1: 9, Pulse2: 6, Triangle: 11, Noise: 5, DMC: 90},
			want: 0.730875,
		},
		{
			name: "every channel at 0 mixes to 0",
			in:   apu.Outputs{},
			want: 0,
		},
		{
			name: "every channel at its highest mixes to 0.999999",
			in:   apu.Outputs{Pulse1: 15, Pulse2: 15, Triangle: 15, Noise: 15, DMC: 127},
			want: 0.999999,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apu.Mix(tt.in)
			// Written as "not within" so that a NaN, which fails every
			// comparison, fails the test too.
			if !(math.Abs(float64(got)-tt.want) <= mixTolerance) {
				t.Errorf("Mix(%+v) = %.6f, want %.6f", tt.in, got, tt.want)
			}
		})
	}
}

func TestOutputs(t *testing.T) {
	tests := []struct {
		name  string
		start apu.APU
		want  apu.Outputs
	}{
		{
			name: "five sounding channels give 9, 6, 11, 5 and 90, each in its own field",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x0FD, Step: 1},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 6},
				Pulse2:         apu.Pulse{Duty: 2, Period: 0x1AB, Step: 1},
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{Count: 40},
				Triangle:       apu.Triangle{Period: 0x0FD, Step: 4},
				NoiseLength:    apu.LengthCounter{Enabled: true, Count: 50},
				NoiseEnvelope:  apu.Envelope{ConstantVolume: true, Period: 5},
				Noise:          apu.Noise{PeriodIndex: 8, ShiftRegister: 0x7FFE},
				DMC:            apu.DMC{Level: 90, Sounding: true},
			},
			want: apu.Outputs{Pulse1: 9, Pulse2: 6, Triangle: 11, Noise: 5, DMC: 90},
		},
		{
			// The same channels, silenced: every length count is 0 and the DMC
			// has no byte to play. The triangle and the DMC hold their level.
			name: "five silenced channels give 0 for the pulses and noise, while the triangle holds 3 and the DMC 85",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x0FD, Step: 1},
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 6},
				Pulse2:         apu.Pulse{Duty: 2, Period: 0x1AB, Step: 1},
				TriangleLength: apu.LengthCounter{Enabled: true},
				Triangle:       apu.Triangle{Period: 0x0FD, Step: 12},
				NoiseLength:    apu.LengthCounter{Enabled: true},
				NoiseEnvelope:  apu.Envelope{ConstantVolume: true, Period: 5},
				Noise:          apu.Noise{PeriodIndex: 8, ShiftRegister: 0x7FFE},
				DMC:            apu.DMC{Level: 85},
			},
			want: apu.Outputs{Triangle: 3, DMC: 85},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := tt.start
			if got := a.Outputs(); got != tt.want {
				t.Errorf("Outputs() = %+v, want %+v", got, tt.want)
			}
			if a != tt.start {
				t.Errorf("Outputs() changed the APU:\n%s", diff(a, tt.start))
			}
		})
	}
}
