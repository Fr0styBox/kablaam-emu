package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestNoisePeriodWrite(t *testing.T) {
	// $400E bit 7 is the mode and bits 3-0 the index into the period table; bits
	// 6-4 are unused. The length counter is disabled, so a write that is skipped
	// while the channel is silent fails.
	tests := []stateTest{
		{
			// The new period waits for the timer's next reload, and the shift
			// register carries on from where it is.
			name: "writing $8A to $400E sets Mode and PeriodIndex $A over $5, leaving Timer and ShiftRegister",
			start: apu.APU{
				Noise: apu.Noise{PeriodIndex: 0x5, Timer: 9, ShiftRegister: 0x2A5A},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoisePeriodRegister, 0x8A) },
			want: func(a *apu.APU) {
				a.Noise.Mode = true
				a.Noise.PeriodIndex = 0xA
			},
		},
		{
			// Bits 6-4 are set here, so a write that lets them into PeriodIndex
			// fails, as does one that reads the mode from the wrong bit.
			name: "writing $75 to $400E clears Mode and sets PeriodIndex $5 over $A, ignoring bits 6-4",
			start: apu.APU{
				Noise: apu.Noise{Mode: true, PeriodIndex: 0xA, Timer: 14, ShiftRegister: 0x55A5},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoisePeriodRegister, 0x75) },
			want: func(a *apu.APU) {
				a.Noise.Mode = false
				a.Noise.PeriodIndex = 0x5
			},
		},
		{
			// Unlike $4003 and $4007 on the pulses, the write restarts only the
			// envelope, not the waveform.
			name: "writing $FF to $400F leaves Mode, PeriodIndex, Timer and ShiftRegister",
			start: apu.APU{
				Noise: apu.Noise{PeriodIndex: 0x5, Timer: 9, ShiftRegister: 0x2A5A},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0xFF) },
			want: func(a *apu.APU) { a.NoiseEnvelope.Start = true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestNoiseTimer(t *testing.T) {
	// Unless a row says otherwise: one cycle from FrameCycle 100, away from
	// every frame counter step, with the length count non-zero.
	length := apu.LengthCounter{Enabled: true, Count: 30}
	tests := []stateTest{
		{
			name: "Timer 5 counts to 4, leaving ShiftRegister",
			start: apu.APU{
				FrameCycle:  100,
				NoiseLength: length,
				Noise:       apu.Noise{PeriodIndex: 0x8, Timer: 5, ShiftRegister: 0x0001},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Noise.Timer = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Reaching 0 isn't the clock: that takes the next cycle.
			name: "Timer 1 counts to 0, leaving ShiftRegister",
			start: apu.APU{
				FrameCycle:  100,
				NoiseLength: length,
				Noise:       apu.Noise{PeriodIndex: 0x8, Timer: 1, ShiftRegister: 0x0001},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Noise.Timer = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Index $8 is a period of 202 CPU cycles: this one and 201 more. The
			// clock shifts the register right, and the 1 that leaves bit 0 comes
			// back in at bit 14.
			name: "Timer 0 with PeriodIndex $8 reloads Timer 201 and clocks ShiftRegister $0001 to $4000",
			start: apu.APU{
				FrameCycle:  100,
				NoiseLength: length,
				Noise:       apu.Noise{PeriodIndex: 0x8, Timer: 0, ShiftRegister: 0x0001},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Noise.Timer = 201
				a.Noise.ShiftRegister = 0x4000
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// A period of 8 cycles clocks on the first cycle and the ninth. A
			// period one cycle too long clocks once.
			name: "9 cycles with PeriodIndex $1 clock ShiftRegister twice",
			start: apu.APU{
				FrameCycle:  100,
				NoiseLength: length,
				Noise:       apu.Noise{PeriodIndex: 0x1, Timer: 0, ShiftRegister: 0x0001},
			},
			run:    func(a *apu.APU) { a.Advance(9) },
			cycles: 9,
			want: func(a *apu.APU) {
				a.FrameCycle = 109
				a.Noise.Timer = 7
				a.Noise.ShiftRegister = 0x2000
				a.DMC.Timer = 419
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Unlike the triangle's waveform, the shift register doesn't stop
			// while the channel is silent. Enabled stays set, as when the counter
			// has run down by itself.
			name: "a length count of 0 still reloads Timer and clocks ShiftRegister",
			start: apu.APU{
				FrameCycle:  100,
				NoiseLength: apu.LengthCounter{Enabled: true},
				Noise:       apu.Noise{PeriodIndex: 0x4, Timer: 0, ShiftRegister: 0x0001},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 101
				a.Noise.Timer = 63
				a.Noise.ShiftRegister = 0x4000
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The restart takes the frame counter's whole cycle, not the channels'.
			name: "a cycle the frame counter restarts on still runs the timer",
			start: apu.APU{
				FrameRestartDelay: 1,
				FrameCycle:        100,
				NoiseLength:       length,
				Noise:             apu.Noise{PeriodIndex: 0x8, Timer: 5, ShiftRegister: 0x0001},
			},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.Noise.Timer = 4
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}

	t.Run("each PeriodIndex reloads its NTSC period less 1", func(t *testing.T) {
		// The NTSC periods in CPU cycles, from the nesdev wiki's APU Noise page.
		periods := [16]int{
			4, 8, 16, 32, 64, 96, 128, 160,
			202, 254, 380, 508, 762, 1016, 2034, 4068,
		}
		for index, period := range periods {
			a := apu.APU{Noise: apu.Noise{PeriodIndex: byte(index), ShiftRegister: 0x0001}}
			a.Advance(1)
			if got, want := a.Noise.Timer, period-1; got != want {
				t.Errorf("PeriodIndex %#x: Timer = %d, want %d", index, got, want)
			}
		}
	})
}

func TestNoiseShiftRegister(t *testing.T) {
	// One clock: the register shifts right, and bit 14 becomes bit 0 XOR bit 1,
	// or in mode 1 bit 0 XOR bit 6, both read before the shift.
	tests := []struct {
		name  string
		mode  bool
		start uint16
		want  uint16
	}{
		{name: "mode 0 shifts $0002 to $4001, feeding back bit 1", start: 0x0002, want: 0x4001},
		{name: "mode 0 shifts $0003 to $0001, bits 0 and 1 cancelling", start: 0x0003, want: 0x0001},
		{name: "mode 0 shifts $0040 to $0020, ignoring bit 6", start: 0x0040, want: 0x0020},
		// Alternate bits, so a shift that loses one shows up.
		{name: "mode 0 shifts $5555 to $6AAA", start: 0x5555, want: 0x6AAA},
		{name: "mode 1 shifts $0001 to $4000, feeding back bit 0", mode: true, start: 0x0001, want: 0x4000},
		{name: "mode 1 shifts $0040 to $4020, feeding back bit 6", mode: true, start: 0x0040, want: 0x4020},
		{name: "mode 1 shifts $0041 to $0020, bits 0 and 6 cancelling", mode: true, start: 0x0041, want: 0x0020},
		{name: "mode 1 shifts $0002 to $0001, ignoring bit 1", mode: true, start: 0x0002, want: 0x0001},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := apu.APU{Noise: apu.Noise{Mode: tt.mode, ShiftRegister: tt.start}}
			a.Advance(1)
			if got := a.Noise.ShiftRegister; got != tt.want {
				t.Errorf("ShiftRegister = %#04x, want %#04x", got, tt.want)
			}
		})
	}

	// The register runs through a fixed sequence and starts again. The lengths
	// are the nesdev wiki's: 32767 clocks in mode 0, and 93 or 31 in mode 1,
	// depending on the value it holds. $0737 is one of the 31.
	sequences := []struct {
		name  string
		mode  bool
		start uint16
		want  int
	}{
		{name: "mode 0 from $0001 first repeats after 32767 clocks", start: 0x0001, want: 32767},
		{name: "mode 1 from $0001 first repeats after 93 clocks", mode: true, start: 0x0001, want: 93},
		{name: "mode 1 from $0737 first repeats after 31 clocks", mode: true, start: 0x0737, want: 31},
	}
	for _, tt := range sequences {
		t.Run(tt.name, func(t *testing.T) {
			// PeriodIndex 0 is a period of 4 cycles, so each Advance(4) is one clock.
			a := apu.APU{Noise: apu.Noise{Mode: tt.mode, ShiftRegister: tt.start}}
			clocks := 0
			for clocks <= tt.want {
				a.Advance(4)
				clocks++
				if a.Noise.ShiftRegister == tt.start {
					break
				}
			}
			if clocks != tt.want {
				t.Errorf("first repeat after %d clocks (gave up past %d), want %d", clocks, tt.want, tt.want)
			}
		})
	}
}

func TestNoiseOutput(t *testing.T) {
	tests := []struct {
		name  string
		start apu.APU
		want  byte
	}{
		{
			// Decay differs from Period, so an output that takes the wrong one fails.
			name: "bit 0 clear with every other bit set outputs the constant volume",
			start: apu.APU{
				NoiseLength:   apu.LengthCounter{Enabled: true, Count: 30},
				NoiseEnvelope: apu.Envelope{ConstantVolume: true, Period: 11, Decay: 6},
				Noise:         apu.Noise{PeriodIndex: 0x8, Timer: 5, ShiftRegister: 0x7FFE},
			},
			want: 11,
		},
		{
			name: "bit 0 set with every other bit clear outputs 0",
			start: apu.APU{
				NoiseLength:   apu.LengthCounter{Enabled: true, Count: 30},
				NoiseEnvelope: apu.Envelope{ConstantVolume: true, Period: 11, Decay: 6},
				Noise:         apu.Noise{PeriodIndex: 0x8, Timer: 5, ShiftRegister: 0x0001},
			},
			want: 0,
		},
		{
			name: "bit 0 clear outputs the decay level when ConstantVolume is clear",
			start: apu.APU{
				NoiseLength:   apu.LengthCounter{Enabled: true, Count: 30},
				NoiseEnvelope: apu.Envelope{Period: 11, Decay: 6},
				Noise:         apu.Noise{PeriodIndex: 0x8, Timer: 5, ShiftRegister: 0x7FFE},
			},
			want: 6,
		},
		{
			// Enabled stays set, as when the counter has run down by itself.
			name: "a length count of 0 outputs 0",
			start: apu.APU{
				NoiseLength:   apu.LengthCounter{Enabled: true},
				NoiseEnvelope: apu.Envelope{ConstantVolume: true, Period: 11, Decay: 6},
				Noise:         apu.Noise{PeriodIndex: 0x8, Timer: 5, ShiftRegister: 0x7FFE},
			},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.start.NoiseOutput(); got != tt.want {
				t.Errorf("NoiseOutput() = %d, want %d", got, tt.want)
			}
		})
	}
}
