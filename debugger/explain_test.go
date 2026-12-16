package debugger_test

import (
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// lineAt disassembles the one instruction whose bytes are code, at $8000.
func lineAt(code ...byte) debugger.DisasmLine {
	peek := func(addr uint16) uint8 {
		if i := int(addr) - 0x8000; i >= 0 && i < len(code) {
			return code[i]
		}
		return 0
	}
	noBreakpoints := func(uint16) bool { return false }
	return debugger.Disassemble(peek, 0x8000, noBreakpoints, 0, 0)[0]
}

func TestEveryOfficialMnemonicIsExplained(t *testing.T) {
	// Every one of the 56 mnemonics gets a plain-words explanation of its
	// own, never the fallback for a byte that is no instruction.
	data := debugger.InstructionExplanation(lineAt(0x02)).First
	_, dataWhat, _ := strings.Cut(data, ": ")
	for op := range 256 {
		inst, ok := cpu.Decode(uint8(op))
		if !ok {
			continue
		}
		line := lineAt(uint8(op), 0x10, 0x00)
		got := debugger.InstructionExplanation(line).First
		prefix := line.Mnemonic + " "
		if line.Operand == "" {
			prefix = line.Mnemonic + ":"
		}
		if !strings.HasPrefix(got, prefix) {
			t.Errorf("opcode $%02X (%s): First = %q, want it to start %q", op, inst.Mnemonic, got, prefix)
		}
		if _, what, _ := strings.Cut(got, ": "); what == "" || what == dataWhat {
			t.Errorf("opcode $%02X (%s): First = %q, want an explanation of %s", op, inst.Mnemonic, got, inst.Mnemonic)
		}
	}
}

func TestInstructionExplanation(t *testing.T) {
	tests := []struct {
		name string
		code []byte
		want widget.Explanation
	}{
		{"a PPU register read", []byte{0xAD, 0x02, 0x20}, widget.Explanation{
			First:  "LDA $2002: load A from memory.",
			Second: "$2002 is PPUSTATUS: reading it clears the vblank flag and W.",
		}},
		{"a PPU register write", []byte{0x8D, 0x05, 0x20}, widget.Explanation{
			First:  "STA $2005: store A to memory.",
			Second: "$2005 is PPUSCROLL: two writes set the scroll, X then Y.",
		}},
		{"OAM DMA", []byte{0x8D, 0x14, 0x40}, widget.Explanation{
			First:  "STA $4014: store A to memory.",
			Second: "$4014 is OAMDMA: a write copies a page of memory into OAM.",
		}},
		// Plus X, the address may not be the register's, so the mode is
		// explained instead.
		{"an indexed address near a register", []byte{0x9D, 0x00, 0x20}, widget.Explanation{
			First:  "STA $2000,X: store A to memory.",
			Second: "Absolute,X: the address plus X.",
		}},
		{"immediate", []byte{0xA9, 0x10}, widget.Explanation{
			First:  "LDA #$10: load A from memory.",
			Second: "Immediate: the value itself, not an address.",
		}},
		{"implied", []byte{0xE8}, widget.Explanation{
			First:  "INX: add one to X.",
			Second: "Implied: the instruction names what it works on.",
		}},
		{"a branch", []byte{0xD0, 0xFE}, widget.Explanation{
			First:  "BNE $8000: branch if the last result wasn't zero.",
			Second: "Relative: a jump of -128 to 127 bytes, shown as where it lands.",
		}},
		{"a byte that is no instruction", []byte{0x02}, widget.Explanation{
			First:  ".db $02: not an official opcode.",
			Second: "This emulator stops if it runs this byte, so it is likely data.",
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := debugger.InstructionExplanation(lineAt(tc.code...)); got != tc.want {
				t.Errorf("InstructionExplanation() =\n%q\n%q\nwant\n%q\n%q", got.First, got.Second, tc.want.First, tc.want.Second)
			}
		})
	}
}
