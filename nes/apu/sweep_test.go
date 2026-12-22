package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestSweepWrite(t *testing.T) {
	// Divider and the pulse are set, so a write that reloads the divider or
	// changes the pulse's Period at once fails: both wait for a half-frame.
	tests := []stateTest{
		{
			name: "writing $A5 to $4001 sets pulse 1's Enabled, Period 2, Shift 5 and Reload and clears Negate, leaving Divider and the pulse",
			start: apu.APU{
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Period: 5, Negate: true, Shift: 2, Divider: 3},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1SweepRegister, 0xA5) },
			want: func(a *apu.APU) {
				a.Pulse1Sweep = apu.Sweep{Enabled: true, Period: 2, Shift: 5, Reload: true, Divider: 3}
			},
		},
		{
			// $A5 and $5A between them set and clear every bit.
			name: "writing $5A to $4001 clears pulse 1's Enabled and sets Period 5, Negate, Shift 2 and Reload",
			start: apu.APU{
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x25A, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 2, Shift: 5, Divider: 3},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1SweepRegister, 0x5A) },
			want: func(a *apu.APU) {
				a.Pulse1Sweep = apu.Sweep{Period: 5, Negate: true, Shift: 2, Reload: true, Divider: 3}
			},
		},
		{
			name: "writing $A5 to $4005 sets pulse 2's Enabled, Period 2, Shift 5 and Reload and clears Negate, leaving Divider and the pulse",
			start: apu.APU{
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Period: 5, Negate: true, Shift: 2, Divider: 4},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2SweepRegister, 0xA5) },
			want: func(a *apu.APU) {
				a.Pulse2Sweep = apu.Sweep{Enabled: true, Period: 2, Shift: 5, Reload: true, Divider: 4}
			},
		},
		{
			name: "writing $5A to $4005 clears pulse 2's Enabled and sets Period 5, Negate, Shift 2 and Reload",
			start: apu.APU{
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x5A5, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 2, Shift: 5, Divider: 4},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2SweepRegister, 0x5A) },
			want: func(a *apu.APU) {
				a.Pulse2Sweep = apu.Sweep{Period: 5, Negate: true, Shift: 2, Reload: true, Divider: 4}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
