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

func TestWorkRAM(t *testing.T) {
	tests := []consoleStepTest{
		{
			// The cartridge must stay unchanged, so a write passed on to it
			// fails.
			name:    "STA $0005 writes RAM[5] and not the cartridge",
			start:   nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program: []uint8{0x8D, 0x05, 0x00}, // STA $0005
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.RAM[0x0005] = 0x42
				c.Cycles = 4
			},
			cycles: 4,
		},
		{
			// The cartridge holds a different byte at $0005, so a read passed
			// on to it loads the wrong value.
			name:    "LDA $0005 reads RAM[5]",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, RAM: [0x800]uint8{0x0005: 0x42}},
			cart:    map[uint16]uint8{0x0005: 0x99},
			program: []uint8{0xAD, 0x05, 0x00}, // LDA $0005
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8003
				c.Cycles = 4
			},
			cycles: 4,
		},
		{
			// $1FFF is the last mirror's last byte: $1FFF & $07FF = $07FF.
			name:    "writes to $0800-$1FFF land in the mirrored byte",
			start:   nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program: []uint8{0x8D, 0xFF, 0x1F}, // STA $1FFF
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.RAM[0x07FF] = 0x42
				c.Cycles = 4
			},
			cycles: 4,
		},
		{
			// $1805 is in the third mirror: $1805 & $07FF = $0005.
			name:    "reads from $0800-$1FFF come from the mirrored byte",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, RAM: [0x800]uint8{0x0005: 0x42}},
			cart:    map[uint16]uint8{0x1805: 0x99},
			program: []uint8{0xAD, 0x05, 0x18}, // LDA $1805
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8003
				c.Cycles = 4
			},
			cycles: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}

func TestIOStub(t *testing.T) {
	tests := []consoleStepTest{
		{
			// A starts at $FF and the cartridge holds $FF at $2002, so a read
			// passed on to the cartridge, or no load at all, leaves A at $FF.
			name:    "LDA $2002 reads 0",
			start:   nes.Console{CPU: cpu.CPU{A: 0xFF, PC: 0x8000}},
			cart:    map[uint16]uint8{0x2002: 0xFF},
			program: []uint8{0xAD, 0x02, 0x20}, // LDA $2002
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
			},
			cycles: 4,
		},
		{
			// The stub's last byte; $4020, one above, is the cartridge's.
			name:    "LDA $401F reads 0",
			start:   nes.Console{CPU: cpu.CPU{A: 0xFF, PC: 0x8000}},
			cart:    map[uint16]uint8{0x401F: 0xFF},
			program: []uint8{0xAD, 0x1F, 0x40}, // LDA $401F
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
			},
			cycles: 4,
		},
		// One Step per store, so this row is two entries. RAM and the
		// cartridge must both stay unchanged: a write masked into RAM would
		// land in RAM[$00] or RAM[$14].
		{
			name:    "STA $2000 and STA $4014 write nowhere ($2000)",
			start:   nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program: []uint8{0x8D, 0x00, 0x20}, // STA $2000
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
			},
			cycles: 4,
		},
		{
			name:    "STA $2000 and STA $4014 write nowhere ($4014)",
			start:   nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
			},
			cycles: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}
