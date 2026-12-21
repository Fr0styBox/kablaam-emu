package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/apu"
)

func TestEnvelopeControlWrite(t *testing.T) {
	// Start, Divider and Decay are set, so a write that restarts the envelope
	// or reloads its divider fails.
	tests := []stateTest{
		{
			name: "writing $1A to $4000 sets pulse 1's ConstantVolume and Period $A over $5, leaving Start, Divider and Decay",
			start: apu.APU{
				Pulse1Envelope: apu.Envelope{Period: 0x5, Start: true, Divider: 3, Decay: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x1A) },
			want: func(a *apu.APU) {
				a.Pulse1Envelope.ConstantVolume = true
				a.Pulse1Envelope.Period = 0xA
			},
		},
		{
			name: "writing $05 to $4000 clears pulse 1's ConstantVolume and sets Period $5 over $A",
			start: apu.APU{
				Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 0xA, Start: true, Divider: 3, Decay: 9},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse1ControlRegister, 0x05) },
			want: func(a *apu.APU) {
				a.Pulse1Envelope.ConstantVolume = false
				a.Pulse1Envelope.Period = 0x5
			},
		},
		{
			name: "writing $16 to $4004 sets pulse 2's ConstantVolume and Period $6 over $9",
			start: apu.APU{
				Pulse2Envelope: apu.Envelope{Period: 0x9, Start: true, Divider: 4, Decay: 11},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x16) },
			want: func(a *apu.APU) {
				a.Pulse2Envelope.ConstantVolume = true
				a.Pulse2Envelope.Period = 0x6
			},
		},
		{
			name: "writing $09 to $4004 clears pulse 2's ConstantVolume and sets Period $9 over $6",
			start: apu.APU{
				Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 0x6, Start: true, Divider: 4, Decay: 11},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.Pulse2ControlRegister, 0x09) },
			want: func(a *apu.APU) {
				a.Pulse2Envelope.ConstantVolume = false
				a.Pulse2Envelope.Period = 0x9
			},
		},
		{
			name: "writing $1C to $400C sets noise's ConstantVolume and Period $C over $3",
			start: apu.APU{
				NoiseEnvelope: apu.Envelope{Period: 0x3, Start: true, Divider: 2, Decay: 13},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x1C) },
			want: func(a *apu.APU) {
				a.NoiseEnvelope.ConstantVolume = true
				a.NoiseEnvelope.Period = 0xC
			},
		},
		{
			name: "writing $03 to $400C clears noise's ConstantVolume and sets Period $3 over $C",
			start: apu.APU{
				NoiseEnvelope: apu.Envelope{ConstantVolume: true, Period: 0xC, Start: true, Divider: 2, Decay: 13},
			},
			run: func(a *apu.APU) { a.WriteRegister(apu.NoiseControlRegister, 0x03) },
			want: func(a *apu.APU) {
				a.NoiseEnvelope.ConstantVolume = false
				a.NoiseEnvelope.Period = 0x3
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}

func TestEnvelopeStart(t *testing.T) {
	// The length counters are disabled, so a write that sets Start only when
	// the load goes through fails. Divider and Decay are set, so a write that
	// restarts them at once fails: that waits for the quarter-frame clock.
	tests := []stateTest{
		{
			name:  "writing $00 to $4003 with pulse 1 disabled sets its Start, leaving Divider and Decay",
			start: apu.APU{Pulse1Envelope: apu.Envelope{Period: 0x5, Divider: 3, Decay: 9}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse1LengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse1Envelope.Start = true },
		},
		{
			name:  "writing $00 to $4007 with pulse 2 disabled sets its Start, leaving Divider and Decay",
			start: apu.APU{Pulse2Envelope: apu.Envelope{Period: 0x6, Divider: 4, Decay: 11}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.Pulse2LengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.Pulse2Envelope.Start = true },
		},
		{
			name:  "writing $00 to $400F with noise disabled sets its Start, leaving Divider and Decay",
			start: apu.APU{NoiseEnvelope: apu.Envelope{Period: 0x7, Divider: 2, Decay: 13}},
			run:   func(a *apu.APU) { a.WriteRegister(apu.NoiseLengthRegister, 0x00) },
			want:  func(a *apu.APU) { a.NoiseEnvelope.Start = true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkState(t, tt) })
	}
}
