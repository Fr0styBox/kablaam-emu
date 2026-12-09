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

var opcodes [256]opCodeEntry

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

type opCodeEntry struct {
	Instruction
	op func(*CPU)
}

type Instruction struct {
	Mnemonic string
	Mode     Mode
}

func Decode(opcode uint8) (Instruction, bool) {
	return opcodes[opcode].Instruction, validOpCode(opcode)
}

func validOpCode(opcode uint8) bool {
	return opcodes[opcode].Mnemonic != ""
}

func init() {
	// ADC
	opcodes[0x69] = opCodeEntry{Instruction{"ADC", Immediate}, func(c *CPU) { c.adc(c.immediate()) }}
	opcodes[0x65] = opCodeEntry{Instruction{"ADC", ZeroPage}, func(c *CPU) { c.adc(c.zeroPage()) }}
	opcodes[0x75] = opCodeEntry{Instruction{"ADC", ZeroPageX}, func(c *CPU) { c.adc(c.zeroPageIndexed(c.X)) }}
	opcodes[0x6D] = opCodeEntry{Instruction{"ADC", Absolute}, func(c *CPU) { c.adc(c.absolute()) }}
	opcodes[0x7D] = opCodeEntry{Instruction{"ADC", AbsoluteX}, func(c *CPU) { c.adc(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x79] = opCodeEntry{Instruction{"ADC", AbsoluteY}, func(c *CPU) { c.adc(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x61] = opCodeEntry{Instruction{"ADC", IndirectX}, func(c *CPU) { c.adc(c.indirectX()) }}
	opcodes[0x71] = opCodeEntry{Instruction{"ADC", IndirectY}, func(c *CPU) { c.adc(c.indirectY(forRead)) }}
	// AND
	opcodes[0x29] = opCodeEntry{Instruction{"AND", Immediate}, func(c *CPU) { c.and(c.immediate()) }}
	opcodes[0x25] = opCodeEntry{Instruction{"AND", ZeroPage}, func(c *CPU) { c.and(c.zeroPage()) }}
	opcodes[0x35] = opCodeEntry{Instruction{"AND", ZeroPageX}, func(c *CPU) { c.and(c.zeroPageIndexed(c.X)) }}
	opcodes[0x2D] = opCodeEntry{Instruction{"AND", Absolute}, func(c *CPU) { c.and(c.absolute()) }}
	opcodes[0x3D] = opCodeEntry{Instruction{"AND", AbsoluteX}, func(c *CPU) { c.and(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x39] = opCodeEntry{Instruction{"AND", AbsoluteY}, func(c *CPU) { c.and(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x21] = opCodeEntry{Instruction{"AND", IndirectX}, func(c *CPU) { c.and(c.indirectX()) }}
	opcodes[0x31] = opCodeEntry{Instruction{"AND", IndirectY}, func(c *CPU) { c.and(c.indirectY(forRead)) }}
	// ASL
	opcodes[0x0A] = opCodeEntry{Instruction{"ASL", Accumulator}, func(c *CPU) { c.accumulator(c.shiftLeft) }}
	opcodes[0x06] = opCodeEntry{Instruction{"ASL", ZeroPage}, func(c *CPU) { c.asl(c.zeroPage()) }}
	opcodes[0x16] = opCodeEntry{Instruction{"ASL", ZeroPageX}, func(c *CPU) { c.asl(c.zeroPageIndexed(c.X)) }}
	opcodes[0x0E] = opCodeEntry{Instruction{"ASL", Absolute}, func(c *CPU) { c.asl(c.absolute()) }}
	opcodes[0x1E] = opCodeEntry{Instruction{"ASL", AbsoluteX}, func(c *CPU) { c.asl(c.absoluteIndexed(c.X, forWrite)) }}
	// BCC
	opcodes[0x90] = opCodeEntry{Instruction{"BCC", Relative}, func(c *CPU) { c.bcc(c.immediate()) }}
	// BCS
	opcodes[0xB0] = opCodeEntry{Instruction{"BCS", Relative}, func(c *CPU) { c.bcs(c.immediate()) }}
	// BEQ
	opcodes[0xF0] = opCodeEntry{Instruction{"BEQ", Relative}, func(c *CPU) { c.beq(c.immediate()) }}
	// BIT
	opcodes[0x24] = opCodeEntry{Instruction{"BIT", ZeroPage}, func(c *CPU) { c.bit(c.zeroPage()) }}
	opcodes[0x2C] = opCodeEntry{Instruction{"BIT", Absolute}, func(c *CPU) { c.bit(c.absolute()) }}
	// BMI
	opcodes[0x30] = opCodeEntry{Instruction{"BMI", Relative}, func(c *CPU) { c.bmi(c.immediate()) }}
	// BNE
	opcodes[0xD0] = opCodeEntry{Instruction{"BNE", Relative}, func(c *CPU) { c.bne(c.immediate()) }}
	// BPL
	opcodes[0x10] = opCodeEntry{Instruction{"BPL", Relative}, func(c *CPU) { c.bpl(c.immediate()) }}
	// BRK
	opcodes[0x00] = opCodeEntry{Instruction{"BRK", Implied}, func(c *CPU) { c.brk() }}
	// BVC
	opcodes[0x50] = opCodeEntry{Instruction{"BVC", Relative}, func(c *CPU) { c.bvc(c.immediate()) }}
	// BVS
	opcodes[0x70] = opCodeEntry{Instruction{"BVS", Relative}, func(c *CPU) { c.bvs(c.immediate()) }}
	// CLC
	opcodes[0x18] = opCodeEntry{Instruction{"CLC", Implied}, func(c *CPU) { c.implied(c.clc) }}
	// CLD
	opcodes[0xD8] = opCodeEntry{Instruction{"CLD", Implied}, func(c *CPU) { c.implied(c.cld) }}
	// CLI
	opcodes[0x58] = opCodeEntry{Instruction{"CLI", Implied}, func(c *CPU) { c.implied(c.cli) }}
	// CLV
	opcodes[0xB8] = opCodeEntry{Instruction{"CLV", Implied}, func(c *CPU) { c.implied(c.clv) }}
	// CMP
	opcodes[0xC9] = opCodeEntry{Instruction{"CMP", Immediate}, func(c *CPU) { c.cmp(c.immediate()) }}
	opcodes[0xC5] = opCodeEntry{Instruction{"CMP", ZeroPage}, func(c *CPU) { c.cmp(c.zeroPage()) }}
	opcodes[0xD5] = opCodeEntry{Instruction{"CMP", ZeroPageX}, func(c *CPU) { c.cmp(c.zeroPageIndexed(c.X)) }}
	opcodes[0xCD] = opCodeEntry{Instruction{"CMP", Absolute}, func(c *CPU) { c.cmp(c.absolute()) }}
	opcodes[0xDD] = opCodeEntry{Instruction{"CMP", AbsoluteX}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0xD9] = opCodeEntry{Instruction{"CMP", AbsoluteY}, func(c *CPU) { c.cmp(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0xC1] = opCodeEntry{Instruction{"CMP", IndirectX}, func(c *CPU) { c.cmp(c.indirectX()) }}
	opcodes[0xD1] = opCodeEntry{Instruction{"CMP", IndirectY}, func(c *CPU) { c.cmp(c.indirectY(forRead)) }}
	// CPX
	opcodes[0xE0] = opCodeEntry{Instruction{"CPX", Immediate}, func(c *CPU) { c.cpx(c.immediate()) }}
	opcodes[0xE4] = opCodeEntry{Instruction{"CPX", ZeroPage}, func(c *CPU) { c.cpx(c.zeroPage()) }}
	opcodes[0xEC] = opCodeEntry{Instruction{"CPX", Absolute}, func(c *CPU) { c.cpx(c.absolute()) }}
	// CPY
	opcodes[0xC0] = opCodeEntry{Instruction{"CPY", Immediate}, func(c *CPU) { c.cpy(c.immediate()) }}
	opcodes[0xC4] = opCodeEntry{Instruction{"CPY", ZeroPage}, func(c *CPU) { c.cpy(c.zeroPage()) }}
	opcodes[0xCC] = opCodeEntry{Instruction{"CPY", Absolute}, func(c *CPU) { c.cpy(c.absolute()) }}
	// DEC
	opcodes[0xC6] = opCodeEntry{Instruction{"DEC", ZeroPage}, func(c *CPU) { c.dec(c.zeroPage()) }}
	opcodes[0xD6] = opCodeEntry{Instruction{"DEC", ZeroPageX}, func(c *CPU) { c.dec(c.zeroPageIndexed(c.X)) }}
	opcodes[0xCE] = opCodeEntry{Instruction{"DEC", Absolute}, func(c *CPU) { c.dec(c.absolute()) }}
	opcodes[0xDE] = opCodeEntry{Instruction{"DEC", AbsoluteX}, func(c *CPU) { c.dec(c.absoluteIndexed(c.X, forWrite)) }}
	// DEX
	opcodes[0xCA] = opCodeEntry{Instruction{"DEX", Implied}, func(c *CPU) { c.implied(c.dex) }}
	// DEY
	opcodes[0x88] = opCodeEntry{Instruction{"DEY", Implied}, func(c *CPU) { c.implied(c.dey) }}
	// EOR
	opcodes[0x49] = opCodeEntry{Instruction{"EOR", Immediate}, func(c *CPU) { c.eor(c.immediate()) }}
	opcodes[0x45] = opCodeEntry{Instruction{"EOR", ZeroPage}, func(c *CPU) { c.eor(c.zeroPage()) }}
	opcodes[0x55] = opCodeEntry{Instruction{"EOR", ZeroPageX}, func(c *CPU) { c.eor(c.zeroPageIndexed(c.X)) }}
	opcodes[0x4D] = opCodeEntry{Instruction{"EOR", Absolute}, func(c *CPU) { c.eor(c.absolute()) }}
	opcodes[0x5D] = opCodeEntry{Instruction{"EOR", AbsoluteX}, func(c *CPU) { c.eor(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x59] = opCodeEntry{Instruction{"EOR", AbsoluteY}, func(c *CPU) { c.eor(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x41] = opCodeEntry{Instruction{"EOR", IndirectX}, func(c *CPU) { c.eor(c.indirectX()) }}
	opcodes[0x51] = opCodeEntry{Instruction{"EOR", IndirectY}, func(c *CPU) { c.eor(c.indirectY(forRead)) }}
	// INC
	opcodes[0xE6] = opCodeEntry{Instruction{"INC", ZeroPage}, func(c *CPU) { c.inc(c.zeroPage()) }}
	opcodes[0xF6] = opCodeEntry{Instruction{"INC", ZeroPageX}, func(c *CPU) { c.inc(c.zeroPageIndexed(c.X)) }}
	opcodes[0xEE] = opCodeEntry{Instruction{"INC", Absolute}, func(c *CPU) { c.inc(c.absolute()) }}
	opcodes[0xFE] = opCodeEntry{Instruction{"INC", AbsoluteX}, func(c *CPU) { c.inc(c.absoluteIndexed(c.X, forWrite)) }}
	// INX
	opcodes[0xE8] = opCodeEntry{Instruction{"INX", Implied}, func(c *CPU) { c.implied(c.inx) }}
	// INY
	opcodes[0xC8] = opCodeEntry{Instruction{"INY", Implied}, func(c *CPU) { c.implied(c.iny) }}
	// JMP
	opcodes[0x4C] = opCodeEntry{Instruction{"JMP", Absolute}, func(c *CPU) { c.jmp(c.absolute()) }}
	opcodes[0x6C] = opCodeEntry{Instruction{"JMP", Indirect}, func(c *CPU) { c.jmp(c.indirect()) }}
	// JSR
	opcodes[0x20] = opCodeEntry{Instruction{"JSR", Absolute}, func(c *CPU) { c.jsr() }}
	// LDA
	opcodes[0xA9] = opCodeEntry{Instruction{"LDA", Immediate}, func(c *CPU) { c.lda(c.immediate()) }}
	opcodes[0xA5] = opCodeEntry{Instruction{"LDA", ZeroPage}, func(c *CPU) { c.lda(c.zeroPage()) }}
	opcodes[0xB5] = opCodeEntry{Instruction{"LDA", ZeroPageX}, func(c *CPU) { c.lda(c.zeroPageIndexed(c.X)) }}
	opcodes[0xAD] = opCodeEntry{Instruction{"LDA", Absolute}, func(c *CPU) { c.lda(c.absolute()) }}
	opcodes[0xBD] = opCodeEntry{Instruction{"LDA", AbsoluteX}, func(c *CPU) { c.lda(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0xB9] = opCodeEntry{Instruction{"LDA", AbsoluteY}, func(c *CPU) { c.lda(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0xA1] = opCodeEntry{Instruction{"LDA", IndirectX}, func(c *CPU) { c.lda(c.indirectX()) }}
	opcodes[0xB1] = opCodeEntry{Instruction{"LDA", IndirectY}, func(c *CPU) { c.lda(c.indirectY(forRead)) }}
	// LDX
	opcodes[0xA2] = opCodeEntry{Instruction{"LDX", Immediate}, func(c *CPU) { c.ldx(c.immediate()) }}
	opcodes[0xA6] = opCodeEntry{Instruction{"LDX", ZeroPage}, func(c *CPU) { c.ldx(c.zeroPage()) }}
	opcodes[0xB6] = opCodeEntry{Instruction{"LDX", ZeroPageY}, func(c *CPU) { c.ldx(c.zeroPageIndexed(c.Y)) }}
	opcodes[0xAE] = opCodeEntry{Instruction{"LDX", Absolute}, func(c *CPU) { c.ldx(c.absolute()) }}
	opcodes[0xBE] = opCodeEntry{Instruction{"LDX", AbsoluteY}, func(c *CPU) { c.ldx(c.absoluteIndexed(c.Y, forRead)) }}
	// LDY
	opcodes[0xA0] = opCodeEntry{Instruction{"LDY", Immediate}, func(c *CPU) { c.ldy(c.immediate()) }}
	opcodes[0xA4] = opCodeEntry{Instruction{"LDY", ZeroPage}, func(c *CPU) { c.ldy(c.zeroPage()) }}
	opcodes[0xB4] = opCodeEntry{Instruction{"LDY", ZeroPageX}, func(c *CPU) { c.ldy(c.zeroPageIndexed(c.X)) }}
	opcodes[0xAC] = opCodeEntry{Instruction{"LDY", Absolute}, func(c *CPU) { c.ldy(c.absolute()) }}
	opcodes[0xBC] = opCodeEntry{Instruction{"LDY", AbsoluteX}, func(c *CPU) { c.ldy(c.absoluteIndexed(c.X, forRead)) }}
	// LSR
	opcodes[0x4A] = opCodeEntry{Instruction{"LSR", Accumulator}, func(c *CPU) { c.accumulator(c.shiftRight) }}
	opcodes[0x46] = opCodeEntry{Instruction{"LSR", ZeroPage}, func(c *CPU) { c.lsr(c.zeroPage()) }}
	opcodes[0x56] = opCodeEntry{Instruction{"LSR", ZeroPageX}, func(c *CPU) { c.lsr(c.zeroPageIndexed(c.X)) }}
	opcodes[0x4E] = opCodeEntry{Instruction{"LSR", Absolute}, func(c *CPU) { c.lsr(c.absolute()) }}
	opcodes[0x5E] = opCodeEntry{Instruction{"LSR", AbsoluteX}, func(c *CPU) { c.lsr(c.absoluteIndexed(c.X, forWrite)) }}
	// NOP
	opcodes[0xEA] = opCodeEntry{Instruction{"NOP", Implied}, func(c *CPU) { c.implied(c.nop) }}
	// ORA
	opcodes[0x09] = opCodeEntry{Instruction{"ORA", Immediate}, func(c *CPU) { c.ora(c.immediate()) }}
	opcodes[0x05] = opCodeEntry{Instruction{"ORA", ZeroPage}, func(c *CPU) { c.ora(c.zeroPage()) }}
	opcodes[0x15] = opCodeEntry{Instruction{"ORA", ZeroPageX}, func(c *CPU) { c.ora(c.zeroPageIndexed(c.X)) }}
	opcodes[0x0D] = opCodeEntry{Instruction{"ORA", Absolute}, func(c *CPU) { c.ora(c.absolute()) }}
	opcodes[0x1D] = opCodeEntry{Instruction{"ORA", AbsoluteX}, func(c *CPU) { c.ora(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0x19] = opCodeEntry{Instruction{"ORA", AbsoluteY}, func(c *CPU) { c.ora(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0x01] = opCodeEntry{Instruction{"ORA", IndirectX}, func(c *CPU) { c.ora(c.indirectX()) }}
	opcodes[0x11] = opCodeEntry{Instruction{"ORA", IndirectY}, func(c *CPU) { c.ora(c.indirectY(forRead)) }}
	// PHA
	opcodes[0x48] = opCodeEntry{Instruction{"PHA", Implied}, func(c *CPU) { c.implied(c.pha) }}
	// PHP
	opcodes[0x08] = opCodeEntry{Instruction{"PHP", Implied}, func(c *CPU) { c.implied(c.php) }}
	// PLA
	opcodes[0x68] = opCodeEntry{Instruction{"PLA", Implied}, func(c *CPU) { c.implied(c.pla) }}
	// PLP
	opcodes[0x28] = opCodeEntry{Instruction{"PLP", Implied}, func(c *CPU) { c.implied(c.plp) }}
	// ROL
	opcodes[0x2A] = opCodeEntry{Instruction{"ROL", Accumulator}, func(c *CPU) { c.accumulator(c.rotateLeft) }}
	opcodes[0x26] = opCodeEntry{Instruction{"ROL", ZeroPage}, func(c *CPU) { c.rol(c.zeroPage()) }}
	opcodes[0x36] = opCodeEntry{Instruction{"ROL", ZeroPageX}, func(c *CPU) { c.rol(c.zeroPageIndexed(c.X)) }}
	opcodes[0x2E] = opCodeEntry{Instruction{"ROL", Absolute}, func(c *CPU) { c.rol(c.absolute()) }}
	opcodes[0x3E] = opCodeEntry{Instruction{"ROL", AbsoluteX}, func(c *CPU) { c.rol(c.absoluteIndexed(c.X, forWrite)) }}
	// ROR
	opcodes[0x6A] = opCodeEntry{Instruction{"ROR", Accumulator}, func(c *CPU) { c.accumulator(c.rotateRight) }}
	opcodes[0x66] = opCodeEntry{Instruction{"ROR", ZeroPage}, func(c *CPU) { c.ror(c.zeroPage()) }}
	opcodes[0x76] = opCodeEntry{Instruction{"ROR", ZeroPageX}, func(c *CPU) { c.ror(c.zeroPageIndexed(c.X)) }}
	opcodes[0x6E] = opCodeEntry{Instruction{"ROR", Absolute}, func(c *CPU) { c.ror(c.absolute()) }}
	opcodes[0x7E] = opCodeEntry{Instruction{"ROR", AbsoluteX}, func(c *CPU) { c.ror(c.absoluteIndexed(c.X, forWrite)) }}
	// RTI
	opcodes[0x40] = opCodeEntry{Instruction{"RTI", Implied}, func(c *CPU) { c.rti() }}
	// RTS
	opcodes[0x60] = opCodeEntry{Instruction{"RTS", Implied}, func(c *CPU) { c.rts() }}
	// SBC
	opcodes[0xE9] = opCodeEntry{Instruction{"SBC", Immediate}, func(c *CPU) { c.sbc(c.immediate()) }}
	opcodes[0xE5] = opCodeEntry{Instruction{"SBC", ZeroPage}, func(c *CPU) { c.sbc(c.zeroPage()) }}
	opcodes[0xF5] = opCodeEntry{Instruction{"SBC", ZeroPageX}, func(c *CPU) { c.sbc(c.zeroPageIndexed(c.X)) }}
	opcodes[0xED] = opCodeEntry{Instruction{"SBC", Absolute}, func(c *CPU) { c.sbc(c.absolute()) }}
	opcodes[0xFD] = opCodeEntry{Instruction{"SBC", AbsoluteX}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.X, forRead)) }}
	opcodes[0xF9] = opCodeEntry{Instruction{"SBC", AbsoluteY}, func(c *CPU) { c.sbc(c.absoluteIndexed(c.Y, forRead)) }}
	opcodes[0xE1] = opCodeEntry{Instruction{"SBC", IndirectX}, func(c *CPU) { c.sbc(c.indirectX()) }}
	opcodes[0xF1] = opCodeEntry{Instruction{"SBC", IndirectY}, func(c *CPU) { c.sbc(c.indirectY(forRead)) }}
	// SEC
	opcodes[0x38] = opCodeEntry{Instruction{"SEC", Implied}, func(c *CPU) { c.implied(c.sec) }}
	// SED
	opcodes[0xF8] = opCodeEntry{Instruction{"SED", Implied}, func(c *CPU) { c.implied(c.sed) }}
	// SEI
	opcodes[0x78] = opCodeEntry{Instruction{"SEI", Implied}, func(c *CPU) { c.implied(c.sei) }}
	// STA
	opcodes[0x85] = opCodeEntry{Instruction{"STA", ZeroPage}, func(c *CPU) { c.sta(c.zeroPage()) }}
	opcodes[0x95] = opCodeEntry{Instruction{"STA", ZeroPageX}, func(c *CPU) { c.sta(c.zeroPageIndexed(c.X)) }}
	opcodes[0x8D] = opCodeEntry{Instruction{"STA", Absolute}, func(c *CPU) { c.sta(c.absolute()) }}
	opcodes[0x9D] = opCodeEntry{Instruction{"STA", AbsoluteX}, func(c *CPU) { c.sta(c.absoluteIndexed(c.X, forWrite)) }}
	opcodes[0x99] = opCodeEntry{Instruction{"STA", AbsoluteY}, func(c *CPU) { c.sta(c.absoluteIndexed(c.Y, forWrite)) }}
	opcodes[0x81] = opCodeEntry{Instruction{"STA", IndirectX}, func(c *CPU) { c.sta(c.indirectX()) }}
	opcodes[0x91] = opCodeEntry{Instruction{"STA", IndirectY}, func(c *CPU) { c.sta(c.indirectY(forWrite)) }}
	// STX
	opcodes[0x86] = opCodeEntry{Instruction{"STX", ZeroPage}, func(c *CPU) { c.stx(c.zeroPage()) }}
	opcodes[0x96] = opCodeEntry{Instruction{"STX", ZeroPageY}, func(c *CPU) { c.stx(c.zeroPageIndexed(c.Y)) }}
	opcodes[0x8E] = opCodeEntry{Instruction{"STX", Absolute}, func(c *CPU) { c.stx(c.absolute()) }}
	// STY
	opcodes[0x84] = opCodeEntry{Instruction{"STY", ZeroPage}, func(c *CPU) { c.sty(c.zeroPage()) }}
	opcodes[0x94] = opCodeEntry{Instruction{"STY", ZeroPageX}, func(c *CPU) { c.sty(c.zeroPageIndexed(c.X)) }}
	opcodes[0x8C] = opCodeEntry{Instruction{"STY", Absolute}, func(c *CPU) { c.sty(c.absolute()) }}
	// TAX
	opcodes[0xAA] = opCodeEntry{Instruction{"TAX", Implied}, func(c *CPU) { c.implied(c.tax) }}
	// TAY
	opcodes[0xA8] = opCodeEntry{Instruction{"TAY", Implied}, func(c *CPU) { c.implied(c.tay) }}
	// TSX
	opcodes[0xBA] = opCodeEntry{Instruction{"TSX", Implied}, func(c *CPU) { c.implied(c.tsx) }}
	// TXA
	opcodes[0x8A] = opCodeEntry{Instruction{"TXA", Implied}, func(c *CPU) { c.implied(c.txa) }}
	// TXS
	opcodes[0x9A] = opCodeEntry{Instruction{"TXS", Implied}, func(c *CPU) { c.implied(c.txs) }}
	// TYA
	opcodes[0x98] = opCodeEntry{Instruction{"TYA", Implied}, func(c *CPU) { c.implied(c.tya) }}
}
