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

func TestPulseSequencerReset(t *testing.T) {
	// The reset doesn't depend on the channel's Enabled bit, so each channel has
	// a disabled row and an enabled one. Bits 2-0 of each write match the Period
	// already there, so Period doesn't change.
	tests := []stateTest{
		{
			name: "writing $4003 with pulse 1 disabled sets its Step 5 to 0, leaving Timer and pulse 2's Step",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
				Pulse2: apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x02) },
			want: func(a *apu.APU) {
				a.Pulse1.Step = 0
				a.Pulse1Envelope.Start = true
			},
		},
		{
			name: "writing $4007 with pulse 2 disabled sets its Step 3 to 0, leaving Timer and pulse 1's Step",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
				Pulse2: apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse2.Step = 0
				a.Pulse2Envelope.Start = true
			},
		},
		{
			// Enabled, the write loads the length counter too: index 0 is 10.
			name: "writing $4003 with pulse 1 enabled also sets its Step 5 to 0",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true, Count: 4},
				Pulse1:       apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x02) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Count = 10
				a.Pulse1.Step = 0
				a.Pulse1Envelope.Start = true
			},
		},
		{
			name: "writing $4007 with pulse 2 enabled also sets its Step 3 to 0",
			start: apu.APU{
				Pulse2Length: apu.LengthCounter{Enabled: true, Count: 4},
				Pulse2:       apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Count = 10
				a.Pulse2.Step = 0
				a.Pulse2Envelope.Start = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestPulseTimer(t *testing.T) {
	// Unless a row says otherwise: one cycle from FrameCycle 100, away from
	// every frame counter step. The length counters are disabled, so a timer
	// that stops while its channel is silent fails.
	tests := []stateTest{
		{
			name: "Timer 5 counts to 4, leaving Step",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0x0FD, Timer: 5, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Reaching 0 isn't the clock: that takes the next cycle.
			name: "Timer 1 counts to 0, leaving Step",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0x0FD, Timer: 1, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Hardware clocks the timer every other CPU cycle, so a period lasts
			// 2*(253+1) = 508 cycles: this one and 507 more.
			name: "Timer 0 with Period $0FD reloads Timer 507 and moves Step 3 to 4",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0x0FD, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 507
				a.Pulse1.Step = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The longest period, 4096 cycles.
			name: "Timer 0 with Period $7FF reloads Timer 4095",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0x7FF, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 4095
				a.Pulse1.Step = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The shortest period, 2 cycles. Period 0 doesn't stop the timer.
			name: "Timer 0 with Period 0 reloads Timer 1 and still moves Step",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 1
				a.Pulse1.Step = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Step 7 wraps to 0",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0x0FD, Timer: 0, Step: 7},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 507
				a.Pulse1.Step = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 2*(291+1)-1 = 583 and 2*(1110+1)-1 = 2221.
			name: "pulse 1 and pulse 2 each reload from their own Period",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 0x123, Timer: 0, Step: 2},
				Pulse2:     apu.Pulse{Duty: 2, Period: 0x456, Timer: 0, Step: 6},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Pulse1.Timer = 583
				a.Pulse1.Step = 3
				a.Pulse2.Timer = 2221
				a.Pulse2.Step = 7
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// A step lasts 2*(8+1) = 18 cycles, so the 8 steps take 144 and cycle 145
			// is the ninth clock. A step one cycle too long or short misses it.
			name: "145 cycles with Period 8 run one whole waveform and start the next",
			start: apu.APU{
				FrameCycle: 100,
				Pulse1:     apu.Pulse{Duty: 1, Period: 8, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(145) },
			cycles: 145,
			want: func(a *apu.APU) {
				a.FrameCycle = 245
				a.Pulse1.Timer = 17
				a.Pulse1.Step = 4
				a.DMC.Timer = 283
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The restart takes the frame counter's whole cycle, not the channels'.
			name: "a cycle the frame counter restarts on still runs both timers",
			start: apu.APU{
				FrameRestartDelay: 1,
				FrameCycle:        100,
				Pulse1:            apu.Pulse{Duty: 1, Period: 0x123, Timer: 5, Step: 2},
				Pulse2:            apu.Pulse{Duty: 2, Period: 0x456, Timer: 9, Step: 6},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.Pulse1.Timer = 4
				a.Pulse2.Timer = 8
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
