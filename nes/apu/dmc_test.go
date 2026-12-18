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
