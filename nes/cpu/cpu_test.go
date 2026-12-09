package cpu_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

func TestLDA(t *testing.T) {
	tests := []stepTest{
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
		{
			name:    "zero page loads from page zero",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x37},
			program: []uint8{0xA5, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  3,
		},
		{
			name:    "zero page,X loads from operand + X",
			start:   cpu.CPU{X: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x99, 0x0047: 0x37},
			program: []uint8{0xB5, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  4,
		},
		{
			name:    "zero page,X wraps within page zero",
			start:   cpu.CPU{X: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x007F: 0x37, 0x017F: 0x99},
			program: []uint8{0xB5, 0x80},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  4,
		},
		{
			name:    "zero page,X dummy-reads the unindexed address first",
			start:   cpu.CPU{X: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x99, 0x0047: 0x37},
			program: []uint8{0xB5, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  4,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xB5},
				{Addr: 0x8001, Value: 0x42},
				{Addr: 0x0042, Value: 0x99},
				{Addr: 0x0047, Value: 0x37},
			},
		},
		{
			name:    "absolute loads from the little-endian 16-bit operand",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x1234: 0x37, 0x3412: 0x99},
			program: []uint8{0xAD, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8003 },
			cycles:  4,
		},
		{
			name:    "absolute,X loads from operand + X without a page cross",
			start:   cpu.CPU{X: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x1234: 0x99, 0x1239: 0x37},
			program: []uint8{0xBD, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8003 },
			cycles:  4,
		},
		{
			name:    "absolute,X takes 5 cycles when crossing a page",
			start:   cpu.CPU{X: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xBD, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8003 },
			cycles:  5,
		},
		{
			name:    "absolute,X dummy-reads the unfixed address when crossing a page",
			start:   cpu.CPU{X: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xBD, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8003 },
			cycles:  5,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xBD},
				{Addr: 0x8001, Value: 0x34},
				{Addr: 0x8002, Value: 0x12},
				{Addr: 0x1233, Value: 0x99},
				{Addr: 0x1333, Value: 0x37},
			},
		},
		{
			name:    "absolute,Y loads from operand + Y without a page cross",
			start:   cpu.CPU{Y: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x1234: 0x99, 0x1239: 0x37},
			program: []uint8{0xB9, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8003 },
			cycles:  4,
		},
		{
			name:    "absolute,Y takes 5 cycles when crossing a page",
			start:   cpu.CPU{Y: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xB9, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8003 },
			cycles:  5,
		},
		{
			name:  "(indirect,X) loads through the pointer at operand + X in page zero",
			start: cpu.CPU{X: 0x04, PC: 0x8000},
			mem: map[uint16]uint8{
				0x0020: 0x78, 0x0021: 0x56, // pointer at the unindexed operand: $5678
				0x0024: 0x34, 0x0025: 0x12, // pointer at operand + X: $1234
				0x5678: 0x99,
				0x1234: 0x37,
			},
			program: []uint8{0xA1, 0x20},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  6,
		},
		{
			name:  "(indirect,X) wraps the pointer's high-byte read within page zero",
			start: cpu.CPU{X: 0x04, PC: 0x8000},
			mem: map[uint16]uint8{
				0x00FF: 0x34, // pointer low byte at $FB + X
				0x0000: 0x12, // high byte wraps to $0000...
				0x0100: 0x56, // ...not $0100
				0x1234: 0x37,
				0x5634: 0x99,
			},
			program: []uint8{0xA1, 0xFB},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  6,
		},
		{
			name:  "(indirect,X) dummy-reads the unindexed zero-page address",
			start: cpu.CPU{X: 0x04, PC: 0x8000},
			mem: map[uint16]uint8{
				0x0020: 0x78, 0x0021: 0x56,
				0x0024: 0x34, 0x0025: 0x12,
				0x1234: 0x37,
			},
			program: []uint8{0xA1, 0x20},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  6,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xA1},
				{Addr: 0x8001, Value: 0x20},
				{Addr: 0x0020, Value: 0x78},
				{Addr: 0x0024, Value: 0x34},
				{Addr: 0x0025, Value: 0x12},
				{Addr: 0x1234, Value: 0x37},
			},
		},
		{
			name:    "(indirect),Y loads from pointer + Y without a page cross",
			start:   cpu.CPU{Y: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x0020: 0x34, 0x0021: 0x12, 0x1234: 0x99, 0x1239: 0x37},
			program: []uint8{0xB1, 0x20},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  5,
		},
		{
			name:    "(indirect),Y takes 6 cycles when crossing a page",
			start:   cpu.CPU{Y: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x0020: 0x34, 0x0021: 0x12, 0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xB1, 0x20},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  6,
		},
		{
			name:  "(indirect),Y wraps the pointer's high-byte read within page zero",
			start: cpu.CPU{Y: 0x05, PC: 0x8000},
			mem: map[uint16]uint8{
				0x00FF: 0x34, // pointer low byte
				0x0000: 0x12, // high byte wraps to $0000...
				0x0100: 0x56, // ...not $0100
				0x1239: 0x37,
				0x5639: 0x99,
			},
			program: []uint8{0xB1, 0xFF},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  5,
		},
		{
			name:    "(indirect),Y dummy-reads the unfixed address when crossing a page",
			start:   cpu.CPU{Y: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x0020: 0x34, 0x0021: 0x12, 0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xB1, 0x20},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8002 },
			cycles:  6,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xB1},
				{Addr: 0x8001, Value: 0x20},
				{Addr: 0x0020, Value: 0x34},
				{Addr: 0x0021, Value: 0x12},
				{Addr: 0x1233, Value: 0x99},
				{Addr: 0x1333, Value: 0x37},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestLDX(t *testing.T) {
	tests := []stepTest{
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
		{
			name:    "zero page loads into X",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x37},
			program: []uint8{0xA6, 0x42},
			want:    func(c *cpu.CPU) { c.X = 0x37; c.PC = 0x8002 },
			cycles:  3,
		},
		{
			name:    "zero page,Y loads from operand + Y, wrapping within page zero",
			start:   cpu.CPU{Y: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x007F: 0x37, 0x017F: 0x99},
			program: []uint8{0xB6, 0x80},
			want:    func(c *cpu.CPU) { c.X = 0x37; c.PC = 0x8002 },
			cycles:  4,
		},
		{
			name:    "absolute loads into X",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x1234: 0x37},
			program: []uint8{0xAE, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.X = 0x37; c.PC = 0x8003 },
			cycles:  4,
		},
		{
			name:    "absolute,Y takes 5 cycles when crossing a page",
			start:   cpu.CPU{Y: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xBE, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.X = 0x37; c.PC = 0x8003 },
			cycles:  5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestLDY(t *testing.T) {
	tests := []stepTest{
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
		{
			name:    "zero page loads into Y",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x37},
			program: []uint8{0xA4, 0x42},
			want:    func(c *cpu.CPU) { c.Y = 0x37; c.PC = 0x8002 },
			cycles:  3,
		},
		{
			name:    "zero page,X loads from operand + X, wrapping within page zero",
			start:   cpu.CPU{X: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x007F: 0x37, 0x017F: 0x99},
			program: []uint8{0xB4, 0x80},
			want:    func(c *cpu.CPU) { c.Y = 0x37; c.PC = 0x8002 },
			cycles:  4,
		},
		{
			name:    "absolute loads into Y",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x1234: 0x37},
			program: []uint8{0xAC, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.Y = 0x37; c.PC = 0x8003 },
			cycles:  4,
		},
		{
			name:    "absolute,X takes 5 cycles when crossing a page",
			start:   cpu.CPU{X: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x1233: 0x99, 0x1333: 0x37},
			program: []uint8{0xBC, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.Y = 0x37; c.PC = 0x8003 },
			cycles:  5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSTA(t *testing.T) {
	tests := []stepTest{
		{
			name:    "zero page stores A and changes no flags",
			start:   cpu.CPU{A: 0x37, PC: 0x8000, P: cpu.FlagN | cpu.FlagZ},
			program: []uint8{0x85, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x0042: 0x37},
		},
		{
			name:    "zero page,X stores at operand + X, wrapping within page zero",
			start:   cpu.CPU{A: 0x37, X: 0xFF, PC: 0x8000},
			program: []uint8{0x95, 0x80},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  4,
			wantMem: map[uint16]uint8{0x007F: 0x37},
		},
		{
			name:    "absolute stores A",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			program: []uint8{0x8D, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003 },
			cycles:  4,
			wantMem: map[uint16]uint8{0x1234: 0x37},
		},
		{
			name:    "absolute,X takes 5 cycles even without a page cross",
			start:   cpu.CPU{A: 0x37, X: 0x05, PC: 0x8000},
			program: []uint8{0x9D, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003 },
			cycles:  5,
			wantMem: map[uint16]uint8{0x1239: 0x37},
		},
		{
			name:    "absolute,X always dummy-reads the unfixed address before writing",
			start:   cpu.CPU{A: 0x37, X: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x1239: 0x99},
			program: []uint8{0x9D, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003 },
			cycles:  5,
			wantMem: map[uint16]uint8{0x1239: 0x37},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x9D},
				{Addr: 0x8001, Value: 0x34},
				{Addr: 0x8002, Value: 0x12},
				{Addr: 0x1239, Value: 0x99},
				{Addr: 0x1239, Value: 0x37, Write: true},
			},
		},
		{
			name:    "absolute,Y stores at operand + Y",
			start:   cpu.CPU{A: 0x37, Y: 0x05, PC: 0x8000},
			program: []uint8{0x99, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003 },
			cycles:  5,
			wantMem: map[uint16]uint8{0x1239: 0x37},
		},
		{
			name:    "(indirect,X) stores through the pointer",
			start:   cpu.CPU{A: 0x37, X: 0x04, PC: 0x8000},
			mem:     map[uint16]uint8{0x0024: 0x34, 0x0025: 0x12},
			program: []uint8{0x81, 0x20},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  6,
			wantMem: map[uint16]uint8{0x1234: 0x37},
		},
		{
			name:    "(indirect),Y stores through pointer + Y, taking 6 cycles even without a page cross",
			start:   cpu.CPU{A: 0x37, Y: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x0020: 0x34, 0x0021: 0x12},
			program: []uint8{0x91, 0x20},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  6,
			wantMem: map[uint16]uint8{0x1239: 0x37},
		},
		{
			name:    "(indirect),Y always dummy-reads the unfixed address before writing",
			start:   cpu.CPU{A: 0x37, Y: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x0020: 0x34, 0x0021: 0x12, 0x1239: 0x99},
			program: []uint8{0x91, 0x20},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  6,
			wantMem: map[uint16]uint8{0x1239: 0x37},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x91},
				{Addr: 0x8001, Value: 0x20},
				{Addr: 0x0020, Value: 0x34},
				{Addr: 0x0021, Value: 0x12},
				{Addr: 0x1239, Value: 0x99},
				{Addr: 0x1239, Value: 0x37, Write: true},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSTX(t *testing.T) {
	tests := []stepTest{
		{
			name:    "zero page stores X",
			start:   cpu.CPU{X: 0x37, PC: 0x8000},
			program: []uint8{0x86, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x0042: 0x37},
		},
		{
			name:    "zero page,Y stores at operand + Y, wrapping within page zero",
			start:   cpu.CPU{X: 0x37, Y: 0xFF, PC: 0x8000},
			program: []uint8{0x96, 0x80},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  4,
			wantMem: map[uint16]uint8{0x007F: 0x37},
		},
		{
			name:    "absolute stores X",
			start:   cpu.CPU{X: 0x37, PC: 0x8000},
			program: []uint8{0x8E, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003 },
			cycles:  4,
			wantMem: map[uint16]uint8{0x1234: 0x37},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSTY(t *testing.T) {
	tests := []stepTest{
		{
			name:    "zero page stores Y",
			start:   cpu.CPU{Y: 0x37, PC: 0x8000},
			program: []uint8{0x84, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x0042: 0x37},
		},
		{
			name:    "zero page,X stores at operand + X, wrapping within page zero",
			start:   cpu.CPU{X: 0xFF, Y: 0x37, PC: 0x8000},
			program: []uint8{0x94, 0x80},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  4,
			wantMem: map[uint16]uint8{0x007F: 0x37},
		},
		{
			name:    "absolute stores Y",
			start:   cpu.CPU{Y: 0x37, PC: 0x8000},
			program: []uint8{0x8C, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003 },
			cycles:  4,
			wantMem: map[uint16]uint8{0x1234: 0x37},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestTAX(t *testing.T) {
	tests := []stepTest{
		{
			name:    "transfers A to X",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			program: []uint8{0xAA},
			want:    func(c *cpu.CPU) { c.X = 0x37; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "dummy-reads the byte after the opcode without advancing past it",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			program: []uint8{0xAA, 0x99, 0x88},
			want:    func(c *cpu.CPU) { c.X = 0x37; c.PC = 0x8001 },
			cycles:  2,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xAA},
				{Addr: 0x8001, Value: 0x99},
			},
		},
		{
			name:    "sets Z when A is zero",
			start:   cpu.CPU{X: 0x37, PC: 0x8000},
			program: []uint8{0xAA},
			want:    func(c *cpu.CPU) { c.X = 0x00; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "sets N when bit 7 of A is set",
			start:   cpu.CPU{A: 0x80, PC: 0x8000},
			program: []uint8{0xAA},
			want:    func(c *cpu.CPU) { c.X = 0x80; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestTAY(t *testing.T) {
	tests := []stepTest{
		{
			name:    "transfers A to Y",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			program: []uint8{0xA8},
			want:    func(c *cpu.CPU) { c.Y = 0x37; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "sets Z when A is zero",
			start:   cpu.CPU{Y: 0x37, PC: 0x8000},
			program: []uint8{0xA8},
			want:    func(c *cpu.CPU) { c.Y = 0x00; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestTXA(t *testing.T) {
	tests := []stepTest{
		{
			name:    "transfers X to A",
			start:   cpu.CPU{X: 0x37, PC: 0x8000},
			program: []uint8{0x8A},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "sets N when bit 7 of X is set",
			start:   cpu.CPU{X: 0x80, PC: 0x8000},
			program: []uint8{0x8A},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestTYA(t *testing.T) {
	tests := []stepTest{
		{
			name:    "transfers Y to A",
			start:   cpu.CPU{Y: 0x37, PC: 0x8000},
			program: []uint8{0x98},
			want:    func(c *cpu.CPU) { c.A = 0x37; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "sets Z when Y is zero",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			program: []uint8{0x98},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestTSX(t *testing.T) {
	tests := []stepTest{
		{
			name:    "transfers SP to X and sets N when bit 7 is set",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000},
			program: []uint8{0xBA},
			want:    func(c *cpu.CPU) { c.X = 0xFD; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestTXS(t *testing.T) {
	tests := []stepTest{
		{
			name:    "transfers X to SP and changes no flags",
			start:   cpu.CPU{X: 0x00, SP: 0xFD, PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0x9A},
			want:    func(c *cpu.CPU) { c.SP = 0x00; c.PC = 0x8001 },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCLC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "clears C and leaves the other flags",
			start:   cpu.CPU{PC: 0x8000, P: 0xFF},
			program: []uint8{0x18},
			want:    func(c *cpu.CPU) { c.PC = 0x8001; c.P = 0xFF &^ cpu.FlagC },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSEC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "sets C and leaves the other flags",
			start:   cpu.CPU{PC: 0x8000, P: 0x00},
			program: []uint8{0x38},
			want:    func(c *cpu.CPU) { c.PC = 0x8001; c.P = cpu.FlagC },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCLI(t *testing.T) {
	tests := []stepTest{
		{
			// CLI clears I in its last cycle, after the 6502 has already polled
			// for interrupts, so the next poll still sees I set. IRQDelay records
			// that.
			name:    "clears I, leaves the other flags, and delays the IRQ check",
			start:   cpu.CPU{PC: 0x8000, P: 0xFF},
			program: []uint8{0x58},
			want: func(c *cpu.CPU) {
				c.PC = 0x8001
				c.P = 0xFF &^ cpu.FlagI
				c.IRQDelay = true
			},
			cycles: 2,
		},
		{
			// I doesn't change, so the next poll sees the same I either way.
			name:    "with I already clear, doesn't delay the IRQ check",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x58},
			want:    func(c *cpu.CPU) { c.PC = 0x8001 },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSEI(t *testing.T) {
	tests := []stepTest{
		{
			// Like CLI, SEI changes I after the poll, so one more IRQ can get in.
			name:    "sets I, leaves the other flags, and delays the IRQ check",
			start:   cpu.CPU{PC: 0x8000, P: 0x00},
			program: []uint8{0x78},
			want: func(c *cpu.CPU) {
				c.PC = 0x8001
				c.P = cpu.FlagI
				c.IRQDelay = true
			},
			cycles: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCLV(t *testing.T) {
	tests := []stepTest{
		{
			name:    "clears V and leaves the other flags",
			start:   cpu.CPU{PC: 0x8000, P: 0xFF},
			program: []uint8{0xB8},
			want:    func(c *cpu.CPU) { c.PC = 0x8001; c.P = 0xFF &^ cpu.FlagV },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCLD(t *testing.T) {
	tests := []stepTest{
		{
			name:    "clears D and leaves the other flags",
			start:   cpu.CPU{PC: 0x8000, P: 0xFF},
			program: []uint8{0xD8},
			want:    func(c *cpu.CPU) { c.PC = 0x8001; c.P = 0xFF &^ cpu.FlagD },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSED(t *testing.T) {
	tests := []stepTest{
		{
			name:    "sets D and leaves the other flags",
			start:   cpu.CPU{PC: 0x8000, P: 0x00},
			program: []uint8{0xF8},
			want:    func(c *cpu.CPU) { c.PC = 0x8001; c.P = cpu.FlagD },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestINX(t *testing.T) {
	tests := []stepTest{
		{
			name:    "increments X",
			start:   cpu.CPU{X: 0x37, PC: 0x8000},
			program: []uint8{0xE8},
			want:    func(c *cpu.CPU) { c.X = 0x38; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "wraps $FF to $00 and sets Z",
			start:   cpu.CPU{X: 0xFF, PC: 0x8000},
			program: []uint8{0xE8},
			want:    func(c *cpu.CPU) { c.X = 0x00; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "sets N when the result has bit 7 set",
			start:   cpu.CPU{X: 0x7F, PC: 0x8000},
			program: []uint8{0xE8},
			want:    func(c *cpu.CPU) { c.X = 0x80; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestINY(t *testing.T) {
	tests := []stepTest{
		{
			name:    "increments Y",
			start:   cpu.CPU{Y: 0x37, PC: 0x8000},
			program: []uint8{0xC8},
			want:    func(c *cpu.CPU) { c.Y = 0x38; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "wraps $FF to $00 and sets Z",
			start:   cpu.CPU{Y: 0xFF, PC: 0x8000},
			program: []uint8{0xC8},
			want:    func(c *cpu.CPU) { c.Y = 0x00; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestDEX(t *testing.T) {
	tests := []stepTest{
		{
			name:    "decrements X",
			start:   cpu.CPU{X: 0x37, PC: 0x8000},
			program: []uint8{0xCA},
			want:    func(c *cpu.CPU) { c.X = 0x36; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "wraps $00 to $FF and sets N",
			start:   cpu.CPU{X: 0x00, PC: 0x8000},
			program: []uint8{0xCA},
			want:    func(c *cpu.CPU) { c.X = 0xFF; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestDEY(t *testing.T) {
	tests := []stepTest{
		{
			name:    "decrements Y",
			start:   cpu.CPU{Y: 0x37, PC: 0x8000},
			program: []uint8{0x88},
			want:    func(c *cpu.CPU) { c.Y = 0x36; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "sets Z when the result is zero",
			start:   cpu.CPU{Y: 0x01, PC: 0x8000},
			program: []uint8{0x88},
			want:    func(c *cpu.CPU) { c.Y = 0x00; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestNOP(t *testing.T) {
	tests := []stepTest{
		{
			name:    "changes nothing but PC",
			start:   cpu.CPU{A: 0x11, X: 0x22, Y: 0x33, SP: 0xFD, PC: 0x8000, P: 0xFF},
			program: []uint8{0xEA},
			want:    func(c *cpu.CPU) { c.PC = 0x8001 },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestPHA(t *testing.T) {
	tests := []stepTest{
		{
			name:    "pushes A to the stack and decrements SP",
			start:   cpu.CPU{A: 0x42, SP: 0xFD, PC: 0x8000},
			program: []uint8{0x48},
			want:    func(c *cpu.CPU) { c.SP = 0xFC; c.PC = 0x8001 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x01FD: 0x42},
		},
		{
			name:    "dummy-reads the byte after the opcode, then writes the stack",
			start:   cpu.CPU{A: 0x42, SP: 0xFD, PC: 0x8000},
			program: []uint8{0x48, 0xEA},
			want:    func(c *cpu.CPU) { c.SP = 0xFC; c.PC = 0x8001 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x01FD: 0x42},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x48},
				{Addr: 0x8001, Value: 0xEA},
				{Addr: 0x01FD, Value: 0x42, Write: true},
			},
		},
		{
			name:    "wraps SP from $00 to $FF",
			start:   cpu.CPU{A: 0x42, SP: 0x00, PC: 0x8000},
			program: []uint8{0x48},
			want:    func(c *cpu.CPU) { c.SP = 0xFF; c.PC = 0x8001 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x0100: 0x42},
		},
		{
			name:    "changes no flags",
			start:   cpu.CPU{A: 0x00, SP: 0xFD, PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0x48},
			want:    func(c *cpu.CPU) { c.SP = 0xFC; c.PC = 0x8001 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x01FD: 0x00},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestPHP(t *testing.T) {
	tests := []stepTest{
		{
			name:    "pushes P with B and bit 5 set and leaves P unchanged",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagN | cpu.FlagC},
			program: []uint8{0x08},
			want:    func(c *cpu.CPU) { c.SP = 0xFC; c.PC = 0x8001 },
			cycles:  3,
			wantMem: map[uint16]uint8{0x01FD: cpu.FlagN | cpu.FlagU | cpu.FlagB | cpu.FlagC},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestPLA(t *testing.T) {
	tests := []stepTest{
		{
			name:    "increments SP and pulls A from the stack",
			start:   cpu.CPU{SP: 0xFC, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FD: 0x42},
			program: []uint8{0x68},
			want:    func(c *cpu.CPU) { c.A = 0x42; c.SP = 0xFD; c.PC = 0x8001 },
			cycles:  4,
		},
		{
			name:    "dummy-reads the byte after the opcode and the stack at the old SP before pulling",
			start:   cpu.CPU{SP: 0xFC, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FC: 0x11, 0x01FD: 0x42},
			program: []uint8{0x68, 0xEA},
			want:    func(c *cpu.CPU) { c.A = 0x42; c.SP = 0xFD; c.PC = 0x8001 },
			cycles:  4,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x68},
				{Addr: 0x8001, Value: 0xEA},
				{Addr: 0x01FC, Value: 0x11},
				{Addr: 0x01FD, Value: 0x42},
			},
		},
		{
			name:    "wraps SP from $FF to $00",
			start:   cpu.CPU{SP: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x0100: 0x42},
			program: []uint8{0x68},
			want:    func(c *cpu.CPU) { c.A = 0x42; c.SP = 0x00; c.PC = 0x8001 },
			cycles:  4,
		},
		{
			name:    "sets Z when the pulled byte is zero",
			start:   cpu.CPU{A: 0x42, SP: 0xFC, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FD: 0x00},
			program: []uint8{0x68},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.SP = 0xFD; c.PC = 0x8001; c.P = cpu.FlagZ },
			cycles:  4,
		},
		{
			name:    "sets N when the pulled byte has bit 7 set",
			start:   cpu.CPU{SP: 0xFC, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FD: 0x80},
			program: []uint8{0x68},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.SP = 0xFD; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestPLP(t *testing.T) {
	tests := []stepTest{
		{
			name:    "increments SP and pulls P from the stack",
			start:   cpu.CPU{SP: 0xFC, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FD: 0xE3},
			program: []uint8{0x28},
			want:    func(c *cpu.CPU) { c.SP = 0xFD; c.PC = 0x8001; c.P = 0xE3 },
			cycles:  4,
		},
		{
			name:    "ignores the pulled B and bit 5: B ends clear, bit 5 ends set",
			start:   cpu.CPU{SP: 0xFC, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FD: cpu.FlagB},
			program: []uint8{0x28},
			want:    func(c *cpu.CPU) { c.SP = 0xFD; c.PC = 0x8001; c.P = cpu.FlagU },
			cycles:  4,
		},
		{
			// PLP changes I in its last cycle, like CLI and SEI.
			name:    "pulling a different I delays the IRQ check",
			start:   cpu.CPU{SP: 0xFC, PC: 0x8000, P: cpu.FlagU},
			mem:     map[uint16]uint8{0x01FD: cpu.FlagI},
			program: []uint8{0x28},
			want: func(c *cpu.CPU) {
				c.SP = 0xFD
				c.PC = 0x8001
				c.P = cpu.FlagU | cpu.FlagI
				c.IRQDelay = true
			},
			cycles: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestADC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "adds the operand to A",
			start:   cpu.CPU{A: 0x10, PC: 0x8000},
			program: []uint8{0x69, 0x22},
			want:    func(c *cpu.CPU) { c.A = 0x32; c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "adds the carry in and clears C when nothing carries out",
			start:   cpu.CPU{A: 0x10, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0x69, 0x22},
			want:    func(c *cpu.CPU) { c.A = 0x33; c.PC = 0x8002; c.P = 0x00 },
			cycles:  2,
		},
		{
			name:    "sets C and Z when the sum wraps",
			start:   cpu.CPU{A: 0xFF, PC: 0x8000},
			program: []uint8{0x69, 0x01},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "sets V and N when two positives give a negative",
			start:   cpu.CPU{A: 0x50, PC: 0x8000},
			program: []uint8{0x69, 0x50},
			want:    func(c *cpu.CPU) { c.A = 0xA0; c.PC = 0x8002; c.P = cpu.FlagV | cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "sets V and C when two negatives give a positive",
			start:   cpu.CPU{A: 0xD0, PC: 0x8000},
			program: []uint8{0x69, 0x90},
			want:    func(c *cpu.CPU) { c.A = 0x60; c.PC = 0x8002; c.P = cpu.FlagV | cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "clears V when same-sign operands don't overflow",
			start:   cpu.CPU{A: 0x10, PC: 0x8000, P: cpu.FlagV},
			program: []uint8{0x69, 0x10},
			want:    func(c *cpu.CPU) { c.A = 0x20; c.PC = 0x8002; c.P = 0x00 },
			cycles:  2,
		},
		{
			name:    "the carry in can cause overflow",
			start:   cpu.CPU{A: 0x00, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0x69, 0x7F},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8002; c.P = cpu.FlagV | cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "clears V when the operands' signs differ",
			start:   cpu.CPU{A: 0x50, PC: 0x8000, P: cpu.FlagV},
			program: []uint8{0x69, 0x90},
			want:    func(c *cpu.CPU) { c.A = 0xE0; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "ignores D and adds in binary",
			start:   cpu.CPU{A: 0x09, PC: 0x8000, P: cpu.FlagD},
			program: []uint8{0x69, 0x01},
			want:    func(c *cpu.CPU) { c.A = 0x0A; c.PC = 0x8002 },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestSBC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "subtracts the operand when C is set, and C stays set",
			start:   cpu.CPU{A: 0x50, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xE9, 0x10},
			want:    func(c *cpu.CPU) { c.A = 0x40; c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "subtracts one more when C is clear",
			start:   cpu.CPU{A: 0x50, PC: 0x8000},
			program: []uint8{0xE9, 0x10},
			want:    func(c *cpu.CPU) { c.A = 0x3F; c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "clears C and sets N when the result borrows",
			start:   cpu.CPU{A: 0x10, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xE9, 0x20},
			want:    func(c *cpu.CPU) { c.A = 0xF0; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "sets Z when A equals the operand",
			start:   cpu.CPU{A: 0x42, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xE9, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "sets V when a positive minus a negative gives a negative",
			start:   cpu.CPU{A: 0x50, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xE9, 0xB0},
			want:    func(c *cpu.CPU) { c.A = 0xA0; c.PC = 0x8002; c.P = cpu.FlagV | cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "sets V when a negative minus a positive gives a positive",
			start:   cpu.CPU{A: 0xD0, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xE9, 0x70},
			want:    func(c *cpu.CPU) { c.A = 0x60; c.PC = 0x8002; c.P = cpu.FlagV | cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "ignores D and subtracts in binary",
			start:   cpu.CPU{A: 0x10, PC: 0x8000, P: cpu.FlagC | cpu.FlagD},
			program: []uint8{0xE9, 0x01},
			want:    func(c *cpu.CPU) { c.A = 0x0F; c.PC = 0x8002 },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestAND(t *testing.T) {
	tests := []stepTest{
		{
			name:    "ANDs the operand into A",
			start:   cpu.CPU{A: 0xF0, PC: 0x8000},
			program: []uint8{0x29, 0x3C},
			want:    func(c *cpu.CPU) { c.A = 0x30; c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "sets Z when the result is zero",
			start:   cpu.CPU{A: 0xF0, PC: 0x8000},
			program: []uint8{0x29, 0x0F},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "sets N when the result has bit 7 set",
			start:   cpu.CPU{A: 0xF0, PC: 0x8000},
			program: []uint8{0x29, 0x80},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestORA(t *testing.T) {
	tests := []stepTest{
		{
			name:    "ORs the operand into A and sets N",
			start:   cpu.CPU{A: 0x80, PC: 0x8000},
			program: []uint8{0x09, 0x01},
			want:    func(c *cpu.CPU) { c.A = 0x81; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "sets Z when both are zero",
			start:   cpu.CPU{A: 0x00, PC: 0x8000},
			program: []uint8{0x09, 0x00},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestEOR(t *testing.T) {
	tests := []stepTest{
		{
			name:    "XORs the operand into A and sets N",
			start:   cpu.CPU{A: 0xFF, PC: 0x8000},
			program: []uint8{0x49, 0x0F},
			want:    func(c *cpu.CPU) { c.A = 0xF0; c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "sets Z when A equals the operand",
			start:   cpu.CPU{A: 0x42, PC: 0x8000},
			program: []uint8{0x49, 0x42},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCMP(t *testing.T) {
	tests := []stepTest{
		{
			name:    "sets C and clears Z when A is greater, leaving A unchanged",
			start:   cpu.CPU{A: 0x50, PC: 0x8000, P: cpu.FlagZ},
			program: []uint8{0xC9, 0x30},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "sets C and Z when A equals the operand, whatever the carry in",
			start:   cpu.CPU{A: 0x42, PC: 0x8000},
			program: []uint8{0xC9, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "clears C and sets N when A is less",
			start:   cpu.CPU{A: 0x30, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xC9, 0x50},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "takes N from the difference, not from A",
			start:   cpu.CPU{A: 0x80, PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0xC9, 0x01},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "leaves V unchanged",
			start:   cpu.CPU{A: 0x50, PC: 0x8000, P: cpu.FlagV},
			program: []uint8{0xC9, 0x30},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagV | cpu.FlagC },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCPX(t *testing.T) {
	tests := []stepTest{
		{
			name:    "sets C and Z when X equals the operand",
			start:   cpu.CPU{X: 0x42, PC: 0x8000},
			program: []uint8{0xE0, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "clears C when X is less",
			start:   cpu.CPU{X: 0x30, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xE0, 0x50},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestCPY(t *testing.T) {
	tests := []stepTest{
		{
			name:    "sets C and Z when Y equals the operand",
			start:   cpu.CPU{Y: 0x42, PC: 0x8000},
			program: []uint8{0xC0, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "clears C when Y is less",
			start:   cpu.CPU{Y: 0x30, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xC0, 0x50},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBIT(t *testing.T) {
	tests := []stepTest{
		{
			name:    "zero page sets Z when A AND memory is zero, leaving A unchanged",
			start:   cpu.CPU{A: 0x0F, PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x30},
			program: []uint8{0x24, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  3,
		},
		{
			name:    "copies memory's bits 7 and 6 into N and V whatever A is",
			start:   cpu.CPU{A: 0xFF, PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0xC0},
			program: []uint8{0x24, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagN | cpu.FlagV },
			cycles:  3,
		},
		{
			name:    "clears N and V when memory's bits 7 and 6 are clear",
			start:   cpu.CPU{A: 0x01, PC: 0x8000, P: cpu.FlagN | cpu.FlagV},
			mem:     map[uint16]uint8{0x0042: 0x3F},
			program: []uint8{0x24, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = 0x00 },
			cycles:  3,
		},
		{
			name:    "absolute reads from a 16-bit address",
			start:   cpu.CPU{A: 0x0F, PC: 0x8000},
			mem:     map[uint16]uint8{0x1234: 0x30},
			program: []uint8{0x2C, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003; c.P = cpu.FlagZ },
			cycles:  4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestASL(t *testing.T) {
	tests := []stepTest{
		{
			name:    "accumulator shifts A left with bit 7 going into C",
			start:   cpu.CPU{A: 0x81, PC: 0x8000},
			program: []uint8{0x0A},
			want:    func(c *cpu.CPU) { c.A = 0x02; c.PC = 0x8001; c.P = cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "accumulator dummy-reads the byte after the opcode without consuming it",
			start:   cpu.CPU{A: 0x81, PC: 0x8000},
			program: []uint8{0x0A, 0xEA},
			want:    func(c *cpu.CPU) { c.A = 0x02; c.PC = 0x8001; c.P = cpu.FlagC },
			cycles:  2,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x0A},
				{Addr: 0x8001, Value: 0xEA},
			},
		},
		{
			name:    "clears C when bit 7 is clear and sets N from the result",
			start:   cpu.CPU{A: 0x40, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0x0A},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "sets Z when the result is zero",
			start:   cpu.CPU{A: 0x80, PC: 0x8000},
			program: []uint8{0x0A},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8001; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "zero page shifts memory and leaves A unchanged",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x81},
			program: []uint8{0x06, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x02},
		},
		{
			name:    "zero page writes the unmodified value back before the result",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x81},
			program: []uint8{0x06, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x02},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x06},
				{Addr: 0x8001, Value: 0x42},
				{Addr: 0x0042, Value: 0x81},
				{Addr: 0x0042, Value: 0x81, Write: true},
				{Addr: 0x0042, Value: 0x02, Write: true},
			},
		},
		{
			name:    "absolute,X always makes the dummy read, even without a page cross",
			start:   cpu.CPU{X: 0x05, PC: 0x8000},
			mem:     map[uint16]uint8{0x1239: 0x81},
			program: []uint8{0x1E, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x8003; c.P = cpu.FlagC },
			cycles:  7,
			wantMem: map[uint16]uint8{0x1239: 0x02},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x1E},
				{Addr: 0x8001, Value: 0x34},
				{Addr: 0x8002, Value: 0x12},
				{Addr: 0x1239, Value: 0x81}, // dummy read: same page, so the right address
				{Addr: 0x1239, Value: 0x81},
				{Addr: 0x1239, Value: 0x81, Write: true},
				{Addr: 0x1239, Value: 0x02, Write: true},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestLSR(t *testing.T) {
	tests := []stepTest{
		{
			name:    "accumulator shifts A right with bit 0 going into C and clears N",
			start:   cpu.CPU{A: 0x81, PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0x4A},
			want:    func(c *cpu.CPU) { c.A = 0x40; c.PC = 0x8001; c.P = cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "sets Z when the result is zero",
			start:   cpu.CPU{A: 0x01, PC: 0x8000},
			program: []uint8{0x4A},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8001; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "zero page shifts memory",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x81},
			program: []uint8{0x46, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x40},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestROL(t *testing.T) {
	tests := []stepTest{
		{
			name:    "accumulator rotates C into bit 0 and bit 7 into C",
			start:   cpu.CPU{A: 0x80, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0x2A},
			want:    func(c *cpu.CPU) { c.A = 0x01; c.PC = 0x8001; c.P = cpu.FlagC },
			cycles:  2,
		},
		{
			name:    "with C clear, bit 0 becomes 0",
			start:   cpu.CPU{A: 0x40, PC: 0x8000},
			program: []uint8{0x2A},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8001; c.P = cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "zero page rotates memory",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagC},
			mem:     map[uint16]uint8{0x0042: 0x80},
			program: []uint8{0x26, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x01},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestROR(t *testing.T) {
	tests := []stepTest{
		{
			name:    "accumulator rotates C into bit 7 and bit 0 into C",
			start:   cpu.CPU{A: 0x01, PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0x6A},
			want:    func(c *cpu.CPU) { c.A = 0x80; c.PC = 0x8001; c.P = cpu.FlagC | cpu.FlagN },
			cycles:  2,
		},
		{
			name:    "with C clear, bit 7 becomes 0",
			start:   cpu.CPU{A: 0x02, PC: 0x8000},
			program: []uint8{0x6A},
			want:    func(c *cpu.CPU) { c.A = 0x01; c.PC = 0x8001 },
			cycles:  2,
		},
		{
			name:    "sets Z when the result is zero",
			start:   cpu.CPU{A: 0x01, PC: 0x8000},
			program: []uint8{0x6A},
			want:    func(c *cpu.CPU) { c.A = 0x00; c.PC = 0x8001; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  2,
		},
		{
			name:    "zero page rotates memory",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagC},
			mem:     map[uint16]uint8{0x0042: 0x01},
			program: []uint8{0x66, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagN },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x80},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestINC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "zero page increments memory and leaves A unchanged",
			start:   cpu.CPU{A: 0x37, PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x41},
			program: []uint8{0xE6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x42},
		},
		{
			name:    "writes the unmodified value back before the result",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x41},
			program: []uint8{0xE6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x42},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xE6},
				{Addr: 0x8001, Value: 0x42},
				{Addr: 0x0042, Value: 0x41},
				{Addr: 0x0042, Value: 0x41, Write: true},
				{Addr: 0x0042, Value: 0x42, Write: true},
			},
		},
		{
			name:    "wraps $FF to $00 and sets Z, leaving C unchanged",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagC},
			mem:     map[uint16]uint8{0x0042: 0xFF},
			program: []uint8{0xE6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagC | cpu.FlagZ },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x00},
		},
		{
			name:    "sets N when the result has bit 7 set",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x7F},
			program: []uint8{0xE6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x80},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestDEC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "zero page decrements memory",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x43},
			program: []uint8{0xC6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x42},
		},
		{
			name:    "wraps $00 to $FF and sets N",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x00},
			program: []uint8{0xC6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagN },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0xFF},
		},
		{
			name:    "sets Z when the result is zero",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0042: 0x01},
			program: []uint8{0xC6, 0x42},
			want:    func(c *cpu.CPU) { c.PC = 0x8002; c.P = cpu.FlagZ },
			cycles:  5,
			wantMem: map[uint16]uint8{0x0042: 0x00},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBCC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when C set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0x90, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when C clear adds the offset to the address after the operand",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x90, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
		{
			name:    "taken dummy-reads the next opcode",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x90, 0x10, 0xEA},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x90},
				{Addr: 0x8001, Value: 0x10},
				{Addr: 0x8002, Value: 0xEA},
			},
		},
		{
			name:    "negative offset branches backward",
			start:   cpu.CPU{PC: 0x8050},
			program: []uint8{0x90, 0xF0},
			want:    func(c *cpu.CPU) { c.PC = 0x8042 },
			cycles:  3,
		},
		{
			name:    "taken across a page dummy-reads the unfixed address and takes 4 cycles",
			start:   cpu.CPU{PC: 0x80F0},
			program: []uint8{0x90, 0x20},
			want:    func(c *cpu.CPU) { c.PC = 0x8112 },
			cycles:  4,
			wantBus: []busAccess{
				{Addr: 0x80F0, Value: 0x90},
				{Addr: 0x80F1, Value: 0x20},
				{Addr: 0x80F2},
				{Addr: 0x8012}, // new low byte, old high byte: the page isn't fixed yet
			},
		},
		{
			name:    "taken backward across a page dummy-reads the unfixed address",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x90, 0xF0},
			want:    func(c *cpu.CPU) { c.PC = 0x7FF2 },
			cycles:  4,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x90},
				{Addr: 0x8001, Value: 0xF0},
				{Addr: 0x8002},
				{Addr: 0x80F2}, // the low byte borrowed, but the high byte isn't fixed yet
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBCS(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when C clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xB0, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when C set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagC},
			program: []uint8{0xB0, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBEQ(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when Z clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xF0, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when Z set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagZ},
			program: []uint8{0xF0, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBMI(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when N clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x30, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when N set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0x30, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBNE(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when Z set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagZ},
			program: []uint8{0xD0, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when Z clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0xD0, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBPL(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when N set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagN},
			program: []uint8{0x10, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when N clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x10, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBVC(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when V set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagV},
			program: []uint8{0x50, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when V clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x50, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBVS(t *testing.T) {
	tests := []stepTest{
		{
			name:    "not taken when V clear",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x70, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8002 },
			cycles:  2,
		},
		{
			name:    "taken when V set",
			start:   cpu.CPU{PC: 0x8000, P: cpu.FlagV},
			program: []uint8{0x70, 0x10},
			want:    func(c *cpu.CPU) { c.PC = 0x8012 },
			cycles:  3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestJMP(t *testing.T) {
	tests := []stepTest{
		{
			name:    "absolute jumps to the operand",
			start:   cpu.CPU{PC: 0x8000},
			program: []uint8{0x4C, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.PC = 0x1234 },
			cycles:  3,
		},
		{
			name:    "indirect jumps to the address stored at the pointer",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x0220: 0x34, 0x0221: 0x12},
			program: []uint8{0x6C, 0x20, 0x02},
			want:    func(c *cpu.CPU) { c.PC = 0x1234 },
			cycles:  5,
		},
		{
			// The 6502 increments only the pointer's low byte, so a pointer at
			// the end of a page wraps to the start of the same page.
			name:    "indirect with the pointer at a page end reads the high byte from the same page",
			start:   cpu.CPU{PC: 0x8000},
			mem:     map[uint16]uint8{0x02FF: 0x34, 0x0200: 0x12, 0x0300: 0x56},
			program: []uint8{0x6C, 0xFF, 0x02},
			want:    func(c *cpu.CPU) { c.PC = 0x1234 },
			cycles:  5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestJSR(t *testing.T) {
	tests := []stepTest{
		{
			// The pushed address is one short of the next instruction; RTS adds
			// the 1 back.
			name:    "pushes the address of its last byte, high byte first, and jumps",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000},
			program: []uint8{0x20, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.SP = 0xFB; c.PC = 0x1234 },
			cycles:  6,
			wantMem: map[uint16]uint8{0x01FD: 0x80, 0x01FC: 0x02},
		},
		{
			name:    "reads the operand's high byte only after the pushes",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000},
			program: []uint8{0x20, 0x34, 0x12},
			want:    func(c *cpu.CPU) { c.SP = 0xFB; c.PC = 0x1234 },
			cycles:  6,
			wantMem: map[uint16]uint8{0x01FD: 0x80, 0x01FC: 0x02},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x20},
				{Addr: 0x8001, Value: 0x34},
				{Addr: 0x01FD}, // dummy stack read
				{Addr: 0x01FD, Value: 0x80, Write: true},
				{Addr: 0x01FC, Value: 0x02, Write: true},
				{Addr: 0x8002, Value: 0x12},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestRTS(t *testing.T) {
	tests := []stepTest{
		{
			name:    "pulls the return address low byte first and jumps one past it",
			start:   cpu.CPU{SP: 0xFB, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FC: 0x02, 0x01FD: 0x80},
			program: []uint8{0x60},
			want:    func(c *cpu.CPU) { c.SP = 0xFD; c.PC = 0x8003 },
			cycles:  6,
		},
		{
			name:    "makes one dummy stack read, not one per pull, and dummy-reads the pulled address",
			start:   cpu.CPU{SP: 0xFB, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FC: 0x02, 0x01FD: 0x80},
			program: []uint8{0x60},
			want:    func(c *cpu.CPU) { c.SP = 0xFD; c.PC = 0x8003 },
			cycles:  6,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x60},
				{Addr: 0x8001}, // dummy read of the byte after the opcode
				{Addr: 0x01FB}, // dummy stack read
				{Addr: 0x01FC, Value: 0x02},
				{Addr: 0x01FD, Value: 0x80},
				{Addr: 0x8002}, // dummy read of the pulled address, while adding 1
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestBRK(t *testing.T) {
	tests := []stepTest{
		{
			// BRK skips the byte after its opcode (the padding byte), so the
			// pushed address is two past the opcode. D is set to show the NES's
			// 6502 leaves it alone.
			name:    "pushes PC+2 and P with B and bit 5 set, sets I and jumps through $FFFE",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagN | cpu.FlagD | cpu.FlagC},
			mem:     map[uint16]uint8{0xFFFE: 0x34, 0xFFFF: 0x12},
			program: []uint8{0x00, 0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x1234
				c.P |= cpu.FlagI
			},
			cycles: 7,
			wantMem: map[uint16]uint8{
				0x01FD: 0x80,
				0x01FC: 0x02,
				0x01FB: cpu.FlagN | cpu.FlagU | cpu.FlagB | cpu.FlagD | cpu.FlagC,
			},
		},
		{
			name:    "reads the padding byte, pushes, then reads the vector low byte first",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagC},
			mem:     map[uint16]uint8{0xFFFE: 0x34, 0xFFFF: 0x12},
			program: []uint8{0x00, 0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x1234
				c.P |= cpu.FlagI
			},
			cycles: 7,
			wantMem: map[uint16]uint8{
				0x01FD: 0x80,
				0x01FC: 0x02,
				0x01FB: cpu.FlagU | cpu.FlagB | cpu.FlagC,
			},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x00},
				{Addr: 0x8001, Value: 0xEA}, // padding byte
				{Addr: 0x01FD, Value: 0x80, Write: true},
				{Addr: 0x01FC, Value: 0x02, Write: true},
				{Addr: 0x01FB, Value: cpu.FlagU | cpu.FlagB | cpu.FlagC, Write: true},
				{Addr: 0xFFFE, Value: 0x34},
				{Addr: 0xFFFF, Value: 0x12},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestRTI(t *testing.T) {
	tests := []stepTest{
		{
			// Unlike RTS, the pulled address is where execution resumes: BRK and
			// the interrupt entries push the real return address, so there's no
			// +1. The pulled P is the one BRK pushed, with B set and bit 5 clear
			// here to show RTI handles them as PLP does.
			name:    "pulls P then PC low and high, and jumps to the pulled address",
			start:   cpu.CPU{SP: 0xFA, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FB: cpu.FlagN | cpu.FlagB | cpu.FlagC, 0x01FC: 0x34, 0x01FD: 0x12},
			program: []uint8{0x40},
			want: func(c *cpu.CPU) {
				c.SP = 0xFD
				c.PC = 0x1234
				c.P = cpu.FlagN | cpu.FlagU | cpu.FlagC
			},
			cycles: 6,
		},
		{
			name:    "dummy-reads the byte after the opcode and the stack top once before the pulls",
			start:   cpu.CPU{SP: 0xFA, PC: 0x8000},
			mem:     map[uint16]uint8{0x01FA: 0x99, 0x01FB: cpu.FlagC, 0x01FC: 0x34, 0x01FD: 0x12},
			program: []uint8{0x40, 0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFD
				c.PC = 0x1234
				c.P = cpu.FlagU | cpu.FlagC
			},
			cycles: 6,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0x40},
				{Addr: 0x8001, Value: 0xEA},
				{Addr: 0x01FA, Value: 0x99}, // dummy stack read
				{Addr: 0x01FB, Value: cpu.FlagC},
				{Addr: 0x01FC, Value: 0x34},
				{Addr: 0x01FD, Value: 0x12},
			},
		},
		{
			// RTI pulls P early enough that the poll already sees the new I, so
			// a pending IRQ is taken right after it, with no delay.
			name:    "pulling a cleared I doesn't delay the IRQ check",
			start:   cpu.CPU{SP: 0xFA, PC: 0x8000, P: cpu.FlagI},
			mem:     map[uint16]uint8{0x01FB: cpu.FlagU, 0x01FC: 0x34, 0x01FD: 0x12},
			program: []uint8{0x40},
			want: func(c *cpu.CPU) {
				c.SP = 0xFD
				c.PC = 0x1234
				c.P = cpu.FlagU
			},
			cycles: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestIRQ(t *testing.T) {
	tests := []stepTest{
		{
			// The Step takes the IRQ instead of running the LDA at PC, so A is
			// untouched. The pushed PC is the LDA's own address: the handler's
			// RTI resumes there. IRQ stays set because the CPU never writes the
			// line; the device clears it once the handler acknowledges it.
			name:    "with I clear, is taken instead of the instruction at PC",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagC, IRQ: true},
			mem:     map[uint16]uint8{0xFFFE: 0x34, 0xFFFF: 0x12},
			program: []uint8{0xA9, 0x42}, // LDA #$42
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x1234
				c.P |= cpu.FlagI
			},
			cycles: 7,
			wantMem: map[uint16]uint8{
				0x01FD: 0x80,
				0x01FC: 0x00,
				0x01FB: cpu.FlagU | cpu.FlagC, // B clear: this wasn't a BRK
			},
		},
		{
			// The 6502 fetches the opcode and then throws it away, so both reads
			// are of the same byte and PC never moves past it.
			name:    "reads the opcode at PC twice without advancing PC",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, IRQ: true},
			mem:     map[uint16]uint8{0xFFFE: 0x34, 0xFFFF: 0x12},
			program: []uint8{0xA9, 0x42},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x1234
				c.P |= cpu.FlagI
			},
			cycles:  7,
			wantMem: map[uint16]uint8{0x01FD: 0x80, 0x01FC: 0x00, 0x01FB: cpu.FlagU},
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xA9},
				{Addr: 0x8000, Value: 0xA9},
				{Addr: 0x01FD, Value: 0x80, Write: true},
				{Addr: 0x01FC, Value: 0x00, Write: true},
				{Addr: 0x01FB, Value: cpu.FlagU, Write: true},
				{Addr: 0xFFFE, Value: 0x34},
				{Addr: 0xFFFF, Value: 0x12},
			},
		},
		{
			name:    "with I set, is ignored and the instruction at PC runs",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagI, IRQ: true},
			program: []uint8{0xEA}, // NOP
			want:    func(c *cpu.CPU) { c.PC = 0x8001 },
			cycles:  2,
		},
		{
			// IRQDelay with I clear is the state just after a CLI: the poll at
			// the end of the CLI still saw I set, so one more instruction runs.
			name:    "just after CLI, waits one instruction",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, IRQ: true, IRQDelay: true},
			program: []uint8{0xEA}, // NOP
			want: func(c *cpu.CPU) {
				c.PC = 0x8001
				c.IRQDelay = false
			},
			cycles: 2,
		},
		{
			// IRQDelay with I set is the state just after a SEI: the poll at the
			// end of the SEI still saw I clear, so the IRQ gets in. The entry
			// pushes P as it is now, with SEI's I set.
			name:    "just after SEI, is still taken",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagI, IRQ: true, IRQDelay: true},
			mem:     map[uint16]uint8{0xFFFE: 0x34, 0xFFFF: 0x12},
			program: []uint8{0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x1234
				c.IRQDelay = false
			},
			cycles:  7,
			wantMem: map[uint16]uint8{0x01FD: 0x80, 0x01FC: 0x00, 0x01FB: cpu.FlagU | cpu.FlagI},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestNMI(t *testing.T) {
	tests := []stepTest{
		{
			// The IRQ vector holds a different address, to show NMI has its own.
			// NMI is a pending latch, so taking it clears it; a new NMI needs a
			// new edge from the PPU.
			name:  "is taken through $FFFA, sets I and clears NMI",
			start: cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagC, NMI: true},
			mem: map[uint16]uint8{
				0xFFFA: 0x00, 0xFFFB: 0x90,
				0xFFFE: 0x34, 0xFFFF: 0x12,
			},
			program: []uint8{0xA9, 0x42}, // LDA #$42
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x9000
				c.P |= cpu.FlagI
				c.NMI = false
			},
			cycles: 7,
			wantMem: map[uint16]uint8{
				0x01FD: 0x80,
				0x01FC: 0x00,
				0x01FB: cpu.FlagU | cpu.FlagC, // B clear, as for IRQ
			},
		},
		{
			// NMI is non-maskable: I doesn't stop it. The pushed P keeps the I
			// it had, so the handler's RTI restores it.
			name:    "is taken even with I set",
			start:   cpu.CPU{SP: 0xFD, PC: 0x8000, P: cpu.FlagI, NMI: true},
			mem:     map[uint16]uint8{0xFFFA: 0x00, 0xFFFB: 0x90},
			program: []uint8{0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x9000
				c.NMI = false
			},
			cycles:  7,
			wantMem: map[uint16]uint8{0x01FD: 0x80, 0x01FC: 0x00, 0x01FB: cpu.FlagU | cpu.FlagI},
		},
		{
			// IRQ stays set, but the entry sets I, so it waits until the NMI
			// handler is done.
			name:  "wins over a pending IRQ",
			start: cpu.CPU{SP: 0xFD, PC: 0x8000, NMI: true, IRQ: true},
			mem: map[uint16]uint8{
				0xFFFA: 0x00, 0xFFFB: 0x90,
				0xFFFE: 0x34, 0xFFFF: 0x12,
			},
			program: []uint8{0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0x9000
				c.P |= cpu.FlagI
				c.NMI = false
			},
			cycles:  7,
			wantMem: map[uint16]uint8{0x01FD: 0x80, 0x01FC: 0x00, 0x01FB: cpu.FlagU},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

func TestReset(t *testing.T) {
	tests := []stepTest{
		{
			// The NMI and IRQ vectors hold other addresses, to show reset has
			// its own. Reset moves SP like an interrupt entry but writes
			// nothing: wantMem is empty, so pushing PC and P would fail.
			name:  "takes the reset through $FFFC, sets I and U, moves SP down 3 and clears Reset",
			start: cpu.CPU{SP: 0xFD, PC: 0x8000, Reset: true},
			mem: map[uint16]uint8{
				0xFFFA: 0x00, 0xFFFB: 0x90,
				0xFFFC: 0x00, 0xFFFD: 0xC0,
				0xFFFE: 0x34, 0xFFFF: 0x12,
			},
			program: []uint8{0xA9, 0x42}, // LDA #$42, never run
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0xC000
				c.P |= cpu.FlagI | cpu.FlagU
				c.Reset = false
			},
			cycles: 7,
		},
		{
			// The same cycles as an interrupt entry, but the three that would
			// push PC and P read the stack instead. The stack bytes are
			// non-zero so the log shows they really were read.
			name:  "reads the stack instead of writing it",
			start: cpu.CPU{SP: 0xFD, PC: 0x8000, Reset: true},
			mem: map[uint16]uint8{
				0x01FD: 0x11, 0x01FC: 0x22, 0x01FB: 0x33,
				0xFFFC: 0x00, 0xFFFD: 0xC0,
			},
			program: []uint8{0xA9, 0x42},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0xC000
				c.P |= cpu.FlagI | cpu.FlagU
				c.Reset = false
			},
			cycles: 7,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xA9}, // opcode fetch, discarded
				{Addr: 0x8000, Value: 0xA9}, // and again, PC not advanced
				{Addr: 0x01FD, Value: 0x11},
				{Addr: 0x01FC, Value: 0x22},
				{Addr: 0x01FB, Value: 0x33},
				{Addr: 0xFFFC, Value: 0x00},
				{Addr: 0xFFFD, Value: 0xC0},
			},
		},
		{
			// Reset only sets I (and U); a reset that zeroes registers, or loads
			// P with $24, gets this wrong.
			name: "leaves A, X, Y and the other flags unchanged",
			start: cpu.CPU{
				A: 0x11, X: 0x22, Y: 0x33, SP: 0xFD, PC: 0x8000,
				P:     cpu.FlagN | cpu.FlagV | cpu.FlagD | cpu.FlagZ | cpu.FlagC,
				Reset: true,
			},
			mem:     map[uint16]uint8{0xFFFC: 0x00, 0xFFFD: 0xC0},
			program: []uint8{0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFA
				c.PC = 0xC000
				c.P |= cpu.FlagI | cpu.FlagU
				c.Reset = false
			},
			cycles: 7,
		},
		{
			// SP is a uint8 offset into page $01, so going below $00 wraps to
			// $FF and the read stays in page $01, not $00FF.
			name:    "wraps SP within page $01",
			start:   cpu.CPU{SP: 0x01, PC: 0x8000, Reset: true},
			mem:     map[uint16]uint8{0xFFFC: 0x00, 0xFFFD: 0xC0},
			program: []uint8{0xEA},
			want: func(c *cpu.CPU) {
				c.SP = 0xFE
				c.PC = 0xC000
				c.P |= cpu.FlagI | cpu.FlagU
				c.Reset = false
			},
			cycles: 7,
			wantBus: []busAccess{
				{Addr: 0x8000, Value: 0xEA},
				{Addr: 0x8000, Value: 0xEA},
				{Addr: 0x0101},
				{Addr: 0x0100},
				{Addr: 0x01FF},
				{Addr: 0xFFFC, Value: 0x00},
				{Addr: 0xFFFD, Value: 0xC0},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStep(t, tt)
		})
	}
}

// TestPowerOn checks that power-on is a zeroed CPU plus the reset sequence,
// giving nestest line 1's state (A:00 X:00 Y:00 P:24 SP:FD), and that P then
// reads back as $34 through PHP, as cpu_reset expects.
func TestPowerOn(t *testing.T) {
	t.Run("a zeroed CPU with Reset set powers on with SP $FD and P $24, and PHP then pushes $34", func(t *testing.T) {
		bus := &fakeBus{}
		bus.mem[0xFFFC], bus.mem[0xFFFD] = 0x00, 0xC0
		bus.mem[0xC000] = 0x08 // PHP

		c := cpu.CPU{Reset: true}
		c.Connect(bus)

		if _, err := c.Step(); err != nil {
			t.Fatalf("reset Step() error = %v", err)
		}
		want := cpu.CPU{SP: 0xFD, PC: 0xC000, P: 0x24}
		want.Connect(bus) // the bus is unexported wiring, but == compares it too
		if c != want {
			t.Fatalf("after reset, CPU mismatch:\n%s", diff(c, want))
		}

		if _, err := c.Step(); err != nil {
			t.Fatalf("PHP Step() error = %v", err)
		}
		if got := bus.mem[0x01FD]; got != 0x34 {
			t.Errorf("PHP pushed $%02X, want $34", got)
		}
	})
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
		{
			// Step clears IRQDelay at its interrupt check, before it fetches the
			// opcode, so it has to put the field back too.
			name:    "leaves IRQDelay as it was",
			start:   cpu.CPU{PC: 0x8000, IRQDelay: true},
			program: []uint8{0x02},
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

// singleStepOpcodes is every opcode TestSingleStepTests sweeps.
// TestSingleStepOpcodes checks it against the pinned data's official set.
var singleStepOpcodes = []struct {
	name   string
	opcode uint8
	mode   cpu.Mode
}{
	{name: "LDA immediate", opcode: 0xA9, mode: cpu.Immediate},
	{name: "LDA zero page", opcode: 0xA5, mode: cpu.ZeroPage},
	{name: "LDA zero page,X", opcode: 0xB5, mode: cpu.ZeroPageX},
	{name: "LDA absolute", opcode: 0xAD, mode: cpu.Absolute},
	{name: "LDA absolute,X", opcode: 0xBD, mode: cpu.AbsoluteX},
	{name: "LDA absolute,Y", opcode: 0xB9, mode: cpu.AbsoluteY},
	{name: "LDA (indirect,X)", opcode: 0xA1, mode: cpu.IndirectX},
	{name: "LDA (indirect),Y", opcode: 0xB1, mode: cpu.IndirectY},
	{name: "LDX immediate", opcode: 0xA2, mode: cpu.Immediate},
	{name: "LDX zero page", opcode: 0xA6, mode: cpu.ZeroPage},
	{name: "LDX zero page,Y", opcode: 0xB6, mode: cpu.ZeroPageY},
	{name: "LDX absolute", opcode: 0xAE, mode: cpu.Absolute},
	{name: "LDX absolute,Y", opcode: 0xBE, mode: cpu.AbsoluteY},
	{name: "LDY immediate", opcode: 0xA0, mode: cpu.Immediate},
	{name: "LDY zero page", opcode: 0xA4, mode: cpu.ZeroPage},
	{name: "LDY zero page,X", opcode: 0xB4, mode: cpu.ZeroPageX},
	{name: "LDY absolute", opcode: 0xAC, mode: cpu.Absolute},
	{name: "LDY absolute,X", opcode: 0xBC, mode: cpu.AbsoluteX},
	{name: "STA zero page", opcode: 0x85, mode: cpu.ZeroPage},
	{name: "STA zero page,X", opcode: 0x95, mode: cpu.ZeroPageX},
	{name: "STA absolute", opcode: 0x8D, mode: cpu.Absolute},
	{name: "STA absolute,X", opcode: 0x9D, mode: cpu.AbsoluteX},
	{name: "STA absolute,Y", opcode: 0x99, mode: cpu.AbsoluteY},
	{name: "STA (indirect,X)", opcode: 0x81, mode: cpu.IndirectX},
	{name: "STA (indirect),Y", opcode: 0x91, mode: cpu.IndirectY},
	{name: "STX zero page", opcode: 0x86, mode: cpu.ZeroPage},
	{name: "STX zero page,Y", opcode: 0x96, mode: cpu.ZeroPageY},
	{name: "STX absolute", opcode: 0x8E, mode: cpu.Absolute},
	{name: "STY zero page", opcode: 0x84, mode: cpu.ZeroPage},
	{name: "STY zero page,X", opcode: 0x94, mode: cpu.ZeroPageX},
	{name: "STY absolute", opcode: 0x8C, mode: cpu.Absolute},
	{name: "TAX", opcode: 0xAA, mode: cpu.Implied},
	{name: "TAY", opcode: 0xA8, mode: cpu.Implied},
	{name: "TXA", opcode: 0x8A, mode: cpu.Implied},
	{name: "TYA", opcode: 0x98, mode: cpu.Implied},
	{name: "TSX", opcode: 0xBA, mode: cpu.Implied},
	{name: "TXS", opcode: 0x9A, mode: cpu.Implied},
	{name: "CLC", opcode: 0x18, mode: cpu.Implied},
	{name: "SEC", opcode: 0x38, mode: cpu.Implied},
	{name: "CLI", opcode: 0x58, mode: cpu.Implied},
	{name: "SEI", opcode: 0x78, mode: cpu.Implied},
	{name: "CLV", opcode: 0xB8, mode: cpu.Implied},
	{name: "CLD", opcode: 0xD8, mode: cpu.Implied},
	{name: "SED", opcode: 0xF8, mode: cpu.Implied},
	{name: "INX", opcode: 0xE8, mode: cpu.Implied},
	{name: "INY", opcode: 0xC8, mode: cpu.Implied},
	{name: "DEX", opcode: 0xCA, mode: cpu.Implied},
	{name: "DEY", opcode: 0x88, mode: cpu.Implied},
	{name: "NOP", opcode: 0xEA, mode: cpu.Implied},
	{name: "PHA", opcode: 0x48, mode: cpu.Implied},
	{name: "PHP", opcode: 0x08, mode: cpu.Implied},
	{name: "PLA", opcode: 0x68, mode: cpu.Implied},
	{name: "PLP", opcode: 0x28, mode: cpu.Implied},
	{name: "ADC immediate", opcode: 0x69, mode: cpu.Immediate},
	{name: "ADC zero page", opcode: 0x65, mode: cpu.ZeroPage},
	{name: "ADC zero page,X", opcode: 0x75, mode: cpu.ZeroPageX},
	{name: "ADC absolute", opcode: 0x6D, mode: cpu.Absolute},
	{name: "ADC absolute,X", opcode: 0x7D, mode: cpu.AbsoluteX},
	{name: "ADC absolute,Y", opcode: 0x79, mode: cpu.AbsoluteY},
	{name: "ADC (indirect,X)", opcode: 0x61, mode: cpu.IndirectX},
	{name: "ADC (indirect),Y", opcode: 0x71, mode: cpu.IndirectY},
	{name: "SBC immediate", opcode: 0xE9, mode: cpu.Immediate},
	{name: "SBC zero page", opcode: 0xE5, mode: cpu.ZeroPage},
	{name: "SBC zero page,X", opcode: 0xF5, mode: cpu.ZeroPageX},
	{name: "SBC absolute", opcode: 0xED, mode: cpu.Absolute},
	{name: "SBC absolute,X", opcode: 0xFD, mode: cpu.AbsoluteX},
	{name: "SBC absolute,Y", opcode: 0xF9, mode: cpu.AbsoluteY},
	{name: "SBC (indirect,X)", opcode: 0xE1, mode: cpu.IndirectX},
	{name: "SBC (indirect),Y", opcode: 0xF1, mode: cpu.IndirectY},
	{name: "AND immediate", opcode: 0x29, mode: cpu.Immediate},
	{name: "AND zero page", opcode: 0x25, mode: cpu.ZeroPage},
	{name: "AND zero page,X", opcode: 0x35, mode: cpu.ZeroPageX},
	{name: "AND absolute", opcode: 0x2D, mode: cpu.Absolute},
	{name: "AND absolute,X", opcode: 0x3D, mode: cpu.AbsoluteX},
	{name: "AND absolute,Y", opcode: 0x39, mode: cpu.AbsoluteY},
	{name: "AND (indirect,X)", opcode: 0x21, mode: cpu.IndirectX},
	{name: "AND (indirect),Y", opcode: 0x31, mode: cpu.IndirectY},
	{name: "ORA immediate", opcode: 0x09, mode: cpu.Immediate},
	{name: "ORA zero page", opcode: 0x05, mode: cpu.ZeroPage},
	{name: "ORA zero page,X", opcode: 0x15, mode: cpu.ZeroPageX},
	{name: "ORA absolute", opcode: 0x0D, mode: cpu.Absolute},
	{name: "ORA absolute,X", opcode: 0x1D, mode: cpu.AbsoluteX},
	{name: "ORA absolute,Y", opcode: 0x19, mode: cpu.AbsoluteY},
	{name: "ORA (indirect,X)", opcode: 0x01, mode: cpu.IndirectX},
	{name: "ORA (indirect),Y", opcode: 0x11, mode: cpu.IndirectY},
	{name: "EOR immediate", opcode: 0x49, mode: cpu.Immediate},
	{name: "EOR zero page", opcode: 0x45, mode: cpu.ZeroPage},
	{name: "EOR zero page,X", opcode: 0x55, mode: cpu.ZeroPageX},
	{name: "EOR absolute", opcode: 0x4D, mode: cpu.Absolute},
	{name: "EOR absolute,X", opcode: 0x5D, mode: cpu.AbsoluteX},
	{name: "EOR absolute,Y", opcode: 0x59, mode: cpu.AbsoluteY},
	{name: "EOR (indirect,X)", opcode: 0x41, mode: cpu.IndirectX},
	{name: "EOR (indirect),Y", opcode: 0x51, mode: cpu.IndirectY},
	{name: "CMP immediate", opcode: 0xC9, mode: cpu.Immediate},
	{name: "CMP zero page", opcode: 0xC5, mode: cpu.ZeroPage},
	{name: "CMP zero page,X", opcode: 0xD5, mode: cpu.ZeroPageX},
	{name: "CMP absolute", opcode: 0xCD, mode: cpu.Absolute},
	{name: "CMP absolute,X", opcode: 0xDD, mode: cpu.AbsoluteX},
	{name: "CMP absolute,Y", opcode: 0xD9, mode: cpu.AbsoluteY},
	{name: "CMP (indirect,X)", opcode: 0xC1, mode: cpu.IndirectX},
	{name: "CMP (indirect),Y", opcode: 0xD1, mode: cpu.IndirectY},
	{name: "CPX immediate", opcode: 0xE0, mode: cpu.Immediate},
	{name: "CPX zero page", opcode: 0xE4, mode: cpu.ZeroPage},
	{name: "CPX absolute", opcode: 0xEC, mode: cpu.Absolute},
	{name: "CPY immediate", opcode: 0xC0, mode: cpu.Immediate},
	{name: "CPY zero page", opcode: 0xC4, mode: cpu.ZeroPage},
	{name: "CPY absolute", opcode: 0xCC, mode: cpu.Absolute},
	{name: "BIT zero page", opcode: 0x24, mode: cpu.ZeroPage},
	{name: "BIT absolute", opcode: 0x2C, mode: cpu.Absolute},
	{name: "ASL accumulator", opcode: 0x0A, mode: cpu.Accumulator},
	{name: "ASL zero page", opcode: 0x06, mode: cpu.ZeroPage},
	{name: "ASL zero page,X", opcode: 0x16, mode: cpu.ZeroPageX},
	{name: "ASL absolute", opcode: 0x0E, mode: cpu.Absolute},
	{name: "ASL absolute,X", opcode: 0x1E, mode: cpu.AbsoluteX},
	{name: "LSR accumulator", opcode: 0x4A, mode: cpu.Accumulator},
	{name: "LSR zero page", opcode: 0x46, mode: cpu.ZeroPage},
	{name: "LSR zero page,X", opcode: 0x56, mode: cpu.ZeroPageX},
	{name: "LSR absolute", opcode: 0x4E, mode: cpu.Absolute},
	{name: "LSR absolute,X", opcode: 0x5E, mode: cpu.AbsoluteX},
	{name: "ROL accumulator", opcode: 0x2A, mode: cpu.Accumulator},
	{name: "ROL zero page", opcode: 0x26, mode: cpu.ZeroPage},
	{name: "ROL zero page,X", opcode: 0x36, mode: cpu.ZeroPageX},
	{name: "ROL absolute", opcode: 0x2E, mode: cpu.Absolute},
	{name: "ROL absolute,X", opcode: 0x3E, mode: cpu.AbsoluteX},
	{name: "ROR accumulator", opcode: 0x6A, mode: cpu.Accumulator},
	{name: "ROR zero page", opcode: 0x66, mode: cpu.ZeroPage},
	{name: "ROR zero page,X", opcode: 0x76, mode: cpu.ZeroPageX},
	{name: "ROR absolute", opcode: 0x6E, mode: cpu.Absolute},
	{name: "ROR absolute,X", opcode: 0x7E, mode: cpu.AbsoluteX},
	{name: "INC zero page", opcode: 0xE6, mode: cpu.ZeroPage},
	{name: "INC zero page,X", opcode: 0xF6, mode: cpu.ZeroPageX},
	{name: "INC absolute", opcode: 0xEE, mode: cpu.Absolute},
	{name: "INC absolute,X", opcode: 0xFE, mode: cpu.AbsoluteX},
	{name: "DEC zero page", opcode: 0xC6, mode: cpu.ZeroPage},
	{name: "DEC zero page,X", opcode: 0xD6, mode: cpu.ZeroPageX},
	{name: "DEC absolute", opcode: 0xCE, mode: cpu.Absolute},
	{name: "DEC absolute,X", opcode: 0xDE, mode: cpu.AbsoluteX},
	{name: "BCC", opcode: 0x90, mode: cpu.Relative},
	{name: "BCS", opcode: 0xB0, mode: cpu.Relative},
	{name: "BEQ", opcode: 0xF0, mode: cpu.Relative},
	{name: "BMI", opcode: 0x30, mode: cpu.Relative},
	{name: "BNE", opcode: 0xD0, mode: cpu.Relative},
	{name: "BPL", opcode: 0x10, mode: cpu.Relative},
	{name: "BVC", opcode: 0x50, mode: cpu.Relative},
	{name: "BVS", opcode: 0x70, mode: cpu.Relative},
	{name: "JMP absolute", opcode: 0x4C, mode: cpu.Absolute},
	{name: "JMP indirect", opcode: 0x6C, mode: cpu.Indirect},
	{name: "JSR", opcode: 0x20, mode: cpu.Absolute},
	{name: "RTS", opcode: 0x60, mode: cpu.Implied},
	{name: "BRK", opcode: 0x00, mode: cpu.Implied},
	{name: "RTI", opcode: 0x40, mode: cpu.Implied},
}

// TestSingleStepOpcodes checks that TestSingleStepTests sweeps each of the 151
// official opcodes exactly once, so "all 151 pass" needs no hand count. It
// reads only the pinned file list, so it runs under -short.
func TestSingleStepOpcodes(t *testing.T) {
	official := make(map[string]bool)
	for _, f := range testroms.SingleStepTests.Files {
		official[f.Name] = true
	}
	if len(official) != 151 {
		t.Fatalf("pinned SingleStepTests data has %d opcodes, want 151", len(official))
	}
	seen := make(map[string]string)
	for _, tt := range singleStepOpcodes {
		file := fmt.Sprintf("%02x.json", tt.opcode)
		if prev, ok := seen[file]; ok {
			t.Errorf("opcode $%02X listed twice: %q and %q", tt.opcode, prev, tt.name)
		}
		seen[file] = tt.name
		if !official[file] {
			t.Errorf("%q: opcode $%02X is not an official opcode", tt.name, tt.opcode)
		}
	}
	for file := range official {
		if _, ok := seen[file]; !ok {
			t.Errorf("official opcode %s is not swept by TestSingleStepTests", strings.TrimSuffix(file, ".json"))
		}
	}
}

func TestSingleStepTests(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: SingleStepTests run without -short")
	}
	for _, tt := range singleStepOpcodes {
		t.Run(tt.name, func(t *testing.T) {
			for _, tc := range loadSingleStepCases(t, tt.opcode) {
				t.Run(tc.Name, func(t *testing.T) {
					checkSingleStepCase(t, tc)
				})
			}
		})
	}
}
