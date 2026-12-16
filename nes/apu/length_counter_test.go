package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestLengthLoad(t *testing.T) {
	tests := []stateTest{
		{
			// Halt stops the clocks, not the loads.
			name: "writing $08 to $4003 loads pulse 1 with 254",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 5},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x08) },
			want: func(a *apu.APU) { a.Pulse1Length.Count = 254 },
		},
		{
			// Bits 2-0 are the timer's high bits, not part of the index.
			name: "writing $FF to $4007 loads pulse 2 with 30",
			start: apu.APU{
				Pulse2Length: apu.LengthCounter{Enabled: true, Count: 7},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0xFF) },
			want: func(a *apu.APU) { a.Pulse2Length.Count = 30 },
		},
		{
			name: "writing $50 to $400B loads triangle with 60",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 3},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x50) },
			want: func(a *apu.APU) { a.TriangleLength.Count = 60 },
		},
		{
			name: "writing $A0 to $400F loads noise with 48",
			start: apu.APU{
				NoiseLength: apu.LengthCounter{Enabled: true, Count: 9},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0xA0) },
			want: func(a *apu.APU) { a.NoiseLength.Count = 48 },
		},
		{
			// The other channels are enabled, so a load that ignores which
			// channel's Enabled it checks still fails.
			name: "writing $08 to $4003 with pulse 1 disabled leaves its count 0",
			start: apu.APU{
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
		{
			name: "writing $08 to $4007 with pulse 2 disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
		{
			name: "writing $08 to $400B with triangle disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true},
				Pulse2Length: apu.LengthCounter{Enabled: true},
				NoiseLength:  apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
		{
			name: "writing $08 to $400F with noise disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
