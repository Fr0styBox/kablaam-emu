package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestPowerOn(t *testing.T) {
	tests := []stateTest{
		{
			// Every field starts non-zero, so a power-on that misses one
			// leaves it behind. Noise's shift register can't start at 0: the bits
			// it feeds back would all be 0, so it would stay there and the channel
			// would never make noise.
			name: "power-on from a running APU leaves the zero APU with a $00 write pending and ShiftRegister 1",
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
				Pulse1Envelope:    apu.Envelope{ConstantVolume: true, Period: 5, Start: true, Divider: 3, Decay: 9},
				Pulse2Envelope:    apu.Envelope{ConstantVolume: true, Period: 6, Start: true, Divider: 4, Decay: 11},
				NoiseEnvelope:     apu.Envelope{ConstantVolume: true, Period: 7, Start: true, Divider: 2, Decay: 13},
				Pulse1:            apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
				Pulse2:            apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
				Pulse1Sweep:       apu.Sweep{Enabled: true, Period: 5, Negate: true, Shift: 2, Reload: true, Divider: 3},
				Pulse2Sweep:       apu.Sweep{Enabled: true, Period: 6, Negate: true, Shift: 3, Reload: true, Divider: 4},
				Triangle:          apu.Triangle{Period: 0x3C3, Timer: 17, Step: 21},
				TriangleLinear:    apu.LinearCounter{ReloadValue: 0x55, Reload: true, Count: 7},
				Noise:             apu.Noise{Mode: true, PeriodIndex: 0xA, Timer: 19, ShiftRegister: 0x2A5A},
				DMC: apu.DMC{
					IRQEnabled:     true,
					Loop:           true,
					Rate:           0xF,
					SampleAddress:  0x12,
					SampleLength:   0x34,
					Address:        0xC123,
					BytesRemaining: 50,
					Buffer:         0xA5,
					BufferFull:     true,
					Timer:          20,
					BitsRemaining:  5,
					Level:          0x55,
					ShiftRegister:  0x5A,
					Sounding:       true,
					IRQ:            true,
				},
			},
			run: func(a *apu.APU) { a.PowerOn() },
			want: func(a *apu.APU) {
				*a = apu.APU{FrameRestartDelay: 3, Noise: apu.Noise{ShiftRegister: 0x0001}}
			},
		},
		{
			// The reader is wiring, not state: a Replay's power cycle must
			// leave the APU able to fetch samples. A sample started after
			// power-on reads its first byte on the next cycle.
			name:   "power-on keeps the memory reader connected",
			start:  apu.APU{FrameCycle: 1000},
			memory: map[uint16]byte{0xC000: 0xA5},
			run: func(a *apu.APU) {
				a.PowerOn()
				a.WriteRegister(apu.StatusRegister, 0x10)
				a.Advance(1)
			},
			cycles: 1,
			want: func(a *apu.APU) {
				// One cycle after power-on: the $00 write's restart delay counts
				// 3 to 2 as FrameCycle steps 0 to 1, noise's shift register clocks
				// once, and the zero DMC clocks (Timer 427, BitsRemaining 7) before
				// the reader fills the buffer from the 1-byte sample.
				*a = apu.APU{FrameRestartDelay: 2, FrameCycle: 1, Noise: apu.Noise{Timer: 3, ShiftRegister: 0x4000}, DMC: apu.DMC{
					Address:       0xC001,
					Buffer:        0xA5,
					BufferFull:    true,
					Timer:         427,
					BitsRemaining: 7,
				}}
			},
			wantReads: []uint16{0xC000},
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
		{
			// The envelopes belong to the channels' own registers, which reset
			// leaves alone, as it does each Halt.
			name: "reset leaves the three envelopes",
			start: apu.APU{
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 5, Start: true, Divider: 3, Decay: 9},
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 6, Start: true, Divider: 4, Decay: 11},
				NoiseEnvelope:  apu.Envelope{ConstantVolume: true, Period: 7, Start: true, Divider: 2, Decay: 13},
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
			},
		},
		{
			// Duty and Period come from the channels' own registers, and the
			// sequencer restarts only on a length register write.
			name: "reset leaves both pulses",
			start: apu.APU{
				Pulse1: apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
				Pulse2: apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
			},
		},
		{
			// $4001 and $4005 are the channels' own registers too.
			name: "reset leaves both sweeps",
			start: apu.APU{
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 5, Negate: true, Shift: 2, Reload: true, Divider: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 6, Negate: true, Shift: 3, Reload: true, Divider: 4},
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
			},
		},
		{
			// Unlike the pulses' Step, the triangle's goes back to the start of the
			// waveform, a level of 15 (nesdev wiki, CPU power up state). Period and
			// the linear counter come from the channel's own registers.
			name: "reset sets the triangle's Step to 0, leaving its Period and Timer and the linear counter",
			start: apu.APU{
				Triangle:       apu.Triangle{Period: 0x3C3, Timer: 17, Step: 21},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x55, Reload: true, Count: 7},
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
				a.Triangle.Step = 0
			},
		},
		{
			// Unlike power-on, reset doesn't restart the shift register (nesdev wiki,
			// APU Noise), and Mode and PeriodIndex come from the channel's own
			// register.
			name: "reset leaves the noise channel's Mode, PeriodIndex, Timer and ShiftRegister",
			start: apu.APU{
				Noise: apu.Noise{Mode: true, PeriodIndex: 0xA, Timer: 19, ShiftRegister: 0x2A5A},
			},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
			},
		},
		{
			// As a $4015 write of $00: the sample stops and the DMC IRQ clears.
			// The $4010-$4013 values, the buffer and the output unit carry on,
			// so the timer keeps running and the buffered byte still plays.
			name: "reset clears BytesRemaining and the DMC IRQ and takes Level $7E to 0, leaving the rest of the DMC",
			start: apu.APU{DMC: apu.DMC{
				IRQEnabled:     true,
				Loop:           true,
				Rate:           0xF,
				SampleAddress:  0x12,
				SampleLength:   0x34,
				Address:        0xC123,
				BytesRemaining: 50,
				Buffer:         0xA5,
				BufferFull:     true,
				Timer:          20,
				BitsRemaining:  5,
				Level:          0x7E,
				ShiftRegister:  0x5A,
				Sounding:       true,
				IRQ:            true,
			}},
			run: func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
				a.DMC.BytesRemaining = 0
				a.DMC.IRQ = false
				a.DMC.Level = 0
			},
		},
		{
			// Reset keeps only bit 0 of the level (nesdev wiki, CPU power up
			// state). It isn't a $4011 write of $00, which would clear bit 0 too.
			name:  "reset takes Level $7F to 1",
			start: apu.APU{DMC: apu.DMC{Level: 0x7F}},
			run:   func(a *apu.APU) { a.Reset() },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 3
				a.DMC.Level = 1
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
