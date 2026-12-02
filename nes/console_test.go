package nes_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

func TestConsoleStep(t *testing.T) {
	tests := []consoleStepTest{
		{
			name:    "runs one instruction and returns its cycles",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}},
			program: []uint8{0xA9, 0x42}, // LDA #$42
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8002
				c.Cycles = 2
			},
			cycles: 2,
		},
		{
			// Cycles starts non-zero, so setting it instead of adding fails.
			name:    "adds the cycles to Cycles",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, Cycles: 100},
			program: []uint8{0xA9, 0x42}, // LDA #$42
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8002
				c.Cycles = 102
			},
			cycles: 2,
		},
		{
			// $02 is an unofficial opcode the CPU doesn't implement. The CPU
			// leaves itself unchanged, so the whole Console should too.
			name:    "returns the CPU's error for an unknown opcode and leaves Cycles unchanged",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, Cycles: 100},
			program: []uint8{0x02},
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8000},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}
