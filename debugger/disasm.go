package debugger

// This file disassembles the code around PC for the Disassembly panel, from
// the CPU's opcode table (cpu.Decode, ADR 0004). It reads memory only
// through a peek function, so disassembling changes nothing the game sees.

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// DisasmLine is one line of the Disassembly panel: an instruction, or a
// byte that is no official opcode, shown as data.
type DisasmLine struct {
	Addr       uint16
	Bytes      []uint8 // the instruction's bytes, opcode first
	Mnemonic   string  // "LDA", or ".db" for a byte of data
	Operand    string  // "#$10", "$1234,X", "A", ...; empty for implied
	PC         bool    // Addr is PC: the next instruction to run
	Breakpoint bool    // a breakpoint is set at Addr
}

// String is the line as the panel shows it, in columns: a > if it is PC,
// the address, the bytes, and the instruction, such as
// "> 8000  A9 10     LDA #$10". The breakpoint mark is the panel's own.
func (l DisasmLine) String() string {
	marker := ' '
	if l.PC {
		marker = '>'
	}
	text := l.Mnemonic
	if l.Operand != "" {
		text += " " + l.Operand
	}
	// % X puts a space between the bytes; %-8s pads to 3 bytes' width.
	return fmt.Sprintf("%c %04X  %-8s  %s", marker, l.Addr, fmt.Sprintf("% X", l.Bytes), text)
}

// Disassemble returns before+1+after lines around pc: up to before lines
// leading up to it, the instruction at pc, and the lines following it. When
// fewer than before lines decode before pc, the lines left over go after
// it, so the count stays the same. It reads memory through peek, which must
// have no side effects, as Console.Peek has none: reading through the CPU's
// bus would clear vblank or move V on. isBreakpoint says which lines get a
// breakpoint mark.
//
// Disassembling forward from pc is exact, but backward is ambiguous: the
// 6502's instructions are 1 to 3 bytes long, so the bytes before pc can
// often be read as instructions from more than one start. Disassemble
// tries each start from 3*before bytes back (room for before instructions
// of 3 bytes) up to pc-1, and keeps the earliest whose instructions are all
// official opcodes and end exactly at pc; then it shows the last before of
// them. A wrong reading tends to fall into step with the right one within a
// few instructions, so the earliest start gives the lines nearest pc the
// most bytes to fall into step, and data such as $FF bytes, which are no
// official opcode, rules a start out. It can still guess wrong on data
// that happens to decode; the line at pc and those after it are always
// right.
func Disassemble(peek func(uint16) uint8, pc uint16, isBreakpoint func(uint16) bool, before, after int) []DisasmLine {
	lines := backward(peek, pc, before)
	after += before - len(lines)
	addr := pc
	for range 1 + after {
		line := decode(peek, addr)
		lines = append(lines, line)
		addr += uint16(len(line.Bytes))
	}
	for i := range lines {
		lines[i].PC = lines[i].Addr == pc
		lines[i].Breakpoint = isBreakpoint(lines[i].Addr)
	}
	return lines
}

// backward returns up to n instructions that end exactly at pc, as
// Disassemble describes, or none when no start decodes to pc.
func backward(peek func(uint16) uint8, pc uint16, n int) []DisasmLine {
	for distance := 3 * n; distance > 0; distance-- {
		if lines, ok := decodeTo(peek, pc-uint16(distance), distance); ok {
			return lines[max(0, len(lines)-n):]
		}
	}
	return nil
}

// decodeTo decodes the instructions from start through the next distance
// bytes. It reports whether they are all official opcodes and the last one
// ends exactly distance bytes on.
func decodeTo(peek func(uint16) uint8, start uint16, distance int) ([]DisasmLine, bool) {
	var lines []DisasmLine
	done := 0
	for done < distance {
		line := decode(peek, start+uint16(done))
		if line.Mnemonic == dataMnemonic {
			return nil, false
		}
		lines = append(lines, line)
		done += len(line.Bytes)
	}
	return lines, done == distance
}

// dataMnemonic is the mnemonic of a byte that is no official opcode.
const dataMnemonic = ".db"

// decode decodes the instruction at addr. A byte that is no official
// opcode is one byte of data, since the CPU would stop there. An
// instruction's operand bytes wrap past $FFFF to $0000, as the CPU's PC
// does.
func decode(peek func(uint16) uint8, addr uint16) DisasmLine {
	opcode := peek(addr)
	inst, ok := cpu.Decode(opcode)
	if !ok {
		return DisasmLine{Addr: addr, Bytes: []uint8{opcode}, Mnemonic: dataMnemonic, Operand: fmt.Sprintf("$%02X", opcode)}
	}
	bytes := make([]uint8, inst.Mode.Length())
	for i := range bytes {
		bytes[i] = peek(addr + uint16(i))
	}
	return DisasmLine{Addr: addr, Bytes: bytes, Mnemonic: inst.Mnemonic, Operand: operand(inst.Mode, addr, bytes)}
}

// operand formats the operand of the instruction at addr, whose bytes are
// bytes, as assemblers write it for mode. A branch shows its target, the
// address after it plus its signed offset, rather than the offset.
func operand(mode cpu.Mode, addr uint16, bytes []uint8) string {
	var zp uint8   // a one-byte operand
	var abs uint16 // a two-byte operand, little-endian
	if len(bytes) >= 2 {
		zp = bytes[1]
	}
	if len(bytes) == 3 {
		abs = uint16(bytes[1]) | uint16(bytes[2])<<8
	}
	switch mode {
	case cpu.Accumulator:
		return "A"
	case cpu.Immediate:
		return fmt.Sprintf("#$%02X", zp)
	case cpu.ZeroPage:
		return fmt.Sprintf("$%02X", zp)
	case cpu.ZeroPageX:
		return fmt.Sprintf("$%02X,X", zp)
	case cpu.ZeroPageY:
		return fmt.Sprintf("$%02X,Y", zp)
	case cpu.Absolute:
		return fmt.Sprintf("$%04X", abs)
	case cpu.AbsoluteX:
		return fmt.Sprintf("$%04X,X", abs)
	case cpu.AbsoluteY:
		return fmt.Sprintf("$%04X,Y", abs)
	case cpu.Indirect:
		return fmt.Sprintf("($%04X)", abs)
	case cpu.IndirectX:
		return fmt.Sprintf("($%02X,X)", zp)
	case cpu.IndirectY:
		return fmt.Sprintf("($%02X),Y", zp)
	case cpu.Relative:
		// int8 reads the offset's bits as signed; converting that to
		// uint16 sign-extends it, so adding it subtracts for a negative
		// offset, wrapping as uint16 arithmetic does.
		return fmt.Sprintf("$%04X", addr+2+uint16(int8(zp)))
	default: // Implied
		return ""
	}
}
