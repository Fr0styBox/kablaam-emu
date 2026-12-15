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

func TestFrameSequencer(t *testing.T) {
	tests := []stateTest{
		{
			// The written $80 waits for the restart: until then the 4-step
			// sequence goes on counting.
			name:  "two cycles with a restart 3 away run the old sequence",
			start: apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 1000},
			run:   func(a *apu.APU) { a.Advance(2) },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 1
				a.FrameCycle = 1002
			},
		},
		{
			name:  "three cycles with a restart 3 away and FrameCounter $80 restart in 5-step mode at FrameCycle 0",
			start: apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 1000},
			run:   func(a *apu.APU) { a.Advance(3) },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.FiveStep = true
			},
		},
		{
			name:  "four cycles with a restart 3 away and FrameCounter $00 end at FrameCycle 1 in 4-step mode",
			start: apu.APU{FiveStep: true, FrameRestartDelay: 3, FrameCycle: 1000},
			run:   func(a *apu.APU) { a.Advance(4) },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 1
				a.FiveStep = false
			},
		},
		{
			// From FrameCycle 29829 a 4-step wrap would also reach 0, and
			// set the flag; a restart doesn't.
			name:  "a restart with the IRQ enabled leaves FrameIRQ clear",
			start: apu.APU{FrameRestartDelay: 1, FrameCycle: 29829},
			run:   func(a *apu.APU) { a.Advance(1) },
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
			},
		},
		{
			// 29829 is where a 4-step sequence wraps.
			name:  "5-step mode runs from FrameCycle 29829 to 29830",
			start: apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 29829},
			run:   func(a *apu.APU) { a.Advance(1) },
			want:  func(a *apu.APU) { a.FrameCycle = 29830 },
		},
		{
			name:  "5-step mode wraps from FrameCycle 37281 to 0",
			start: apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37281},
			run:   func(a *apu.APU) { a.Advance(1) },
			want:  func(a *apu.APU) { a.FrameCycle = 0 },
		},
		{
			name:  "two cycles from FrameCycle 37281 in 5-step mode end at 1, leaving FrameIRQ clear",
			start: apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37281},
			run:   func(a *apu.APU) { a.Advance(2) },
			want:  func(a *apu.APU) { a.FrameCycle = 1 },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
