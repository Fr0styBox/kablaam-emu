package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestEnvelopeControlWrite(t *testing.T) {
	// Start, Divider and Decay are set, so a write that restarts the envelope
	// or reloads its divider fails.
	tests := []stateTest{
		{
			name: "writing $1A to $4000 sets pulse 1's ConstantVolume and Period $A over $5, leaving Start, Divider and Decay",
			start: apu.APU{
				Pulse1Envelope: apu.Envelope{Period: 0x5, Start: true, Divider: 3, Decay: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x1A) },
			want: func(a *apu.APU) {
				a.Pulse1Envelope.ConstantVolume = true
				a.Pulse1Envelope.Period = 0xA
			},
		},
		{
			name: "writing $05 to $4000 clears pulse 1's ConstantVolume and sets Period $5 over $A",
			start: apu.APU{
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 0xA, Start: true, Divider: 3, Decay: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse1Envelope.ConstantVolume = false
				a.Pulse1Envelope.Period = 0x5
			},
		},
		{
			name: "writing $16 to $4004 sets pulse 2's ConstantVolume and Period $6 over $9",
			start: apu.APU{
				Pulse2Envelope: apu.Envelope{Period: 0x9, Start: true, Divider: 4, Decay: 11},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x16) },
			want: func(a *apu.APU) {
				a.Pulse2Envelope.ConstantVolume = true
				a.Pulse2Envelope.Period = 0x6
			},
		},
		{
			name: "writing $09 to $4004 clears pulse 2's ConstantVolume and sets Period $9 over $6",
			start: apu.APU{
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 0x6, Start: true, Divider: 4, Decay: 11},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x09) },
			want: func(a *apu.APU) {
				a.Pulse2Envelope.ConstantVolume = false
				a.Pulse2Envelope.Period = 0x9
			},
		},
		{
			name: "writing $1C to $400C sets noise's ConstantVolume and Period $C over $3",
			start: apu.APU{
				NoiseEnvelope: apu.Envelope{Period: 0x3, Start: true, Divider: 2, Decay: 13},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x1C) },
			want: func(a *apu.APU) {
				a.NoiseEnvelope.ConstantVolume = true
				a.NoiseEnvelope.Period = 0xC
			},
		},
		{
			name: "writing $03 to $400C clears noise's ConstantVolume and sets Period $3 over $C",
			start: apu.APU{
				NoiseEnvelope: apu.Envelope{ConstantVolume: true, Period: 0xC, Start: true, Divider: 2, Decay: 13},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x03) },
			want: func(a *apu.APU) {
				a.NoiseEnvelope.ConstantVolume = false
				a.NoiseEnvelope.Period = 0x3
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestEnvelopeStart(t *testing.T) {
	// The length counters are disabled, so a write that sets Start only when
	// the load goes through fails. Divider and Decay are set, so a write that
	// restarts them at once fails: that waits for the quarter-frame clock.
	tests := []stateTest{
		{
			name:  "writing $00 to $4003 with pulse 1 disabled sets its Start, leaving Divider and Decay",
			start: apu.APU{Pulse1Envelope: apu.Envelope{Period: 0x5, Divider: 3, Decay: 9}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse1Envelope.Start = true },
		},
		{
			name:  "writing $00 to $4007 with pulse 2 disabled sets its Start, leaving Divider and Decay",
			start: apu.APU{Pulse2Envelope: apu.Envelope{Period: 0x6, Divider: 4, Decay: 11}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse2Envelope.Start = true },
		},
		{
			name:  "writing $00 to $400F with noise disabled sets its Start, leaving Divider and Decay",
			start: apu.APU{NoiseEnvelope: apu.Envelope{Period: 0x7, Divider: 2, Decay: 13}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.NoiseEnvelope.Start = true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestEnvelopeClock(t *testing.T) {
	// Unless a row says otherwise: one cycle from FrameCycle 7456 to 7457,
	// step 1 of the 4-step sequence, a quarter-frame clock with no half-frame
	// clock beside it. Pulse 1 is not halted, so its envelope doesn't loop.
	tests := []stateTest{
		{
			// Period differs from Divider, so a clock that reloads instead of
			// counting fails.
			name: "Divider 5 counts to 4, leaving Decay",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 6, Divider: 5, Decay: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Reaching 0 isn't the reload: that takes the next clock, so a
			// Period of 6 lasts 7 quarter-frames.
			name: "Divider 1 counts to 0, leaving Decay",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 6, Divider: 1, Decay: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Divider 0 reloads from Period 6 and counts Decay 9 to 8",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 6, Divider: 0, Decay: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 6
				a.Pulse1Envelope.Decay = 8
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Divider 0 with Period 0 stays 0 and counts Decay 9 to 8",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 0, Divider: 0, Decay: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Decay = 8
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The decay level runs on unheard behind a constant volume.
			name: "Divider 0 with ConstantVolume set still counts Decay down",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 4, Divider: 0, Decay: 12},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 4
				a.Pulse1Envelope.Decay = 11
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Decay 1 counts to 0",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 3, Divider: 0, Decay: 1},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 3
				a.Pulse1Envelope.Decay = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Decay 0 stays 0 while Divider reloads",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 5, Divider: 0, Decay: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 5
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The loop flag is the length counter's Halt, the same bit of
			// $4000.
			name: "Decay 0 with Halt set goes to 15",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Length:   apu.LengthCounter{Halt: true},
				Pulse1Envelope: apu.Envelope{Period: 7, Divider: 0, Decay: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 7
				a.Pulse1Envelope.Decay = 15
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Decay 9 with Halt set counts to 8",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Length:   apu.LengthCounter{Halt: true},
				Pulse1Envelope: apu.Envelope{Period: 7, Divider: 0, Decay: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 7
				a.Pulse1Envelope.Decay = 8
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The loop back to 15 waits for the divider, as every step of
			// Decay does.
			name: "Decay 0 with Halt set and Divider 2 only counts Divider",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Length:   apu.LengthCounter{Halt: true},
				Pulse1Envelope: apu.Envelope{Period: 7, Divider: 2, Decay: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 1
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The start takes the whole clock: Divider reloads rather than
			// counting to 1.
			name: "Start with Divider 2 and Decay 4 clears Start, sets Decay 15 and reloads Divider",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 8, Start: true, Divider: 2, Decay: 4},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Start = false
				a.Pulse1Envelope.Divider = 8
				a.Pulse1Envelope.Decay = 15
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Start with Divider 0 sets Decay 15 without also counting it down",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Envelope: apu.Envelope{Period: 3, Start: true, Divider: 0, Decay: 6},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Start = false
				a.Pulse1Envelope.Divider = 3
				a.Pulse1Envelope.Decay = 15
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Every envelope is at Decay 0 with its divider due, so each
			// channel's own Halt decides. The triangle's is set as well, so
			// an envelope that reads it instead of its own fails.
			name: "a clock with only pulse 2 and the triangle halted loops only pulse 2's Decay",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse2Length:   apu.LengthCounter{Halt: true},
				TriangleLength: apu.LengthCounter{Halt: true},
				Pulse1Envelope: apu.Envelope{Period: 4},
				Pulse2Envelope: apu.Envelope{Period: 5},
				NoiseEnvelope:  apu.Envelope{Period: 6},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 4
				a.Pulse2Envelope.Divider = 5
				a.Pulse2Envelope.Decay = 15
				a.NoiseEnvelope.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "a clock with only pulse 1 and noise halted loops only their Decays",
			start: apu.APU{
				FrameCycle:     7456,
				Pulse1Length:   apu.LengthCounter{Halt: true},
				NoiseLength:    apu.LengthCounter{Halt: true},
				Pulse1Envelope: apu.Envelope{Period: 7},
				Pulse2Envelope: apu.Envelope{Period: 8},
				NoiseEnvelope:  apu.Envelope{Period: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 7
				a.Pulse1Envelope.Decay = 15
				a.Pulse2Envelope.Divider = 8
				a.NoiseEnvelope.Divider = 9
				a.NoiseEnvelope.Decay = 15
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestQuarterFrame(t *testing.T) {
	// Which cycles clock the envelopes, seen on pulse 1's Divider: each clock
	// takes one off its 5. Its length counter, at 10, shows whether a
	// half-frame clock came too. Unless a row says otherwise: 4-step mode,
	// FrameCounter $00, no restart pending.
	pulse1Envelope := apu.Envelope{Period: 6, Divider: 5, Decay: 9}
	pulse1Length := apu.LengthCounter{Enabled: true, Count: 10}
	tests := []stateTest{
		{
			name:   "one cycle from FrameCycle 7455 leaves the envelope",
			start:  apu.APU{FrameCycle: 7455, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7456
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 7457 leaves the envelope",
			start:  apu.APU{FrameCycle: 7457, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7458
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 14912, 14913 and 14914: step 2 is both a quarter-frame and a
			// half-frame.
			name:   "three cycles from FrameCycle 14911 clock the envelope and the length counter once each",
			start:  apu.APU{FrameCycle: 14911, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(3) },
			cycles: 3,
			want: func(a *apu.APU) {
				a.FrameCycle = 14914
				a.Pulse1Length.Count = 9
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 425
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 22370, 22371 and 22372: step 3 is a quarter-frame only.
			name:   "three cycles from FrameCycle 22369 clock the envelope once, leaving the length counter",
			start:  apu.APU{FrameCycle: 22369, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(3) },
			cycles: 3,
			want: func(a *apu.APU) {
				a.FrameCycle = 22372
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 425
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 29828 sets the frame IRQ flag, a cycle before the clocks.
			name:   "one cycle from FrameCycle 29827 leaves the envelope",
			start:  apu.APU{FrameCycle: 29827, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29828
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 29828 clocks the envelope and the length counter",
			start:  apu.APU{FrameCycle: 29828, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29829
				a.FrameIRQ = true
				a.Pulse1Length.Count = 9
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 29829 wraps to 0 leaving the envelope",
			start:  apu.APU{FrameCycle: 29829, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// One call across a whole sequence. The first clock starts the
			// envelope (Decay 15, Divider 1), the second counts Divider to 0,
			// the third steps Decay and reloads, the fourth counts Divider
			// again.
			name: "29830 cycles from FrameCycle 0 clock the envelope four times: Start with Period 1 ends at Decay 14",
			start: apu.APU{
				Pulse1Length:   pulse1Length,
				Pulse1Envelope: apu.Envelope{Period: 1, Start: true, Divider: 5, Decay: 9},
			},
			run:    func(a *apu.APU) { a.Advance(29830) },
			cycles: 29830,
			want: func(a *apu.APU) {
				a.FrameIRQ = true
				a.Pulse1Length.Count = 8
				a.Pulse1Envelope = apu.Envelope{Period: 1, Divider: 0, Decay: 14}
				// 29830 cycles clock the DMC timer 70 times, every 428 from the first: Timer 427 - 297, BitsRemaining 7 - 69 mod 8
				a.DMC.Timer = 130
				a.DMC.BitsRemaining = 2
			},
		},
		{
			name:   "5-step mode clocks at FrameCycle 7457",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 7456, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode clocks at FrameCycle 14913",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 14912, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode clocks at FrameCycle 22371",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 22370, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 22371
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The 4-step sequence's end cycle; 5-step mode runs on through it.
			name:   "5-step mode leaves the envelope at FrameCycle 29829",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 29828, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29829
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode clocks at FrameCycle 37281",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37280, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 37281
				a.Pulse1Length.Count = 9
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode wraps from 37281 to 0 leaving the envelope",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37281, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "a restart with FrameCounter $80 clocks the envelope and the length counter",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 1, FrameCycle: 1000, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.FiveStep = true
				a.Pulse1Length.Count = 9
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Starting in 5-step mode, so the clock can't come from the mode
			// the sequence leaves either.
			name:   "a restart with FrameCounter $00 leaves the envelope",
			start:  apu.APU{FiveStep: true, FrameRestartDelay: 1, FrameCycle: 1000, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.FiveStep = false
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The restart takes the whole cycle, so step 1 is never reached.
			name:   "a restart due on the cycle that would reach 7457 leaves the envelope",
			start:  apu.APU{FrameRestartDelay: 1, FrameCycle: 7456, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "the old sequence clocks at 7457 while a restart is pending",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 7456, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 2
				a.FrameCycle = 7457
				a.Pulse1Envelope.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The restart, then 7457, 14913, 22371 and 37281. The length
			// counter takes the restart, 14913 and 37281.
			name:  "37284 cycles after writing $80 clock the envelope five times",
			start: apu.APU{FrameCycle: 20000, Pulse1Length: pulse1Length, Pulse1Envelope: pulse1Envelope},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x80)
				a.Advance(37284)
			},
			cycles: 37284,
			want: func(a *apu.APU) {
				a.FrameCounter = 0x80
				a.FiveStep = true
				a.FrameCycle = 37281
				a.Pulse1Length.Count = 7
				a.Pulse1Envelope.Divider = 0
				// 37284 cycles clock the DMC timer 88 times, every 428 from the first: Timer 427 - 47, BitsRemaining 7 - 87 mod 8
				a.DMC.Timer = 380
				a.DMC.BitsRemaining = 0
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestEnvelopeVolume(t *testing.T) {
	tests := []struct {
		name     string
		envelope apu.Envelope
		want     byte
	}{
		{
			name:     "with ConstantVolume clear, Period 9 and Decay 4 return 4",
			envelope: apu.Envelope{Period: 9, Decay: 4},
			want:     4,
		},
		{
			name:     "with ConstantVolume set, Period 9 and Decay 4 return 9",
			envelope: apu.Envelope{ConstantVolume: true, Period: 9, Decay: 4},
			want:     9,
		},
		{
			// 0 is a volume like any other, not a sign to use Decay.
			name:     "with ConstantVolume set, Period 0 and Decay 15 return 0",
			envelope: apu.Envelope{ConstantVolume: true, Period: 0, Decay: 15},
			want:     0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.envelope.Volume(); got != tt.want {
				t.Errorf("Volume() = %d, want %d", got, tt.want)
			}
		})
	}
}
