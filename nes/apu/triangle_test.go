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
