package apu_test

import (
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
