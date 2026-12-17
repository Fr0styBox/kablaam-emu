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
