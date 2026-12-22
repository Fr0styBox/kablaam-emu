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

func TestPulsePeriodWrite(t *testing.T) {
	// $A5 and $5A between them set and clear every low bit. Timer and Step are
	// set, so a write that reloads the timer at once fails: a new period waits
	// for the next reload.
	tests := []stateTest{
		{
			name: "writing $A5 to $4002 sets pulse 1's Period $2A5 over $25A, leaving Timer and Step",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1TimerRegister, 0xA5) },
			want: func(a *apu.APU) { a.Pulse1.Period = 0x2A5 },
		},
		{
			name: "writing $5A to $4002 sets pulse 1's Period $55A over $5A5",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x5A5, Timer: 9, Step: 5},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1TimerRegister, 0x5A) },
			want: func(a *apu.APU) { a.Pulse1.Period = 0x55A },
		},
		{
			// The length register also resets Step, which TestPulseSequencerReset
			// covers, so Step starts at 0 here. The envelope restarts as always.
			name: "writing $05 to $4003 sets pulse 1's Period $55A over $25A",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse1.Period = 0x55A
				a.Pulse1Envelope.Start = true
			},
		},
		{
			// Bits 7-3 are the length counter load, not part of the period.
			name: "writing $FA to $4003 sets pulse 1's Period $2A5 over $5A5",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x5A5, Timer: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0xFA) },
			want: func(a *apu.APU) {
				a.Pulse1.Period = 0x2A5
				a.Pulse1Envelope.Start = true
			},
		},
		{
			name: "writing $A5 to $4006 sets pulse 2's Period $2A5 over $25A, leaving Timer and Step",
			start: apu.APU{
				Pulse2: apu.Pulse{Duty: 2, Period: 0x25A, Timer: 14, Step: 3},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2TimerRegister, 0xA5) },
			want: func(a *apu.APU) { a.Pulse2.Period = 0x2A5 },
		},
		{
			name: "writing $5A to $4006 sets pulse 2's Period $55A over $5A5",
			start: apu.APU{
				Pulse2: apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2TimerRegister, 0x5A) },
			want: func(a *apu.APU) { a.Pulse2.Period = 0x55A },
		},
		{
			name: "writing $05 to $4007 sets pulse 2's Period $55A over $25A",
			start: apu.APU{
				Pulse2: apu.Pulse{Duty: 2, Period: 0x25A, Timer: 14},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse2.Period = 0x55A
				a.Pulse2Envelope.Start = true
			},
		},
		{
			name: "writing $FA to $4007 sets pulse 2's Period $2A5 over $5A5",
			start: apu.APU{
				Pulse2: apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0xFA) },
			want: func(a *apu.APU) {
				a.Pulse2.Period = 0x2A5
				a.Pulse2Envelope.Start = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
