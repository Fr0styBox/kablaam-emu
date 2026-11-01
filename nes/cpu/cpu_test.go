package cpu_test

import (
	"errors"
	"testing"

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
		{name: "LDA zero page", opcode: 0xA5},
		{name: "LDA zero page,X", opcode: 0xB5},
		{name: "LDA absolute", opcode: 0xAD},
		{name: "LDA absolute,X", opcode: 0xBD},
		{name: "LDA absolute,Y", opcode: 0xB9},
		{name: "LDA (indirect,X)", opcode: 0xA1},
		{name: "LDA (indirect),Y", opcode: 0xB1},
		{name: "LDX immediate", opcode: 0xA2},
		{name: "LDX zero page", opcode: 0xA6},
		{name: "LDX zero page,Y", opcode: 0xB6},
		{name: "LDX absolute", opcode: 0xAE},
		{name: "LDX absolute,Y", opcode: 0xBE},
		{name: "LDY immediate", opcode: 0xA0},
		{name: "LDY zero page", opcode: 0xA4},
		{name: "LDY zero page,X", opcode: 0xB4},
		{name: "LDY absolute", opcode: 0xAC},
		{name: "LDY absolute,X", opcode: 0xBC},
		{name: "STA zero page", opcode: 0x85},
		{name: "STA zero page,X", opcode: 0x95},
		{name: "STA absolute", opcode: 0x8D},
		{name: "STA absolute,X", opcode: 0x9D},
		{name: "STA absolute,Y", opcode: 0x99},
		{name: "STA (indirect,X)", opcode: 0x81},
		{name: "STA (indirect),Y", opcode: 0x91},
		{name: "STX zero page", opcode: 0x86},
		{name: "STX zero page,Y", opcode: 0x96},
		{name: "STX absolute", opcode: 0x8E},
		{name: "STY zero page", opcode: 0x84},
		{name: "STY zero page,X", opcode: 0x94},
		{name: "STY absolute", opcode: 0x8C},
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
