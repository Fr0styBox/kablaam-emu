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

func TestLinearCounterClock(t *testing.T) {
	// Unless a row says otherwise: one cycle from FrameCycle 7456 to 7457, the
	// frame counter's first step, which clocks a quarter-frame and no
	// half-frame. The triangle's Period and Timer are 0, so its timer clocks on
	// that cycle, and Step moves to 1 in the rows that end with both counters
	// non-zero.
	tests := []stateTest{
		{
			// The length counter silences the channel but doesn't stop this one.
			name: "Count 5 counts to 4, even with a length count of 0",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLinear: apu.LinearCounter{ReloadValue: 9, Count: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.TriangleLinear.Count = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name: "Count 1 counts to 0",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLinear: apu.LinearCounter{ReloadValue: 9, Count: 1},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.TriangleLinear.Count = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Only Reload loads the count: running out doesn't.
			name: "Count 0 stays 0 with ReloadValue 9",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLinear: apu.LinearCounter{ReloadValue: 9},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Halt stops the length counter, not this one. Here it only keeps Reload
			// set, and Reload is clear.
			name: "Count 5 counts to 4 with Halt set",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 9, Count: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.TriangleLinear.Count = 4
				a.Triangle.Step = 1
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The clock loads the count instead of counting it down, so the result is
			// 96 and not 95.
			name: "Reload with Halt clear loads Count from ReloadValue and clears Reload",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 96, Reload: true, Count: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.TriangleLinear.Count = 96
				a.TriangleLinear.Reload = false
				a.Triangle.Step = 1
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// With Reload kept, every clock loads the count again, so the note
			// holds until a $4008 write clears Halt.
			name: "Reload with Halt set loads Count from ReloadValue and keeps Reload",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 31, Reload: true, Count: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.TriangleLinear.Count = 31
				a.Triangle.Step = 1
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 0 is a real value to load, which silences the channel.
			name: "Reload with ReloadValue 0 sets Count 0 and clears Reload",
			start: apu.APU{
				FrameCycle:     7456,
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{Reload: true, Count: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				a.TriangleLinear.Count = 0
				a.TriangleLinear.Reload = false
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Step 2 is a half-frame and a quarter-frame at once, so the length
			// counter counts down too.
			name: "a half-frame clock counts it down once",
			start: apu.APU{
				FrameCycle:     14912,
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 9, Count: 5},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 14913
				a.TriangleLength.Count = 29
				a.TriangleLinear.Count = 4
				a.Triangle.Step = 1
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestTriangleTimer(t *testing.T) {
	// Unless a row says otherwise: one cycle from FrameCycle 100, away from
	// every frame counter step, with both counters non-zero so the channel
	// sounds.
	length := apu.LengthCounter{Enabled: true, Count: 30}
	linear := apu.LinearCounter{ReloadValue: 9, Count: 5}
	tests := []stateTest{
		{
			name: "Timer 5 counts to 4, leaving Step",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0x0FD, Timer: 5, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Reaching 0 isn't the clock: that takes the next cycle.
			name: "Timer 1 counts to 0, leaving Step",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0x0FD, Timer: 1, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Hardware clocks this timer every CPU cycle, not every other one as
			// on the pulses, so a step lasts 253+1 = 254 cycles: this one and 253
			// more.
			name: "Timer 0 with Period $0FD reloads Timer 253 and moves Step 3 to 4",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0x0FD, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 253
				a.Triangle.Step = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The longest period, 2048 cycles.
			name: "Timer 0 with Period $7FF reloads Timer 2047",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0x7FF, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 2047
				a.Triangle.Step = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The shortest period, a step every cycle. Period 0 doesn't stop the waveform.
			name: "Timer 0 with Period 0 reloads Timer 0 and still moves Step",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 0
				a.Triangle.Step = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The waveform has 32 steps, not the pulses' 8.
			name: "Step 31 wraps to 0",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0x0FD, Timer: 0, Step: 31},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 253
				a.Triangle.Step = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The timer runs on while the channel is silent; only the waveform stops.
			name: "a linear count of 0 leaves Step and still reloads Timer",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: apu.LinearCounter{ReloadValue: 9},
				Triangle:       apu.Triangle{Period: 0x123, Timer: 0, Step: 21},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 291
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Enabled stays set, as when the counter has run down by itself.
			name: "a length count of 0 leaves Step and still reloads Timer",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: apu.LengthCounter{Enabled: true},
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 0x123, Timer: 0, Step: 21},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Triangle.Timer = 291
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// A step lasts 8+1 = 9 cycles, so the 32 steps take 288 and cycle 289
			// is the 33rd clock. A step one cycle too long or short misses it.
			name: "289 cycles with Period 8 run one whole waveform and start the next",
			start: apu.APU{
				FrameCycle:     100,
				TriangleLength: length,
				TriangleLinear: linear,
				Triangle:       apu.Triangle{Period: 8, Timer: 0, Step: 3},
			},
			run:    func(a *apu.APU) { a.Advance(289) },
			cycles: 289,
			want: func(a *apu.APU) {
				a.FrameCycle = 389
				a.Triangle.Timer = 8
				a.Triangle.Step = 4
				a.DMC.Timer = 139
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The restart takes the frame counter's whole cycle, not the channels'.
			name: "a cycle the frame counter restarts on still runs the timer",
			start: apu.APU{
				FrameRestartDelay: 1,
				FrameCycle:        100,
				TriangleLength:    length,
				TriangleLinear:    linear,
				Triangle:          apu.Triangle{Period: 0x123, Timer: 5, Step: 21},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.Triangle.Timer = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestTriangleOutput(t *testing.T) {
	t.Run("the 32 steps play 15 down to 0, then 0 up to 15", func(t *testing.T) {
		// The sequence from the nesdev wiki's APU Triangle page. 0 and 15 each
		// play twice in a row, where it turns round.
		levels := [32]byte{
			15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0,
			0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
		}
		for step, want := range levels {
			a := apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 9, Count: 5},
				Triangle:       apu.Triangle{Period: 0x0FD, Step: byte(step)},
			}
			if got := a.TriangleOutput(); got != want {
				t.Errorf("step %d: TriangleOutput() = %d, want %d", step, got, want)
			}
		}
	})

	// A silent pulse outputs 0, but a silent triangle only stops moving: it
	// holds the level of the step it stopped on.
	held := []struct {
		name  string
		start apu.APU
		want  byte
	}{
		{
			name: "a linear count of 0 holds the current step's level",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				TriangleLinear: apu.LinearCounter{ReloadValue: 9},
				Triangle:       apu.Triangle{Period: 0x0FD, Step: 5},
			},
			want: 10,
		},
		{
			name: "a length count of 0 holds the current step's level",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true},
				TriangleLinear: apu.LinearCounter{ReloadValue: 9, Count: 5},
				Triangle:       apu.Triangle{Period: 0x0FD, Step: 20},
			},
			want: 4,
		},
	}
	for _, tt := range held {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.start.TriangleOutput(); got != tt.want {
				t.Errorf("TriangleOutput() = %d, want %d", got, tt.want)
			}
		})
	}
}
