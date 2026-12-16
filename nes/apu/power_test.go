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

func TestReset(t *testing.T) {
	tests := []stateTest{
		{
			// $80 has no inhibit bit, so only the reset itself can clear
			// FrameIRQ. As with a $4017 write, the mode and FrameCycle wait
			// for the restart.
			name: "reset clears FrameIRQ and writes FrameCounter $80 again, leaving FiveStep and FrameCycle until the restart",
			start: apu.APU{
				FrameCounter: 0x80,
				FiveStep:     true,
				FrameCycle:   1000,
				FrameIRQ:     true,
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameIRQ = false
				a.FrameRestartDelay = 3
			},
		},
		{
			// A reset that writes $00, as power-on does, or always $80,
			// changes FrameCounter.
			name:  "reset with FrameCounter $40 keeps it and sets FrameRestartDelay 3",
			start: apu.APU{FrameCounter: 0x40, FrameCycle: 2000},
			run:   func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
			},
		},
		{
			// As a $4015 write of $00. The Halt bits come from the control
			// registers, which reset leaves: apu_reset len_ctrs_enabled
			// needs the triangle's kept. Two are halted and two not, so a
			// reset that sets Halt fails as well as one that clears it.
			name: "reset disables the four length counters, zeroing their counts and keeping their Halt bits",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Halt: true, Count: 10},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 30},
				NoiseLength:    apu.LengthCounter{Enabled: true, Count: 40},
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
				a.Pulse1Length = apu.LengthCounter{Halt: true}
				a.Pulse2Length = apu.LengthCounter{}
				a.TriangleLength = apu.LengthCounter{Halt: true}
				a.NoiseLength = apu.LengthCounter{}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
