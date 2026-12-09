package debugger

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

// Disassemble returns the lines around pc: the instruction at pc, after
// lines following it, and up to before lines leading up to it. It reads
// memory through peek, which must have no side effects, as Console.Peek
// has none: reading through the CPU's bus would clear vblank or move V on.
// isBreakpoint says which lines get a breakpoint mark.
func Disassemble(peek func(uint16) uint8, pc uint16, isBreakpoint func(uint16) bool, before, after int) []DisasmLine {
	lines := make([]DisasmLine, 0, before+1+after)
	addr := pc
	for range 1 + after {
		line := decode(peek, addr)
		line.PC = addr == pc
		line.Breakpoint = isBreakpoint(addr)
		lines = append(lines, line)
		addr += uint16(len(line.Bytes))
	}
	return lines
}

// decode decodes the instruction at addr. A byte that is no official
// opcode is one byte of data, since the CPU would stop there. An
// instruction's operand bytes wrap past $FFFF to $0000, as the CPU's PC
// does.
func decode(peek func(uint16) uint8, addr uint16) DisasmLine {
	opcode := peek(addr)
	inst, ok := cpu.Decode(opcode)
	if !ok {
		return DisasmLine{Addr: addr, Bytes: []uint8{opcode}, Mnemonic: ".db", Operand: fmt.Sprintf("$%02X", opcode)}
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
