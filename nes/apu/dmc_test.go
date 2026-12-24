package apu_test

import (
	"fmt"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestDMCControlWrite(t *testing.T) {
	tests := []stateTest{
		{
			// A new rate takes effect when Timer next reloads, not at the
			// write.
			name:  "writing $CF sets IRQEnabled, Loop and Rate $F, leaving Timer",
			start: apu.APU{DMC: apu.DMC{Timer: 100}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCControlRegister, 0xCF) },
			want: func(a *apu.APU) {
				a.DMC.IRQEnabled = true
				a.DMC.Loop = true
				a.DMC.Rate = 0x0F
			},
		},
		{
			// Bits 4-5 are unused: they mustn't reach Rate.
			name:  "writing $30 clears IRQEnabled, Loop and Rate",
			start: apu.APU{DMC: apu.DMC{IRQEnabled: true, Loop: true, Rate: 0x0F}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCControlRegister, 0x30) },
			want: func(a *apu.APU) {
				a.DMC.IRQEnabled = false
				a.DMC.Loop = false
				a.DMC.Rate = 0x00
			},
		},
		{
			name:  "writing $00 with IRQ set clears it",
			start: apu.APU{DMC: apu.DMC{IRQEnabled: true, IRQ: true}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCControlRegister, 0x00) },
			want: func(a *apu.APU) {
				a.DMC.IRQEnabled = false
				a.DMC.IRQ = false
			},
		},
		{
			// Bit 6 is Loop, not the IRQ enable: $40 still disables the IRQ.
			name:  "writing $40 with IRQ set clears it",
			start: apu.APU{DMC: apu.DMC{IRQEnabled: true, IRQ: true}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCControlRegister, 0x40) },
			want: func(a *apu.APU) {
				a.DMC.IRQEnabled = false
				a.DMC.Loop = true
				a.DMC.IRQ = false
			},
		},
		{
			// Enabling the IRQ never clears the flag; only disabling does.
			name:  "writing $80 with IRQ set leaves it set",
			start: apu.APU{DMC: apu.DMC{IRQ: true}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCControlRegister, 0x80) },
			want:  func(a *apu.APU) { a.DMC.IRQEnabled = true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCSampleRegisters(t *testing.T) {
	tests := []stateTest{
		{
			// $4012 holds where the next sample starts; the playing one reads
			// on from Address.
			name:  "writing $FF to $4012 stores SampleAddress $FF, leaving Address",
			start: apu.APU{DMC: apu.DMC{Address: 0xC123}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCAddressRegister, 0xFF) },
			want:  func(a *apu.APU) { a.DMC.SampleAddress = 0xFF },
		},
		{
			name:  "writing $00 to $4012 over $FF stores $00",
			start: apu.APU{DMC: apu.DMC{SampleAddress: 0xFF}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCAddressRegister, 0x00) },
			want:  func(a *apu.APU) { a.DMC.SampleAddress = 0x00 },
		},
		{
			// Changing $4013 doesn't touch the sample already playing
			// (apu_test 7-dmc_basics).
			name:  "writing $FF to $4013 stores SampleLength $FF, leaving BytesRemaining",
			start: apu.APU{DMC: apu.DMC{BytesRemaining: 5}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCLengthRegister, 0xFF) },
			want:  func(a *apu.APU) { a.DMC.SampleLength = 0xFF },
		},
		{
			name:  "writing $00 to $4013 over $FF stores $00",
			start: apu.APU{DMC: apu.DMC{SampleLength: 0xFF}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCLengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.DMC.SampleLength = 0x00 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCLevelWrite(t *testing.T) {
	tests := []stateTest{
		{
			// The level is 7 bits, so bit 7 mustn't reach it. The write acts at
			// once, and a byte that is playing carries on from the new level.
			name: "writing $FF to $4011 sets Level $7F, leaving the timer and the output unit",
			start: apu.APU{DMC: apu.DMC{
				Buffer:        0xA5,
				BufferFull:    true,
				Timer:         100,
				BitsRemaining: 3,
				ShiftRegister: 0x5A,
				Sounding:      true,
			}},
			run:  func(a *apu.APU) { a.WriteRegister(apu.DMCLevelRegister, 0xFF) },
			want: func(a *apu.APU) { a.DMC.Level = 0x7F },
		},
		{
			// Every level bit goes from 1 to 0, and bit 7 is set alone, so it
			// mustn't count for anything.
			name:  "writing $80 to $4011 over $7F sets Level 0",
			start: apu.APU{DMC: apu.DMC{Level: 0x7F}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.DMCLevelRegister, 0x80) },
			want:  func(a *apu.APU) { a.DMC.Level = 0 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCStart(t *testing.T) {
	tests := []stateTest{
		{
			// A sample starts at $C000 + SampleAddress*64 and runs
			// SampleLength*16 + 1 bytes: $C000 + $3FC0 and $FF0 + 1.
			name:  "writing $10 with SampleAddress and SampleLength $FF starts at Address $FFC0 with 4081 bytes",
			start: apu.APU{DMC: apu.DMC{SampleAddress: 0xFF, SampleLength: 0xFF}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x10) },
			want: func(a *apu.APU) {
				a.DMC.Address = 0xFFC0
				a.DMC.BytesRemaining = 4081
			},
		},
		{
			// $4013 = 0 still plays 1 byte (apu_test 7-dmc_basics). Address
			// starts at $FFC0, so every bit the start sets it to 0 is cleared.
			name:  "writing $10 with SampleAddress and SampleLength $00 starts at Address $C000 with 1 byte",
			start: apu.APU{DMC: apu.DMC{Address: 0xFFC0}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x10) },
			want: func(a *apu.APU) {
				a.DMC.Address = 0xC000
				a.DMC.BytesRemaining = 1
			},
		},
		{
			// Different values in the two registers, so swapping them fails:
			// $C000 + $5A*64 = $D680, and $A5*16 + 1 = 2641.
			name:  "writing $10 with SampleAddress $5A and SampleLength $A5 starts at Address $D680 with 2641 bytes",
			start: apu.APU{DMC: apu.DMC{SampleAddress: 0x5A, SampleLength: 0xA5}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x10) },
			want: func(a *apu.APU) {
				a.DMC.Address = 0xD680
				a.DMC.BytesRemaining = 2641
			},
		},
		{
			// $10 restarts only a finished sample (apu_test 7-dmc_basics).
			name: "writing $10 with 5 bytes remaining leaves Address and BytesRemaining",
			start: apu.APU{DMC: apu.DMC{
				SampleAddress:  0x5A,
				SampleLength:   0xA5,
				Address:        0xC123,
				BytesRemaining: 5,
			}},
			run:  func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x10) },
			want: func(a *apu.APU) {},
		},
		{
			// The empty buffer fills on the APU's next cycle, in Advance, not
			// during the write; $C000 holds a byte a fill would take.
			name:   "writing $10 doesn't read memory or fill the buffer",
			start:  apu.APU{},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x10) },
			want: func(a *apu.APU) {
				a.DMC.Address = 0xC000
				a.DMC.BytesRemaining = 1
				a.DMC.Buffer = 0x00
				a.DMC.BufferFull = false
			},
			wantReads: nil,
		},
		{
			// Clearing bit 4 stops the sample at once (apu_test
			// 7-dmc_basics), but the byte already in the buffer still plays.
			name: "writing $00 sets BytesRemaining 0, leaving Address and the full buffer",
			start: apu.APU{DMC: apu.DMC{
				Address:        0xC123,
				BytesRemaining: 5,
				Buffer:         0xA5,
				BufferFull:     true,
			}},
			run:  func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x00) },
			want: func(a *apu.APU) { a.DMC.BytesRemaining = 0 },
		},
		{
			// Every bit but bit 4: only bit 4 keeps the sample playing. Bits
			// 0-3 enable the length counters as usual.
			name:  "writing $EF sets BytesRemaining 0",
			start: apu.APU{DMC: apu.DMC{Address: 0xC123, BytesRemaining: 5}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0xEF) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = true
				a.Pulse2Length.Enabled = true
				a.TriangleLength.Enabled = true
				a.NoiseLength.Enabled = true
				a.DMC.BytesRemaining = 0
			},
		},
		{
			// Any $4015 write clears the DMC IRQ flag (apu_test
			// 7-dmc_basics). The sample was finished, so $10 restarts it.
			name:  "writing $10 with IRQ set clears it",
			start: apu.APU{DMC: apu.DMC{IRQEnabled: true, IRQ: true}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x10) },
			want: func(a *apu.APU) {
				a.DMC.Address = 0xC000
				a.DMC.BytesRemaining = 1
				a.DMC.IRQ = false
			},
		},
		{
			// Only a $4015 read clears the frame IRQ flag, not a write.
			name:  "writing $00 with both IRQ flags set clears only the DMC's",
			start: apu.APU{FrameIRQ: true, DMC: apu.DMC{IRQEnabled: true, IRQ: true}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x00) },
			want:  func(a *apu.APU) { a.DMC.IRQ = false },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCReader(t *testing.T) {
	tests := []stateTest{
		{
			// Timer is away from 0, so the output unit doesn't clock: only the
			// reader acts.
			name: "an empty buffer with 3 bytes remaining reads Address into Buffer and counts down",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xC000,
				BytesRemaining: 3,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 2
			},
			wantReads: []uint16{0xC000},
		},
		{
			name: "a full buffer doesn't read",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xC000,
				BytesRemaining: 3,
				Buffer:         0x5A,
				BufferFull:     true,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
			},
		},
		{
			// The sample is finished: nothing left to fetch.
			name: "an empty buffer with 0 bytes remaining doesn't read",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:       0xC000,
				Timer:         100,
				BitsRemaining: 3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
			},
		},
		{
			// The carry crosses into the high byte.
			name: "Address $C0FF moves on to $C100",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xC0FF,
				BytesRemaining: 3,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC0FF: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xC100
				a.DMC.BytesRemaining = 2
			},
			wantReads: []uint16{0xC0FF},
		},
		{
			// The reader never leaves $8000-$FFFF: past $FFFF it carries on
			// from $8000, not $0000.
			name: "Address $FFFF wraps to $8000",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xFFFF,
				BytesRemaining: 3,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xFFFF: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0x8000
				a.DMC.BytesRemaining = 2
			},
			wantReads: []uint16{0xFFFF},
		},
		{
			// The first cycle fills the buffer; nothing empties it while
			// Timer stays away from 0, so the other four don't read.
			name: "Advance(5) with an empty buffer reads only once",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xC000,
				BytesRemaining: 3,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5, 0xC001: 0x5A},
			run:    func(a *apu.APU) { a.Advance(5) },
			cycles: 5,
			want: func(a *apu.APU) {
				a.FrameCycle = 105
				a.DMC.Timer = 95
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 2
			},
			wantReads: []uint16{0xC000},
		},
		{
			name: "the last byte without loop or IRQEnabled leaves IRQ clear",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xC000,
				BytesRemaining: 1,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 0
			},
			wantReads: []uint16{0xC000},
		},
		{
			// The sample ends when its last byte is fetched, not when it
			// has played.
			name: "the last byte with IRQEnabled sets IRQ",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				IRQEnabled:     true,
				Address:        0xC000,
				BytesRemaining: 1,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 0
				a.DMC.IRQ = true
			},
			wantReads: []uint16{0xC000},
		},
		{
			// A looped sample never ends, so never sets the flag, even with
			// IRQEnabled. It restarts from $4012 and $4013 as they are now,
			// not as the sample started: $C000 + $5A*64 = $D680, and
			// $A5*16 + 1 = 2641 (apu_test 7-dmc_basics).
			name: "the last byte with Loop restarts from SampleAddress and SampleLength as they are now, leaving IRQ clear",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				IRQEnabled:     true,
				Loop:           true,
				SampleAddress:  0x5A,
				SampleLength:   0xA5,
				Address:        0xC123,
				BytesRemaining: 1,
				Timer:          100,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC123: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 99
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xD680
				a.DMC.BytesRemaining = 2641
			},
			wantReads: []uint16{0xC123},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCOutputTimer(t *testing.T) {
	tests := []stateTest{
		{
			// The frame counter steps on too: FrameCycle 100 to 101.
			name:   "a cycle with Timer 5 counts it to 4, leaving BitsRemaining",
			start:  apu.APU{FrameCycle: 100, DMC: apu.DMC{Timer: 5, BitsRemaining: 3}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 4
			},
		},
		{
			// The restart takes the frame counter's whole cycle, but the
			// DMC runs on every CPU cycle regardless.
			name: "a cycle the frame counter restarts on still runs the DMC: Timer counts down and the buffer fills",
			start: apu.APU{FrameCycle: 100, FrameRestartDelay: 1, DMC: apu.DMC{
				Address:        0xC000,
				BytesRemaining: 3,
				Timer:          5,
				BitsRemaining:  3,
			}},
			memory: map[uint16]byte{0xC000: 0xA5},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.FrameRestartDelay = 0
				a.DMC.Timer = 4
				a.DMC.Buffer = 0xA5
				a.DMC.BufferFull = true
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 2
			},
			wantReads: []uint16{0xC000},
		},
		{
			// The timer runs with no sample playing. Timer 0 clocks the output
			// unit and reloads rate 0's period 428, minus 1; BitsRemaining 0
			// starts a new output cycle, 7 more clocks.
			name:   "the zero DMC clocks on the first cycle: Timer 427, BitsRemaining 7",
			start:  apu.APU{FrameCycle: 100},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "Timer 0 with BitsRemaining 3 reloads Timer and counts BitsRemaining to 2",
			start:  apu.APU{FrameCycle: 100, DMC: apu.DMC{Timer: 0, BitsRemaining: 3}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
			},
		},
		{
			// Only a clock that starts an output cycle empties the buffer.
			name: "BitsRemaining 1 counts to 0, keeping the full buffer",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Buffer:        0xA5,
				BufferFull:    true,
				Timer:         0,
				BitsRemaining: 1,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 0
			},
		},
		{
			// The output unit takes the byte, so the buffer reads as empty
			// and its byte as 0. With no bytes remaining, the reader leaves it.
			name: "BitsRemaining 0 with a full buffer and 0 bytes remaining empties it",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Buffer:        0xA5,
				BufferFull:    true,
				Timer:         0,
				BitsRemaining: 0,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Buffer = 0
				a.DMC.BufferFull = false
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
				a.DMC.ShiftRegister = 0xA5
				a.DMC.Sounding = true
			},
		},
		{
			// The output unit runs before the reader within a cycle, so the
			// reader sees the buffer it just emptied and fetches the next byte.
			name: "BitsRemaining 0 with a full buffer and 2 bytes remaining empties and refills it on the same cycle",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Address:        0xC000,
				BytesRemaining: 2,
				Buffer:         0xA5,
				BufferFull:     true,
				Timer:          0,
				BitsRemaining:  0,
			}},
			memory: map[uint16]byte{0xC000: 0x3C},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 1
				a.DMC.Buffer = 0x3C
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
				a.DMC.ShiftRegister = 0xA5
				a.DMC.Sounding = true
			},
			wantReads: []uint16{0xC000},
		},
		{
			// An empty buffer gives the output unit no byte: the output cycle
			// is silent, Sounding staying false, but it still runs its 8 clocks.
			name: "BitsRemaining 0 with an empty buffer starts a silent output cycle",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 0,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Rate $F's period is 54. Cycle 1 clocks (BitsRemaining 0 to 7)
			// and the reader fills the empty buffer. Clocks follow every 54
			// cycles; the 8th, on cycle 379, counts BitsRemaining to 0, and
			// 53 more cycles bring Timer back to 0. The next output cycle,
			// which would empty the buffer, starts on cycle 433.
			name: "Advance(432) at rate $F from a boundary reads once",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Rate:           0xF,
				Address:        0xC000,
				BytesRemaining: 3,
				Timer:          0,
				BitsRemaining:  0,
			}},
			memory: map[uint16]byte{0xC000: 0x11, 0xC001: 0x22},
			run:    func(a *apu.APU) { a.Advance(432) },
			cycles: 432,
			want: func(a *apu.APU) {
				a.FrameCycle = 532
				a.DMC.Address = 0xC001
				a.DMC.BytesRemaining = 2
				a.DMC.Buffer = 0x11
				a.DMC.BufferFull = true
				a.DMC.Timer = 0
				a.DMC.BitsRemaining = 0
			},
			wantReads: []uint16{0xC000},
		},
		{
			// Cycle 433 is the 9th clock: a new output cycle takes the byte
			// and the reader fetches the next one.
			name: "Advance(433) at rate $F from a boundary reads twice",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Rate:           0xF,
				Address:        0xC000,
				BytesRemaining: 3,
				Timer:          0,
				BitsRemaining:  0,
			}},
			memory: map[uint16]byte{0xC000: 0x11, 0xC001: 0x22},
			run:    func(a *apu.APU) { a.Advance(433) },
			cycles: 433,
			want: func(a *apu.APU) {
				a.FrameCycle = 533
				a.DMC.Address = 0xC002
				a.DMC.BytesRemaining = 1
				a.DMC.Buffer = 0x22
				a.DMC.BufferFull = true
				a.DMC.Timer = 53
				a.DMC.BitsRemaining = 7
				a.DMC.ShiftRegister = 0x11
				a.DMC.Sounding = true
			},
			wantReads: []uint16{0xC000, 0xC001},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCOutputLevel(t *testing.T) {
	// Unless a row says otherwise: one cycle that clocks the output unit in the
	// middle of an output cycle that is playing a byte.
	tests := []stateTest{
		{
			name: "bit 0 set takes Level 50 to 52 and shifts $01 to $00",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         50,
				ShiftRegister: 0x01,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.Level = 52
				a.DMC.ShiftRegister = 0x00
			},
		},
		{
			// Every other bit is set, so only bit 0 may pick the direction, and the
			// shift brings a 0 in at the top.
			name: "bit 0 clear takes Level 50 to 48 and shifts $FE to $7F",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         50,
				ShiftRegister: 0xFE,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.Level = 48
				a.DMC.ShiftRegister = 0x7F
			},
		},
		{
			// The last level a step up fits from.
			name: "bit 0 set takes Level 125 to 127",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         125,
				ShiftRegister: 0x01,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.Level = 127
				a.DMC.ShiftRegister = 0x00
			},
		},
		{
			// 128 is out of range, so the level doesn't move at all: it isn't
			// clamped to 127.
			name: "bit 0 set leaves Level 126, still shifting",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         126,
				ShiftRegister: 0x03,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.ShiftRegister = 0x01
			},
		},
		{
			name: "bit 0 set leaves Level 127",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         127,
				ShiftRegister: 0x01,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.ShiftRegister = 0x00
			},
		},
		{
			// The last level a step down fits from.
			name: "bit 0 clear takes Level 2 to 0",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         2,
				ShiftRegister: 0x02,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.Level = 0
				a.DMC.ShiftRegister = 0x01
			},
		},
		{
			// As at the top: not clamped to 0, and not wrapped to 255.
			name: "bit 0 clear leaves Level 1, still shifting",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         1,
				ShiftRegister: 0x02,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.ShiftRegister = 0x01
			},
		},
		{
			name: "bit 0 clear leaves Level 0",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         0,
				ShiftRegister: 0x02,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
				a.DMC.ShiftRegister = 0x01
			},
		},
		{
			// Silence isn't a run of 0 bits, which would step the level down. The
			// register is empty, as the last byte's 8 shifts leave it.
			name: "a silent output cycle leaves Level 50",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 3,
				Level:         50,
				ShiftRegister: 0x00,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 2
			},
		},
		{
			// The level moves once per output clock, not once per CPU cycle.
			name: "a cycle that only counts Timer down leaves Level and ShiftRegister",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         5,
				BitsRemaining: 3,
				Level:         50,
				ShiftRegister: 0xA5,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 4
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCOutputCycle(t *testing.T) {
	// One cycle that clocks the output unit at BitsRemaining 0, where one output
	// cycle ends and the next begins.
	tests := []stateTest{
		{
			// The byte's bit 0 is set, so playing it on this clock already would
			// move the level: it waits for the next one.
			name: "a silent channel with a full buffer takes the byte and sets Sounding, leaving Level",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Buffer:        0x5B,
				BufferFull:    true,
				Timer:         0,
				BitsRemaining: 0,
				Level:         50,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Buffer = 0
				a.DMC.BufferFull = false
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
				a.DMC.ShiftRegister = 0x5B
				a.DMC.Sounding = true
			},
		},
		{
			// The old byte's last bit is a 1 and the new byte's first a 0, so a
			// clock that plays the wrong one steps the level down, and one that
			// plays neither leaves it.
			name: "the old byte's last bit plays before the buffer's byte is taken",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Buffer:        0xA4,
				BufferFull:    true,
				Timer:         0,
				BitsRemaining: 0,
				Level:         50,
				ShiftRegister: 0x01,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Buffer = 0
				a.DMC.BufferFull = false
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
				a.DMC.Level = 52
				a.DMC.ShiftRegister = 0xA4
			},
		},
		{
			// The sample has run out: its last bit still plays, and the output
			// cycle that starts here is silent.
			name: "with an empty buffer the last bit plays, then Sounding clears",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{
				Timer:         0,
				BitsRemaining: 0,
				Level:         70,
				ShiftRegister: 0x01,
				Sounding:      true,
			}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
				a.DMC.Level = 72
				a.DMC.ShiftRegister = 0x00
				a.DMC.Sounding = false
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestDMCOutput(t *testing.T) {
	tests := []struct {
		name  string
		start apu.APU
		want  byte
	}{
		{
			// All 7 bits: the other channels' outputs are only 4 bits wide.
			name: "outputs Level $7F while sounding",
			start: apu.APU{DMC: apu.DMC{
				BytesRemaining: 5,
				Timer:          100,
				BitsRemaining:  3,
				Level:          0x7F,
				ShiftRegister:  0x5A,
				Sounding:       true,
			}},
			want: 0x7F,
		},
		{
			// Unlike a pulse or noise, a silent DMC holds its level instead of
			// dropping to 0. Games play sound through $4011 alone this way.
			name:  "outputs Level $55 while silent",
			start: apu.APU{DMC: apu.DMC{Timer: 100, BitsRemaining: 3, Level: 0x55}},
			want:  0x55,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.start.DMCOutput(); got != tt.want {
				t.Errorf("DMCOutput() = %d, want %d", got, tt.want)
			}
		})
	}

	// $35 is 00110101, so its bits come out 1 0 1 0 1 1 0 0. High bit first,
	// they would be 0 0 1 1 0 1 0 1.
	t.Run("byte $35 from Level 50 plays low bit first", func(t *testing.T) {
		a := apu.APU{DMC: apu.DMC{Rate: 0xF, Buffer: 0x35, BufferFull: true, Level: 50}}
		a.Advance(1) // the output unit takes the byte; none of it has played yet
		if got := a.DMCOutput(); got != 50 {
			t.Errorf("before the first bit: DMCOutput() = %d, want 50", got)
		}
		// Rate $F clocks every 54 cycles. The two clocks after the byte's 8 are
		// silent, since the buffer is empty.
		for i, want := range []byte{52, 50, 52, 50, 52, 54, 52, 50, 50, 50} {
			a.Advance(54)
			if got := a.DMCOutput(); got != want {
				t.Errorf("after clock %d: DMCOutput() = %d, want %d", i+1, got, want)
			}
		}
	})
}

func TestDMCRateTable(t *testing.T) {
	// The NTSC periods in CPU cycles, from the NESdev wiki's DMC page.
	periods := [16]int{428, 380, 340, 320, 286, 254, 226, 214, 190, 160, 142, 128, 106, 84, 72, 54}
	for rate, period := range periods {
		// BitsRemaining 3 keeps the clock to a count-down, so only Timer
		// shows the period.
		tt := stateTest{
			name:   fmt.Sprintf("rate $%X reloads Timer with %d", rate, period-1),
			start:  apu.APU{FrameCycle: 100, DMC: apu.DMC{Rate: byte(rate), Timer: 0, BitsRemaining: 3}},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.DMC.Timer = period - 1
				a.DMC.BitsRemaining = 2
			},
		}
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
