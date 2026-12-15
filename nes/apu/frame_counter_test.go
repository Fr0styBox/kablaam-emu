package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestFrameCounterWrite(t *testing.T) {
	tests := []stateTest{
		{
			name: "writing $00 stores it and sets FrameRestartDelay 3, leaving FiveStep, FrameCycle and FrameIRQ set",
			start: apu.APU{
				FrameCounter: 0xC0,
				FiveStep:     true,
				FrameCycle:   1000,
				FrameIRQ:     true,
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0x00) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0x00
				a.FrameRestartDelay = 3
			},
		},
		{
			name:  "writing $80 leaves FrameIRQ set",
			start: apu.APU{FrameIRQ: true},
			run:   func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0x80) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0x80
				a.FrameRestartDelay = 3
			},
		},
		{
			name:  "writing $40 clears FrameIRQ",
			start: apu.APU{FrameIRQ: true},
			run:   func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0x40) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0x40
				a.FrameRestartDelay = 3
				a.FrameIRQ = false
			},
		},
		{
			name:  "writing $C0 clears FrameIRQ",
			start: apu.APU{FrameIRQ: true},
			run:   func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0xC0) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0xC0
				a.FrameRestartDelay = 3
				a.FrameIRQ = false
			},
		},
		{
			// Bits 0-5 are unused: none of them inhibits the IRQ.
			name:  "writing $3F leaves FrameIRQ set",
			start: apu.APU{FrameIRQ: true},
			run:   func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0x3F) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0x3F
				a.FrameRestartDelay = 3
			},
		},
		{
			name:  "writing with a restart 1 cycle away sets FrameRestartDelay back to 3",
			start: apu.APU{FrameCounter: 0x80, FrameRestartDelay: 1, FrameCycle: 500},
			run:   func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0x00) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0x00
				a.FrameRestartDelay = 3
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
