package debugger_test

import (
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
)

// memory is a whole 64 KiB address space for the disassembler to read.
type memory [0x10000]uint8

// program returns memory filled with $FF, which is no official opcode, with
// code copied in at org. It wraps past $FFFF to $0000, as the CPU's PC does.
func program(org uint16, code ...uint8) *memory {
	var m memory
	for i := range m {
		m[i] = 0xFF
	}
	for i, b := range code {
		m[org+uint16(i)] = b
	}
	return &m
}

// peek reads m as Console.Peek reads the Console. Disassemble takes it as a
// method value, m.peek: a func(uint16) uint8 with m already bound to it.
func (m *memory) peek(addr uint16) uint8 { return m[addr] }

// noBreakpoints is a breakpoint set with nothing in it.
func noBreakpoints(uint16) bool { return false }

func TestDisassembleFormatsEachAddressingMode(t *testing.T) {
	tests := []struct {
		name     string
		code     []uint8
		mnemonic string
		operand  string
	}{
		{"implied", []uint8{0xE8}, "INX", ""},
		{"accumulator", []uint8{0x0A}, "ASL", "A"},
		{"immediate", []uint8{0xA9, 0x10}, "LDA", "#$10"},
		{"zero page", []uint8{0xA5, 0x10}, "LDA", "$10"},
		{"zero page,X", []uint8{0xB5, 0x10}, "LDA", "$10,X"},
		{"zero page,Y", []uint8{0xB6, 0x10}, "LDX", "$10,Y"},
		{"absolute", []uint8{0xAD, 0x34, 0x12}, "LDA", "$1234"},
		{"absolute,X", []uint8{0xBD, 0x34, 0x12}, "LDA", "$1234,X"},
		{"absolute,Y", []uint8{0xB9, 0x34, 0x12}, "LDA", "$1234,Y"},
		{"JMP indirect", []uint8{0x6C, 0x34, 0x12}, "JMP", "($1234)"},
		{"(indirect,X)", []uint8{0xA1, 0x10}, "LDA", "($10,X)"},
		{"(indirect),Y", []uint8{0xB1, 0x10}, "LDA", "($10),Y"},
		// A branch shows where it goes: the address after it, $8002, plus
		// its signed offset.
		{"branch forward", []uint8{0xD0, 0x05}, "BNE", "$8007"},
		{"branch backward", []uint8{0xD0, 0xFE}, "BNE", "$8000"},
		// $02 is no official opcode, so it is a byte of data.
		{"unofficial opcode", []uint8{0x02, 0xEA}, ".db", "$02"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := program(0x8000, tt.code...)

			got := debugger.Disassemble(m.peek, 0x8000, noBreakpoints, 0, 0)

			if len(got) != 1 {
				t.Fatalf("Disassemble() returned %d lines, want 1", len(got))
			}
			line := got[0]
			if line.Addr != 0x8000 || line.Mnemonic != tt.mnemonic || line.Operand != tt.operand {
				t.Errorf("Disassemble() = $%04X %q %q, want $8000 %q %q",
					line.Addr, line.Mnemonic, line.Operand, tt.mnemonic, tt.operand)
			}
			// An unofficial opcode is one byte long, whatever follows it.
			wantBytes := tt.code
			if tt.mnemonic == ".db" {
				wantBytes = tt.code[:1]
			}
			if !slices.Equal(line.Bytes, wantBytes) {
				t.Errorf("Bytes = % X, want % X", line.Bytes, wantBytes)
			}
		})
	}
}

// lineSummary is the part of a DisasmLine the multi-line tests compare.
type lineSummary struct {
	addr    uint16
	text    string // mnemonic and operand
	pc, brk bool
}

func summarize(lines []debugger.DisasmLine) []lineSummary {
	var got []lineSummary
	for _, l := range lines {
		text := l.Mnemonic
		if l.Operand != "" {
			text += " " + l.Operand
		}
		got = append(got, lineSummary{l.Addr, text, l.PC, l.Breakpoint})
	}
	return got
}

func TestDisassembleFollowsPC(t *testing.T) {
	// LDA #$10, STA $0200, then INX at $8005.
	m := program(0x8000, 0xA9, 0x10, 0x8D, 0x00, 0x02, 0xE8)
	var run debugger.RunControl
	run.AddBreakpoint(0x8002)

	// run.HasBreakpoint is a method value too: it checks run's own set.
	got := summarize(debugger.Disassemble(m.peek, 0x8000, run.HasBreakpoint, 0, 3))

	want := []lineSummary{
		{0x8000, "LDA #$10", true, false},
		{0x8002, "STA $0200", false, true},
		{0x8005, "INX", false, false},
		{0x8006, ".db $FF", false, false},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Disassemble() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestDisassembleWrapsPastFFFF(t *testing.T) {
	// LDA $1234 at $FFFE runs past $FFFF: its last byte is at $0000, as
	// the CPU reads it, and the next instruction is at $0001.
	m := program(0xFFFE, 0xAD, 0x34, 0x12, 0xE8)

	lines := debugger.Disassemble(m.peek, 0xFFFE, noBreakpoints, 0, 1)

	want := []lineSummary{
		{0xFFFE, "LDA $1234", true, false},
		{0x0001, "INX", false, false},
	}
	if got := summarize(lines); !slices.Equal(got, want) {
		t.Errorf("Disassemble() =\n%+v\nwant\n%+v", got, want)
	}
	if wantBytes := []uint8{0xAD, 0x34, 0x12}; !slices.Equal(lines[0].Bytes, wantBytes) {
		t.Errorf("Bytes = % X, want % X", lines[0].Bytes, wantBytes)
	}
}

func TestDisassembleBeforePC(t *testing.T) {
	tests := []struct {
		name   string
		org    uint16
		code   []uint8
		pc     uint16
		before int
		after  int
		want   []lineSummary
	}{
		{
			name: "the instructions leading up to PC",
			// LDA #$10, STA $0200, INX, then PC at the DEX after them.
			org: 0x8000, code: []uint8{0xA9, 0x10, 0x8D, 0x00, 0x02, 0xE8, 0xCA},
			pc: 0x8006, before: 3, after: 0,
			want: []lineSummary{
				{0x8000, "LDA #$10", false, false},
				{0x8002, "STA $0200", false, false},
				{0x8005, "INX", false, false},
				{0x8006, "DEX", true, false},
			},
		},
		{
			// Starting at $8001 reads LDA #$EA, which also ends at PC;
			// the earliest start that ends there is the one shown.
			name: "the earliest start that lands on PC",
			org:  0x8000, code: []uint8{0xA9, 0xA9, 0xEA, 0xCA},
			pc: 0x8003, before: 2, after: 0,
			want: []lineSummary{
				{0x8000, "LDA #$A9", false, false},
				{0x8002, "NOP", false, false},
				{0x8003, "DEX", true, false},
			},
		},
		{
			// Only $FF lies before PC: no run of official opcodes ends
			// there, so the lines start at PC and run on after it.
			name: "nothing decodes before PC",
			org:  0x8000, code: []uint8{0xE8, 0xCA, 0xC8},
			pc: 0x8000, before: 2, after: 0,
			want: []lineSummary{
				{0x8000, "INX", true, false},
				{0x8001, "DEX", false, false},
				{0x8002, "INY", false, false},
			},
		},
		{
			// One NOP decodes before PC; the line it leaves spare goes
			// after PC, so there are still before+1+after lines.
			name: "fewer instructions before PC than asked for",
			org:  0x7FFF, code: []uint8{0xEA, 0xE8, 0xCA},
			pc: 0x8000, before: 2, after: 0,
			want: []lineSummary{
				{0x7FFF, "NOP", false, false},
				{0x8000, "INX", true, false},
				{0x8001, "DEX", false, false},
			},
		},
		{
			name: "back past $0000",
			// NOP at $FFFF, INX at $0000, PC at the DEX at $0001.
			org: 0xFFFF, code: []uint8{0xEA, 0xE8, 0xCA},
			pc: 0x0001, before: 2, after: 0,
			want: []lineSummary{
				{0xFFFF, "NOP", false, false},
				{0x0000, "INX", false, false},
				{0x0001, "DEX", true, false},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := program(tt.org, tt.code...)

			got := summarize(debugger.Disassemble(m.peek, tt.pc, noBreakpoints, tt.before, tt.after))

			if !slices.Equal(got, tt.want) {
				t.Errorf("Disassemble() =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestDisasmLineString(t *testing.T) {
	tests := []struct {
		name string
		line debugger.DisasmLine
		want string
	}{
		{
			name: "PC is marked",
			line: debugger.DisasmLine{Addr: 0x8000, Bytes: []uint8{0xA9, 0x10}, Mnemonic: "LDA", Operand: "#$10", PC: true},
			want: "> 8000  A9 10     LDA #$10",
		},
		{
			name: "three bytes",
			line: debugger.DisasmLine{Addr: 0xC5F5, Bytes: []uint8{0x6C, 0x34, 0x12}, Mnemonic: "JMP", Operand: "($1234)"},
			want: "  C5F5  6C 34 12  JMP ($1234)",
		},
		{
			// The bytes' column keeps its width, so the mnemonics line up.
			name: "implied",
			line: debugger.DisasmLine{Addr: 0x8002, Bytes: []uint8{0xE8}, Mnemonic: "INX"},
			want: "  8002  E8        INX",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.line.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDisassembleBranchTargetWraps(t *testing.T) {
	// BPL -3 at $0000 goes to $0002 - 3, which wraps to $FFFF.
	m := program(0x0000, 0x10, 0xFD)

	got := debugger.Disassemble(m.peek, 0x0000, noBreakpoints, 0, 0)

	if got[0].Operand != "$FFFF" {
		t.Errorf("Operand = %q, want %q", got[0].Operand, "$FFFF")
	}
}
