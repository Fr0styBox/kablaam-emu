package frontend_test

import (
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// prgRAMProbe is a 6502 program that sets RAM[$00] to 1 and writes $A5 to
// PRG-RAM[$6000] on a fresh cartridge. If PRG-RAM already holds a value, it
// leaves RAM[$00] as 2 instead.
var prgRAMProbe = []byte{
	0xAD, 0x00, 0x60, // LDA $6000
	0xD0, 0x0C, // BNE kept
	0xA9, 0xA5, // LDA #$A5
	0x8D, 0x00, 0x60, // STA $6000
	0xA9, 0x01, // LDA #1
	0x85, 0x00, // STA $00
	0x4C, 0x15, 0x80, // JMP done
	// kept:
	0xA9, 0x02, // LDA #2
	0x85, 0x00, // STA $00
	// done:
	0x4C, 0x15, 0x80, // JMP done
}

// chrRAMProbe is a 6502 program that sets RAM[$01] to 1 and writes $3C to
// CHR-RAM[$0000] through the PPU on a fresh cartridge. If CHR-RAM already
// holds a value, it leaves RAM[$01] as 2 instead.
var chrRAMProbe = []byte{
	0xA9, 0x00, // LDA #$00
	0x8D, 0x06, 0x20, // STA $2006
	0x8D, 0x06, 0x20, // STA $2006
	0xAD, 0x07, 0x20, // LDA $2007 (dummy read to fill the buffer)
	0xAD, 0x07, 0x20, // LDA $2007 (CHR-RAM[$0000])
	0xD0, 0x14, // BNE kept
	0xA9, 0x00, // LDA #$00
	0x8D, 0x06, 0x20, // STA $2006
	0x8D, 0x06, 0x20, // STA $2006
	0xA9, 0x3C, // LDA #$3C
	0x8D, 0x07, 0x20, // STA $2007
	0xA9, 0x01, // LDA #1
	0x85, 0x01, // STA $01
	0x4C, 0x28, 0x80, // JMP done
	// kept:
	0xA9, 0x02, // LDA #2
	0x85, 0x01, // STA $01
	// done:
	0x4C, 0x28, 0x80, // JMP done
}

// TestTransportRestartStartsWithAFreshCartridge checks that a restart builds
// a fresh cartridge from the ROM: PRG-RAM and CHR-RAM written before the
// restart are zero after it, as on a first power-on.
func TestTransportRestartStartsWithAFreshCartridge(t *testing.T) {
	tests := []struct {
		name string
		prog []byte
		ram  int // offset in RAM where the program records 1 if fresh, 2 if the old cartridge kept its RAM
	}{
		{"PRG-RAM", prgRAMProbe, 0},
		{"CHR-RAM", chrRAMProbe, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := frontend.NewGame(nromFile(tt.prog))
			runFrames(t, g, 1)
			if got := g.Console.RAM[tt.ram]; got != 1 {
				t.Fatalf("before restart: RAM[$%04X] = %d, want 1: the program did not run on a fresh cartridge", tt.ram, got)
			}

			file := filepath.Join(t.TempDir(), "out.replay")
			if err := g.StartRecording(file); err != nil {
				t.Fatalf("StartRecording: %v", err)
			}
			runFrames(t, g, 1)

			if got := g.Console.RAM[tt.ram]; got != 1 {
				t.Errorf("after restart: RAM[$%04X] = %d, want 1: the cartridge kept its RAM from before the restart", tt.ram, got)
			}
		})
	}
}
