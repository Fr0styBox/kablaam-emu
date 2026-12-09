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

var opcodes [256]operation

func (m Mode) Length() int {
	switch m {
	case Implied, Accumulator:
		return 1
	case Immediate, ZeroPage, ZeroPageX, ZeroPageY, IndirectX, IndirectY, Relative:
		return 2
	case Absolute, AbsoluteX, AbsoluteY, Indirect:
		return 3
	default:
		return 0
	}
}

type operation struct {
	Instruction Instruction
	op          func(*CPU)
}

type Instruction struct {
	Mnemonic string
	Mode     Mode
}

func Decode(opcode uint8) (Instruction, bool) {
	return opcodes[opcode].Instruction, opcodes[opcode].Instruction.Mnemonic != ""
}

func init() {
	// ADC
	opcodes[0x69] = operation{Instruction{"ADC", Immediate}, func(c *CPU) { c.adc(c.immediate()) }}
	opcodes[0x65] = operation{Instruction{"ADC", ZeroPage}, func(c *CPU) { c.adc(c.zeroPage()) }}
	opcodes[0x75] = operation{Instruction{"ADC", ZeroPageX}, func(c *CPU) { c.adc(c.zeroPageIndexed(c.X)) }}
	opcodes[0x6D] = operation{Instruction{"ADC", Absolute}, func(c *CPU) { c.adc(c.absolute()) }}
	opcodes[0x7D] = operation{Instruction{"ADC", AbsoluteX}, func(c *CPU) { c.adc(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x79] = operation{Instruction{"ADC", AbsoluteY}, func(c *CPU) { c.adc(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x61] = operation{Instruction{"ADC", IndirectX}, func(c *CPU) { c.adc(c.indirectX()) }}
	opcodes[0x71] = operation{Instruction{"ADC", IndirectY}, func(c *CPU) { c.adc(c.indirectY(forRead)) }}
	// AND
	opcodes[0x29] = operation{Instruction{"AND", Immediate}, func(c *CPU) { c.and(c.immediate()) }}
	opcodes[0x25] = operation{Instruction{"AND", ZeroPage}, func(c *CPU) { c.and(c.zeroPage()) }}
	opcodes[0x35] = operation{Instruction{"AND", ZeroPageX}, func(c *CPU) { c.and(c.zeroPageIndexed(c.X)) }}
	opcodes[0x2D] = operation{Instruction{"AND", Absolute}, func(c *CPU) { c.and(c.absolute()) }}
	opcodes[0x3D] = operation{Instruction{"AND", AbsoluteX}, func(c *CPU) { c.and(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x39] = operation{Instruction{"AND", AbsoluteY}, func(c *CPU) { c.and(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x21] = operation{Instruction{"AND", IndirectX}, func(c *CPU) { c.and(c.indirectX()) }}
	opcodes[0x31] = operation{Instruction{"AND", IndirectY}, func(c *CPU) { c.and(c.indirectY(forRead)) }}
	// ASL
	opcodes[0x0A] = operation{Instruction{"ASL", Accumulator}, func(c *CPU) { c.accumulator(c.shiftLeft) }}
	opcodes[0x06] = operation{Instruction{"ASL", ZeroPage}, func(c *CPU) { c.asl(c.zeroPage()) }}
	opcodes[0x16] = operation{Instruction{"ASL", ZeroPageX}, func(c *CPU) { c.asl(c.zeroPageIndexed(c.X)) }}
	opcodes[0x0E] = operation{Instruction{"ASL", Absolute}, func(c *CPU) { c.asl(c.absolute()) }}
	opcodes[0x1E] = operation{Instruction{"ASL", AbsoluteX}, func(c *CPU) { c.asl(c.absoluteIndexed(c.X, forWrite)) }}
	// BCC
	opcodes[0x90] = operation{Instruction{"BCC", Relative}, func(c *CPU) { c.bcc(c.immediate()) }}
	// BCS
	opcodes[0xB0] = operation{Instruction{"BCS", Relative}, func(c *CPU) { c.bcs(c.immediate()) }}
	// BEQ
	opcodes[0xF0] = operation{Instruction{"BEQ", Relative}, func(c *CPU) { c.beq(c.immediate()) }}
	// BIT
	opcodes[0x24] = operation{Instruction{"BIT", ZeroPage}, func(c *CPU) { c.bit(c.zeroPage()) }}
	opcodes[0x2C] = operation{Instruction{"BIT", Absolute}, func(c *CPU) { c.bit(c.absolute()) }}
	// BMI
	opcodes[0x30] = operation{Instruction{"BMI", Relative}, func(c *CPU) { c.bmi(c.immediate()) }}
	// BNE
	opcodes[0xD0] = operation{Instruction{"BNE", Relative}, func(c *CPU) { c.bne(c.immediate()) }}
	// BPL
	opcodes[0x10] = operation{Instruction{"BPL", Relative}, func(c *CPU) { c.bpl(c.immediate()) }}
	// BRK
	opcodes[0x00] = operation{Instruction{"BRK", Implied}, func(c *CPU) { c.brk() }}
	// BVC
	opcodes[0x50] = operation{Instruction{"BVC", Relative}, func(c *CPU) { c.bvc(c.immediate()) }}
	// BVS
	opcodes[0x70] = operation{Instruction{"BVS", Relative}, func(c *CPU) { c.bvs(c.immediate()) }}
	// CLC
	opcodes[0x18] = operation{Instruction{"CLC", Implied}, func(c *CPU) { c.implied(c.clc) }}
	// CLD
	opcodes[0xD8] = operation{Instruction{"CLD", Implied}, func(c *CPU) { c.implied(c.cld) }}
	// CLI
	opcodes[0x58] = operation{Instruction{"CLI", Implied}, func(c *CPU) { c.implied(c.cli) }}
	// CLV
	opcodes[0xB8] = operation{Instruction{"CLV", Implied}, func(c *CPU) { c.implied(c.clv) }}
	// CMP
	opcodes[0xC9] = operation{Instruction{"CMP", Immediate}, func(c *CPU) { c.cmp(c.immediate()) }}
	opcodes[0xC5] = operation{Instruction{"CMP", ZeroPage}, func(c *CPU) { c.cmp(c.zeroPage()) }}
	opcodes[0xD5] = operation{Instruction{"CMP", ZeroPageX}, func(c *CPU) { c.cmp(c.zeroPageIndexed(c.X)) }}
	opcodes[0xCD] = operation{Instruction{"CMP", Absolute}, func(c *CPU) { c.cmp(c.absolute()) }}
	opcodes[0xDD] = operation{Instruction{"CMP", AbsoluteX}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0xD9] = operation{Instruction{"CMP", AbsoluteY}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0xC1] = operation{Instruction{"CMP", IndirectX}, func(c *CPU) { c.cmp(c.indirectX()) }}
	opcodes[0xD1] = operation{Instruction{"CMP", IndirectY}, func(c *CPU) { c.cmp(c.indirectY(forRead)) }}
	// CPX
	opcodes[0xE0] = operation{Instruction{"CPX", Immediate}, func(c *CPU) { c.cpx(c.immediate()) }}
	opcodes[0xE4] = operation{Instruction{"CPX", ZeroPage}, func(c *CPU) { c.cpx(c.zeroPage()) }}
	opcodes[0xEC] = operation{Instruction{"CPX", Absolute}, func(c *CPU) { c.cpx(c.absolute()) }}
	// CPY
	opcodes[0xC0] = operation{Instruction{"CPY", Immediate}, func(c *CPU) { c.cpy(c.immediate()) }}
	opcodes[0xC4] = operation{Instruction{"CPY", ZeroPage}, func(c *CPU) { c.cpy(c.zeroPage()) }}
	opcodes[0xCC] = operation{Instruction{"CPY", Absolute}, func(c *CPU) { c.cpy(c.absolute()) }}
	// DEC
	opcodes[0xC6] = operation{Instruction{"DEC", ZeroPage}, func(c *CPU) { c.dec(c.zeroPage()) }}
	opcodes[0xD6] = operation{Instruction{"DEC", ZeroPageX}, func(c *CPU) { c.dec(c.zeroPageIndexed(c.X)) }}
	opcodes[0xCE] = operation{Instruction{"DEC", Absolute}, func(c *CPU) { c.dec(c.absolute()) }}
	opcodes[0xDE] = operation{Instruction{"DEC", AbsoluteX}, func(c *CPU) { c.dec(c.absoluteIndexed(c.X, forWrite)) }}
	// DEX
	opcodes[0xCA] = operation{Instruction{"DEX", Implied}, func(c *CPU) { c.implied(c.dex) }}
	// DEY
	opcodes[0x88] = operation{Instruction{"DEY", Implied}, func(c *CPU) { c.implied(c.dey) }}
	// EOR
	opcodes[0x49] = operation{Instruction{"EOR", Immediate}, func(c *CPU) { c.eor(c.immediate()) }}
	opcodes[0x45] = operation{Instruction{"EOR", ZeroPage}, func(c *CPU) { c.eor(c.zeroPage()) }}
	opcodes[0x55] = operation{Instruction{"EOR", ZeroPageX}, func(c *CPU) { c.eor(c.zeroPageIndexed(c.X)) }}
	opcodes[0x4D] = operation{Instruction{"EOR", Absolute}, func(c *CPU) { c.eor(c.absolute()) }}
	opcodes[0x5D] = operation{Instruction{"EOR", AbsoluteX}, func(c *CPU) { c.eor(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x59] = operation{Instruction{"EOR", AbsoluteY}, func(c *CPU) { c.eor(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x41] = operation{Instruction{"EOR", IndirectX}, func(c *CPU) { c.eor(c.indirectX()) }}
	opcodes[0x51] = operation{Instruction{"EOR", IndirectY}, func(c *CPU) { c.eor(c.indirectY(forRead)) }}
	// INC
	opcodes[0xE6] = operation{Instruction{"INC", ZeroPage}, func(c *CPU) { c.inc(c.zeroPage()) }}
	opcodes[0xF6] = operation{Instruction{"INC", ZeroPageX}, func(c *CPU) { c.inc(c.zeroPageIndexed(c.X)) }}
	opcodes[0xEE] = operation{Instruction{"INC", Absolute}, func(c *CPU) { c.inc(c.absolute()) }}
	opcodes[0xFE] = operation{Instruction{"INC", AbsoluteX}, func(c *CPU) { c.inc(c.absoluteIndexed(c.X, forWrite)) }}
	// INX
	opcodes[0xE8] = operation{Instruction{"INX", Implied}, func(c *CPU) { c.implied(c.inx) }}
	// INY
	opcodes[0xC8] = operation{Instruction{"INY", Implied}, func(c *CPU) { c.implied(c.iny) }}
	// JMP
	opcodes[0x4C] = operation{Instruction{"JMP", Absolute}, func(c *CPU) { c.jmp(c.absolute()) }}
	opcodes[0x6C] = operation{Instruction{"JMP", Indirect}, func(c *CPU) { c.jmp(c.indirect()) }}
	// JSR
	opcodes[0x20] = operation{Instruction{"JSR", Absolute}, func(c *CPU) { c.jsr() }}
	// LDA
	opcodes[0xA9] = operation{Instruction{"LDA", Immediate}, func(c *CPU) { c.lda(c.immediate()) }}
	opcodes[0xA5] = operation{Instruction{"LDA", ZeroPage}, func(c *CPU) { c.lda(c.zeroPage()) }}
	opcodes[0xB5] = operation{Instruction{"LDA", ZeroPageX}, func(c *CPU) { c.lda(c.zeroPageIndexed(c.X)) }}
	opcodes[0xAD] = operation{Instruction{"LDA", Absolute}, func(c *CPU) { c.lda(c.absolute()) }}
	opcodes[0xBD] = operation{Instruction{"LDA", AbsoluteX}, func(c *CPU) { c.lda(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0xB9] = operation{Instruction{"LDA", AbsoluteY}, func(c *CPU) { c.lda(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0xA1] = operation{Instruction{"LDA", IndirectX}, func(c *CPU) { c.lda(c.indirectX()) }}
	opcodes[0xB1] = operation{Instruction{"LDA", IndirectY}, func(c *CPU) { c.lda(c.indirectY(forRead)) }}
	// LDX
	opcodes[0xA2] = operation{Instruction{"LDX", Immediate}, func(c *CPU) { c.ldx(c.immediate()) }}
	opcodes[0xA6] = operation{Instruction{"LDX", ZeroPage}, func(c *CPU) { c.ldx(c.zeroPage()) }}
	opcodes[0xB6] = operation{Instruction{"LDX", ZeroPageY}, func(c *CPU) { c.ldx(c.zeroPageIndexed(c.Y)) }}
	opcodes[0xAE] = operation{Instruction{"LDX", Absolute}, func(c *CPU) { c.ldx(c.absolute()) }}
	opcodes[0xBE] = operation{Instruction{"LDX", AbsoluteY}, func(c *CPU) { c.ldx(c.absoluteIndexed(c.Y, forRead)) }}
	// LDY
	opcodes[0xA0] = operation{Instruction{"LDY", Immediate}, func(c *CPU) { c.ldy(c.immediate()) }}
	opcodes[0xA4] = operation{Instruction{"LDY", ZeroPage}, func(c *CPU) { c.ldy(c.zeroPage()) }}
	opcodes[0xB4] = operation{Instruction{"LDY", ZeroPageX}, func(c *CPU) { c.ldy(c.zeroPageIndexed(c.X)) }}
	opcodes[0xAC] = operation{Instruction{"LDY", Absolute}, func(c *CPU) { c.ldy(c.absolute()) }}
	opcodes[0xBC] = operation{Instruction{"LDY", AbsoluteX}, func(c *CPU) { c.ldy(c.absoluteIndexed(c.X, forRead)) }}
	// LSR
	opcodes[0x4A] = operation{Instruction{"LSR", Accumulator}, func(c *CPU) { c.accumulator(c.shiftRight) }}
	opcodes[0x46] = operation{Instruction{"LSR", ZeroPage}, func(c *CPU) { c.lsr(c.zeroPage()) }}
	opcodes[0x56] = operation{Instruction{"LSR", ZeroPageX}, func(c *CPU) { c.lsr(c.zeroPageIndexed(c.X)) }}
	opcodes[0x4E] = operation{Instruction{"LSR", Absolute}, func(c *CPU) { c.lsr(c.absolute()) }}
	opcodes[0x5E] = operation{Instruction{"LSR", AbsoluteX}, func(c *CPU) { c.lsr(c.absoluteIndexed(c.X, forWrite)) }}
	// NOP
	opcodes[0xEA] = operation{Instruction{"NOP", Implied}, func(c *CPU) { c.implied(c.nop) }}
	// ORA
	opcodes[0x09] = operation{Instruction{"ORA", Immediate}, func(c *CPU) { c.ora(c.immediate()) }}
	opcodes[0x05] = operation{Instruction{"ORA", ZeroPage}, func(c *CPU) { c.ora(c.zeroPage()) }}
	opcodes[0x15] = operation{Instruction{"ORA", ZeroPageX}, func(c *CPU) { c.ora(c.zeroPageIndexed(c.X)) }}
	opcodes[0x0D] = operation{Instruction{"ORA", Absolute}, func(c *CPU) { c.ora(c.absolute()) }}
	opcodes[0x1D] = operation{Instruction{"ORA", AbsoluteX}, func(c *CPU) { c.ora(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x19] = operation{Instruction{"ORA", AbsoluteY}, func(c *CPU) { c.ora(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x01] = operation{Instruction{"ORA", IndirectX}, func(c *CPU) { c.ora(c.indirectX()) }}
	opcodes[0x11] = operation{Instruction{"ORA", IndirectY}, func(c *CPU) { c.ora(c.indirectY(forRead)) }}
	// PHA
	opcodes[0x48] = operation{Instruction{"PHA", Implied}, func(c *CPU) { c.implied(c.pha) }}
	// PHP
	opcodes[0x08] = operation{Instruction{"PHP", Implied}, func(c *CPU) { c.implied(c.php) }}
	// PLA
	opcodes[0x68] = operation{Instruction{"PLA", Implied}, func(c *CPU) { c.implied(c.pla) }}
	// PLP
	opcodes[0x28] = operation{Instruction{"PLP", Implied}, func(c *CPU) { c.implied(c.plp) }}
	// ROL
	opcodes[0x2A] = operation{Instruction{"ROL", Accumulator}, func(c *CPU) { c.accumulator(c.rotateLeft) }}
	opcodes[0x26] = operation{Instruction{"ROL", ZeroPage}, func(c *CPU) { c.rol(c.zeroPage()) }}
	opcodes[0x36] = operation{Instruction{"ROL", ZeroPageX}, func(c *CPU) { c.rol(c.zeroPageIndexed(c.X)) }}
	opcodes[0x2E] = operation{Instruction{"ROL", Absolute}, func(c *CPU) { c.rol(c.absolute()) }}
	opcodes[0x3E] = operation{Instruction{"ROL", AbsoluteX}, func(c *CPU) { c.rol(c.absoluteIndexed(c.X, forWrite)) }}
	// ROR
	opcodes[0x6A] = operation{Instruction{"ROR", Accumulator}, func(c *CPU) { c.accumulator(c.rotateRight) }}
	opcodes[0x66] = operation{Instruction{"ROR", ZeroPage}, func(c *CPU) { c.ror(c.zeroPage()) }}
	opcodes[0x76] = operation{Instruction{"ROR", ZeroPageX}, func(c *CPU) { c.ror(c.zeroPageIndexed(c.X)) }}
	opcodes[0x6E] = operation{Instruction{"ROR", Absolute}, func(c *CPU) { c.ror(c.absolute()) }}
	opcodes[0x7E] = operation{Instruction{"ROR", AbsoluteX}, func(c *CPU) { c.ror(c.absoluteIndexed(c.X, forWrite)) }}
	// RTI
	opcodes[0x40] = operation{Instruction{"RTI", Implied}, func(c *CPU) { c.rti() }}
	// RTS
	opcodes[0x60] = operation{Instruction{"RTS", Implied}, func(c *CPU) { c.rts() }}
	// SBC
	opcodes[0xE9] = operation{Instruction{"SBC", Immediate}, func(c *CPU) { c.sbc(c.immediate()) }}
	opcodes[0xE5] = operation{Instruction{"SBC", ZeroPage}, func(c *CPU) { c.sbc(c.zeroPage()) }}
	opcodes[0xF5] = operation{Instruction{"SBC", ZeroPageX}, func(c *CPU) { c.sbc(c.zeroPageIndexed(c.X)) }}
	opcodes[0xED] = operation{Instruction{"SBC", Absolute}, func(c *CPU) { c.sbc(c.absolute()) }}
	opcodes[0xFD] = operation{Instruction{"SBC", AbsoluteX}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0xF9] = operation{Instruction{"SBC", AbsoluteY}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0xE1] = operation{Instruction{"SBC", IndirectX}, func(c *CPU) { c.sbc(c.indirectX()) }}
	opcodes[0xF1] = operation{Instruction{"SBC", IndirectY}, func(c *CPU) { c.sbc(c.indirectY(forRead)) }}
	// SEC
	opcodes[0x38] = operation{Instruction{"SEC", Implied}, func(c *CPU) { c.implied(c.sec) }}
	// SED
	opcodes[0xF8] = operation{Instruction{"SED", Implied}, func(c *CPU) { c.implied(c.sed) }}
	// SEI
	opcodes[0x78] = operation{Instruction{"SEI", Implied}, func(c *CPU) { c.implied(c.sei) }}
	// STA
	opcodes[0x85] = operation{Instruction{"STA", ZeroPage}, func(c *CPU) { c.sta(c.zeroPage()) }}
	opcodes[0x95] = operation{Instruction{"STA", ZeroPageX}, func(c *CPU) { c.sta(c.zeroPageIndexed(c.X)) }}
	opcodes[0x8D] = operation{Instruction{"STA", Absolute}, func(c *CPU) { c.sta(c.absolute()) }}
	opcodes[0x9D] = operation{Instruction{"STA", AbsoluteX}, func(c *CPU) { c.sta(c.absoluteIndexed(c.X, forWrite)) }}
	opcodes[0x99] = operation{Instruction{"STA", AbsoluteY}, func(c *CPU) { c.sta(c.absoluteIndexed(c.Y, forWrite)) }}
	opcodes[0x81] = operation{Instruction{"STA", IndirectX}, func(c *CPU) { c.sta(c.indirectX()) }}
	opcodes[0x91] = operation{Instruction{"STA", IndirectY}, func(c *CPU) { c.sta(c.indirectY(forWrite)) }}
	// STX
	opcodes[0x86] = operation{Instruction{"STX", ZeroPage}, func(c *CPU) { c.stx(c.zeroPage()) }}
	opcodes[0x96] = operation{Instruction{"STX", ZeroPageY}, func(c *CPU) { c.stx(c.zeroPageIndexed(c.Y)) }}
	opcodes[0x8E] = operation{Instruction{"STX", Absolute}, func(c *CPU) { c.stx(c.absolute()) }}
	// STY
	opcodes[0x84] = operation{Instruction{"STY", ZeroPage}, func(c *CPU) { c.sty(c.zeroPage()) }}
	opcodes[0x94] = operation{Instruction{"STY", ZeroPageX}, func(c *CPU) { c.sty(c.zeroPageIndexed(c.X)) }}
	opcodes[0x8C] = operation{Instruction{"STY", Absolute}, func(c *CPU) { c.sty(c.absolute()) }}
	// TAX
	opcodes[0xAA] = operation{Instruction{"TAX", Implied}, func(c *CPU) { c.implied(c.tax) }}
	// TAY
	opcodes[0xA8] = operation{Instruction{"TAY", Implied}, func(c *CPU) { c.implied(c.tay) }}
	// TSX
	opcodes[0xBA] = operation{Instruction{"TSX", Implied}, func(c *CPU) { c.implied(c.tsx) }}
	// TXA
	opcodes[0x8A] = operation{Instruction{"TXA", Implied}, func(c *CPU) { c.implied(c.txa) }}
	// TXS
	opcodes[0x9A] = operation{Instruction{"TXS", Implied}, func(c *CPU) { c.implied(c.txs) }}
	// TYA
	opcodes[0x98] = operation{Instruction{"TYA", Implied}, func(c *CPU) { c.implied(c.tya) }}
}
