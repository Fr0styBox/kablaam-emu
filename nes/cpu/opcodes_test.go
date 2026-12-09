package cpu_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

func TestDecode(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		want   cpu.Instruction
		wantOK bool
	}{
		{
			name:   "LDA immediate is LDA in Immediate mode",
			opcode: 0xA9,
			want:   cpu.Instruction{Mnemonic: "LDA", Mode: cpu.Immediate},
			wantOK: true,
		},
		{
			name:   "unofficial opcode $02 is not decoded",
			opcode: 0x02,
			want:   cpu.Instruction{},
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkDecode(t, tt.opcode, tt.want, tt.wantOK)
		})
	}

	// Each family sweeps its mnemonics' entries in singleStepOpcodes. The
	// expected mnemonic is the first word of the entry's name, and the expected
	// mode is its mode column.
	families := []struct {
		name      string
		mnemonics []string
	}{
		{name: "loads (LDA, LDX, LDY)", mnemonics: []string{"LDA", "LDX", "LDY"}},
		{name: "stores (STA, STX, STY)", mnemonics: []string{"STA", "STX", "STY"}},
		{name: "transfers (TAX, TAY, TXA, TYA, TSX, TXS)", mnemonics: []string{"TAX", "TAY", "TXA", "TYA", "TSX", "TXS"}},
		{name: "flag instructions (CLC, SEC, CLI, SEI, CLV, CLD, SED)", mnemonics: []string{"CLC", "SEC", "CLI", "SEI", "CLV", "CLD", "SED"}},
		{name: "register increments and decrements (INX, INY, DEX, DEY)", mnemonics: []string{"INX", "INY", "DEX", "DEY"}},
		{name: "NOP", mnemonics: []string{"NOP"}},
		{name: "stack (PHA, PHP, PLA, PLP)", mnemonics: []string{"PHA", "PHP", "PLA", "PLP"}},
		{name: "arithmetic and logic (ADC, SBC, AND, ORA, EOR)", mnemonics: []string{"ADC", "SBC", "AND", "ORA", "EOR"}},
		{name: "compares and BIT (CMP, CPX, CPY, BIT)", mnemonics: []string{"CMP", "CPX", "CPY", "BIT"}},
		{name: "shifts and rotates (ASL, LSR, ROL, ROR)", mnemonics: []string{"ASL", "LSR", "ROL", "ROR"}},
		{name: "memory increments and decrements (INC, DEC)", mnemonics: []string{"INC", "DEC"}},
		{name: "branches (BCC, BCS, BEQ, BMI, BNE, BPL, BVC, BVS)", mnemonics: []string{"BCC", "BCS", "BEQ", "BMI", "BNE", "BPL", "BVC", "BVS"}},
		{name: "jumps and subroutines (JMP, JSR, RTS)", mnemonics: []string{"JMP", "JSR", "RTS"}},
		{name: "interrupts (BRK, RTI)", mnemonics: []string{"BRK", "RTI"}},
	}
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			swept := 0
			for _, op := range singleStepOpcodes {
				mnemonic, _, _ := strings.Cut(op.name, " ")
				if !slices.Contains(f.mnemonics, mnemonic) {
					continue
				}
				swept++
				t.Run(op.name, func(t *testing.T) {
					checkDecode(t, op.opcode, cpu.Instruction{Mnemonic: mnemonic, Mode: op.mode}, true)
				})
			}
			if swept == 0 {
				t.Fatalf("no singleStepOpcodes entries for %v", f.mnemonics)
			}
		})
	}
}

func TestModeLength(t *testing.T) {
	// Instruction bytes, opcode included: no operand, a one-byte operand (a
	// value, a zero-page address or a branch offset), or a two-byte address.
	lengths := []struct {
		mode cpu.Mode
		want int
	}{
		{cpu.Implied, 1},
		{cpu.Accumulator, 1},
		{cpu.Immediate, 2},
		{cpu.ZeroPage, 2},
		{cpu.ZeroPageX, 2},
		{cpu.ZeroPageY, 2},
		{cpu.IndirectX, 2},
		{cpu.IndirectY, 2},
		{cpu.Relative, 2},
		{cpu.Absolute, 3},
		{cpu.AbsoluteX, 3},
		{cpu.AbsoluteY, 3},
		{cpu.Indirect, 3},
	}
	t.Run("each mode has its instruction length", func(t *testing.T) {
		for _, tt := range lengths {
			t.Run(modeNames[tt.mode], func(t *testing.T) {
				if got := tt.mode.Length(); got != tt.want {
					t.Errorf("%s.Length() = %d, want %d", modeNames[tt.mode], got, tt.want)
				}
			})
		}
	})
}

// TestDecodeMatchesStep checks the opcode table's two consumers against each
// other: the disassembler's Decode and the CPU's Step must agree on which
// opcodes exist (ADR 0004).
func TestDecodeMatchesStep(t *testing.T) {
	t.Run("Step returns UnknownOpcodeError exactly for the opcodes Decode rejects", func(t *testing.T) {
		for i := range 256 {
			opcode := uint8(i)
			t.Run(fmt.Sprintf("$%02X", opcode), func(t *testing.T) {
				bus := &fakeBus{}
				bus.mem[0x8000] = opcode
				c := cpu.CPU{PC: 0x8000}
				c.Connect(bus)

				_, err := c.Step()
				_, unknown := errors.AsType[*cpu.UnknownOpcodeError](err)
				_, decoded := cpu.Decode(opcode)
				if unknown == decoded {
					t.Errorf("Decode($%02X) ok = %t, but Step() error = %v", opcode, decoded, err)
				}
				if err != nil && !unknown {
					t.Errorf("Step() error = %v, want nil or *cpu.UnknownOpcodeError", err)
				}
			})
		}
	})
}
