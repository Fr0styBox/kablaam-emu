package apu_test

import (
	"fmt"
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
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x08) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Count = 254
				a.Pulse1Envelope.Start = true
			},
		},
		{
			// Bits 2-0 are the timer's high bits, not part of the index.
			name: "writing $FF to $4007 loads pulse 2 with 30",
			start: apu.APU{
				Pulse2Length: apu.LengthCounter{Enabled: true, Count: 7},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0xFF) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Count = 30
				a.Pulse2Envelope.Start = true
				a.Pulse2.Period = 0x700
			},
		},
		{
			name: "writing $50 to $400B loads triangle with 60",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 3},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x50) },
			want: func(a *apu.APU) {
				a.TriangleLength.Count = 60
				a.TriangleLinear.Reload = true
			},
		},
		{
			name: "writing $A0 to $400F loads noise with 48",
			start: apu.APU{
				NoiseLength: apu.LengthCounter{Enabled: true, Count: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0xA0) },
			want: func(a *apu.APU) {
				a.NoiseLength.Count = 48
				a.NoiseEnvelope.Start = true
			},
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
			want: func(a *apu.APU) { a.Pulse1Envelope.Start = true },
		},
		{
			name: "writing $08 to $4007 with pulse 2 disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x08) },
			want: func(a *apu.APU) { a.Pulse2Envelope.Start = true },
		},
		{
			name: "writing $08 to $400B with triangle disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true},
				Pulse2Length: apu.LengthCounter{Enabled: true},
				NoiseLength:  apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x08) },
			want: func(a *apu.APU) { a.TriangleLinear.Reload = true },
		},
		{
			name: "writing $08 to $400F with noise disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0x08) },
			want: func(a *apu.APU) { a.NoiseEnvelope.Start = true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestLengthHalt(t *testing.T) {
	// Each "clears" row writes every other bit as 1, so a mask that picks up
	// the wrong bit fails. The counts are set, so a write that loads or
	// clears them fails too.
	tests := []stateTest{
		{
			name:  "writing $20 to $4000 sets pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Count: 10}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x20) },
			want:  func(a *apu.APU) { a.Pulse1Length.Halt = true },
		},
		{
			name:  "writing $DF to $4000 clears pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 11}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0xDF) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Halt = false
				a.Pulse1.Duty = 3
				a.Pulse1Envelope.ConstantVolume = true
				a.Pulse1Envelope.Period = 0xF
			},
		},
		{
			name:  "writing $20 to $4004 sets pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Count: 20}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x20) },
			want:  func(a *apu.APU) { a.Pulse2Length.Halt = true },
		},
		{
			name:  "writing $DF to $4004 clears pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 21}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0xDF) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Halt = false
				a.Pulse2.Duty = 3
				a.Pulse2Envelope.ConstantVolume = true
				a.Pulse2Envelope.Period = 0xF
			},
		},
		{
			// The triangle's halt is bit 7, not bit 5.
			name:  "writing $80 to $4008 sets triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Count: 30}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x80) },
			want:  func(a *apu.APU) { a.TriangleLength.Halt = true },
		},
		{
			name:  "writing $7F to $4008 clears triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 31}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x7F) },
			want: func(a *apu.APU) {
				a.TriangleLength.Halt = false
				a.TriangleLinear.ReloadValue = 0x7F
			},
		},
		{
			name:  "writing $20 to $400C sets noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Count: 40}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x20) },
			want:  func(a *apu.APU) { a.NoiseLength.Halt = true },
		},
		{
			name:  "writing $DF to $400C clears noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 41}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0xDF) },
			want: func(a *apu.APU) {
				a.NoiseLength.Halt = false
				a.NoiseEnvelope.ConstantVolume = true
				a.NoiseEnvelope.Period = 0xF
			},
		},
		// Only the halt bit decides: the other bits (duty, volume, the
		// triangle's reload value) don't matter, whatever they hold.
		{
			name:  "writing $FF to $4000 sets pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Count: 12}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0xFF) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Halt = true
				a.Pulse1.Duty = 3
				a.Pulse1Envelope.ConstantVolume = true
				a.Pulse1Envelope.Period = 0xF
			},
		},
		{
			name:  "writing $00 to $4000 clears pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 13}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse1Length.Halt = false },
		},
		{
			name:  "writing $FF to $4004 sets pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Count: 22}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0xFF) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Halt = true
				a.Pulse2.Duty = 3
				a.Pulse2Envelope.ConstantVolume = true
				a.Pulse2Envelope.Period = 0xF
			},
		},
		{
			name:  "writing $00 to $4004 clears pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 23}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse2Length.Halt = false },
		},
		{
			name:  "writing $FF to $4008 sets triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Count: 32}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0xFF) },
			want: func(a *apu.APU) {
				a.TriangleLength.Halt = true
				a.TriangleLinear.ReloadValue = 0x7F
			},
		},
		{
			name:  "writing $00 to $4008 clears triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 33}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.TriangleLength.Halt = false },
		},
		{
			name:  "writing $FF to $400C sets noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Count: 42}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0xFF) },
			want: func(a *apu.APU) {
				a.NoiseLength.Halt = true
				a.NoiseEnvelope.ConstantVolume = true
				a.NoiseEnvelope.Period = 0xF
			},
		},
		{
			name:  "writing $00 to $400C clears noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 43}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.NoiseLength.Halt = false },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestStatusWrite(t *testing.T) {
	// All four channels enabled and counting, each with its own count. Pulse
	// 1 and noise are halted, so a disable that clears Halt fails.
	counting := apu.APU{
		Pulse1Length:   apu.LengthCounter{Enabled: true, Halt: true, Count: 10},
		Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
		TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
		NoiseLength:    apu.LengthCounter{Enabled: true, Halt: true, Count: 40},
	}
	tests := []stateTest{
		{
			name:  "writing $05 enables pulse 1 and triangle",
			start: apu.APU{},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = true
				a.TriangleLength.Enabled = true
			},
		},
		{
			name:  "writing $0A enables pulse 2 and noise",
			start: apu.APU{},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x0A) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Enabled = true
				a.NoiseLength.Enabled = true
			},
		},
		{
			name:  "writing $0A disables pulse 1 and triangle and clears their counts, leaving pulse 2's and noise's",
			start: counting,
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x0A) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = false
				a.Pulse1Length.Count = 0
				a.TriangleLength.Enabled = false
				a.TriangleLength.Count = 0
			},
		},
		{
			name:  "writing $05 disables pulse 2 and noise and clears their counts, leaving pulse 1's and triangle's",
			start: counting,
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Enabled = false
				a.Pulse2Length.Count = 0
				a.NoiseLength.Enabled = false
				a.NoiseLength.Count = 0
			},
		},
		{
			// Bits 4-7 are the DMC's and unused: none of them enables a
			// length counter. Bit 4 starts the DMC's sample, 1 byte at $C000
			// from the zero SampleAddress and SampleLength.
			name:  "writing $F0 disables all four and clears their counts",
			start: counting,
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0xF0) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = false
				a.Pulse1Length.Count = 0
				a.Pulse2Length.Enabled = false
				a.Pulse2Length.Count = 0
				a.TriangleLength.Enabled = false
				a.TriangleLength.Count = 0
				a.NoiseLength.Enabled = false
				a.NoiseLength.Count = 0
				a.DMC.Address = 0xC000
				a.DMC.BytesRemaining = 1
			},
		},
		{
			// Only a $4015 read clears the frame IRQ flag, not a write.
			name:  "writing $0F leaves FrameIRQ set",
			start: apu.APU{FrameIRQ: true},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x0F) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = true
				a.Pulse2Length.Enabled = true
				a.TriangleLength.Enabled = true
				a.NoiseLength.Enabled = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestLengthClock(t *testing.T) {
	// Unless a row says otherwise: 4-step mode, FrameCounter $00, no restart
	// pending, pulse 1 enabled at 10 and not halted.
	pulse1At10 := apu.LengthCounter{Enabled: true, Count: 10}
	tests := []stateTest{
		{
			name:   "one cycle from FrameCycle 14911 leaves the count",
			start:  apu.APU{FrameCycle: 14911, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14912
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 14912 clocks the count",
			start:  apu.APU{FrameCycle: 14912, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 14913 leaves the count",
			start:  apu.APU{FrameCycle: 14913, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14914
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 7457 is a quarter-frame step only.
			name:   "two cycles from FrameCycle 7456 leave the count",
			start:  apu.APU{FrameCycle: 7456, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(2) },
			cycles: 2,
			want: func(a *apu.APU) {
				a.FrameCycle = 7458
				a.DMC.Timer = 426
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 22371 is a quarter-frame step only.
			name:   "two cycles from FrameCycle 22370 leave the count",
			start:  apu.APU{FrameCycle: 22370, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(2) },
			cycles: 2,
			want: func(a *apu.APU) {
				a.FrameCycle = 22372
				a.DMC.Timer = 426
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 29829 also sets the frame IRQ flag.
			name:   "one cycle from FrameCycle 29828 clocks the count",
			start:  apu.APU{FrameCycle: 29828, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29829
				a.FrameIRQ = true
				a.Pulse1Length.Count = 9
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The wrap to 0 sets the flag again but doesn't clock.
			name:   "one cycle from FrameCycle 29829 wraps to 0 leaving the count",
			start:  apu.APU{FrameCycle: 29829, Pulse1Length: pulse1At10},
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
			// One call across a whole sequence: 14913 and 29829, then the
			// wrap.
			name:   "29830 cycles from FrameCycle 0 clock the count twice",
			start:  apu.APU{FrameCycle: 0, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(29830) },
			cycles: 29830,
			want: func(a *apu.APU) {
				a.FrameIRQ = true
				a.Pulse1Length.Count = 8
				// 29830 cycles clock the DMC timer 70 times, every 428 from the first: Timer 427 - 297, BitsRemaining 7 - 69 mod 8
				a.DMC.Timer = 130
				a.DMC.BitsRemaining = 2
			},
		},
		{
			name:   "5-step mode clocks at FrameCycle 14913",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 14912, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 29829 ends a 4-step sequence, but 5-step mode runs on.
			name:   "5-step mode leaves the count at FrameCycle 29829",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 29828, Pulse1Length: pulse1At10},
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
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37280, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 37281
				a.Pulse1Length.Count = 9
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode wraps from 37281 to 0 leaving the count",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37281, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Pulse 2 goes from 1 to 0, the last clock that changes a count.
			name: "a clock decrements all four counters",
			start: apu.APU{
				FrameCycle:     14912,
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 1},
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 254},
				NoiseLength:    apu.LengthCounter{Enabled: true, Count: 30},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				a.Pulse2Length.Count = 0
				a.TriangleLength.Count = 253
				a.NoiseLength.Count = 29
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "a clock leaves a count of 0 at 0",
			start: apu.APU{
				FrameCycle:   14912,
				Pulse1Length: apu.LengthCounter{Enabled: true, Count: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "a clock leaves pulse 1's and triangle's halted counts",
			start: apu.APU{
				FrameCycle:     14912,
				Pulse1Length:   apu.LengthCounter{Enabled: true, Halt: true, Count: 10},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 30},
				NoiseLength:    apu.LengthCounter{Enabled: true, Count: 40},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse2Length.Count = 19
				a.NoiseLength.Count = 39
				// Step 2 is a quarter-frame too, and Halt is the envelope's loop flag.
				a.Pulse1Envelope.Decay = 15
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "a clock leaves pulse 2's and noise's halted counts",
			start: apu.APU{
				FrameCycle:     14912,
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Halt: true, Count: 20},
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				NoiseLength:    apu.LengthCounter{Enabled: true, Halt: true, Count: 40},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				a.TriangleLength.Count = 29
				// Step 2 is a quarter-frame too, and Halt is the envelope's loop flag.
				a.Pulse2Envelope.Decay = 15
				a.NoiseEnvelope.Decay = 15
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "a restart with FrameCounter $80 clocks the count",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 1, FrameCycle: 1000, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.FiveStep = true
				a.Pulse1Length.Count = 9
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Starting in 5-step mode, so the clock can't come from the
			// mode the sequence leaves either.
			name:   "a restart with FrameCounter $00 leaves the count",
			start:  apu.APU{FiveStep: true, FrameRestartDelay: 1, FrameCycle: 1000, Pulse1Length: pulse1At10},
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
			name:   "the old sequence clocks at 14913 while a restart is pending",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 14912, Pulse1Length: pulse1At10},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 2
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		// apu_test 5-len_timing's windows: a $4015 read 14915 cycles after
		// writing $00 sees the count unchanged, one 14916 after sees it
		// clocked. The old sequence, at 20000, would clock at 29829 sooner
		// without the restart.
		{
			name:  "14915 cycles after writing $00 leave the count",
			start: apu.APU{FrameCycle: 20000, Pulse1Length: pulse1At10},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x00)
				a.Advance(14915)
			},
			cycles: 14915,
			want: func(a *apu.APU) {
				a.FrameCycle = 14912
				// 14915 cycles clock the DMC timer 35 times, every 428 from the first: Timer 427 - 362, BitsRemaining 7 - 34 mod 8
				a.DMC.Timer = 65
				a.DMC.BitsRemaining = 5
			},
		},
		{
			name:  "14916 cycles after writing $00 clock the count",
			start: apu.APU{FrameCycle: 20000, Pulse1Length: pulse1At10},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x00)
				a.Advance(14916)
			},
			cycles: 14916,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Length.Count = 9
				// 14916 cycles clock the DMC timer 35 times, every 428 from the first: Timer 427 - 363, BitsRemaining 7 - 34 mod 8
				a.DMC.Timer = 64
				a.DMC.BitsRemaining = 5
			},
		},
		{
			// The restart clocks once, then 14913.
			name:  "37283 cycles after writing $80 clock the count twice",
			start: apu.APU{FrameCycle: 20000, Pulse1Length: apu.LengthCounter{Enabled: true, Count: 4}},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x80)
				a.Advance(37283)
			},
			cycles: 37283,
			want: func(a *apu.APU) {
				a.FrameCounter = 0x80
				a.FiveStep = true
				a.FrameCycle = 37280
				a.Pulse1Length.Count = 2
				// 37283 cycles clock the DMC timer 88 times, every 428 from the first: Timer 427 - 46, BitsRemaining 7 - 87 mod 8
				a.DMC.Timer = 381
				a.DMC.BitsRemaining = 0
			},
		},
		{
			name:  "37284 cycles after writing $80 clock the count three times",
			start: apu.APU{FrameCycle: 20000, Pulse1Length: apu.LengthCounter{Enabled: true, Count: 4}},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x80)
				a.Advance(37284)
			},
			cycles: 37284,
			want: func(a *apu.APU) {
				a.FrameCounter = 0x80
				a.FiveStep = true
				a.FrameCycle = 37281
				a.Pulse1Length.Count = 1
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

func TestLengthTable(t *testing.T) {
	// The length table from the nesdev wiki's APU Length Counter page,
	// by the index in bits 7-3 of the write.
	counts := [32]byte{
		10, 254, 20, 2, 40, 4, 80, 6, 160, 8, 60, 10, 14, 12, 26, 14,
		12, 16, 24, 18, 48, 20, 96, 22, 192, 24, 72, 26, 16, 28, 32, 30,
	}
	for index, count := range counts {
		tt := stateTest{
			name: fmt.Sprintf("index $%02X loads %d", index, count),
			// 1 is in no entry, so every row's load changes it.
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Count: 1}},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.Pulse1LengthRegister, byte(index<<3))
			},
			want: func(a *apu.APU) {
				a.Pulse1Length.Count = count
				a.Pulse1Envelope.Start = true
			},
		}
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
