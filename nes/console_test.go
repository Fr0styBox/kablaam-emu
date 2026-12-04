package nes_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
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
				c.PPU.Dot, c.PPU.Dots = 6, 6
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
				c.PPU.Dot, c.PPU.Dots = 6, 6
			},
			cycles: 2,
		},
		{
			// LDA # takes 2 cycles, so 6 Dots, which carry Dot 339 into the
			// next Scanline. One Dot per cycle would stop at Scanline 6 Dot
			// 0, and Dots starts non-zero, so setting it instead of adding
			// fails.
			name:    "advances the PPU 3 Dots per CPU cycle",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, PPU: ppu.PPU{Scanline: 5, Dot: 339, Dots: 1000}},
			program: []uint8{0xA9, 0x42}, // LDA #$42
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8002
				c.Cycles = 2
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 6, 4, 1006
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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
				c.PPU.Dot, c.PPU.Dots = 12, 12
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

func TestCartridgeSpace(t *testing.T) {
	tests := []consoleStepTest{
		{
			// The cartridge's first byte; $401F, one below, is the stub's.
			name:    "LDA $4020 reads the cartridge",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}},
			cart:    map[uint16]uint8{0x4020: 0x42},
			program: []uint8{0xAD, 0x20, 0x40}, // LDA $4020
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
			},
			cycles: 4,
		},
		// One Step per store, so this row is two entries. The fake cartridge
		// is indexed by CPU address, so a write that arrives with the address
		// offset (say $6000 - $4020) lands on the wrong byte.
		{
			name:     "STA $4020 and STA $6000 reach the cartridge with the full CPU address ($4020)",
			start:    nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program:  []uint8{0x8D, 0x20, 0x40}, // STA $4020
			wantCart: map[uint16]uint8{0x4020: 0x42},
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
			},
			cycles: 4,
		},
		{
			name:     "STA $4020 and STA $6000 reach the cartridge with the full CPU address ($6000)",
			start:    nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program:  []uint8{0x8D, 0x00, 0x60}, // STA $6000
			wantCart: map[uint16]uint8{0x6000: 0x42},
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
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

func TestPeek(t *testing.T) {
	tests := []struct {
		name  string
		start nes.Console
		cart  map[uint16]uint8 // bytes to place in the cartridge
		addr  uint16
		want  uint8
	}{
		{
			// $0805 & $07FF = $0005. The cartridge holds a different byte at
			// $0805, so a Peek passed on to it returns the wrong value.
			name:  "returns work RAM through its mirror",
			start: nes.Console{RAM: [0x800]uint8{0x0005: 0x42}},
			cart:  map[uint16]uint8{0x0805: 0x99},
			addr:  0x0805,
			want:  0x42,
		},
		{
			name: "returns the cartridge's byte",
			cart: map[uint16]uint8{0x8000: 0x42},
			addr: 0x8000,
			want: 0x42,
		},
		// The cartridge holds $FF under the stub, so a Peek passed on to it
		// returns $FF. One entry per end of the range.
		{
			name: "returns 0 for $2000-$401F ($2002)",
			cart: map[uint16]uint8{0x2002: 0xFF},
			addr: 0x2002,
			want: 0x00,
		},
		{
			name: "returns 0 for $2000-$401F ($401F)",
			cart: map[uint16]uint8{0x401F: 0xFF},
			addr: 0x401F,
			want: 0x00,
		},
		{
			// Every row checks that the Console is unchanged; this one starts
			// from non-zero registers, RAM and Cycles, so a Peek that resets
			// or steps anything shows up.
			name: "leaves the Console unchanged",
			start: nes.Console{
				CPU:    cpu.CPU{A: 0x11, X: 0x22, Y: 0x33, SP: 0xFD, PC: 0xC000, P: cpu.FlagU | cpu.FlagI},
				RAM:    [0x800]uint8{0x0005: 0x42},
				Cycles: 100,
			},
			addr: 0x0005,
			want: 0x42,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cart := &fakeCart{}
			for addr, v := range tt.cart {
				cart.prg[addr] = v
			}
			wantPRG := cart.prg
			c := tt.start
			c.Connect(cart)
			wantConsole := c // copied after Connect, as in checkConsoleStep

			if got := c.Peek(tt.addr); got != tt.want {
				t.Errorf("Peek($%04X) = $%02X, want $%02X", tt.addr, got, tt.want)
			}
			if c != wantConsole {
				t.Errorf("Peek changed the Console:\n%s", consoleDiff(c, wantConsole))
			}
			if cart.prg != wantPRG {
				t.Errorf("Peek changed the cartridge:\n%s", memDiff(cart.prg[:], wantPRG[:]))
			}
		})
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		cart    map[uint16]uint8 // bytes to place in the cartridge
		program []uint8          // placed in the cartridge at $8123, the reset vector rows use; if set, one Step runs after New
		want    nes.Console      // exported state after New (and the Step); the wiring is not compared
	}{
		{
			// The vector is $8123, low byte first, so a PC left at 0 or read
			// byte-swapped ($2381) fails. RAM zeroed and A, X, Y at 0 are
			// covered by comparing the whole state. The PPU starts at Scanline
			// 0 Dot 0 and the 7 reset cycles move it 21 Dots, where nestest's
			// first line has it (PPU: 0, 21).
			name: "runs the reset sequence: PC from the reset vector, SP $FD, P $24, Cycles 7, PPU at Scanline 0 Dot 21, RAM zeroed",
			cart: map[uint16]uint8{0xFFFC: 0x23, 0xFFFD: 0x81},
			want: nes.Console{
				CPU:    cpu.CPU{SP: 0xFD, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles: 7,
				PPU:    ppu.PPU{Dot: 21, Dots: 21},
			},
		},
		{
			// A New that connects one Console and returns a copy of it leaves
			// the CPU writing the first one's RAM, so the returned RAM[5]
			// stays 0.
			name:    "the CPU writes the returned Console's RAM",
			cart:    map[uint16]uint8{0xFFFC: 0x23, 0xFFFD: 0x81},
			program: []uint8{0xE6, 0x05}, // INC $05
			want: nes.Console{
				CPU:    cpu.CPU{SP: 0xFD, P: cpu.FlagU | cpu.FlagI, PC: 0x8125},
				RAM:    [0x800]uint8{0x0005: 0x01},
				Cycles: 7 + 5,
				PPU:    ppu.PPU{Dot: 36, Dots: 36},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cart := &fakeCart{}
			for addr, v := range tt.cart {
				cart.prg[addr] = v
			}
			copy(cart.prg[0x8123:], tt.program)
			wantPRG := cart.prg

			c := nes.New(cart)
			if tt.program != nil {
				if _, err := c.Step(); err != nil {
					t.Fatalf("Step error = %v, want none", err)
				}
			}

			if d := stateDiff(*c, tt.want); d != "" {
				t.Errorf("Console mismatch:\n%s", d)
			}
			if cart.prg != wantPRG {
				t.Errorf("cartridge PRG mismatch:\n%s", memDiff(cart.prg[:], wantPRG[:]))
			}
		})
	}
}

func TestConsoleReset(t *testing.T) {
	tests := []struct {
		name  string
		cart  map[uint16]uint8     // bytes to place in the cartridge besides the reset vector
		setup func(c *nes.Console) // changes the Console after New, before Reset
		want  nes.Console          // exported state after Reset; the wiring is not compared
	}{
		{
			// I starts clear and Cycles starts at 1000, so leaving I alone,
			// or setting Cycles to 7 instead of adding, fails. A Reset that
			// only latches CPU.Reset for the next Step leaves PC at $9000.
			name: "jumps through the reset vector, sets I, moves SP down 3 and adds 7 to Cycles",
			setup: func(c *nes.Console) {
				c.CPU.SP = 0xF0
				c.CPU.PC = 0x9000
				c.CPU.P = cpu.FlagC | cpu.FlagU
				c.Cycles = 1000
			},
			want: nes.Console{
				CPU:    cpu.CPU{SP: 0xED, P: cpu.FlagC | cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles: 1007,
				PPU:    ppu.PPU{Dot: 42, Dots: 42},
			},
		},
		{
			// A, X, Y, RAM[5] and the cartridge's PRG-RAM at $6000 all start
			// non-zero, so a Reset that zeroes any of them, by building a new
			// Console say, fails. The cartridge is checked separately below.
			name: "keeps A, X, Y, RAM and the cartridge's PRG-RAM",
			cart: map[uint16]uint8{0x6000: 0x99},
			setup: func(c *nes.Console) {
				c.CPU.A = 0x11
				c.CPU.X = 0x22
				c.CPU.Y = 0x33
				c.RAM[0x0005] = 0x42
			},
			want: nes.Console{
				CPU:    cpu.CPU{A: 0x11, X: 0x22, Y: 0x33, SP: 0xFA, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				RAM:    [0x800]uint8{0x0005: 0x42},
				Cycles: 7 + 7,
				PPU:    ppu.PPU{Dot: 42, Dots: 42},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cart := &fakeCart{}
			cart.prg[0xFFFC], cart.prg[0xFFFD] = 0x23, 0x81 // reset vector $8123
			for addr, v := range tt.cart {
				cart.prg[addr] = v
			}
			wantPRG := cart.prg

			c := nes.New(cart)
			tt.setup(c)
			c.Reset()

			if d := stateDiff(*c, tt.want); d != "" {
				t.Errorf("Console mismatch:\n%s", d)
			}
			if cart.prg != wantPRG {
				t.Errorf("cartridge PRG mismatch:\n%s", memDiff(cart.prg[:], wantPRG[:]))
			}
		})
	}
}
