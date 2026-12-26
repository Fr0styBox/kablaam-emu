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
			// The immediate clock from bit 7 comes on the restart, 3 cycles
			// later, not at the write.
			name: "writing $80 leaves the length counts",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true, Count: 10},
				NoiseLength:  apu.LengthCounter{Enabled: true, Count: 2},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.FrameCounterRegister, 0x80) },
			want: func(a *apu.APU) {
				a.FrameCounter = 0x80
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
			name:   "two cycles with a restart 3 away run the old sequence",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 1000},
			run:    func(a *apu.APU) { a.Advance(2) },
			cycles: 2,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 1
				a.FrameCycle = 1002
				a.DMC.Timer = 426
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "three cycles with a restart 3 away and FrameCounter $80 restart in 5-step mode at FrameCycle 0",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 1000},
			run:    func(a *apu.APU) { a.Advance(3) },
			cycles: 3,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.FiveStep = true
				a.DMC.Timer = 425
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "four cycles with a restart 3 away and FrameCounter $00 end at FrameCycle 1 in 4-step mode",
			start:  apu.APU{FiveStep: true, FrameRestartDelay: 3, FrameCycle: 1000},
			run:    func(a *apu.APU) { a.Advance(4) },
			cycles: 4,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 1
				a.FiveStep = false
				a.DMC.Timer = 424
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// From FrameCycle 29829 a 4-step wrap would also reach 0, and
			// set the flag; a restart doesn't.
			name:   "a restart with the IRQ enabled leaves FrameIRQ clear",
			start:  apu.APU{FrameRestartDelay: 1, FrameCycle: 29829},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// 29829 is where a 4-step sequence wraps.
			name:   "5-step mode runs from FrameCycle 29829 to 29830",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 29829},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29830
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode wraps from FrameCycle 37281 to 0",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37281},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "two cycles from FrameCycle 37281 in 5-step mode end at 1, leaving FrameIRQ clear",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 37281},
			run:    func(a *apu.APU) { a.Advance(2) },
			cycles: 2,
			want: func(a *apu.APU) {
				a.FrameCycle = 1
				a.DMC.Timer = 426
				a.DMC.BitsRemaining = 7
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestFrameIRQ(t *testing.T) {
	tests := []stateTest{
		{
			name:   "one cycle from FrameCycle 29826 leaves FrameIRQ clear",
			start:  apu.APU{FrameCycle: 29826},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29827
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 29827 sets FrameIRQ",
			start:  apu.APU{FrameCycle: 29827},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29828
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// As after a $4015 read cleared the flag on 29828.
			name:   "one cycle from FrameCycle 29828 with FrameIRQ clear sets it",
			start:  apu.APU{FrameCycle: 29828},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 29829
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 29829 with FrameIRQ clear sets it and wraps to 0",
			start:  apu.APU{FrameCycle: 29829},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "one cycle from FrameCycle 0 with FrameIRQ clear leaves it clear",
			start:  apu.APU{FrameCycle: 0},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameCycle = 1
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// One call across the whole range and past the wrap, as a long
			// instruction or a DMA stall makes.
			name:   "seven cycles from FrameCycle 29825 set FrameIRQ and end at 2",
			start:  apu.APU{FrameCycle: 29825},
			run:    func(a *apu.APU) { a.Advance(7) },
			cycles: 7,
			want: func(a *apu.APU) {
				a.FrameCycle = 2
				a.FrameIRQ = true
				a.DMC.Timer = 421
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "FrameCounter $40 leaves FrameIRQ clear across 29827-29829",
			start:  apu.APU{FrameCounter: 0x40, FrameCycle: 29827},
			run:    func(a *apu.APU) { a.Advance(3) },
			cycles: 3,
			want: func(a *apu.APU) {
				a.FrameCycle = 0
				a.DMC.Timer = 425
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "5-step mode leaves FrameIRQ clear across 29826-29833",
			start:  apu.APU{FrameCounter: 0x80, FiveStep: true, FrameCycle: 29826},
			run:    func(a *apu.APU) { a.Advance(8) },
			cycles: 8,
			want: func(a *apu.APU) {
				a.FrameCycle = 29834
				a.DMC.Timer = 420
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// Only a $4015 read or the inhibit bit clears the flag.
			name:   "FrameIRQ stays set through 7457 cycles from FrameCycle 0",
			start:  apu.APU{FrameCycle: 0, FrameIRQ: true},
			run:    func(a *apu.APU) { a.Advance(7457) },
			cycles: 7457,
			want: func(a *apu.APU) {
				a.FrameCycle = 7457
				// 7457 cycles clock the DMC timer 18 times, every 428 from the first: Timer 427 - 180, BitsRemaining 7 - 17 mod 8
				a.DMC.Timer = 247
				a.DMC.BitsRemaining = 6
			},
		},
		{
			// The written $80 waits for the restart, so the 4-step sequence
			// still ends as usual.
			name:   "the old 4-step sequence sets FrameIRQ while a restart is pending",
			start:  apu.APU{FrameCounter: 0x80, FrameRestartDelay: 3, FrameCycle: 29827},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 2
				a.FrameCycle = 29828
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			name:   "a pending $00 write leaves the old sequence setting FrameIRQ",
			start:  apu.APU{FrameRestartDelay: 3, FrameCycle: 29827},
			run:    func(a *apu.APU) { a.Advance(1) },
			cycles: 1,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 2
				a.FrameCycle = 29828
				a.FrameIRQ = true
				a.DMC.Timer = 427
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// The inhibit bit acts from the write on, without waiting for the
			// restart.
			name:   "a pending $C0 write leaves FrameIRQ clear across 29827-29829",
			start:  apu.APU{FrameCounter: 0xC0, FrameRestartDelay: 3, FrameCycle: 29827},
			run:    func(a *apu.APU) { a.Advance(3) },
			cycles: 3,
			want: func(a *apu.APU) {
				a.FrameRestartDelay = 0
				a.FrameCycle = 0
				a.FiveStep = true
				a.DMC.Timer = 425
				a.DMC.BitsRemaining = 7
			},
		},
		{
			// apu_test 4-jitter and 6-irq_flag_timing: a read 29830 cycles
			// after the write sees the flag clear, one 29831 after sees it
			// set. The old sequence, at 20000, would end sooner without the
			// restart.
			name:  "29830 cycles after writing $00 leave FrameIRQ clear",
			start: apu.APU{FrameCycle: 20000},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x00)
				a.Advance(29830)
			},
			cycles: 29830,
			want: func(a *apu.APU) {
				a.FrameCycle = 29827
				// 29830 cycles clock the DMC timer 70 times, every 428 from the first: Timer 427 - 297, BitsRemaining 7 - 69 mod 8
				a.DMC.Timer = 130
				a.DMC.BitsRemaining = 2
			},
		},
		{
			name:  "29831 cycles after writing $00 set FrameIRQ",
			start: apu.APU{FrameCycle: 20000},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.FrameCounterRegister, 0x00)
				a.Advance(29831)
			},
			cycles: 29831,
			want: func(a *apu.APU) {
				a.FrameCycle = 29828
				a.FrameIRQ = true
				// 29831 cycles clock the DMC timer 70 times, every 428 from the first: Timer 427 - 298, BitsRemaining 7 - 69 mod 8
				a.DMC.Timer = 129
				a.DMC.BitsRemaining = 2
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestStatusRead(t *testing.T) {
	tests := []readTest{
		{
			name:     "reading with FrameIRQ set returns $40 and clears it",
			start:    apu.APU{FrameCycle: 29829, FrameIRQ: true},
			wantRead: 0x40,
			want:     func(a *apu.APU) { a.FrameIRQ = false },
		},
		{
			name:     "reading with FrameIRQ clear returns $00",
			start:    apu.APU{FrameCycle: 100},
			wantRead: 0x00,
			want:     func(a *apu.APU) {},
		},
		{
			// Bits 0-3 are Count != 0, not Enabled: pulse 2 and noise are
			// enabled but at 0.
			name: "reading with pulse 1 at count 1 and triangle at 254 returns $05",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 1},
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 254},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			wantRead: 0x05,
			want:     func(a *apu.APU) {},
		},
		{
			name: "reading with pulse 2 and noise counting returns $0A",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true, Halt: true, Count: 40},
			},
			wantRead: 0x0A,
			want:     func(a *apu.APU) {},
		},
		{
			name: "reading with all four enabled at count 0 returns $00",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			wantRead: 0x00,
			want:     func(a *apu.APU) {},
		},
		{
			name: "reading with all four counting and FrameIRQ set returns $4F and clears only FrameIRQ",
			start: apu.APU{
				FrameIRQ:       true,
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				NoiseLength:    apu.LengthCounter{Enabled: true, Count: 40},
			},
			wantRead: 0x4F,
			want:     func(a *apu.APU) { a.FrameIRQ = false },
		},
		{
			// Bit 4 is the DMC's BytesRemaining != 0: a sample is playing.
			name:     "reading with 1 byte remaining returns $10",
			start:    apu.APU{DMC: apu.DMC{Address: 0xC000, BytesRemaining: 1}},
			wantRead: 0x10,
			want:     func(a *apu.APU) {},
		},
		{
			// 256 is $100: a read that keeps only the low byte sees 0.
			name:     "reading with 256 bytes remaining returns $10",
			start:    apu.APU{DMC: apu.DMC{Address: 0xC000, BytesRemaining: 256}},
			wantRead: 0x10,
			want:     func(a *apu.APU) {},
		},
		{
			// The last byte has been fetched, so the sample has ended even
			// though the buffer still holds it for the output unit.
			name:     "reading with 0 bytes remaining and a full buffer returns $00",
			start:    apu.APU{DMC: apu.DMC{Address: 0xC001, Buffer: 0xA5, BufferFull: true}},
			wantRead: 0x00,
			want:     func(a *apu.APU) {},
		},
		{
			// Unlike FrameIRQ, the DMC IRQ survives the read: only a $4010
			// write with IRQEnabled clear, or a $4015 write, clears it.
			name:     "reading with the DMC IRQ set returns $80 and leaves it set",
			start:    apu.APU{DMC: apu.DMC{IRQEnabled: true, IRQ: true}},
			wantRead: 0x80,
			want:     func(a *apu.APU) {},
		},
		{
			// Bits 0-4 and 6-7 set; bit 5 is unused and reads 0 here.
			name: "reading with everything set returns $DF and clears only FrameIRQ",
			start: apu.APU{
				FrameIRQ:       true,
				Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
				Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				NoiseLength:    apu.LengthCounter{Enabled: true, Count: 40},
				DMC: apu.DMC{
					IRQEnabled:     true,
					Address:        0xC000,
					BytesRemaining: 1,
					IRQ:            true,
				},
			},
			wantRead: 0xDF,
			want:     func(a *apu.APU) { a.FrameIRQ = false },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkRead(t, apu.StatusRegister, tt) })
	}
}

func TestIRQ(t *testing.T) {
	tests := []struct {
		name  string
		start apu.APU
		want  bool
	}{
		{
			name:  "FrameIRQ set raises IRQ",
			start: apu.APU{FrameCycle: 29829, FrameIRQ: true},
			want:  true,
		},
		{
			name:  "FrameIRQ clear leaves IRQ low",
			start: apu.APU{FrameCycle: 29829},
			want:  false,
		},
		{
			// The APU has one IRQ line, shared by the frame counter and the
			// DMC; either flag raises it.
			name:  "the DMC IRQ set raises IRQ",
			start: apu.APU{FrameCycle: 100, DMC: apu.DMC{IRQEnabled: true, IRQ: true}},
			want:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := tt.start
			if got := a.IRQ(); got != tt.want {
				t.Errorf("IRQ() = %v, want %v", got, tt.want)
			}
		})
	}
}
