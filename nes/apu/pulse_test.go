package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestPulseDutyWrite(t *testing.T) {
	// Period, Timer and Step are set, so a write that restarts the waveform or
	// reloads its timer fails: a new duty only changes the pattern being played.
	tests := []stateTest{
		{
			name: "writing $80 to $4000 sets pulse 1's Duty 2 over 1, leaving Period, Timer and Step",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x80) },
			want: func(a *apu.APU) { a.Pulse1.Duty = 2 },
		},
		{
			// $40 and $80 between them set and clear both duty bits.
			name: "writing $40 to $4000 sets pulse 1's Duty 1 over 2",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 2, Period: 0x25A, Timer: 9, Step: 5},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x40) },
			want: func(a *apu.APU) { a.Pulse1.Duty = 1 },
		},
		{
			name: "writing $80 to $4004 sets pulse 2's Duty 2 over 1, leaving Period, Timer and Step",
			start: apu.APU{
				Pulse2: apu.Pulse{Duty: 1, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x80) },
			want: func(a *apu.APU) { a.Pulse2.Duty = 2 },
		},
		{
			name: "writing $40 to $4004 sets pulse 2's Duty 1 over 2",
			start: apu.APU{
				Pulse2: apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x40) },
			want: func(a *apu.APU) { a.Pulse2.Duty = 1 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
