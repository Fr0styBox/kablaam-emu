package cpu

// Mode is an addressing mode: how an instruction's operand bytes say where its
// operand is. The Debugger's disassembler reads it, with Length, to format an
// instruction and find the next one. It describes; the addressing-mode methods
// in cpu.go (immediate, zeroPage, ...) are what Step runs.
type Mode uint8

// The 6502's addressing modes. The zero value is Implied, so an entry the
// opcodes table leaves out is Implied with no mnemonic.
const (
	Implied     Mode = iota // no operand, or one the instruction implies (TAX, RTS, BRK)
	Accumulator             // the operand is A (ASL A and the other shifts and rotates)
	Immediate               // a one-byte value: LDA #$10
	ZeroPage                // a one-byte address in page zero: LDA $10
	ZeroPageX               // zero page plus X, wrapping within page zero: LDA $10,X
	ZeroPageY               // zero page plus Y, wrapping within page zero: LDX $10,Y
	Absolute                // a two-byte address: LDA $1234
	AbsoluteX               // an absolute address plus X: LDA $1234,X
	AbsoluteY               // an absolute address plus Y: LDA $1234,Y
	Indirect                // JMP's alone: jump to the address stored at a two-byte pointer: JMP ($1234)
	IndirectX               // a pointer in page zero at operand+X: LDA ($10,X)
	IndirectY               // a pointer in page zero, plus Y: LDA ($10),Y
	Relative                // the branches' signed one-byte offset from the next instruction: BNE loop
)

// Length is how many bytes an instruction in mode m takes, opcode included:
// 1 with no operand bytes, 2 with one, 3 with a two-byte address. A
// disassembler adds it to an instruction's address to find the next one.
// BRK counts as 1, as disassemblers list it, though the 6502 skips the byte
// after it (it pushes PC+2).
func (m Mode) Length() int {
	switch m {
	case Implied, Accumulator:
		return 1
	case Immediate, ZeroPage, ZeroPageX, ZeroPageY, IndirectX, IndirectY, Relative:
		return 2
	case Absolute, AbsoluteX, AbsoluteY, Indirect:
		return 3
	default:
		panic("unsupported addressing mode")
	}
}

// Instruction is what an opcode means, for Tooling: its mnemonic ("LDA") and
// its addressing mode. It holds no behaviour, so Tooling can read the opcodes
// table but never change how Step runs it.
type Instruction struct {
	Mnemonic string
	Mode     Mode
}

// Decode returns the Instruction an opcode encodes. It returns false for the
// 105 unofficial opcodes, which Step rejects with *UnknownOpcodeError, so the
// two always agree on which opcodes exist.
func Decode(opcode uint8) (Instruction, bool) {
	return opcodes[opcode].Instruction, validOpcode(opcode)
}

// opcodeEntry is one opcode's row in the opcodes table: what it means
// (Instruction, which Decode exports) and how to run it (op, which Step calls).
// op is unexported, and kept out of Instruction, because a func field would
// make Instruction incomparable and let Tooling change emulation.
type opcodeEntry struct {
	Instruction
	op func(*CPU)
}

// validOpcode reports whether opcode is one of the 151 official opcodes. An
// unofficial one has no entry, so its Mnemonic is empty.
func validOpcode(opcode uint8) bool {
	return opcodes[opcode].Mnemonic != ""
}

// opcodes is the CPU's dispatch table, one entry per official opcode, keyed by
// opcode so a repeated one is a compile error. Step and Decode are its two
// consumers (ADR 0004). Each entry's op is one line: an addressing mode works
// out where the operand is and an operation uses it, as Step describes.
//
// Entries run alphabetically by mnemonic, as the NESdev wiki's instruction
// reference does. The indexed read modes are told forRead, so they pay the
// page-cross dummy read only when they cross; stores and read-modify-write
// instructions are told forWrite, so they always pay it.
var opcodes = [256]opcodeEntry{
	// ADC - Add with Carry
	0x69: {Instruction{"ADC", Immediate}, func(c *CPU) { c.adc(c.immediate()) }},
	0x65: {Instruction{"ADC", ZeroPage}, func(c *CPU) { c.adc(c.zeroPage()) }},
	0x75: {Instruction{"ADC", ZeroPageX}, func(c *CPU) { c.adc(c.zeroPageIndexed(c.X)) }},
	0x6D: {Instruction{"ADC", Absolute}, func(c *CPU) { c.adc(c.absolute()) }},
	0x7D: {Instruction{"ADC", AbsoluteX}, func(c *CPU) { c.adc(c.absoluteIndexed(c.X, forRead)) }},
	0x79: {Instruction{"ADC", AbsoluteY}, func(c *CPU) { c.adc(c.absoluteIndexed(c.Y, forRead)) }},
	0x61: {Instruction{"ADC", IndirectX}, func(c *CPU) { c.adc(c.indirectX()) }},
	0x71: {Instruction{"ADC", IndirectY}, func(c *CPU) { c.adc(c.indirectY(forRead)) }},
	// AND - Bitwise AND with A
	0x29: {Instruction{"AND", Immediate}, func(c *CPU) { c.and(c.immediate()) }},
	0x25: {Instruction{"AND", ZeroPage}, func(c *CPU) { c.and(c.zeroPage()) }},
	0x35: {Instruction{"AND", ZeroPageX}, func(c *CPU) { c.and(c.zeroPageIndexed(c.X)) }},
	0x2D: {Instruction{"AND", Absolute}, func(c *CPU) { c.and(c.absolute()) }},
	0x3D: {Instruction{"AND", AbsoluteX}, func(c *CPU) { c.and(c.absoluteIndexed(c.X, forRead)) }},
	0x39: {Instruction{"AND", AbsoluteY}, func(c *CPU) { c.and(c.absoluteIndexed(c.Y, forRead)) }},
	0x21: {Instruction{"AND", IndirectX}, func(c *CPU) { c.and(c.indirectX()) }},
	0x31: {Instruction{"AND", IndirectY}, func(c *CPU) { c.and(c.indirectY(forRead)) }},
	// ASL - Arithmetic Shift Left. The memory forms are read-modify-write, so
	// absolute,X is forWrite.
	0x0A: {Instruction{"ASL", Accumulator}, func(c *CPU) { c.accumulator(c.shiftLeft) }},
	0x06: {Instruction{"ASL", ZeroPage}, func(c *CPU) { c.asl(c.zeroPage()) }},
	0x16: {Instruction{"ASL", ZeroPageX}, func(c *CPU) { c.asl(c.zeroPageIndexed(c.X)) }},
	0x0E: {Instruction{"ASL", Absolute}, func(c *CPU) { c.asl(c.absolute()) }},
	0x1E: {Instruction{"ASL", AbsoluteX}, func(c *CPU) { c.asl(c.absoluteIndexed(c.X, forWrite)) }},
	// Branches take Relative mode: immediate gives the offset byte's address, and
	// the operation reads it and decides.
	// BCC - Branch if Carry Clear
	0x90: {Instruction{"BCC", Relative}, func(c *CPU) { c.bcc(c.immediate()) }},
	// BCS - Branch if Carry Set
	0xB0: {Instruction{"BCS", Relative}, func(c *CPU) { c.bcs(c.immediate()) }},
	// BEQ - Branch if Equal (Z set)
	0xF0: {Instruction{"BEQ", Relative}, func(c *CPU) { c.beq(c.immediate()) }},
	// BIT - Bit Test
	0x24: {Instruction{"BIT", ZeroPage}, func(c *CPU) { c.bit(c.zeroPage()) }},
	0x2C: {Instruction{"BIT", Absolute}, func(c *CPU) { c.bit(c.absolute()) }},
	// BMI - Branch if Minus (N set)
	0x30: {Instruction{"BMI", Relative}, func(c *CPU) { c.bmi(c.immediate()) }},
	// BNE - Branch if Not Equal (Z clear)
	0xD0: {Instruction{"BNE", Relative}, func(c *CPU) { c.bne(c.immediate()) }},
	// BPL - Branch if Plus (N clear)
	0x10: {Instruction{"BPL", Relative}, func(c *CPU) { c.bpl(c.immediate()) }},
	// BRK - Break (software IRQ). Implied for the disassembler, though it skips
	// the byte after it; brk makes all its own accesses (ADR 0004).
	0x00: {Instruction{"BRK", Implied}, func(c *CPU) { c.brk() }},
	// BVC - Branch if Overflow Clear
	0x50: {Instruction{"BVC", Relative}, func(c *CPU) { c.bvc(c.immediate()) }},
	// BVS - Branch if Overflow Set
	0x70: {Instruction{"BVS", Relative}, func(c *CPU) { c.bvs(c.immediate()) }},
	// CLC - Clear Carry
	0x18: {Instruction{"CLC", Implied}, func(c *CPU) { c.implied(c.clc) }},
	// CLD - Clear Decimal
	0xD8: {Instruction{"CLD", Implied}, func(c *CPU) { c.implied(c.cld) }},
	// CLI - Clear Interrupt Disable
	0x58: {Instruction{"CLI", Implied}, func(c *CPU) { c.implied(c.cli) }},
	// CLV - Clear Overflow
	0xB8: {Instruction{"CLV", Implied}, func(c *CPU) { c.implied(c.clv) }},
	// CMP - Compare A
	0xC9: {Instruction{"CMP", Immediate}, func(c *CPU) { c.cmp(c.immediate()) }},
	0xC5: {Instruction{"CMP", ZeroPage}, func(c *CPU) { c.cmp(c.zeroPage()) }},
	0xD5: {Instruction{"CMP", ZeroPageX}, func(c *CPU) { c.cmp(c.zeroPageIndexed(c.X)) }},
	0xCD: {Instruction{"CMP", Absolute}, func(c *CPU) { c.cmp(c.absolute()) }},
	0xDD: {Instruction{"CMP", AbsoluteX}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.X, forRead)) }},
	0xD9: {Instruction{"CMP", AbsoluteY}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.Y, forRead)) }},
	0xC1: {Instruction{"CMP", IndirectX}, func(c *CPU) { c.cmp(c.indirectX()) }},
	0xD1: {Instruction{"CMP", IndirectY}, func(c *CPU) { c.cmp(c.indirectY(forRead)) }},
	// CPX - Compare X
	0xE0: {Instruction{"CPX", Immediate}, func(c *CPU) { c.cpx(c.immediate()) }},
	0xE4: {Instruction{"CPX", ZeroPage}, func(c *CPU) { c.cpx(c.zeroPage()) }},
	0xEC: {Instruction{"CPX", Absolute}, func(c *CPU) { c.cpx(c.absolute()) }},
	// CPY - Compare Y
	0xC0: {Instruction{"CPY", Immediate}, func(c *CPU) { c.cpy(c.immediate()) }},
	0xC4: {Instruction{"CPY", ZeroPage}, func(c *CPU) { c.cpy(c.zeroPage()) }},
	0xCC: {Instruction{"CPY", Absolute}, func(c *CPU) { c.cpy(c.absolute()) }},
	// DEC - Decrement Memory (read-modify-write, so absolute,X is forWrite)
	0xC6: {Instruction{"DEC", ZeroPage}, func(c *CPU) { c.dec(c.zeroPage()) }},
	0xD6: {Instruction{"DEC", ZeroPageX}, func(c *CPU) { c.dec(c.zeroPageIndexed(c.X)) }},
	0xCE: {Instruction{"DEC", Absolute}, func(c *CPU) { c.dec(c.absolute()) }},
	0xDE: {Instruction{"DEC", AbsoluteX}, func(c *CPU) { c.dec(c.absoluteIndexed(c.X, forWrite)) }},
	// DEX - Decrement X
	0xCA: {Instruction{"DEX", Implied}, func(c *CPU) { c.implied(c.dex) }},
	// DEY - Decrement Y
	0x88: {Instruction{"DEY", Implied}, func(c *CPU) { c.implied(c.dey) }},
	// EOR - Bitwise Exclusive OR with A
	0x49: {Instruction{"EOR", Immediate}, func(c *CPU) { c.eor(c.immediate()) }},
	0x45: {Instruction{"EOR", ZeroPage}, func(c *CPU) { c.eor(c.zeroPage()) }},
	0x55: {Instruction{"EOR", ZeroPageX}, func(c *CPU) { c.eor(c.zeroPageIndexed(c.X)) }},
	0x4D: {Instruction{"EOR", Absolute}, func(c *CPU) { c.eor(c.absolute()) }},
	0x5D: {Instruction{"EOR", AbsoluteX}, func(c *CPU) { c.eor(c.absoluteIndexed(c.X, forRead)) }},
	0x59: {Instruction{"EOR", AbsoluteY}, func(c *CPU) { c.eor(c.absoluteIndexed(c.Y, forRead)) }},
	0x41: {Instruction{"EOR", IndirectX}, func(c *CPU) { c.eor(c.indirectX()) }},
	0x51: {Instruction{"EOR", IndirectY}, func(c *CPU) { c.eor(c.indirectY(forRead)) }},
	// INC - Increment Memory (read-modify-write, so absolute,X is forWrite)
	0xE6: {Instruction{"INC", ZeroPage}, func(c *CPU) { c.inc(c.zeroPage()) }},
	0xF6: {Instruction{"INC", ZeroPageX}, func(c *CPU) { c.inc(c.zeroPageIndexed(c.X)) }},
	0xEE: {Instruction{"INC", Absolute}, func(c *CPU) { c.inc(c.absolute()) }},
	0xFE: {Instruction{"INC", AbsoluteX}, func(c *CPU) { c.inc(c.absoluteIndexed(c.X, forWrite)) }},
	// INX - Increment X
	0xE8: {Instruction{"INX", Implied}, func(c *CPU) { c.implied(c.inx) }},
	// INY - Increment Y
	0xC8: {Instruction{"INY", Implied}, func(c *CPU) { c.implied(c.iny) }},
	// JMP - Jump. The operation takes the target address, not a byte there.
	0x4C: {Instruction{"JMP", Absolute}, func(c *CPU) { c.jmp(c.absolute()) }},
	0x6C: {Instruction{"JMP", Indirect}, func(c *CPU) { c.jmp(c.indirect()) }},
	// JSR - Jump to Subroutine. Absolute for the disassembler, but jsr fetches its
	// own operand, around its pushes (ADR 0004).
	0x20: {Instruction{"JSR", Absolute}, func(c *CPU) { c.jsr() }},
	// LDA - Load A
	0xA9: {Instruction{"LDA", Immediate}, func(c *CPU) { c.lda(c.immediate()) }},
	0xA5: {Instruction{"LDA", ZeroPage}, func(c *CPU) { c.lda(c.zeroPage()) }},
	0xB5: {Instruction{"LDA", ZeroPageX}, func(c *CPU) { c.lda(c.zeroPageIndexed(c.X)) }},
	0xAD: {Instruction{"LDA", Absolute}, func(c *CPU) { c.lda(c.absolute()) }},
	0xBD: {Instruction{"LDA", AbsoluteX}, func(c *CPU) { c.lda(c.absoluteIndexed(c.X, forRead)) }},
	0xB9: {Instruction{"LDA", AbsoluteY}, func(c *CPU) { c.lda(c.absoluteIndexed(c.Y, forRead)) }},
	0xA1: {Instruction{"LDA", IndirectX}, func(c *CPU) { c.lda(c.indirectX()) }},
	0xB1: {Instruction{"LDA", IndirectY}, func(c *CPU) { c.lda(c.indirectY(forRead)) }},
	// LDX - Load X (its indexed forms use Y, as X is the destination)
	0xA2: {Instruction{"LDX", Immediate}, func(c *CPU) { c.ldx(c.immediate()) }},
	0xA6: {Instruction{"LDX", ZeroPage}, func(c *CPU) { c.ldx(c.zeroPage()) }},
	0xB6: {Instruction{"LDX", ZeroPageY}, func(c *CPU) { c.ldx(c.zeroPageIndexed(c.Y)) }},
	0xAE: {Instruction{"LDX", Absolute}, func(c *CPU) { c.ldx(c.absolute()) }},
	0xBE: {Instruction{"LDX", AbsoluteY}, func(c *CPU) { c.ldx(c.absoluteIndexed(c.Y, forRead)) }},
	// LDY - Load Y
	0xA0: {Instruction{"LDY", Immediate}, func(c *CPU) { c.ldy(c.immediate()) }},
	0xA4: {Instruction{"LDY", ZeroPage}, func(c *CPU) { c.ldy(c.zeroPage()) }},
	0xB4: {Instruction{"LDY", ZeroPageX}, func(c *CPU) { c.ldy(c.zeroPageIndexed(c.X)) }},
	0xAC: {Instruction{"LDY", Absolute}, func(c *CPU) { c.ldy(c.absolute()) }},
	0xBC: {Instruction{"LDY", AbsoluteX}, func(c *CPU) { c.ldy(c.absoluteIndexed(c.X, forRead)) }},
	// LSR - Logical Shift Right (memory forms read-modify-write, as ASL)
	0x4A: {Instruction{"LSR", Accumulator}, func(c *CPU) { c.accumulator(c.shiftRight) }},
	0x46: {Instruction{"LSR", ZeroPage}, func(c *CPU) { c.lsr(c.zeroPage()) }},
	0x56: {Instruction{"LSR", ZeroPageX}, func(c *CPU) { c.lsr(c.zeroPageIndexed(c.X)) }},
	0x4E: {Instruction{"LSR", Absolute}, func(c *CPU) { c.lsr(c.absolute()) }},
	0x5E: {Instruction{"LSR", AbsoluteX}, func(c *CPU) { c.lsr(c.absoluteIndexed(c.X, forWrite)) }},
	// NOP - No Operation
	0xEA: {Instruction{"NOP", Implied}, func(c *CPU) { c.implied(c.nop) }},
	// ORA - Bitwise OR with A
	0x09: {Instruction{"ORA", Immediate}, func(c *CPU) { c.ora(c.immediate()) }},
	0x05: {Instruction{"ORA", ZeroPage}, func(c *CPU) { c.ora(c.zeroPage()) }},
	0x15: {Instruction{"ORA", ZeroPageX}, func(c *CPU) { c.ora(c.zeroPageIndexed(c.X)) }},
	0x0D: {Instruction{"ORA", Absolute}, func(c *CPU) { c.ora(c.absolute()) }},
	0x1D: {Instruction{"ORA", AbsoluteX}, func(c *CPU) { c.ora(c.absoluteIndexed(c.X, forRead)) }},
	0x19: {Instruction{"ORA", AbsoluteY}, func(c *CPU) { c.ora(c.absoluteIndexed(c.Y, forRead)) }},
	0x01: {Instruction{"ORA", IndirectX}, func(c *CPU) { c.ora(c.indirectX()) }},
	0x11: {Instruction{"ORA", IndirectY}, func(c *CPU) { c.ora(c.indirectY(forRead)) }},
	// PHA - Push A
	0x48: {Instruction{"PHA", Implied}, func(c *CPU) { c.implied(c.pha) }},
	// PHP - Push P (with B and U set in the pushed copy)
	0x08: {Instruction{"PHP", Implied}, func(c *CPU) { c.implied(c.php) }},
	// PLA - Pull A
	0x68: {Instruction{"PLA", Implied}, func(c *CPU) { c.implied(c.pla) }},
	// PLP - Pull P
	0x28: {Instruction{"PLP", Implied}, func(c *CPU) { c.implied(c.plp) }},
	// ROL - Rotate Left through Carry (memory forms read-modify-write, as ASL)
	0x2A: {Instruction{"ROL", Accumulator}, func(c *CPU) { c.accumulator(c.rotateLeft) }},
	0x26: {Instruction{"ROL", ZeroPage}, func(c *CPU) { c.rol(c.zeroPage()) }},
	0x36: {Instruction{"ROL", ZeroPageX}, func(c *CPU) { c.rol(c.zeroPageIndexed(c.X)) }},
	0x2E: {Instruction{"ROL", Absolute}, func(c *CPU) { c.rol(c.absolute()) }},
	0x3E: {Instruction{"ROL", AbsoluteX}, func(c *CPU) { c.rol(c.absoluteIndexed(c.X, forWrite)) }},
	// ROR - Rotate Right through Carry (memory forms read-modify-write, as ASL)
	0x6A: {Instruction{"ROR", Accumulator}, func(c *CPU) { c.accumulator(c.rotateRight) }},
	0x66: {Instruction{"ROR", ZeroPage}, func(c *CPU) { c.ror(c.zeroPage()) }},
	0x76: {Instruction{"ROR", ZeroPageX}, func(c *CPU) { c.ror(c.zeroPageIndexed(c.X)) }},
	0x6E: {Instruction{"ROR", Absolute}, func(c *CPU) { c.ror(c.absolute()) }},
	0x7E: {Instruction{"ROR", AbsoluteX}, func(c *CPU) { c.ror(c.absoluteIndexed(c.X, forWrite)) }},
	// RTI - Return from Interrupt (makes all its own accesses)
	0x40: {Instruction{"RTI", Implied}, func(c *CPU) { c.rti() }},
	// RTS - Return from Subroutine (makes all its own accesses)
	0x60: {Instruction{"RTS", Implied}, func(c *CPU) { c.rts() }},
	// SBC - Subtract with Carry
	0xE9: {Instruction{"SBC", Immediate}, func(c *CPU) { c.sbc(c.immediate()) }},
	0xE5: {Instruction{"SBC", ZeroPage}, func(c *CPU) { c.sbc(c.zeroPage()) }},
	0xF5: {Instruction{"SBC", ZeroPageX}, func(c *CPU) { c.sbc(c.zeroPageIndexed(c.X)) }},
	0xED: {Instruction{"SBC", Absolute}, func(c *CPU) { c.sbc(c.absolute()) }},
	0xFD: {Instruction{"SBC", AbsoluteX}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.X, forRead)) }},
	0xF9: {Instruction{"SBC", AbsoluteY}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.Y, forRead)) }},
	0xE1: {Instruction{"SBC", IndirectX}, func(c *CPU) { c.sbc(c.indirectX()) }},
	0xF1: {Instruction{"SBC", IndirectY}, func(c *CPU) { c.sbc(c.indirectY(forRead)) }},
	// SEC - Set Carry
	0x38: {Instruction{"SEC", Implied}, func(c *CPU) { c.implied(c.sec) }},
	// SED - Set Decimal (stored, but the NES ignores it)
	0xF8: {Instruction{"SED", Implied}, func(c *CPU) { c.implied(c.sed) }},
	// SEI - Set Interrupt Disable
	0x78: {Instruction{"SEI", Implied}, func(c *CPU) { c.implied(c.sei) }},
	// STA - Store A. No immediate form, and its indexed forms are forWrite.
	0x85: {Instruction{"STA", ZeroPage}, func(c *CPU) { c.sta(c.zeroPage()) }},
	0x95: {Instruction{"STA", ZeroPageX}, func(c *CPU) { c.sta(c.zeroPageIndexed(c.X)) }},
	0x8D: {Instruction{"STA", Absolute}, func(c *CPU) { c.sta(c.absolute()) }},
	0x9D: {Instruction{"STA", AbsoluteX}, func(c *CPU) { c.sta(c.absoluteIndexed(c.X, forWrite)) }},
	0x99: {Instruction{"STA", AbsoluteY}, func(c *CPU) { c.sta(c.absoluteIndexed(c.Y, forWrite)) }},
	0x81: {Instruction{"STA", IndirectX}, func(c *CPU) { c.sta(c.indirectX()) }},
	0x91: {Instruction{"STA", IndirectY}, func(c *CPU) { c.sta(c.indirectY(forWrite)) }},
	// STX - Store X
	0x86: {Instruction{"STX", ZeroPage}, func(c *CPU) { c.stx(c.zeroPage()) }},
	0x96: {Instruction{"STX", ZeroPageY}, func(c *CPU) { c.stx(c.zeroPageIndexed(c.Y)) }},
	0x8E: {Instruction{"STX", Absolute}, func(c *CPU) { c.stx(c.absolute()) }},
	// STY - Store Y
	0x84: {Instruction{"STY", ZeroPage}, func(c *CPU) { c.sty(c.zeroPage()) }},
	0x94: {Instruction{"STY", ZeroPageX}, func(c *CPU) { c.sty(c.zeroPageIndexed(c.X)) }},
	0x8C: {Instruction{"STY", Absolute}, func(c *CPU) { c.sty(c.absolute()) }},
	// TAX - Transfer A to X
	0xAA: {Instruction{"TAX", Implied}, func(c *CPU) { c.implied(c.tax) }},
	// TAY - Transfer A to Y
	0xA8: {Instruction{"TAY", Implied}, func(c *CPU) { c.implied(c.tay) }},
	// TSX - Transfer SP to X
	0xBA: {Instruction{"TSX", Implied}, func(c *CPU) { c.implied(c.tsx) }},
	// TXA - Transfer X to A
	0x8A: {Instruction{"TXA", Implied}, func(c *CPU) { c.implied(c.txa) }},
	// TXS - Transfer X to SP (sets no flags)
	0x9A: {Instruction{"TXS", Implied}, func(c *CPU) { c.implied(c.txs) }},
	// TYA - Transfer Y to A
	0x98: {Instruction{"TYA", Implied}, func(c *CPU) { c.implied(c.tya) }},
}
