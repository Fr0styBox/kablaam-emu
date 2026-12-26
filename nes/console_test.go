package nes_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/aputest"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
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
				c.APU.FrameCycle = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 2
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 6, 4, 1006
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
		{
			// The next Dot to run, Scanline 241 Dot 1, sets vblank. Reading
			// $2002 before the catch-up finds it clear, and the catch-up then
			// sets it. Catching up first would read $80 and clear vblank.
			name: "catches the PPU up after the instruction",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				PPU: ppu.PPU{Scanline: 241, Dot: 1},
			},
			program: []uint8{0xAD, 0x02, 0x20}, // LDA $2002
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.VBlank = true
				c.PPU.Dot, c.PPU.Dots = 13, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $02 is an unofficial opcode the CPU doesn't implement. The CPU
			// leaves itself unchanged, so the whole Console should too.
			name:    "returns the CPU's error for an unknown opcode and leaves Cycles unchanged",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, Cycles: 100},
			program: []uint8{0x02},
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8000},
		},
		{
			// LDA # takes 2 cycles: FrameCycle 14913, the half-frame step
			// that clocks the length counters, falls on the first, and the
			// second runs 1 past it. One step per Step stops at 14913, and
			// one per Dot runs to 14918.
			name: "advances the APU one step per CPU cycle",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{
					FrameCycle:   14912,
					Pulse1Length: apu.LengthCounter{Enabled: true, Count: 5},
				},
			},
			program: []uint8{0xA9, 0x42}, // LDA #$42
			want: func(c *nes.Console) {
				c.CPU.A = 0x42
				c.CPU.PC = 0x8002
				c.Cycles = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.FrameCycle = 14914
				c.APU.Pulse1Length.Count = 4
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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

func TestPPURegisters(t *testing.T) {
	tests := []consoleStepTest{
		{
			// $21 sets Ctrl and, through bits 0-1, T's nametable bits, so a
			// write that stays dropped leaves both at 0. The cartridge must
			// stay unchanged, so a write passed on to it fails.
			name:    "STA $2000 writes PPUCTRL",
			start:   nes.Console{CPU: cpu.CPU{A: 0x21, PC: 0x8000}},
			program: []uint8{0x8D, 0x00, 0x20}, // STA $2000
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Ctrl = 0x21
				c.PPU.T = 0x0400
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Vblank and W start set, and a real read clears both. The
			// cartridge holds $FF at $2002 and the stub reads 0, so a read
			// sent to either loads the wrong value. Scanline 100 is mid-frame,
			// so the 12 Dots run no PPU event.
			name: "LDA $2002 reads PPUSTATUS",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 100, VBlank: true, W: true},
			},
			cart:    map[uint16]uint8{0x2002: 0xFF},
			program: []uint8{0xAD, 0x02, 0x20}, // LDA $2002
			want: func(c *nes.Console) {
				c.CPU.A = 0x80
				c.CPU.P = cpu.FlagN
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.VBlank, c.PPU.W = false, false
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $3FFE & 7 = 6: address bits 1 and 2 set, so dropping either
			// from the decode reaches another register. A first $2006 write
			// sets T's high bits and W.
			name:    "STA $3FFE reaches PPUADDR through a mirror",
			start:   nes.Console{CPU: cpu.CPU{A: 0x15, PC: 0x8000}},
			program: []uint8{0x8D, 0xFE, 0x3F}, // STA $3FFE
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.T = 0x1500
				c.PPU.W = true
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $3FFF is the PPU's last byte and $3FFF & 7 = 7, all three
			// decode bits set. V points into palette RAM, so the write stays
			// inside the PPU.
			name: "STA $3FFF reaches PPUDATA through the last mirror",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x2A, PC: 0x8000},
				PPU: ppu.PPU{V: 0x3F01, A12: true},
			},
			program: []uint8{0x8D, 0xFF, 0x3F}, // STA $3FFF
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Palette[1] = 0x2A
				c.PPU.V = 0x3F02
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $3FFC & 7 = 4, address bit 2 alone. The cartridge holds $FF at
			// $3FFC, so a read passed on to it loads the wrong value.
			name: "LDA $3FFC reads OAMDATA through a mirror",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{OAMAddress: 0x10, OAM: [256]byte{0x10: 0x5A}},
			},
			cart:    map[uint16]uint8{0x3FFC: 0xFF},
			program: []uint8{0xAD, 0xFC, 0x3F}, // LDA $3FFC
			want: func(c *nes.Console) {
				c.CPU.A = 0x5A
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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

func TestNMI(t *testing.T) {
	tests := []consoleStepTest{
		{
			// NOP's 6 Dots run Scanline 241 Dot 1, which sets vblank, and Ctrl
			// bit 7 enables NMI, so the PPU's NMI output rises during the
			// catch-up.
			name: "sets CPU.NMI when vblank starts with NMI enabled",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 241, Ctrl: 0x80},
			},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.CPU.NMI = true
				c.Cycles = 2
				c.APU.FrameCycle = 2
				c.PPU.VBlank = true
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
		{
			// The same vblank start, but Ctrl bit 7 is clear (the other bits
			// are set, so a check of the wrong bit fails), so the NMI output
			// stays low.
			name: "leaves CPU.NMI clear when vblank starts with NMI disabled",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 241, Ctrl: 0x7F},
			},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2
				c.APU.FrameCycle = 2
				c.PPU.VBlank = true
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
		{
			// Vblank is already set and NMI disabled, so the output is low
			// until the STA sets Ctrl bit 7. Scanline 250 is mid-vblank, so
			// the 12 Dots change no PPU flag: only the write raises it.
			name: "sets CPU.NMI when a $2000 write enables NMI during vblank",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x80, PC: 0x8000},
				PPU: ppu.PPU{Scanline: 250, VBlank: true},
			},
			program: []uint8{0x8D, 0x00, 0x20}, // STA $2000
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.CPU.NMI = true
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Ctrl = 0x80
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// The output is already high when Step begins: vblank set, NMI
			// enabled, and CPU.NMI clear as the CPU leaves it after taking
			// the interrupt. Mid-vblank, nothing changes, so there's no edge.
			name: "doesn't set CPU.NMI while the output stays high",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 250, VBlank: true, Ctrl: 0x80},
			},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2
				c.APU.FrameCycle = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
		{
			// NOP's 6 Dots run Scanline 261 Dot 1, which clears vblank, with
			// NMI enabled throughout: the output falls, which is not an edge
			// that sets NMI.
			name: "doesn't set CPU.NMI when vblank ends with NMI enabled",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 261, VBlank: true, Ctrl: 0x80},
			},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2
				c.APU.FrameCycle = 2
				c.PPU.VBlank = false
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}

func TestPPUCartridge(t *testing.T) {
	tests := []consoleStepTest{
		{
			// A $2007 read returns the buffer and refills it from V, which
			// points into CHR, so the refill comes from the cartridge. Both
			// bytes are non-zero and differ, so a refill that reads 0 or
			// skips the cartridge fails.
			name: "LDA $2007 reads CHR from the cartridge",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{V: 0x0123, ReadBuffer: 0x11},
			},
			chr:     map[uint16]uint8{0x0123: 0x5C},
			program: []uint8{0xAD, 0x07, 0x20}, // LDA $2007
			want: func(c *nes.Console) {
				c.CPU.A = 0x11
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.ReadBuffer = 0x5C
				c.PPU.V = 0x0124
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// V points into CHR, so the byte goes to the cartridge, at the
			// PPU address, and nowhere in the PPU.
			name: "STA $2007 writes CHR to the cartridge",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x77, PC: 0x8000},
				PPU: ppu.PPU{V: 0x0456},
			},
			program: []uint8{0x8D, 0x07, 0x20}, // STA $2007
			wantCHR: map[uint16]uint8{0x0456: 0x77},
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.V = 0x0457
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Vertical shares $2000's nametable with $2800, so the write
			// lands in Nametables[0]; Horizontal would put it at $400.
			name: "follows the cartridge's Vertical mirroring",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x31, PC: 0x8000},
				PPU: ppu.PPU{V: 0x2800},
			},
			mirroring: cartridge.Vertical,
			program:   []uint8{0x8D, 0x07, 0x20}, // STA $2007
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Nametables[0] = 0x31
				c.PPU.V = 0x2801
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Horizontal shares $2000's nametable with $2400, so the write
			// lands in Nametables[0]; Vertical would put it at $400. A
			// different byte from the Vertical row, so a hard-coded layout
			// fails one of the two.
			name: "follows the cartridge's Horizontal mirroring",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x32, PC: 0x8000},
				PPU: ppu.PPU{V: 0x2400},
			},
			mirroring: cartridge.Horizontal,
			program:   []uint8{0x8D, 0x07, 0x20}, // STA $2007
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Nametables[0] = 0x32
				c.PPU.V = 0x2401
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// W is set and T holds the high byte $10, so this second $2006
			// write makes V $1023, raising A12 (V bit 12) from 0. The report
			// comes during the instruction, before the catch-up, so it
			// carries the starting Dots, 1000.
			name: "passes the A12 report on to the cartridge",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x23, PC: 0x8000},
				PPU: ppu.PPU{W: true, T: 0x1000, Dots: 1000},
			},
			program: []uint8{0x8D, 0x06, 0x20}, // STA $2006
			wantA12: []a12Report{{high: true, dots: 1000}},
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.W = false
				c.PPU.T, c.PPU.V = 0x1023, 0x1023
				c.PPU.A12 = true
				c.PPU.Dot, c.PPU.Dots = 12, 1012
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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

func TestOAMDMA(t *testing.T) {
	tests := []consoleStepTest{
		{
			// The STA's 4 cycles bring Cycles to 104, even, so the stall is
			// 513 cycles: 517 in all, which is 1551 Dots, 4 Scanlines of 341
			// and 187 Dots more. Page $02 and OAM are both zero, so the copy
			// changes nothing here. Cycles starts non-zero, so a stall that
			// sets Cycles instead of adding fails.
			name:    "stalls 513 cycles when the DMA starts on an even cycle",
			start:   nes.Console{CPU: cpu.CPU{A: 0x02, PC: 0x8000}, Cycles: 100},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 100 + 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// STA $4000,X takes 5 cycles, so Cycles goes from 100 to 105:
			// the DMA starts on an odd cycle and the stall is 514. A parity
			// read before the instruction's cycles are added sees 100, even,
			// and stalls 513. 519 cycles is 1557 Dots: Scanline 4 Dot 193.
			name:    "stalls 514 cycles when the DMA starts on an odd cycle",
			start:   nes.Console{CPU: cpu.CPU{A: 0x02, X: 0x14, PC: 0x8000}, Cycles: 100},
			program: []uint8{0x9D, 0x00, 0x40}, // STA $4000,X
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 100 + 5 + 514
				c.APU.FrameCycle = 519
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 193, 1557
				// 519 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 90, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 337
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 5 + 514,
		},
		{
			// Vblank starts at Scanline 241 Dot 1, 342 Dots away. The STA's
			// own 12 Dots don't reach it; the stall's do, so the NMI output
			// rises only if the stall's Dots run before the edge check.
			name: "sets CPU.NMI when vblank starts during the stall",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				PPU: ppu.PPU{Scanline: 240, Ctrl: 0x80},
			},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.CPU.NMI = true
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.VBlank = true
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 244, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// The page's first and last bytes land at OAM's first and last,
			// so a copy that stops short or starts late misses one. OAMAddress
			// starts at 0 and 256 writes bring it back round to 0.
			name: "copies page $02 of RAM into OAM",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				RAM: [0x800]uint8{0x0200: 0x11, 0x02FF: 0x22},
			},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.OAM[0x00] = 0x11
				c.PPU.OAM[0xFF] = 0x22
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// The source page is in the cartridge's space. RAM holds other
			// bytes at $C000 & $07FF and $C0FF & $07FF, so a copy that reads
			// RAM through the mirror mask instead of the bus copies those.
			name: "copies a cartridge page through the bus",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xC0, PC: 0x8000},
				RAM: [0x800]uint8{0x0000: 0x99, 0x00FF: 0x98},
			},
			cart:    map[uint16]uint8{0xC000: 0x33, 0xC0FF: 0x44},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.OAM[0x00] = 0x33
				c.PPU.OAM[0xFF] = 0x44
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// OAMAddress starts at $FD, so the page's byte $00 lands at
			// OAM[$FD], byte $03 wraps round to OAM[$00] and byte $FF lands
			// at OAM[$FC]. A copy that starts at OAM[$00] puts all three
			// elsewhere. 256 writes bring OAMAddress back to $FD, so one that
			// resets it to 0 fails too. None of the three is an attribute
			// byte.
			name: "starts at OAMAddress and wraps past $FF, leaving OAMAddress where it started",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				PPU: ppu.PPU{OAMAddress: 0xFD},
				RAM: [0x800]uint8{0x0200: 0x51, 0x0203: 0x52, 0x02FF: 0x53},
			},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.OAM[0xFD] = 0x51
				c.PPU.OAM[0x00] = 0x52
				c.PPU.OAM[0xFC] = 0x53
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// Byte $02 of a sprite is its attribute byte, which has no
			// memory for bits 2-4: $FF arrives as $E3, as a $2004 write
			// stores it. A copy straight into OAM keeps $FF.
			name: "attribute bytes lose bits 2-4, as through $2004",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				RAM: [0x800]uint8{0x0202: 0xFF},
			},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.OAM[0x02] = 0xE3
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// $0A00-$0AFF mirrors work RAM's $0200-$02FF ($0A00 & $07FF =
			// $0200), as the CPU's own reads do. The cartridge holds other
			// bytes at $0A00 and $0AFF, so a copy that sends the page there
			// fails.
			name: "copies a mirrored RAM page",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x0A, PC: 0x8000},
				RAM: [0x800]uint8{0x0200: 0x61, 0x02FF: 0x62},
			},
			cart:    map[uint16]uint8{0x0A00: 0x99, 0x0AFF: 0x98},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.OAM[0x00] = 0x61
				c.PPU.OAM[0xFF] = 0x62
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
		{
			// The STA's 4 cycles and the 513-cycle stall take FrameCycle from
			// 14400 to 14917, through the half-frame step at 14913, which
			// clocks pulse 1 down. Advancing the APU by the STA's 4 cycles
			// alone stops at 14404, before the step.
			name: "advances the APU through the stall",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				APU: apu.APU{
					FrameCycle:   14400,
					Pulse1Length: apu.LengthCounter{Enabled: true, Count: 5},
				},
			},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 187, 1551
				c.APU.FrameCycle = 14917
				c.APU.Pulse1Length.Count = 4
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}

func TestDMCDMA(t *testing.T) {
	tests := []consoleStepTest{
		{
			// The buffer is empty with bytes remaining, so the reader fetches
			// $C000 on the NOP's first cycle. The fetch stalls the CPU 4
			// cycles, so the Step takes 2 + 4 = 6: Cycles, the PPU's 18 Dots,
			// the frame counter and the DMC timer all run through the stall.
			// Timer 100 doesn't reach 0, so the output unit isn't clocked
			// and BitsRemaining keeps its 5.
			name: "a fetch on a NOP's first cycle reads the cartridge byte at Address and stalls 4 cycles",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{Address: 0xC000, BytesRemaining: 3, Timer: 100, BitsRemaining: 5}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2 + 4
				c.APU.FrameCycle = 6
				c.PPU.Dot, c.PPU.Dots = 18, 18
				c.APU.DMC.Buffer, c.APU.DMC.BufferFull = 0x5A, true
				c.APU.DMC.Address = 0xC001
				c.APU.DMC.BytesRemaining = 2
				c.APU.DMC.Timer = 100 - 6
			},
			cycles: 2 + 4,
		},
		{
			// Timer 1 counts to 0 on the NOP's first cycle and clocks the
			// output unit on its second, its last. BitsRemaining 0 starts an
			// output cycle, which takes $11 from the buffer, and the reader
			// refills it on the same cycle, so the fetch falls inside the
			// instruction and stalls this Step. The clock reloads Timer with
			// rate $F's 54 - 1, and the 4 stall cycles count it down to 49.
			name: "a fetch on the NOP's last cycle still stalls this Step",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{
					Rate:    0xF,
					Address: 0xC000, BytesRemaining: 3,
					Buffer: 0x11, BufferFull: true,
					Timer: 1, BitsRemaining: 0,
				}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2 + 4
				c.APU.FrameCycle = 6
				c.PPU.Dot, c.PPU.Dots = 18, 18
				c.APU.DMC.Buffer = 0x5A
				c.APU.DMC.Address = 0xC001
				c.APU.DMC.BytesRemaining = 2
				c.APU.DMC.Timer = 53 - 4
				c.APU.DMC.BitsRemaining = 7
				c.APU.DMC.ShiftRegister, c.APU.DMC.Sounding = 0x11, true
			},
			cycles: 2 + 4,
		},
		{
			// Timer 2 reaches 0 on the NOP's last cycle and clocks only on
			// the cycle after, so the buffer keeps $11 for the next Step and
			// nothing stalls.
			name: "a fetch due one cycle after the NOP doesn't stall, leaving the full buffer for the next Step",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{
					Rate:    0xF,
					Address: 0xC000, BytesRemaining: 3,
					Buffer: 0x11, BufferFull: true,
					Timer: 2, BitsRemaining: 0,
				}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2
				c.APU.FrameCycle = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.DMC.Timer = 0
			},
			cycles: 2,
		},
		{
			// The $4015 write starts a 1-byte sample at $C000 + $01*64 =
			// $C040 before the catch-up, so the empty buffer is filled on the
			// STA's first cycle and the fetch stalls the same Step: 4 + 4.
			// Timer 100 doesn't reach 0.
			name: "STA $4015 starting a 1-byte sample with an empty buffer fetches and stalls in the same Step",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x10, PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{SampleAddress: 0x01, SampleLength: 0x00, Timer: 100, BitsRemaining: 5}},
			},
			cart:    map[uint16]uint8{0xC040: 0xA7},
			program: []uint8{0x8D, 0x15, 0x40}, // STA $4015
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 4
				c.APU.FrameCycle = 8
				c.PPU.Dot, c.PPU.Dots = 24, 24
				c.APU.DMC.Buffer, c.APU.DMC.BufferFull = 0xA7, true
				c.APU.DMC.Address = 0xC041
				c.APU.DMC.Timer = 100 - 8
			},
			cycles: 4 + 4,
		},
		{
			// The STA's 4 cycles leave Cycles even, so the OAM DMA stalls
			// 513. Timer 299 clocks the output unit on cycle 300, inside
			// that stall, which takes $11 and refills the buffer. Rate $0
			// reloads Timer with 428 - 1, and the 221 cycles left of the
			// 521 count it down to 206. 521 cycles is 1563 Dots, 4
			// Scanlines of 341 and 199 Dots more. Page $02 and OAM are both
			// zero, so the copy changes nothing.
			name: "a fetch during an OAM DMA's stall adds 4 cycles",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{
					Address: 0xC000, BytesRemaining: 3,
					Buffer: 0x11, BufferFull: true,
					Timer: 299, BitsRemaining: 0,
				}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513 + 4
				c.APU.FrameCycle = 521
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 199, 1563
				c.APU.DMC.Buffer = 0x5A
				c.APU.DMC.Address = 0xC001
				c.APU.DMC.BytesRemaining = 2
				c.APU.DMC.Timer = 427 - 221
				c.APU.DMC.BitsRemaining = 7
				c.APU.DMC.ShiftRegister, c.APU.DMC.Sounding = 0x11, true
			},
			cycles: 4 + 513 + 4,
		},
		{
			// Rate $F clocks the output unit every 54 cycles, so an output
			// cycle takes 8 * 54 = 432. Timer 9 clocks on cycle 10, which
			// takes $11 and fetches $C000; the output cycle that starts on
			// cycle 442 takes $5A and fetches $C001. Both land inside the
			// STA's 4 cycles and the 513 stall, so the Step stalls 8: 525
			// cycles. The last clock is on cycle 496, BitsRemaining 7 to 6,
			// and the 29 cycles after it count Timer from 53 to 24. That clock
			// plays $5A's bit 0, leaving $2D. Level is back at 0: $11 takes it
			// to 2 twice, each time followed by a 0 bit, and $5A's 0 bit can't
			// lower it. 525
			// cycles is 1575 Dots, 4 Scanlines of 341 and 211 Dots more.
			name: "an OAM DMA spanning two fetches at rate $F adds 8 cycles",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{
					Rate:    0xF,
					Address: 0xC000, BytesRemaining: 3,
					Buffer: 0x11, BufferFull: true,
					Timer: 9, BitsRemaining: 0,
				}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A, 0xC001: 0x6B},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513 + 8
				c.APU.FrameCycle = 525
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 4, 211, 1575
				c.APU.DMC.Buffer = 0x6B
				c.APU.DMC.Address = 0xC002
				c.APU.DMC.BytesRemaining = 1
				c.APU.DMC.Timer = 53 - 29
				c.APU.DMC.BitsRemaining = 6
				c.APU.DMC.ShiftRegister, c.APU.DMC.Sounding = 0x2D, true
			},
			cycles: 4 + 513 + 8,
		},
		{
			// The empty buffer is filled from $C000 on the NOP's first
			// cycle, and Timer 2 clocks the output unit on cycle 3, the
			// first of that fetch's stall. BitsRemaining 0 starts an output
			// cycle, which takes $5A, and the reader fetches $C001, the last
			// byte, on the same cycle: a second stall, so 2 + 4 + 4. The
			// clock reloads Timer with 53, and the 7 cycles after it count
			// it to 46.
			name: "a fetch during another fetch's stall adds its own 4 cycles",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{DMC: apu.DMC{
					Rate:    0xF,
					Address: 0xC000, BytesRemaining: 2,
					Timer: 2, BitsRemaining: 0,
				}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A, 0xC001: 0x6B},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2 + 4 + 4
				c.APU.FrameCycle = 10
				c.PPU.Dot, c.PPU.Dots = 30, 30
				c.APU.DMC.Buffer, c.APU.DMC.BufferFull = 0x6B, true
				c.APU.DMC.Address = 0xC002
				c.APU.DMC.BytesRemaining = 0
				c.APU.DMC.Timer = 53 - 7
				c.APU.DMC.BitsRemaining = 7
				c.APU.DMC.ShiftRegister, c.APU.DMC.Sounding = 0x5A, true
			},
			cycles: 2 + 4 + 4,
		},
		{
			// Vblank starts at Scanline 241 Dot 1, 12 Dots away. The NOP's
			// own 6 Dots don't reach it; the stall's 12 do, so the NMI
			// output rises only if the stall's Dots run before the edge
			// check. 18 Dots from Dot 330 is Scanline 241 Dot 7.
			name: "sets CPU.NMI when vblank starts during the fetch's stall",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 240, Dot: 330, Ctrl: 0x80},
				APU: apu.APU{DMC: apu.DMC{Address: 0xC000, BytesRemaining: 3, Timer: 100, BitsRemaining: 5}},
			},
			cart:    map[uint16]uint8{0xC000: 0x5A},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.CPU.NMI = true
				c.Cycles = 2 + 4
				c.APU.FrameCycle = 6
				c.PPU.VBlank = true
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 241, 7, 18
				c.APU.DMC.Buffer, c.APU.DMC.BufferFull = 0x5A, true
				c.APU.DMC.Address = 0xC001
				c.APU.DMC.BytesRemaining = 2
				c.APU.DMC.Timer = 100 - 6
			},
			cycles: 2 + 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}

func TestConsoleObserver(t *testing.T) {
	tests := []consoleStepTest{
		{
			// The write is reported where the instruction starts, Scanline 10
			// Dot 20, not after the PPU catches up 12 Dots (ADR 0002). It is
			// a first $2005 write: coarse X 15 to T and fine X 5 to X.
			name: "STA $2005 reports the write at the Scanline and Dot the instruction starts at",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x7D, PC: 0x8000},
				PPU: ppu.PPU{Scanline: 10, Dot: 20},
			},
			program:    []uint8{0x8D, 0x05, 0x20}, // STA $2005
			wantWrites: []ppuWrite{{ppu.ScrollRegister, 0x7D, 10, 20}},
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.W = true
				c.PPU.T, c.PPU.X = 0x000F, 5
				c.PPU.Dot, c.PPU.Dots = 32, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// The copy runs during the STA, before the catch-up, so all 256
			// writes report its start, Scanline 10 Dot 20. 1551 Dots then
			// bring the PPU to Scanline 14 Dot 207. The page's first and
			// last bytes are the first and last reported, so a copy that
			// starts late or stops short fails.
			name: "OAM DMA reports 256 $2004 writes at the STA's start position, page $02's bytes in order",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x02, PC: 0x8000},
				PPU: ppu.PPU{Scanline: 10, Dot: 20},
				RAM: [0x800]uint8{0x0200: 0x11, 0x02FF: 0x22},
			},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			wantWrites: func() []ppuWrite {
				writes := make([]ppuWrite, 256)
				for i := range writes {
					writes[i] = ppuWrite{ppu.OAMDataRegister, 0x00, 10, 20}
				}
				writes[0x00].v = 0x11
				writes[0xFF].v = 0x22
				return writes
			}(),
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4 + 513
				c.APU.FrameCycle = 517
				c.PPU.OAM[0x00] = 0x11
				c.PPU.OAM[0xFF] = 0x22
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots = 14, 207, 1551
				// 517 cycles clock the DMC timer 2 times, every 428 from the first: Timer 427 - 88, BitsRemaining 7 - 1 mod 8
				c.APU.DMC.Timer = 339
				c.APU.DMC.BitsRemaining = 6
			},
			cycles: 4 + 513,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkConsoleStep(t, tt)
		})
	}
}

func TestAPURegisters(t *testing.T) {
	tests := []consoleStepTest{
		{
			// $4000 is the APU's first register, offset 0. Bit 5 of A is
			// pulse 1's halt bit; a write dropped, or passed on to the
			// cartridge, leaves Halt clear.
			name:    "STA $4000 sets pulse 1's Halt",
			start:   nes.Console{CPU: cpu.CPU{A: 0x20, PC: 0x8000}},
			program: []uint8{0x8D, 0x00, 0x40}, // STA $4000
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.APU.Pulse1Length.Halt = true
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $400F is the last channel register, offset $0F. Index 1 (A's
			// bits 7-3) loads 254 from the length table.
			name: "STA $400F loads noise's length counter",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x08, PC: 0x8000},
				APU: apu.APU{NoiseLength: apu.LengthCounter{Enabled: true}},
			},
			program: []uint8{0x8D, 0x0F, 0x40}, // STA $400F
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.APU.NoiseLength.Count = 254
				c.APU.NoiseEnvelope.Start = true
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// A is $0A: bits 1 and 3 enable pulse 2 and noise, and bits 0 and
			// 2, clear, disable pulse 1 and the triangle, which start enabled
			// with counts that disabling zeroes.
			name: "STA $4015 enables and disables the length counters",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x0A, PC: 0x8000},
				APU: apu.APU{
					Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
					TriangleLength: apu.LengthCounter{Enabled: true, Count: 30},
				},
			},
			program: []uint8{0x8D, 0x15, 0x40}, // STA $4015
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.APU.Pulse1Length = apu.LengthCounter{}
				c.APU.Pulse2Length.Enabled = true
				c.APU.TriangleLength = apu.LengthCounter{}
				c.APU.NoiseLength.Enabled = true
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// The write sets FrameCounter $C0, clears FrameIRQ (bit 6, the
			// inhibit) and starts the 3-cycle delay. The STA's 4 cycles then
			// run 101, 102, the restart into 5-step mode (bit 7) at 0, and 1.
			// Catching up before the write leaves FrameCycle at 104 with the
			// restart still pending.
			name: "STA $4017 writes the frame counter before the catch-up",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xC0, PC: 0x8000},
				APU: apu.APU{FrameCycle: 100, FrameIRQ: true},
			},
			program: []uint8{0x8D, 0x17, 0x40}, // STA $4017
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCounter = 0xC0
				c.APU.FiveStep = true
				c.APU.FrameCycle = 1
				c.APU.FrameIRQ = false
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $49 is the frame IRQ flag (bit 6) and the non-zero counts of
			// pulse 1 (bit 0) and noise (bit 3). A starts at $FF and the
			// cartridge holds $FF at $4015, so a read that returns 0, or one
			// passed on to the cartridge, fails.
			name: "LDA $4015 reads the status and clears the frame IRQ flag",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				APU: apu.APU{
					FrameIRQ:     true,
					Pulse1Length: apu.LengthCounter{Enabled: true, Count: 5},
					NoiseLength:  apu.LengthCounter{Enabled: true, Count: 1},
				},
			},
			cart:    map[uint16]uint8{0x4015: 0xFF},
			program: []uint8{0xAD, 0x15, 0x40}, // LDA $4015
			want: func(c *nes.Console) {
				c.CPU.A = 0x49
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.APU.FrameIRQ = false
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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

func TestIRQ(t *testing.T) {
	tests := []consoleStepTest{
		{
			// The NOP's 2 cycles run FrameCycle 29828 and 29829, where the
			// 4-step sequence sets the frame IRQ flag. CPU.IRQ starts clear,
			// so the CPU takes no interrupt at the start of this Step.
			name: "sets CPU.IRQ when the frame IRQ flag is set during the catch-up",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{FrameCycle: 29827},
			},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.CPU.IRQ = true
				c.Cycles = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.FrameCycle = 29829
				c.APU.FrameIRQ = true
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
		{
			// The flag was set before this Step and nothing clears it, so
			// the line is high throughout: CPU.IRQ is a level, not a latch
			// set on the flag's rising edge. CPU.IRQ starts clear, so only
			// a line that follows the level sets it, and the NOP's 2 cycles
			// from FrameCycle 100 set nothing new.
			name: "sets CPU.IRQ while the flag stays set, not only when it rises",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{FrameCycle: 100, FrameIRQ: true},
			},
			program: []uint8{0xEA}, // NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.CPU.IRQ = true
				c.Cycles = 2
				c.PPU.Dot, c.PPU.Dots = 6, 6
				c.APU.FrameCycle = 102
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 2,
		},
		{
			// The line starts high with the flag. I is set, so the CPU runs
			// the LDA instead of taking the IRQ, and the read clears the flag.
			// A line that is only ever raised stays high.
			name: "clears CPU.IRQ when a $4015 read clears the flag",
			start: nes.Console{
				CPU: cpu.CPU{P: cpu.FlagI, PC: 0x8000, IRQ: true},
				APU: apu.APU{FrameIRQ: true},
			},
			program: []uint8{0xAD, 0x15, 0x40}, // LDA $4015
			want: func(c *nes.Console) {
				c.CPU.A = 0x40
				c.CPU.PC = 0x8003
				c.CPU.IRQ = false
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.APU.FrameIRQ = false
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
			// The stub's first byte; $3FFF, one below, is the PPU's. A starts
			// at $FF and the cartridge holds $FF at $4000, so a read passed on
			// to the cartridge, or no load at all, leaves A at $FF.
			name:    "LDA $4000 reads 0",
			start:   nes.Console{CPU: cpu.CPU{A: 0xFF, PC: 0x8000}},
			cart:    map[uint16]uint8{0x4000: 0xFF},
			program: []uint8{0xAD, 0x00, 0x40}, // LDA $4000
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		// One Step per store, so this row is two entries. $4018-$401F come
		// after the APU's last register, $4017. RAM, the PPU, the APU and
		// the cartridge must all stay unchanged: a write masked into RAM
		// would land in RAM[$18] or RAM[$1F], and one masked into the PPU's
		// registers in $2000 (PPUCTRL) or $2007 (PPUDATA, which with V at 0
		// writes CHR to the cartridge).
		{
			name:    "STA $4018 and STA $401F write nowhere ($4018)",
			start:   nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program: []uint8{0x8D, 0x18, 0x40}, // STA $4018
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			name:    "STA $4018 and STA $401F write nowhere ($401F)",
			start:   nes.Console{CPU: cpu.CPU{A: 0x42, PC: 0x8000}},
			program: []uint8{0x8D, 0x1F, 0x40}, // STA $401F
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
				c.APU.FrameCycle = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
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
			name: "returns 0 for $4000-$401F ($4000)",
			cart: map[uint16]uint8{0x4000: 0xFF},
			addr: 0x4000,
			want: 0x00,
		},
		{
			name: "returns 0 for $4000-$401F ($401F)",
			cart: map[uint16]uint8{0x401F: 0xFF},
			addr: 0x401F,
			want: 0x00,
		},
		{
			// A $4015 read through the bus returns $40 and clears the frame
			// IRQ flag. Peek must do neither: the flag starts set, and the
			// Console is checked unchanged.
			name:  "returns 0 for $4015 and leaves the frame IRQ flag set",
			start: nes.Console{APU: apu.APU{FrameIRQ: true}},
			cart:  map[uint16]uint8{0x4015: 0xFF},
			addr:  0x4015,
			want:  0x00,
		},
		{
			// A $2002 read through the bus returns $80 and clears vblank and
			// W. Peek must do neither: both start set, and the Console is
			// checked unchanged.
			name:  "returns 0 for $2002 and leaves vblank and W set",
			start: nes.Console{PPU: ppu.PPU{VBlank: true, W: true}},
			cart:  map[uint16]uint8{0x2002: 0xFF},
			addr:  0x2002,
			want:  0x00,
		},
		{
			// A $2007 read through the bus returns the buffer ($11), refills
			// it from V ($66 in the nametable) and moves V on. Peek must do
			// none of these.
			name: "returns 0 for $2007 and leaves V and the read buffer unchanged",
			start: nes.Console{PPU: ppu.PPU{
				V:          0x2005,
				ReadBuffer: 0x11,
				Nametables: [2048]byte{0x0005: 0x66},
			}},
			addr: 0x2007,
			want: 0x00,
		},
		{
			// A $4016 read through the bus returns D0, 1 here, and shifts
			// port 1's register to $D4. Peek must do neither: the Console is
			// checked unchanged, and the cartridge holds $FF at $4016.
			name: "returns 0 for $4016 and leaves the shift register unchanged",
			start: nes.Console{Controllers: [2]nes.Controller{
				{Connected: true, Buttons: nes.ButtonA | nes.ButtonStart | nes.ButtonDown | nes.ButtonRight, Shift: 0xA9},
			}},
			cart: map[uint16]uint8{0x4016: 0xFF},
			addr: 0x4016,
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
				CPU:         cpu.CPU{SP: 0xFD, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles:      7,
				PPU:         ppu.PPU{Dot: 21, Dots: 21},
				APU:         apu.APU{FrameCycle: 6, Noise: apu.Noise{ShiftRegister: 0x0800}, DMC: apu.DMC{Timer: 412, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: 16 cycles, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
			},
		},
		{
			// Power-on writes $00 to $4017 9 cycles before the first
			// instruction: the 7 reset cycles and 2 before them, which only
			// the APU runs, so Cycles and the PPU stay as nestest has them.
			// The restart comes 3 cycles after the write, leaving 6. A zero
			// APU never powered on runs to 7; one with no extra cycles
			// stops at 4.
			name: "powers on the APU 9 cycles before the first instruction",
			cart: map[uint16]uint8{0xFFFC: 0x23, 0xFFFD: 0x81},
			want: nes.Console{
				CPU:         cpu.CPU{SP: 0xFD, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles:      7,
				PPU:         ppu.PPU{Dot: 21, Dots: 21},
				APU:         apu.APU{FrameCycle: 6, Noise: apu.Noise{ShiftRegister: 0x0800}, DMC: apu.DMC{Timer: 412, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: 16 cycles, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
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
				CPU:         cpu.CPU{SP: 0xFD, P: cpu.FlagU | cpu.FlagI, PC: 0x8125},
				RAM:         [0x800]uint8{0x0005: 0x01},
				Cycles:      7 + 5,
				PPU:         ppu.PPU{Dot: 36, Dots: 36},
				APU:         apu.APU{FrameCycle: 11, Noise: apu.Noise{Timer: 3, ShiftRegister: 0x0200}, DMC: apu.DMC{Timer: 407, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: 21 cycles, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
			},
		},
		{
			// Port 1 has a controller plugged in at power-on, and port 2 is
			// empty, as on the routes. A zero Console has both empty, so a New
			// that connects nothing leaves every read of $4016 at 0, and one
			// that connects both lets $4017 read port 2.
			name: "connects port 1 only",
			cart: map[uint16]uint8{0xFFFC: 0x23, 0xFFFD: 0x81},
			want: nes.Console{
				CPU:         cpu.CPU{SP: 0xFD, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles:      7,
				PPU:         ppu.PPU{Dot: 21, Dots: 21},
				APU:         apu.APU{FrameCycle: 6, Noise: apu.Noise{ShiftRegister: 0x0800}, DMC: apu.DMC{Timer: 412, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: 16 cycles, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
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

			// New runs the APU 9 cycles more than it counts in Cycles.
			aputest.IdleChannels(&tt.want.APU, int(tt.want.Cycles)+9)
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
				CPU:         cpu.CPU{SP: 0xED, P: cpu.FlagC | cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles:      1007,
				PPU:         ppu.PPU{Dot: 42, Dots: 42},
				APU:         apu.APU{FrameCycle: 6, Noise: apu.Noise{ShiftRegister: 0x0080}, DMC: apu.DMC{Timer: 396, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: New's 16 cycles and Reset's 16, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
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
				CPU:         cpu.CPU{A: 0x11, X: 0x22, Y: 0x33, SP: 0xFA, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				RAM:         [0x800]uint8{0x0005: 0x42},
				Cycles:      7 + 7,
				PPU:         ppu.PPU{Dot: 42, Dots: 42},
				APU:         apu.APU{FrameCycle: 6, Noise: apu.Noise{ShiftRegister: 0x0080}, DMC: apu.DMC{Timer: 396, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: New's 16 cycles and Reset's 16, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
			},
		},
		{
			// Reset writes $4017's last value, $80, again 9 cycles before the
			// first instruction, as power-on does. The 5-step sequence runs
			// 20001 and 20002, restarts in 5-step mode 3 cycles after the
			// write, then runs 6 more. A $00 written instead restarts in
			// 4-step mode; a Reset that skips the APU leaves FrameCycle at
			// 20007. The $00 write to $4015 disables pulse 1, zeroing its
			// count, and keeps its Halt bit.
			name: "resets the APU 9 cycles before the first instruction",
			setup: func(c *nes.Console) {
				c.APU = apu.APU{
					FrameCounter: 0x80,
					FiveStep:     true,
					FrameCycle:   20000,
					Pulse1Length: apu.LengthCounter{Enabled: true, Halt: true, Count: 10},
				}
			},
			want: nes.Console{
				CPU:    cpu.CPU{SP: 0xFA, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles: 7 + 7,
				PPU:    ppu.PPU{Dot: 42, Dots: 42},
				APU: apu.APU{
					FrameCounter: 0x80,
					FiveStep:     true,
					FrameCycle:   6,
					Pulse1Length: apu.LengthCounter{Halt: true},
					// The 5-step restart is a quarter-frame clock, and Halt loops the envelope from 0.
					Pulse1Envelope: apu.Envelope{Decay: 15},
					DMC:            apu.DMC{Timer: 412, BitsRemaining: 7}, // setup's zero DMC runs Reset's 16 cycles, one clock
				},
				Controllers: [2]nes.Controller{{Connected: true}},
			},
		},
		{
			// The frame IRQ flag and the line start set. Reset clears the
			// flag, so the line the CPU starts running with must be low too;
			// a line last copied while the flag was still set stays high.
			name: "clears CPU.IRQ with the frame IRQ flag",
			setup: func(c *nes.Console) {
				c.CPU.IRQ = true
				c.APU.FrameCycle = 100
				c.APU.FrameIRQ = true
			},
			want: nes.Console{
				CPU:         cpu.CPU{SP: 0xFA, P: cpu.FlagU | cpu.FlagI, PC: 0x8123},
				Cycles:      7 + 7,
				PPU:         ppu.PPU{Dot: 42, Dots: 42},
				APU:         apu.APU{FrameCycle: 6, Noise: apu.Noise{ShiftRegister: 0x0080}, DMC: apu.DMC{Timer: 396, BitsRemaining: 7}}, // noise: a clock every 4 cycles; DMC: New's 16 cycles and Reset's 16, one clock
				Controllers: [2]nes.Controller{{Connected: true}},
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

			aputest.IdleChannels(&tt.want.APU, 32) // New's 16 cycles and Reset's 16
			if d := stateDiff(*c, tt.want); d != "" {
				t.Errorf("Console mismatch:\n%s", d)
			}
			if cart.prg != wantPRG {
				t.Errorf("cartridge PRG mismatch:\n%s", memDiff(cart.prg[:], wantPRG[:]))
			}
		})
	}
}

func TestCollectAudio(t *testing.T) {
	// Period 0 and two running counters move the triangle a step every cycle:
	// 15, 14, 13 and so on.
	steppingTriangle := apu.APU{
		TriangleLength: apu.LengthCounter{Enabled: true, Count: 10},
		TriangleLinear: apu.LinearCounter{Count: 10},
	}

	tests := []collectAudioTest{
		{
			// An entry taken before its cycle runs gives 15, 14; both taken
			// after the whole instruction give 13, 13.
			name:    "a NOP appends 2 entries, each the levels after its own cycle",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, APU: steppingTriangle},
			program: []uint8{0xEA}, // NOP
			want:    []apu.Outputs{{Triangle: 14}, {Triangle: 13}},
		},
		{
			// Every channel has a level of its own, so a channel left out or
			// put in another's field fails. The pulses are on a high step of
			// duty 0, and bit 0 of noise's shift register is clear, so all
			// three give their constant volumes. No timer runs out.
			name: "an entry holds all five channels, each in its own field",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{
					Pulse1Length:   apu.LengthCounter{Enabled: true, Count: 10},
					Pulse1Envelope: apu.Envelope{ConstantVolume: true, Period: 3},
					Pulse1:         apu.Pulse{Period: 0x200, Timer: 100, Step: 1},
					Pulse2Length:   apu.LengthCounter{Enabled: true, Count: 10},
					Pulse2Envelope: apu.Envelope{ConstantVolume: true, Period: 7},
					Pulse2:         apu.Pulse{Period: 0x200, Timer: 100, Step: 1},
					Triangle:       apu.Triangle{Timer: 100, Step: 5},
					NoiseLength:    apu.LengthCounter{Enabled: true, Count: 10},
					NoiseEnvelope:  apu.Envelope{ConstantVolume: true, Period: 12},
					Noise:          apu.Noise{Timer: 100, ShiftRegister: 0x0800},
					DMC:            apu.DMC{Timer: 100, Level: 90},
				},
			},
			program: []uint8{0xEA}, // NOP
			want: []apu.Outputs{
				{Pulse1: 3, Pulse2: 7, Triangle: 10, Noise: 12, DMC: 90},
				{Pulse1: 3, Pulse2: 7, Triangle: 10, Noise: 12, DMC: 90},
			},
		},
		{
			// The APU catches up after the instruction, so the write is
			// heard from the instruction's first cycle, not its last
			// (ADR 0002).
			name: "STA $4011 shows the new DMC level in all 4 of its entries",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x40, PC: 0x8000},
				APU: apu.APU{
					TriangleLength: apu.LengthCounter{Enabled: true, Count: 10},
					TriangleLinear: apu.LinearCounter{Count: 10},
					DMC:            apu.DMC{Level: 10},
				},
			},
			program: []uint8{0x8D, 0x11, 0x40}, // STA $4011
			want: []apu.Outputs{
				{Triangle: 14, DMC: 0x40},
				{Triangle: 13, DMC: 0x40},
				{Triangle: 12, DMC: 0x40},
				{Triangle: 11, DMC: 0x40},
			},
		},
		{
			name:    "a second Step appends after the first one's entries",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, APU: steppingTriangle},
			program: []uint8{0xEA, 0xEA}, // NOP; NOP
			run: func(c *nes.Console, _ *[]apu.Outputs) error {
				return stepTimes(c, 2)
			},
			want: []apu.Outputs{{Triangle: 14}, {Triangle: 13}, {Triangle: 12}, {Triangle: 11}},
		},
		{
			// The caller shortens its own slice between Steps, as the
			// Frontend does before each Frame. A Console that kept its own
			// copy of the slice, or counted entries itself, goes on after
			// the first NOP's two.
			name:    "a batch the caller emptied fills again from its start",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, APU: steppingTriangle},
			program: []uint8{0xEA, 0xEA}, // NOP; NOP
			run: func(c *nes.Console, batch *[]apu.Outputs) error {
				if err := stepTimes(c, 1); err != nil {
					return err
				}
				*batch = (*batch)[:0]
				return stepTimes(c, 1)
			},
			want:       []apu.Outputs{{Triangle: 12}, {Triangle: 11}},
			notInBatch: 2, // the first NOP's, emptied out
		},
		{
			// The STA's 4 cycles leave Cycles even, so the stall is 513.
			name:    "an OAM DMA's stall is collected",
			start:   nes.Console{CPU: cpu.CPU{A: 0x02, PC: 0x8000}, APU: steppingTriangle},
			program: []uint8{0x8D, 0x14, 0x40}, // STA $4014
			want:    triangleEntries(4 + 513),
		},
		{
			// As in TestDMCDMA: the first fetch falls on the NOP's first
			// cycle and the second inside the first one's stall, so the NOP
			// takes 2 + 4 + 4. No sample bit has played, so the level is 0.
			name: "a DMC fetch inside another fetch's stall is collected",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{
					TriangleLength: apu.LengthCounter{Enabled: true, Count: 10},
					TriangleLinear: apu.LinearCounter{Count: 10},
					DMC: apu.DMC{
						Rate:    0xF,
						Address: 0xC000, BytesRemaining: 2,
						Timer: 2, BitsRemaining: 0,
					},
				},
			},
			program: []uint8{0xEA}, // NOP
			want:    triangleEntries(2 + 4 + 4),
		},
		{
			// $02 is an unofficial opcode the CPU doesn't implement.
			name:    "the CPU's error appends nothing and keeps the earlier entries",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, APU: steppingTriangle},
			program: []uint8{0xEA, 0x02}, // NOP; $02
			run: func(c *nes.Console, _ *[]apu.Outputs) error {
				return stepTimes(c, 2)
			},
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8001},
			want:    []apu.Outputs{{Triangle: 14}, {Triangle: 13}},
		},
		{
			name:    "CollectAudio(nil) stops collecting and leaves the old batch alone",
			start:   nes.Console{CPU: cpu.CPU{PC: 0x8000}, APU: steppingTriangle},
			program: []uint8{0xEA, 0xEA}, // NOP; NOP
			run: func(c *nes.Console, _ *[]apu.Outputs) error {
				if err := stepTimes(c, 1); err != nil {
					return err
				}
				c.CollectAudio(nil)
				return stepTimes(c, 1)
			},
			want:       []apu.Outputs{{Triangle: 14}, {Triangle: 13}},
			notInBatch: 2, // the second NOP's
		},
		{
			// The reset sequence is a Step of 7 cycles. The 9 cycles the
			// APU then runs to the first instruction aren't in Cycles, so
			// they have no entries.
			name:  "Reset appends its sequence's 7 cycles, not the 9 the APU runs alone afterwards",
			start: nes.Console{CPU: cpu.CPU{PC: 0x8000}, APU: steppingTriangle},
			run: func(c *nes.Console, _ *[]apu.Outputs) error {
				c.Reset()
				return nil
			},
			want: triangleEntries(7),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkCollectAudio(t, tt)
		})
	}
}

func TestRunFrame(t *testing.T) {
	tests := []runFrameTest{
		{
			// The Frame has 11 Dots left. The first NOP's 6 Dots end on Dot
			// 336, still in Frame 3; the second's run Dots 336-340 and then
			// Scanline 0 Dot 0 of Frame 4, 1 Dot past the boundary. Frame
			// starts at 3, so setting it to 1 instead of counting fails.
			name: "stops after the Step that crosses into the next Frame",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 261, Dot: 330, Frame: 3},
			},
			program: []uint8{0xEA, 0xEA}, // NOP; NOP
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8002
				c.Cycles = 4
				c.APU.FrameCycle = 4
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots, c.PPU.Frame = 0, 1, 12, 4
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
		},
		{
			// A Frame is 341 × 262 = 89,342 Dots. Each JMP takes 3 cycles,
			// 9 Dots, so 9,926 JMPs stop 8 Dots short and the 9,927th
			// crosses the boundary by 1 Dot: 29,781 cycles. Stopping at
			// vblank (Scanline 241) or on the first Step that finds
			// Scanline 0 stops far sooner. Vblank is set and cleared again
			// on the way.
			name: "runs a whole Frame when it starts at the top of one",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Frame: 5},
			},
			program: []uint8{0x4C, 0x00, 0x80}, // JMP $8000
			want: func(c *nes.Console) {
				c.Cycles = 29781
				c.APU.FrameCycle = 29781
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots, c.PPU.Frame = 0, 1, 89343, 6
				// 29781 cycles clock the DMC timer 70 times, every 428 from the first: Timer 427 - 248, BitsRemaining 7 - 69 mod 8
				c.APU.DMC.Timer = 179
				c.APU.DMC.BitsRemaining = 2
			},
		},
		{
			// The same Frame of JMPs, with the triangle moving a step every
			// cycle, so an entry lost or repeated anywhere shifts all the
			// levels after it. 29,781 steps end 21 past the start. On the
			// way the frame counter clocks 3 quarter-frames and 1
			// half-frame, too few to silence the triangle.
			name: "a whole Frame appends one entry per CPU cycle",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				APU: apu.APU{
					TriangleLength: apu.LengthCounter{Enabled: true, Count: 10},
					TriangleLinear: apu.LinearCounter{Count: 10},
				},
				PPU: ppu.PPU{Frame: 5},
			},
			program: []uint8{0x4C, 0x00, 0x80}, // JMP $8000
			want: func(c *nes.Console) {
				c.Cycles = 29781
				c.APU.FrameCycle = 29781
				c.APU.Triangle.Step = 21
				c.APU.TriangleLength.Count = 10 - 1
				c.APU.TriangleLinear.Count = 10 - 3
				c.PPU.Scanline, c.PPU.Dot, c.PPU.Dots, c.PPU.Frame = 0, 1, 89343, 6
				c.APU.DMC.Timer = 179
				c.APU.DMC.BitsRemaining = 2
			},
			wantBatch: triangleEntries(29781),
		},
		{
			// $02 is an unofficial opcode the CPU doesn't implement. The NOP
			// before it runs and stays run; the CPU leaves itself unchanged
			// on the error, so a RunFrame that kept stepping would never
			// leave the Frame.
			name: "returns the CPU's error and stops at the unknown opcode",
			start: nes.Console{
				CPU: cpu.CPU{PC: 0x8000},
				PPU: ppu.PPU{Scanline: 261, Dot: 330, Frame: 3},
			},
			program: []uint8{0xEA, 0x02}, // NOP; $02
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8001
				c.Cycles = 2
				c.APU.FrameCycle = 2
				c.PPU.Dot, c.PPU.Dots = 336, 6
				c.APU.DMC.Timer = 426
				c.APU.DMC.BitsRemaining = 7
			},
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8001},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRunFrame(t, tt)
		})
	}
}
