package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestPowerOn(t *testing.T) {
	tests := []stateTest{
		{
			// Every field starts non-zero, so a power-on that misses one
			// leaves it behind.
			name: "power-on from a running APU leaves the zero APU with a $00 write pending",
			start: apu.APU{
				FrameCounter:      0xC0,
				FiveStep:          true,
				FrameCycle:        1000,
				FrameRestartDelay: 1,
				FrameIRQ:          true,
				Pulse1Length:      apu.LengthCounter{Enabled: true, Halt: true, Count: 10},
				Pulse2Length:      apu.LengthCounter{Enabled: true, Halt: true, Count: 20},
				TriangleLength:    apu.LengthCounter{Enabled: true, Halt: true, Count: 30},
				NoiseLength:       apu.LengthCounter{Enabled: true, Halt: true, Count: 40},
			},
			run: func(a *apu.APU) { a.PowerOn() },
			want: func(a *apu.APU) {
				*a = apu.APU{FrameRestartDelay: 3}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
