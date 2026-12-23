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

func TestSweepDivider(t *testing.T) {
	// One cycle from FrameCycle 14912 reaches 14913, a half-frame clock.
	tests := []stateTest{
		{
			// The divider runs even while the sweep is disabled. Sweep Period 6
			// differs from Divider, so a clock that reloads early fails.
			name: "Divider 5 counts to 4 with the sweep disabled",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Divider: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Sweep.Divider = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The clock that reaches 0 isn't the one that updates the pulse's
			// Period; that is the next one, which finds Divider at 0.
			name: "Divider 1 counts to 0 with the sweep enabled, leaving the pulse's Period",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Divider: 1},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Divider 0 reloads from Period 6",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Sweep.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// A register write set Reload since the last half-frame.
			name: "Reload with Divider 3 reloads from Period 6 and clears Reload",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Reload: true, Divider: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Sweep.Reload = false
				a.Pulse1Sweep.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Divider 0 reloads anyway, so only a leftover Reload tells: it
			// would reload the divider a second time at the next clock.
			name: "Reload with Divider 0 reloads from Period 6 and clears Reload",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Reload: true, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Sweep.Reload = false
				a.Pulse1Sweep.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "pulse 1 and pulse 2 each reload from their own Period",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Divider: 0},
				Pulse2Sweep: apu.Sweep{Period: 3, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1Sweep.Divider = 6
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Only half-frames clock the sweep; 7457 is a quarter-frame alone.
			name: "a quarter-frame clock at FrameCycle 7457 leaves Divider and Reload",
			start: apu.APU{
				FrameCycle:  7456,
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Reload: true, Divider: 3},
				Pulse2Sweep: apu.Sweep{Period: 3, Shift: 2, Divider: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestSweepMuting(t *testing.T) {
	// Each sounding pulse is on step 1 of duty 2, a high step, with its length
	// counter running, so only the sweep's muting can silence it.
	tests := []struct {
		name         string
		start        apu.APU
		want1, want2 byte // the levels of pulse 1 and pulse 2; an idle pulse's is 0
	}{
		{
			name: "Period 8 sounds",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 8, Step: 1},
			},
			want1: 9,
		},
		{
			// The sweep is all zero: it mutes even while disabled.
			name: "Period 7 outputs 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 7, Step: 1},
			},
			want1: 0,
		},
		{
			// The rule reads the current period, whichever way the sweep goes.
			name: "Period 7 with Negate set outputs 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 7, Step: 1},
				Pulse1Sweep:    apu.Sweep{Negate: true, Shift: 1},
			},
			want1: 0,
		},
		{
			// A shift of 0 adds the whole period: the target is $7FE.
			name: "disabled with Shift 0, Period $3FF sounds",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x3FF, Step: 1},
				Pulse1Sweep:    apu.Sweep{Shift: 0},
			},
			want1: 9,
		},
		{
			// The target is $800, one past the 11 bits a period has.
			name: "disabled with Shift 0, Period $400 outputs 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x400, Step: 1},
				Pulse1Sweep:    apu.Sweep{Shift: 0},
			},
			want1: 0,
		},
		{
			// $666 >> 2 is $199.
			name: "disabled with Shift 2, Period $666 sounds: the target is $7FF",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x666, Step: 1},
				Pulse1Sweep:    apu.Sweep{Shift: 2},
			},
			want1: 9,
		},
		{
			// $667 >> 2 is $199 too.
			name: "disabled with Shift 2, Period $667 outputs 0: the target is $800",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x667, Step: 1},
				Pulse1Sweep:    apu.Sweep{Shift: 2},
			},
			want1: 0,
		},
		{
			name: "enabled with Shift 2, Period $667 outputs 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x667, Step: 1},
				Pulse1Sweep:    apu.Sweep{Enabled: true, Shift: 2},
			},
			want1: 0,
		},
		{
			// What games write $08 for: a sweep that subtracts never passes
			// $7FF, so no period of 8 or more is muted.
			name: "Negate with Shift 0 sounds on both pulses at Period $7FF",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x7FF, Step: 1},
				Pulse1Sweep:    apu.Sweep{Negate: true, Shift: 0},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 6},
				Pulse2:         apu.Pulse{Duty: 2, Period: 0x7FF, Step: 1},
				Pulse2Sweep:    apu.Sweep{Negate: true, Shift: 0},
			},
			want1: 9,
			want2: 6,
		},
		{
			// Both pulses have Period $500, so only the shifts tell them apart:
			// the target is $A00 with a shift of 0 and $780 with 1.
			name: "pulse 1 muted by its own sweep leaves pulse 2 sounding",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x500, Step: 1},
				Pulse1Sweep:    apu.Sweep{Shift: 0},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 6},
				Pulse2:         apu.Pulse{Duty: 2, Period: 0x500, Step: 1},
				Pulse2Sweep:    apu.Sweep{Shift: 1},
			},
			want1: 0,
			want2: 6,
		},
		{
			name: "pulse 2 muted by its own sweep leaves pulse 1 sounding",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 9},
				Pulse1:         apu.Pulse{Duty: 2, Period: 0x500, Step: 1},
				Pulse1Sweep:    apu.Sweep{Shift: 1},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 6},
				Pulse2:         apu.Pulse{Duty: 2, Period: 0x500, Step: 1},
				Pulse2Sweep:    apu.Sweep{Shift: 0},
			},
			want1: 9,
			want2: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.start.Pulse1Output(); got != tt.want1 {
				t.Errorf("Pulse1Output() = %d, want %d", got, tt.want1)
			}
			if got := tt.start.Pulse2Output(); got != tt.want2 {
				t.Errorf("Pulse2Output() = %d, want %d", got, tt.want2)
			}
		})
	}
}

func TestSweepUpdate(t *testing.T) {
	// One cycle from FrameCycle 14912 reaches 14913, a half-frame clock. The
	// same cycle also runs the pulse timers, so a non-zero Timer counts down by
	// one: an update that reloaded it would show.
	tests := []stateTest{
		{
			// The length counter's count is 0: a sweep still moves the Period of
			// a pulse its length counter has silenced.
			name: "Shift 1 takes pulse 1's Period $100 to $180, leaving Step and not reloading Timer",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Period = 0x180
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// $321 >> 3 is $64. The length counter is running this time, and
			// the same half-frame counts it down.
			name: "Shift 3 takes pulse 2's Period $321 to $385",
			start: apu.APU{
				FrameCycle:   14912,
				Pulse2Length: apu.LengthCounter{Enabled: true, Count: 20},
				Pulse2:       apu.Pulse{Duty: 2, Period: 0x321, Timer: 14, Step: 3},
				Pulse2Sweep:  apu.Sweep{Enabled: true, Period: 3, Shift: 3, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse2Length.Count = 19
				a.Pulse2.Period = 0x385
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The change is $40; pulse 1 subtracts one more.
			name: "Negate with Shift 2 takes pulse 1's Period $100 to $0BF",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Negate: true, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Period = 0x0BF
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Negate with Shift 2 takes pulse 2's Period $100 to $0C0",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x100, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Negate: true, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse2.Period = 0x0C0
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The change is 0, and pulse 1 still subtracts its one more.
			name: "Negate with Shift 7 takes pulse 1's Period $07F to $07E",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x07F, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Negate: true, Shift: 7, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Period = 0x07E
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Negate with Shift 7 leaves pulse 2's Period $07F",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x07F, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Negate: true, Shift: 7, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Adding would pass $7FF, but a sweep that subtracts isn't muted.
			name: "Negate with Shift 1 takes pulse 2's Period $7FF to $400",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x7FF, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Negate: true, Shift: 1, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse2.Period = 0x400
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The update may end below 8, muting the pulse; only a Period already
			// below 8 stops it.
			name: "Negate with Shift 1 takes pulse 2's Period 8 to 4",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse2:      apu.Pulse{Duty: 2, Period: 8, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Negate: true, Shift: 1, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse2.Period = 4
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "disabled leaves Period and still reloads Divider",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Period: 6, Shift: 1, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x200, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Period: 3, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Each target is double the Period, but a shift of 0 never moves it.
			name: "Shift 0 leaves Period and still reloads Divider",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 0, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x200, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 0, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Reload only restarts the divider; the clock still finds it at 0.
			name: "Reload with Divider 0 updates Period as well",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Reload: true, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x200, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 2, Reload: true, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.Pulse1Sweep.Reload = false
				a.Pulse2Sweep.Reload = false
				a.Pulse1.Period = 0x180
				a.Pulse2.Period = 0x280
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The divider reloads here without having reached 0.
			name: "Reload with Divider 3 leaves Period",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Reload: true, Divider: 3},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x200, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 2, Reload: true, Divider: 2},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.Pulse1Sweep.Reload = false
				a.Pulse2Sweep.Reload = false
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The targets, 10 and 9, would sound, so an update would unmute both.
			name: "Period 7 is muted: it stays, and Divider still reloads",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 7, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 6, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 1, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Period 8 with Shift 1 goes to $00C",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 8, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 8, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 1, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.Pulse1.Period = 0x00C
				a.Pulse2.Period = 0x00C
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Shift 2 takes Period $666 to $7FF",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x666, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 2, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x666, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.Pulse1.Period = 0x7FF
				a.Pulse2.Period = 0x7FF
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The target is $800.
			name: "Shift 2 leaves Period $667, and Divider still reloads",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x667, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 2, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x667, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Pulse 1 adds $80 and pulse 2 subtracts $C0.
			name: "both pulses update, each by its own sweep",
			start: apu.APU{
				FrameCycle:  14912,
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 9, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 6, Shift: 1, Divider: 0},
				Pulse2:      apu.Pulse{Duty: 2, Period: 0x300, Timer: 14, Step: 3},
				Pulse2Sweep: apu.Sweep{Enabled: true, Period: 3, Negate: true, Shift: 2, Divider: 0},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.Pulse1.Timer = 8
				a.Pulse1Sweep.Divider = 6
				a.Pulse2.Timer = 13
				a.Pulse2Sweep.Divider = 3
				a.Pulse1.Period = 0x180
				a.Pulse2.Period = 0x240
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Each $80 write to $4017 clocks a half-frame on the third cycle after
			// it. The first and third clocks find Divider at 0, and the third adds
			// to the Period the first one left.
			name: "three clocks with sweep Period 1 update twice, $100 to $180 to $240",
			start: apu.APU{
				Pulse1:      apu.Pulse{Duty: 1, Period: 0x100, Timer: 100, Step: 5},
				Pulse1Sweep: apu.Sweep{Enabled: true, Period: 1, Shift: 1, Divider: 0},
			},
			run: func(a *apu.APU) {
				for range 3 {
					a.WriteRegister(apu.FrameCounterRegister, 0x80)
					a.Advance(3)
				}
			},
			cycles: 9,
			want: func(a *apu.APU) {
				a.FrameCounter = 0x80
				a.FiveStep = true
				a.Pulse1.Period = 0x240
				a.Pulse1.Timer = 91
				a.Pulse1Sweep.Divider = 1
				a.DMC.Timer = 419
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
