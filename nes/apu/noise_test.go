package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestNoisePeriodWrite(t *testing.T) {
	// $400E bit 7 is the mode and bits 3-0 the index into the period table; bits
	// 6-4 are unused. The length counter is disabled, so a write that is skipped
	// while the channel is silent fails.
	tests := []stateTest{
		{
			// The new period waits for the timer's next reload, and the shift
			// register carries on from where it is.
			name: "writing $8A to $400E sets Mode and PeriodIndex $A over $5, leaving Timer and ShiftRegister",
			start: apu.APU{
				Noise: apu.Noise{PeriodIndex: 0x5, Timer: 9, ShiftRegister: 0x2A5A},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoisePeriodRegister, 0x8A) },
			want: func(a *apu.APU) {
				a.Noise.Mode = true
				a.Noise.PeriodIndex = 0xA
			},
		},
		{
			// Bits 6-4 are set here, so a write that lets them into PeriodIndex
			// fails, as does one that reads the mode from the wrong bit.
			name: "writing $75 to $400E clears Mode and sets PeriodIndex $5 over $A, ignoring bits 6-4",
			start: apu.APU{
				Noise: apu.Noise{Mode: true, PeriodIndex: 0xA, Timer: 14, ShiftRegister: 0x55A5},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoisePeriodRegister, 0x75) },
			want: func(a *apu.APU) {
				a.Noise.Mode = false
				a.Noise.PeriodIndex = 0x5
			},
		},
		{
			// Unlike $4003 and $4007 on the pulses, the write restarts only the
			// envelope, not the waveform.
			name: "writing $FF to $400F leaves Mode, PeriodIndex, Timer and ShiftRegister",
			start: apu.APU{
				Noise: apu.Noise{PeriodIndex: 0x5, Timer: 9, ShiftRegister: 0x2A5A},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0xFF) },
			want: func(a *apu.APU) { a.NoiseEnvelope.Start = true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
