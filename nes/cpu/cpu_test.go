package cpu_test

import (
	"errors"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

func TestLDA(t *testing.T) {
	tests := []struct {
		name    string
		start   cpu.CPU
		program []uint8
		want    func(c *cpu.CPU)
		cycles  int
	}{
		{
			name:    "immediate loads the operand into A",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xA9, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x42; c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "immediate sets Z when the operand is zero",
			start:   cpu.CPU{A: 0x42, PC: 0x8000},
			program: []uint8{0xA9, 0x00},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "immediate clears Z when the operand is nonzero",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagZ},
			program: []uint8{0xA9, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x42; c.PC = 0x8002; c.P = 0x00 },
			cycles:  2,
		},
		{
			name:    "immediate sets N when bit 7 is set",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xA9, 0x80},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "immediate clears N when bit 7 is clear",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0xA9, 0x7F},
			want:    func(c *cpu.CPU) { c.A = 0x7F; c.PC = 0x8002; c.P = 0x00 },
			cycles:  2,
		},
		{
			name:    "immediate leaves the other flags unchanged",
			start:   cpu.CPU{PC: 0x8000, P: 0xFF &^ (cpu.FlagN | cpu.FlagZ)},
			program: []uint8{0xA9, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x42; c.PC = 0x8002 },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt.start, tt.program, tt.want, tt.cycles)
		})
	}
}

func TestLDX(t *testing.T) {
	tests := []struct {
		name    string
		start   cpu.CPU
		program []uint8
		want    func(c *cpu.CPU)
		cycles  int
	}{
		{
			name:    "immediate loads the operand into X",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xA2, 0x42},
			want:    func(c *cpu.CPU) { c.X = 0x42; c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "immediate sets Z when the operand is zero",
			start:   cpu.CPU{X: 0x42, PC: 0x8000},
			program: []uint8{0xA2, 0x00},
			want:    func(c *cpu.CPU) { c.X = 0x00; c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "immediate sets N when bit 7 is set",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xA2, 0x80},
			want:    func(c *cpu.CPU) { c.X = 0x80; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt.start, tt.program, tt.want, tt.cycles)
		})
	}
}

func TestLDY(t *testing.T) {
	tests := []struct {
		name    string
		start   cpu.CPU
		program []uint8
		want    func(c *cpu.CPU)
		cycles  int
	}{
		{
			name:    "immediate loads the operand into Y",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xA0, 0x42},
			want:    func(c *cpu.CPU) { c.Y = 0x42; c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "immediate sets Z when the operand is zero",
			start:   cpu.CPU{Y: 0x42, PC: 0x8000},
			program: []uint8{0xA0, 0x00},
			want:    func(c *cpu.CPU) { c.Y = 0x00; c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "immediate sets N when bit 7 is set",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xA0, 0x80},
			want:    func(c *cpu.CPU) { c.Y = 0x80; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt.start, tt.program, tt.want, tt.cycles)
		})
	}
}

func TestUnknownOpcode(t *testing.T) {
	tests := []struct {
		name    string
		start   cpu.CPU
		program []uint8
	}{
		{
			name:    "returns an UnknownOpcodeError carrying the opcode and its address",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x02},
		},
		{
			name:    "leaves CPU state unchanged and reports 0 cycles",
			start:   cpu.CPU{A: 0x11, X: 0x22, Y: 0x33, SP: 0xFD, PC: 0xC123, P: cpu.FlagN | cpu.FlagZ | cpu.FlagC},
			program: []uint8{0x02, 0x42},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bus := &fakeBus{}
			copy(bus.mem[tt.start.PC:], tt.program)
			c := tt.start
			c.Connect(bus)
			wantCPU := c

			cycles, err := c.Step()
			got, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
			if !ok {
				t.Fatalf("Step() error = %v, want *cpu.UnknownOpcodeError", err)
			}
			want := cpu.UnknownOpcodeError{Opcode: tt.program[0], PC: tt.start.PC}
			if *got != want {
				t.Errorf("UnknownOpcodeError mismatch:\n%s", diff(*got, want))
			}
			if c != wantCPU {
				t.Errorf("CPU changed:\n%s", diff(c, wantCPU))
			}
			if cycles != 0 {
				t.Errorf("Step() cycles = %d, want 0", cycles)
			}
		})
	}
}

func TestSingleStepTests(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: SingleStepTests run without -short")
	}
	tests := []struct {
		name   string
		opcode uint8
	}{
		{name: "LDA immediate", opcode: 0xA9},
		{name: "LDX immediate", opcode: 0xA2},
		{name: "LDY immediate", opcode: 0xA0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, tc := range loadSingleStepCases(t, tt.opcode) {
				t.Run(tc.Name, func(t *testing.T) {
					checkSingleStepCase(t, tc)
				})
			}
		})
	}
}
