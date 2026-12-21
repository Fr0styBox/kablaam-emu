package nes_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

func TestControllerStrobe(t *testing.T) {
	tests := []consoleStepTest{
		{
			// Bit 0 raises the strobe, and the shift register loads port 1's
			// buttons: A, Start, Down and Right, $A9. Port 2 is unconnected, so
			// it has no shift register to load: its Shift stays $00 though its
			// Buttons hold $5A.
			name: "STA $4016 with bit 0 set sets the strobe and loads the buttons",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x01, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonA | nes.ButtonStart | nes.ButtonDown | nes.ButtonRight},
					{Buttons: nes.ButtonB | nes.ButtonStart | nes.ButtonUp | nes.ButtonLeft},
				},
			},
			program: []uint8{0x8D, 0x16, 0x40}, // STA $4016
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.ControllerStrobe = true
				c.Controllers[0].Shift = 0xA9
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Both ports connected, each loading its own buttons: port 1
			// Select and Down ($24), port 2 B, Start, Up and Left ($5A). A
			// write that loads only port 1, or loads them swapped, fails.
			name: "STA $4016 with bit 0 set loads a connected port 2 too",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x01, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonSelect | nes.ButtonDown},
					{Connected: true, Buttons: nes.ButtonB | nes.ButtonStart | nes.ButtonUp | nes.ButtonLeft},
				},
			},
			program: []uint8{0x8D, 0x16, 0x40}, // STA $4016
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.ControllerStrobe = true
				c.Controllers[0].Shift = 0x24
				c.Controllers[1].Shift = 0x5A
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// A is $FE: every bit but bit 0 set, so a strobe taken from any
			// other bit, or from the whole byte being non-zero, stays high.
			// The shift register keeps the buttons it loaded while the strobe
			// was high: a fall that clears it, or shifts it, fails.
			name: "STA $4016 with bit 0 clear clears the strobe and keeps the buttons it holds",
			start: nes.Console{
				CPU:              cpu.CPU{A: 0xFE, PC: 0x8000},
				ControllerStrobe: true,
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonB | nes.ButtonSelect | nes.ButtonUp | nes.ButtonLeft, Shift: 0x56},
				},
			},
			program: []uint8{0x8D, 0x16, 0x40}, // STA $4016
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.ControllerStrobe = false
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $4017 is port 2's read address, but writes to it are the APU's
			// frame counter's: the strobe is $4016's alone. A $01 in 4-step
			// mode, with the frame IRQ left enabled, restarts the sequence 3
			// cycles in, as the frame counter row in TestAPURegisters does.
			// Port 1 holds A, so a write that reaches the strobe loads $01.
			name: "STA $4017 with bit 0 set leaves the strobe clear",
			start: nes.Console{
				CPU: cpu.CPU{A: 0x01, PC: 0x8000},
				APU: apu.APU{FrameCycle: 100},
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonA},
				},
			},
			program: []uint8{0x8D, 0x17, 0x40}, // STA $4017
			want: func(c *nes.Console) {
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCounter = 0x01
				c.APU.FrameCycle = 1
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

func TestControllerRead(t *testing.T) {
	tests := []consoleStepTest{
		{
			// Shift is $A9, so the next button out, bit 0, is held. D0 reads
			// it and D1-D7 read 0: A starts $FF and the cartridge holds $FF at
			// $4016, so a read that keeps bits 1-7, passes the whole byte, or
			// reaches the cartridge fails. The register moves right one and a
			// 1 comes in at bit 7: $54 | $80 = $D4.
			name: "LDA $4016 returns the next button on D0 and shifts a 1 in behind",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonA | nes.ButtonStart | nes.ButtonDown | nes.ButtonRight, Shift: 0xA9},
				},
			},
			cart:    map[uint16]uint8{0x4016: 0xFF},
			program: []uint8{0xAD, 0x16, 0x40}, // LDA $4016
			want: func(c *nes.Console) {
				c.CPU.A = 0x01
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.Controllers[0].Shift = 0xD4
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// One read in: Shift $D4 holds the buttons after A, and the next
			// one out, B, is released. Buttons still has A (bit 0) held, so a
			// read from Buttons instead of the shift register returns 1. A
			// starts $FF, so a read that loads nothing fails, and $00 sets Z.
			// $6A | $80 = $EA.
			name: "LDA $4016 returns 0 when the next button is released",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonA | nes.ButtonStart | nes.ButtonDown | nes.ButtonRight, Shift: 0xD4},
				},
			},
			cart:    map[uint16]uint8{0x4016: 0xFF},
			program: []uint8{0xAD, 0x16, 0x40}, // LDA $4016
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.Controllers[0].Shift = 0xEA
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// While the strobe is high the shift register keeps reloading from
			// the buttons, so a read returns A as it is held now. Tooling
			// pressed A after the last reload: Shift is still $00, so a read
			// of the stale register returns 0. The reload leaves Shift at the
			// buttons, $01, with nothing shifted out.
			name: "LDA $4016 while the strobe is high returns A as held now",
			start: nes.Console{
				CPU:              cpu.CPU{A: 0xFF, PC: 0x8000},
				ControllerStrobe: true,
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonA},
				},
			},
			cart:    map[uint16]uint8{0x4016: 0xFF},
			program: []uint8{0xAD, 0x16, 0x40}, // LDA $4016
			want: func(c *nes.Console) {
				c.CPU.A = 0x01
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.Controllers[0].Shift = 0x01
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Every button but A is held, so D0 reads 0: a read that returns
			// a hard-coded 1 while the strobe is high, or any held button,
			// fails. Shift starts $FF, a stale register from before Tooling
			// released A, and reloads to the full buttons, $FE.
			name: "LDA $4016 while the strobe is high returns 0 with A released",
			start: nes.Console{
				CPU:              cpu.CPU{A: 0xFF, PC: 0x8000},
				ControllerStrobe: true,
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: 0xFF &^ nes.ButtonA, Shift: 0xFF},
				},
			},
			cart:    map[uint16]uint8{0x4016: 0xFF},
			program: []uint8{0xAD, 0x16, 0x40}, // LDA $4016
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.Controllers[0].Shift = 0xFE
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Nothing is plugged into port 1, so the read returns 0 and there
			// is no shift register to move. Its fields hold $A9, so a read
			// that ignores Connected returns 1 and shifts Shift to $D4.
			name: "LDA $4016 returns 0 with port 1 unconnected",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Buttons: nes.ButtonA | nes.ButtonStart | nes.ButtonDown | nes.ButtonRight, Shift: 0xA9},
				},
			},
			cart:    map[uint16]uint8{0x4016: 0xFF},
			program: []uint8{0xAD, 0x16, 0x40}, // LDA $4016
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// $4017 reads port 2. Its Shift, $57, has the next button held;
			// port 1's, $A8, has it released, so a read of port 1 returns 0
			// and moves port 1 to $D4 instead. Port 2 moves right one with a
			// 1 behind: $2B | $80 = $AB. The cartridge holds $FF at $4017, so
			// a read passed on to it fails, and so does one that stays 0.
			name: "LDA $4017 reads a connected port 2 and leaves port 1 alone",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Connected: true, Buttons: nes.ButtonStart | nes.ButtonDown | nes.ButtonRight, Shift: 0xA8},
					{Connected: true, Buttons: nes.ButtonA | nes.ButtonB | nes.ButtonSelect | nes.ButtonUp | nes.ButtonLeft, Shift: 0x57},
				},
			},
			cart:    map[uint16]uint8{0x4017: 0xFF},
			program: []uint8{0xAD, 0x17, 0x40}, // LDA $4017
			want: func(c *nes.Console) {
				c.CPU.A = 0x01
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
				c.Controllers[1].Shift = 0xAB
				c.APU.DMC.Timer = 424
				c.APU.DMC.BitsRemaining = 7
			},
			cycles: 4,
		},
		{
			// Nothing is plugged into port 2, as on the routes, so $4017
			// reads 0 and nothing moves. Port 2's fields hold $A9, so a read
			// that ignores Connected returns 1 and shifts Shift to $D4.
			name: "LDA $4017 returns 0 with port 2 unconnected",
			start: nes.Console{
				CPU: cpu.CPU{A: 0xFF, PC: 0x8000},
				Controllers: [2]nes.Controller{
					{Connected: true},
					{Buttons: nes.ButtonA | nes.ButtonStart | nes.ButtonDown | nes.ButtonRight, Shift: 0xA9},
				},
			},
			cart:    map[uint16]uint8{0x4017: 0xFF},
			program: []uint8{0xAD, 0x17, 0x40}, // LDA $4017
			want: func(c *nes.Console) {
				c.CPU.A = 0x00
				c.CPU.P = cpu.FlagZ
				c.CPU.PC = 0x8003
				c.Cycles = 4
				c.PPU.Dot, c.PPU.Dots = 12, 12
				c.APU.FrameCycle = 4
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
