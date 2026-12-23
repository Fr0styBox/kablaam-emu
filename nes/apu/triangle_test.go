package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestTriangleControlWrite(t *testing.T) {
	// Bits 6-0 are the linear counter's reload value. Bit 7 is its control
	// flag, the same bit as the length counter's Halt, and is stored only there.
	tests := []stateTest{
		{
			// The write only sets the value to reload: Count changes at a later
			// quarter-frame clock, and Reload belongs to $400B.
			name: "writing $D5 to $4008 sets ReloadValue $55 over $2A and Halt, leaving Reload and Count",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x2A, Count: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0xD5) },
			want: func(a *apu.APU) {
				a.TriangleLength.Halt = true
				a.TriangleLinear.ReloadValue = 0x55
			},
		},
		{
			// Reload starts set here, so a write that clears it fails too.
			name: "writing $2A to $4008 sets ReloadValue $2A over $55 and clears Halt",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x55, Reload: true, Count: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x2A) },
			want: func(a *apu.APU) {
				a.TriangleLength.Halt = false
				a.TriangleLinear.ReloadValue = 0x2A
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestTrianglePeriodWrite(t *testing.T) {
	// The 11-bit period is split over two registers: $400A holds its low 8 bits
	// and $400B bits 2-0 its high 3. The length counter is disabled, so a write
	// that skips the period when the load is ignored fails.
	tests := []stateTest{
		{
			// Reload belongs to $400B alone.
			name: "writing $A5 to $400A sets Period $2A5 over $25A, leaving Timer, Step and Reload",
			start: apu.APU{
				Triangle:       apu.Triangle{Period: 0x25A, Timer: 9, Step: 21},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x55, Count: 7},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleTimerRegister, 0xA5) },
			want: func(a *apu.APU) { a.Triangle.Period = 0x2A5 },
		},
		{
			// Reload starts set here, so a write that clears it fails too.
			name: "writing $5A to $400A sets Period $55A over $5A5",
			start: apu.APU{
				Triangle:       apu.Triangle{Period: 0x5A5, Timer: 14, Step: 10},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x2A, Reload: true, Count: 8},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleTimerRegister, 0x5A) },
			want: func(a *apu.APU) { a.Triangle.Period = 0x55A },
		},
		{
			// Unlike $4003 and $4007 on the pulses, the write doesn't restart the
			// waveform. The linear counter's Count waits for a quarter-frame clock.
			name: "writing $05 to $400B sets Period $55A over $25A and Reload, leaving Timer, Step and the linear Count",
			start: apu.APU{
				Triangle:       apu.Triangle{Period: 0x25A, Timer: 9, Step: 21},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x55, Count: 7},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Triangle.Period = 0x55A
				a.TriangleLinear.Reload = true
			},
		},
		{
			// Bits 7-3 are the length counter load, set here so that a write
			// that lets them into Period fails.
			name: "writing $FA to $400B sets Period $2A5 over $5A5 and Reload",
			start: apu.APU{
				Triangle:       apu.Triangle{Period: 0x5A5, Timer: 14, Step: 10},
				TriangleLinear: apu.LinearCounter{ReloadValue: 0x2A, Count: 8},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0xFA) },
			want: func(a *apu.APU) {
				a.Triangle.Period = 0x2A5
				a.TriangleLinear.Reload = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
