package cpu

type Mode uint8

const (
	Implied Mode = iota
	Accumulator
	Immediate
	ZeroPage
	ZeroPageX
	ZeroPageY
	Absolute
	AbsoluteX
	AbsoluteY
	Indirect
	IndirectX
	IndirectY
	Relative
)

func (m Mode) Length() int {
	switch m {
	case Implied, Accumulator:
		return 1
	case Immediate, ZeroPage, ZeroPageX, ZeroPageY, IndirectX, IndirectY, Relative:
		return 2
	case Absolute, AbsoluteX, AbsoluteY, Indirect:
		return 3
	default:
		panic("unsupported opcode")
	}
}

type Instruction struct {
	Mnemonic string
	Mode     Mode
}

func Decode(opcode uint8) (Instruction, bool) {
	return opcodes[opcode].Instruction, validOpcode(opcode)
}

type opcodeEntry struct {
	Instruction
	op func(*CPU)
}

func validOpcode(opcode uint8) bool {
	return opcodes[opcode].Mnemonic != ""
}

var opcodes = [256]opcodeEntry{
	// ADC
	0x69: {Instruction{"ADC", Immediate}, func(c *CPU) { c.adc(c.immediate()) }},
	0x65: {Instruction{"ADC", ZeroPage}, func(c *CPU) { c.adc(c.zeroPage()) }},
	0x75: {Instruction{"ADC", ZeroPageX}, func(c *CPU) { c.adc(c.zeroPageIndexed(c.X)) }},
	0x6D: {Instruction{"ADC", Absolute}, func(c *CPU) { c.adc(c.absolute()) }},
	0x7D: {Instruction{"ADC", AbsoluteX}, func(c *CPU) { c.adc(c.absoluteIndexed(c.X, forRead)) }},
	0x79: {Instruction{"ADC", AbsoluteY}, func(c *CPU) { c.adc(c.absoluteIndexed(c.Y, forRead)) }},
	0x61: {Instruction{"ADC", IndirectX}, func(c *CPU) { c.adc(c.indirectX()) }},
	0x71: {Instruction{"ADC", IndirectY}, func(c *CPU) { c.adc(c.indirectY(forRead)) }},
	// AND
	0x29: {Instruction{"AND", Immediate}, func(c *CPU) { c.and(c.immediate()) }},
	0x25: {Instruction{"AND", ZeroPage}, func(c *CPU) { c.and(c.zeroPage()) }},
	0x35: {Instruction{"AND", ZeroPageX}, func(c *CPU) { c.and(c.zeroPageIndexed(c.X)) }},
	0x2D: {Instruction{"AND", Absolute}, func(c *CPU) { c.and(c.absolute()) }},
	0x3D: {Instruction{"AND", AbsoluteX}, func(c *CPU) { c.and(c.absoluteIndexed(c.X, forRead)) }},
	0x39: {Instruction{"AND", AbsoluteY}, func(c *CPU) { c.and(c.absoluteIndexed(c.Y, forRead)) }},
	0x21: {Instruction{"AND", IndirectX}, func(c *CPU) { c.and(c.indirectX()) }},
	0x31: {Instruction{"AND", IndirectY}, func(c *CPU) { c.and(c.indirectY(forRead)) }},
	// ASL
	0x0A: {Instruction{"ASL", Accumulator}, func(c *CPU) { c.accumulator(c.shiftLeft) }},
	0x06: {Instruction{"ASL", ZeroPage}, func(c *CPU) { c.asl(c.zeroPage()) }},
	0x16: {Instruction{"ASL", ZeroPageX}, func(c *CPU) { c.asl(c.zeroPageIndexed(c.X)) }},
	0x0E: {Instruction{"ASL", Absolute}, func(c *CPU) { c.asl(c.absolute()) }},
	0x1E: {Instruction{"ASL", AbsoluteX}, func(c *CPU) { c.asl(c.absoluteIndexed(c.X, forWrite)) }},
	// BCC
	0x90: {Instruction{"BCC", Relative}, func(c *CPU) { c.bcc(c.immediate()) }},
	// BCS
	0xB0: {Instruction{"BCS", Relative}, func(c *CPU) { c.bcs(c.immediate()) }},
	// BEQ
	0xF0: {Instruction{"BEQ", Relative}, func(c *CPU) { c.beq(c.immediate()) }},
	// BIT
	0x24: {Instruction{"BIT", ZeroPage}, func(c *CPU) { c.bit(c.zeroPage()) }},
	0x2C: {Instruction{"BIT", Absolute}, func(c *CPU) { c.bit(c.absolute()) }},
	// BMI
	0x30: {Instruction{"BMI", Relative}, func(c *CPU) { c.bmi(c.immediate()) }},
	// BNE
	0xD0: {Instruction{"BNE", Relative}, func(c *CPU) { c.bne(c.immediate()) }},
	// BPL
	0x10: {Instruction{"BPL", Relative}, func(c *CPU) { c.bpl(c.immediate()) }},
	// BRK
	0x00: {Instruction{"BRK", Implied}, func(c *CPU) { c.brk() }},
	// BVC
	0x50: {Instruction{"BVC", Relative}, func(c *CPU) { c.bvc(c.immediate()) }},
	// BVS
	0x70: {Instruction{"BVS", Relative}, func(c *CPU) { c.bvs(c.immediate()) }},
	// CLC
	0x18: {Instruction{"CLC", Implied}, func(c *CPU) { c.implied(c.clc) }},
	// CLD
	0xD8: {Instruction{"CLD", Implied}, func(c *CPU) { c.implied(c.cld) }},
	// CLI
	0x58: {Instruction{"CLI", Implied}, func(c *CPU) { c.implied(c.cli) }},
	// CLV
	0xB8: {Instruction{"CLV", Implied}, func(c *CPU) { c.implied(c.clv) }},
	// CMP
	0xC9: {Instruction{"CMP", Immediate}, func(c *CPU) { c.cmp(c.immediate()) }},
	0xC5: {Instruction{"CMP", ZeroPage}, func(c *CPU) { c.cmp(c.zeroPage()) }},
	0xD5: {Instruction{"CMP", ZeroPageX}, func(c *CPU) { c.cmp(c.zeroPageIndexed(c.X)) }},
	0xCD: {Instruction{"CMP", Absolute}, func(c *CPU) { c.cmp(c.absolute()) }},
	0xDD: {Instruction{"CMP", AbsoluteX}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.X, forRead)) }},
	0xD9: {Instruction{"CMP", AbsoluteY}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.Y, forRead)) }},
	0xC1: {Instruction{"CMP", IndirectX}, func(c *CPU) { c.cmp(c.indirectX()) }},
	0xD1: {Instruction{"CMP", IndirectY}, func(c *CPU) { c.cmp(c.indirectY(forRead)) }},
	// CPX
	0xE0: {Instruction{"CPX", Immediate}, func(c *CPU) { c.cpx(c.immediate()) }},
	0xE4: {Instruction{"CPX", ZeroPage}, func(c *CPU) { c.cpx(c.zeroPage()) }},
	0xEC: {Instruction{"CPX", Absolute}, func(c *CPU) { c.cpx(c.absolute()) }},
	// CPY
	0xC0: {Instruction{"CPY", Immediate}, func(c *CPU) { c.cpy(c.immediate()) }},
	0xC4: {Instruction{"CPY", ZeroPage}, func(c *CPU) { c.cpy(c.zeroPage()) }},
	0xCC: {Instruction{"CPY", Absolute}, func(c *CPU) { c.cpy(c.absolute()) }},
	// DEC
	0xC6: {Instruction{"DEC", ZeroPage}, func(c *CPU) { c.dec(c.zeroPage()) }},
	0xD6: {Instruction{"DEC", ZeroPageX}, func(c *CPU) { c.dec(c.zeroPageIndexed(c.X)) }},
	0xCE: {Instruction{"DEC", Absolute}, func(c *CPU) { c.dec(c.absolute()) }},
	0xDE: {Instruction{"DEC", AbsoluteX}, func(c *CPU) { c.dec(c.absoluteIndexed(c.X, forWrite)) }},
	// DEX
	0xCA: {Instruction{"DEX", Implied}, func(c *CPU) { c.implied(c.dex) }},
	// DEY
	0x88: {Instruction{"DEY", Implied}, func(c *CPU) { c.implied(c.dey) }},
	// EOR
	0x49: {Instruction{"EOR", Immediate}, func(c *CPU) { c.eor(c.immediate()) }},
	0x45: {Instruction{"EOR", ZeroPage}, func(c *CPU) { c.eor(c.zeroPage()) }},
	0x55: {Instruction{"EOR", ZeroPageX}, func(c *CPU) { c.eor(c.zeroPageIndexed(c.X)) }},
	0x4D: {Instruction{"EOR", Absolute}, func(c *CPU) { c.eor(c.absolute()) }},
	0x5D: {Instruction{"EOR", AbsoluteX}, func(c *CPU) { c.eor(c.absoluteIndexed(c.X, forRead)) }},
	0x59: {Instruction{"EOR", AbsoluteY}, func(c *CPU) { c.eor(c.absoluteIndexed(c.Y, forRead)) }},
	0x41: {Instruction{"EOR", IndirectX}, func(c *CPU) { c.eor(c.indirectX()) }},
	0x51: {Instruction{"EOR", IndirectY}, func(c *CPU) { c.eor(c.indirectY(forRead)) }},
	// INC
	0xE6: {Instruction{"INC", ZeroPage}, func(c *CPU) { c.inc(c.zeroPage()) }},
	0xF6: {Instruction{"INC", ZeroPageX}, func(c *CPU) { c.inc(c.zeroPageIndexed(c.X)) }},
	0xEE: {Instruction{"INC", Absolute}, func(c *CPU) { c.inc(c.absolute()) }},
	0xFE: {Instruction{"INC", AbsoluteX}, func(c *CPU) { c.inc(c.absoluteIndexed(c.X, forWrite)) }},
	// INX
	0xE8: {Instruction{"INX", Implied}, func(c *CPU) { c.implied(c.inx) }},
	// INY
	0xC8: {Instruction{"INY", Implied}, func(c *CPU) { c.implied(c.iny) }},
	// JMP
	0x4C: {Instruction{"JMP", Absolute}, func(c *CPU) { c.jmp(c.absolute()) }},
	0x6C: {Instruction{"JMP", Indirect}, func(c *CPU) { c.jmp(c.indirect()) }},
	// JSR
	0x20: {Instruction{"JSR", Absolute}, func(c *CPU) { c.jsr() }},
	// LDA
	0xA9: {Instruction{"LDA", Immediate}, func(c *CPU) { c.lda(c.immediate()) }},
	0xA5: {Instruction{"LDA", ZeroPage}, func(c *CPU) { c.lda(c.zeroPage()) }},
	0xB5: {Instruction{"LDA", ZeroPageX}, func(c *CPU) { c.lda(c.zeroPageIndexed(c.X)) }},
	0xAD: {Instruction{"LDA", Absolute}, func(c *CPU) { c.lda(c.absolute()) }},
	0xBD: {Instruction{"LDA", AbsoluteX}, func(c *CPU) { c.lda(c.absoluteIndexed(c.X, forRead)) }},
	0xB9: {Instruction{"LDA", AbsoluteY}, func(c *CPU) { c.lda(c.absoluteIndexed(c.Y, forRead)) }},
	0xA1: {Instruction{"LDA", IndirectX}, func(c *CPU) { c.lda(c.indirectX()) }},
	0xB1: {Instruction{"LDA", IndirectY}, func(c *CPU) { c.lda(c.indirectY(forRead)) }},
	// LDX
	0xA2: {Instruction{"LDX", Immediate}, func(c *CPU) { c.ldx(c.immediate()) }},
	0xA6: {Instruction{"LDX", ZeroPage}, func(c *CPU) { c.ldx(c.zeroPage()) }},
	0xB6: {Instruction{"LDX", ZeroPageY}, func(c *CPU) { c.ldx(c.zeroPageIndexed(c.Y)) }},
	0xAE: {Instruction{"LDX", Absolute}, func(c *CPU) { c.ldx(c.absolute()) }},
	0xBE: {Instruction{"LDX", AbsoluteY}, func(c *CPU) { c.ldx(c.absoluteIndexed(c.Y, forRead)) }},
	// LDY
	0xA0: {Instruction{"LDY", Immediate}, func(c *CPU) { c.ldy(c.immediate()) }},
	0xA4: {Instruction{"LDY", ZeroPage}, func(c *CPU) { c.ldy(c.zeroPage()) }},
	0xB4: {Instruction{"LDY", ZeroPageX}, func(c *CPU) { c.ldy(c.zeroPageIndexed(c.X)) }},
	0xAC: {Instruction{"LDY", Absolute}, func(c *CPU) { c.ldy(c.absolute()) }},
	0xBC: {Instruction{"LDY", AbsoluteX}, func(c *CPU) { c.ldy(c.absoluteIndexed(c.X, forRead)) }},
	// LSR
	0x4A: {Instruction{"LSR", Accumulator}, func(c *CPU) { c.accumulator(c.shiftRight) }},
	0x46: {Instruction{"LSR", ZeroPage}, func(c *CPU) { c.lsr(c.zeroPage()) }},
	0x56: {Instruction{"LSR", ZeroPageX}, func(c *CPU) { c.lsr(c.zeroPageIndexed(c.X)) }},
	0x4E: {Instruction{"LSR", Absolute}, func(c *CPU) { c.lsr(c.absolute()) }},
	0x5E: {Instruction{"LSR", AbsoluteX}, func(c *CPU) { c.lsr(c.absoluteIndexed(c.X, forWrite)) }},
	// NOP
	0xEA: {Instruction{"NOP", Implied}, func(c *CPU) { c.implied(c.nop) }},
	// ORA
	0x09: {Instruction{"ORA", Immediate}, func(c *CPU) { c.ora(c.immediate()) }},
	0x05: {Instruction{"ORA", ZeroPage}, func(c *CPU) { c.ora(c.zeroPage()) }},
	0x15: {Instruction{"ORA", ZeroPageX}, func(c *CPU) { c.ora(c.zeroPageIndexed(c.X)) }},
	0x0D: {Instruction{"ORA", Absolute}, func(c *CPU) { c.ora(c.absolute()) }},
	0x1D: {Instruction{"ORA", AbsoluteX}, func(c *CPU) { c.ora(c.absoluteIndexed(c.X, forRead)) }},
	0x19: {Instruction{"ORA", AbsoluteY}, func(c *CPU) { c.ora(c.absoluteIndexed(c.Y, forRead)) }},
	0x01: {Instruction{"ORA", IndirectX}, func(c *CPU) { c.ora(c.indirectX()) }},
	0x11: {Instruction{"ORA", IndirectY}, func(c *CPU) { c.ora(c.indirectY(forRead)) }},
	// PHA
	0x48: {Instruction{"PHA", Implied}, func(c *CPU) { c.implied(c.pha) }},
	// PHP
	0x08: {Instruction{"PHP", Implied}, func(c *CPU) { c.implied(c.php) }},
	// PLA
	0x68: {Instruction{"PLA", Implied}, func(c *CPU) { c.implied(c.pla) }},
	// PLP
	0x28: {Instruction{"PLP", Implied}, func(c *CPU) { c.implied(c.plp) }},
	// ROL
	0x2A: {Instruction{"ROL", Accumulator}, func(c *CPU) { c.accumulator(c.rotateLeft) }},
	0x26: {Instruction{"ROL", ZeroPage}, func(c *CPU) { c.rol(c.zeroPage()) }},
	0x36: {Instruction{"ROL", ZeroPageX}, func(c *CPU) { c.rol(c.zeroPageIndexed(c.X)) }},
	0x2E: {Instruction{"ROL", Absolute}, func(c *CPU) { c.rol(c.absolute()) }},
	0x3E: {Instruction{"ROL", AbsoluteX}, func(c *CPU) { c.rol(c.absoluteIndexed(c.X, forWrite)) }},
	// ROR
	0x6A: {Instruction{"ROR", Accumulator}, func(c *CPU) { c.accumulator(c.rotateRight) }},
	0x66: {Instruction{"ROR", ZeroPage}, func(c *CPU) { c.ror(c.zeroPage()) }},
	0x76: {Instruction{"ROR", ZeroPageX}, func(c *CPU) { c.ror(c.zeroPageIndexed(c.X)) }},
	0x6E: {Instruction{"ROR", Absolute}, func(c *CPU) { c.ror(c.absolute()) }},
	0x7E: {Instruction{"ROR", AbsoluteX}, func(c *CPU) { c.ror(c.absoluteIndexed(c.X, forWrite)) }},
	// RTI
	0x40: {Instruction{"RTI", Implied}, func(c *CPU) { c.rti() }},
	// RTS
	0x60: {Instruction{"RTS", Implied}, func(c *CPU) { c.rts() }},
	// SBC
	0xE9: {Instruction{"SBC", Immediate}, func(c *CPU) { c.sbc(c.immediate()) }},
	0xE5: {Instruction{"SBC", ZeroPage}, func(c *CPU) { c.sbc(c.zeroPage()) }},
	0xF5: {Instruction{"SBC", ZeroPageX}, func(c *CPU) { c.sbc(c.zeroPageIndexed(c.X)) }},
	0xED: {Instruction{"SBC", Absolute}, func(c *CPU) { c.sbc(c.absolute()) }},
	0xFD: {Instruction{"SBC", AbsoluteX}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.X, forRead)) }},
	0xF9: {Instruction{"SBC", AbsoluteY}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.Y, forRead)) }},
	0xE1: {Instruction{"SBC", IndirectX}, func(c *CPU) { c.sbc(c.indirectX()) }},
	0xF1: {Instruction{"SBC", IndirectY}, func(c *CPU) { c.sbc(c.indirectY(forRead)) }},
	// SEC
	0x38: {Instruction{"SEC", Implied}, func(c *CPU) { c.implied(c.sec) }},
	// SED
	0xF8: {Instruction{"SED", Implied}, func(c *CPU) { c.implied(c.sed) }},
	// SEI
	0x78: {Instruction{"SEI", Implied}, func(c *CPU) { c.implied(c.sei) }},
	// STA
	0x85: {Instruction{"STA", ZeroPage}, func(c *CPU) { c.sta(c.zeroPage()) }},
	0x95: {Instruction{"STA", ZeroPageX}, func(c *CPU) { c.sta(c.zeroPageIndexed(c.X)) }},
	0x8D: {Instruction{"STA", Absolute}, func(c *CPU) { c.sta(c.absolute()) }},
	0x9D: {Instruction{"STA", AbsoluteX}, func(c *CPU) { c.sta(c.absoluteIndexed(c.X, forWrite)) }},
	0x99: {Instruction{"STA", AbsoluteY}, func(c *CPU) { c.sta(c.absoluteIndexed(c.Y, forWrite)) }},
	0x81: {Instruction{"STA", IndirectX}, func(c *CPU) { c.sta(c.indirectX()) }},
	0x91: {Instruction{"STA", IndirectY}, func(c *CPU) { c.sta(c.indirectY(forWrite)) }},
	// STX
	0x86: {Instruction{"STX", ZeroPage}, func(c *CPU) { c.stx(c.zeroPage()) }},
	0x96: {Instruction{"STX", ZeroPageY}, func(c *CPU) { c.stx(c.zeroPageIndexed(c.Y)) }},
	0x8E: {Instruction{"STX", Absolute}, func(c *CPU) { c.stx(c.absolute()) }},
	// STY
	0x84: {Instruction{"STY", ZeroPage}, func(c *CPU) { c.sty(c.zeroPage()) }},
	0x94: {Instruction{"STY", ZeroPageX}, func(c *CPU) { c.sty(c.zeroPageIndexed(c.X)) }},
	0x8C: {Instruction{"STY", Absolute}, func(c *CPU) { c.sty(c.absolute()) }},
	// TAX
	0xAA: {Instruction{"TAX", Implied}, func(c *CPU) { c.implied(c.tax) }},
	// TAY
	0xA8: {Instruction{"TAY", Implied}, func(c *CPU) { c.implied(c.tay) }},
	// TSX
	0xBA: {Instruction{"TSX", Implied}, func(c *CPU) { c.implied(c.tsx) }},
	// TXA
	0x8A: {Instruction{"TXA", Implied}, func(c *CPU) { c.implied(c.txa) }},
	// TXS
	0x9A: {Instruction{"TXS", Implied}, func(c *CPU) { c.implied(c.txs) }},
	// TYA
	0x98: {Instruction{"TYA", Implied}, func(c *CPU) { c.implied(c.tya) }},
}
