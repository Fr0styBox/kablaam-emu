package apu_test

import (
	"fmt"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestLengthLoad(t *testing.T) {
	tests := []stateTest{
		{
			// Halt stops the clocks, not the loads.
			name: "writing $08 to $4003 loads pulse 1 with 254",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 5},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x08) },
			want: func(a *apu.APU) { a.Pulse1Length.Count = 254 },
		},
		{
			// Bits 2-0 are the timer's high bits, not part of the index.
			name: "writing $FF to $4007 loads pulse 2 with 30",
			start: apu.APU{
				Pulse2Length: apu.LengthCounter{Enabled: true, Count: 7},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0xFF) },
			want: func(a *apu.APU) { a.Pulse2Length.Count = 30 },
		},
		{
			name: "writing $50 to $400B loads triangle with 60",
			start: apu.APU{
				TriangleLength: apu.LengthCounter{Enabled: true, Count: 3},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x50) },
			want: func(a *apu.APU) { a.TriangleLength.Count = 60 },
		},
		{
			name: "writing $A0 to $400F loads noise with 48",
			start: apu.APU{
				NoiseLength: apu.LengthCounter{Enabled: true, Count: 9},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0xA0) },
			want: func(a *apu.APU) { a.NoiseLength.Count = 48 },
		},
		{
			// The other channels are enabled, so a load that ignores which
			// channel's Enabled it checks still fails.
			name: "writing $08 to $4003 with pulse 1 disabled leaves its count 0",
			start: apu.APU{
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
		{
			name: "writing $08 to $4007 with pulse 2 disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
				NoiseLength:    apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
		{
			name: "writing $08 to $400B with triangle disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length: apu.LengthCounter{Enabled: true},
				Pulse2Length: apu.LengthCounter{Enabled: true},
				NoiseLength:  apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.TriangleLengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
		{
			name: "writing $08 to $400F with noise disabled leaves its count 0",
			start: apu.APU{
				Pulse1Length:   apu.LengthCounter{Enabled: true},
				Pulse2Length:   apu.LengthCounter{Enabled: true},
				TriangleLength: apu.LengthCounter{Enabled: true},
			},
			run:  func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0x08) },
			want: func(a *apu.APU) {},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestLengthHalt(t *testing.T) {
	// Each "clears" row writes every other bit as 1, so a mask that picks up
	// the wrong bit fails. The counts are set, so a write that loads or
	// clears them fails too.
	tests := []stateTest{
		{
			name:  "writing $20 to $4000 sets pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Count: 10}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x20) },
			want:  func(a *apu.APU) { a.Pulse1Length.Halt = true },
		},
		{
			name:  "writing $DF to $4000 clears pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 11}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0xDF) },
			want:  func(a *apu.APU) { a.Pulse1Length.Halt = false },
		},
		{
			name:  "writing $20 to $4004 sets pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Count: 20}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x20) },
			want:  func(a *apu.APU) { a.Pulse2Length.Halt = true },
		},
		{
			name:  "writing $DF to $4004 clears pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 21}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0xDF) },
			want:  func(a *apu.APU) { a.Pulse2Length.Halt = false },
		},
		{
			// The triangle's halt is bit 7, not bit 5.
			name:  "writing $80 to $4008 sets triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Count: 30}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x80) },
			want:  func(a *apu.APU) { a.TriangleLength.Halt = true },
		},
		{
			name:  "writing $7F to $4008 clears triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 31}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x7F) },
			want:  func(a *apu.APU) { a.TriangleLength.Halt = false },
		},
		{
			name:  "writing $20 to $400C sets noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Count: 40}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x20) },
			want:  func(a *apu.APU) { a.NoiseLength.Halt = true },
		},
		{
			name:  "writing $DF to $400C clears noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 41}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0xDF) },
			want:  func(a *apu.APU) { a.NoiseLength.Halt = false },
		},
		// Only the halt bit decides: the other bits (duty, volume, the
		// triangle's reload value) don't matter, whatever they hold.
		{
			name:  "writing $FF to $4000 sets pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Count: 12}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0xFF) },
			want:  func(a *apu.APU) { a.Pulse1Length.Halt = true },
		},
		{
			name:  "writing $00 to $4000 clears pulse 1's Halt",
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 13}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse1Length.Halt = false },
		},
		{
			name:  "writing $FF to $4004 sets pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Count: 22}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0xFF) },
			want:  func(a *apu.APU) { a.Pulse2Length.Halt = true },
		},
		{
			name:  "writing $00 to $4004 clears pulse 2's Halt",
			start: apu.APU{Pulse2Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 23}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse2Length.Halt = false },
		},
		{
			name:  "writing $FF to $4008 sets triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Count: 32}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0xFF) },
			want:  func(a *apu.APU) { a.TriangleLength.Halt = true },
		},
		{
			name:  "writing $00 to $4008 clears triangle's Halt",
			start: apu.APU{TriangleLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 33}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.TriangleControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.TriangleLength.Halt = false },
		},
		{
			name:  "writing $FF to $400C sets noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Count: 42}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0xFF) },
			want:  func(a *apu.APU) { a.NoiseLength.Halt = true },
		},
		{
			name:  "writing $00 to $400C clears noise's Halt",
			start: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true, Halt: true, Count: 43}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x00) },
			want:  func(a *apu.APU) { a.NoiseLength.Halt = false },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestStatusWrite(t *testing.T) {
	// All four channels enabled and counting, each with its own count. Pulse
	// 1 and noise are halted, so a disable that clears Halt fails.
	counting := apu.APU{
		Pulse1Length:   apu.LengthCounter{Enabled: true, Halt: true, Count: 10},
		Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 20},
		TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
		NoiseLength:    apu.LengthCounter{Enabled: true, Halt: true, Count: 40},
	}
	tests := []stateTest{
		{
			name:  "writing $05 enables pulse 1 and triangle",
			start: apu.APU{},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = true
				a.TriangleLength.Enabled = true
			},
		},
		{
			name:  "writing $0A enables pulse 2 and noise",
			start: apu.APU{},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x0A) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Enabled = true
				a.NoiseLength.Enabled = true
			},
		},
		{
			name:  "writing $0A disables pulse 1 and triangle and clears their counts, leaving pulse 2's and noise's",
			start: counting,
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x0A) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = false
				a.Pulse1Length.Count = 0
				a.TriangleLength.Enabled = false
				a.TriangleLength.Count = 0
			},
		},
		{
			name:  "writing $05 disables pulse 2 and noise and clears their counts, leaving pulse 1's and triangle's",
			start: counting,
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse2Length.Enabled = false
				a.Pulse2Length.Count = 0
				a.NoiseLength.Enabled = false
				a.NoiseLength.Count = 0
			},
		},
		{
			// Bits 4-7 are the DMC's and unused: none of them enables a
			// length counter.
			name:  "writing $F0 disables all four and clears their counts",
			start: counting,
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0xF0) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = false
				a.Pulse1Length.Count = 0
				a.Pulse2Length.Enabled = false
				a.Pulse2Length.Count = 0
				a.TriangleLength.Enabled = false
				a.TriangleLength.Count = 0
				a.NoiseLength.Enabled = false
				a.NoiseLength.Count = 0
			},
		},
		{
			// Only a $4015 read clears the frame IRQ flag, not a write.
			name:  "writing $0F leaves FrameIRQ set",
			start: apu.APU{FrameIRQ: true},
			run:   func(a *apu.APU) { a.WriteRegister(apu.StatusRegister, 0x0F) },
			want: func(a *apu.APU) {
				a.Pulse1Length.Enabled = true
				a.Pulse2Length.Enabled = true
				a.TriangleLength.Enabled = true
				a.NoiseLength.Enabled = true
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestLengthTable(t *testing.T) {
	// The length table from the nesdev wiki's APU Length Counter page,
	// by the index in bits 7-3 of the write.
	counts := [32]byte{
		10, 254, 20, 2, 40, 4, 80, 6, 160, 8, 60, 10, 14, 12, 26, 14,
		12, 16, 24, 18, 48, 20, 96, 22, 192, 24, 72, 26, 16, 28, 32, 30,
	}
	for index, count := range counts {
		tt := stateTest{
			name: fmt.Sprintf("index $%02X loads %d", index, count),
			// 1 is in no entry, so every row's load changes it.
			start: apu.APU{Pulse1Length: apu.LengthCounter{Enabled: true, Count: 1}},
			run: func(a *apu.APU) {
				a.WriteRegister(apu.Pulse1LengthRegister, byte(index<<3))
			},
			want: func(a *apu.APU) { a.Pulse1Length.Count = count },
		}
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
