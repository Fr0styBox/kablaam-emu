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

var opcodes [256]Instruction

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

type Instruction struct {
	Mnemonic string
	Mode     Mode
}

func Decode(opcode uint8) (Instruction, bool) {
	return opcodes[opcode], opcodes[opcode].Mnemonic != ""
}

func init() {
	// ADC
	opcodes[0x69] = Instruction{"ADC", Immediate}
	opcodes[0x65] = Instruction{"ADC", ZeroPage}
	opcodes[0x75] = Instruction{"ADC", ZeroPageX}
	opcodes[0x6D] = Instruction{"ADC", Absolute}
	opcodes[0x7D] = Instruction{"ADC", AbsoluteX}
	opcodes[0x79] = Instruction{"ADC", AbsoluteY}
	opcodes[0x61] = Instruction{"ADC", IndirectX}
	opcodes[0x71] = Instruction{"ADC", IndirectY}
	// AND
	opcodes[0x29] = Instruction{"AND", Immediate}
	opcodes[0x25] = Instruction{"AND", ZeroPage}
	opcodes[0x35] = Instruction{"AND", ZeroPageX}
	opcodes[0x2D] = Instruction{"AND", Absolute}
	opcodes[0x3D] = Instruction{"AND", AbsoluteX}
	opcodes[0x39] = Instruction{"AND", AbsoluteY}
	opcodes[0x21] = Instruction{"AND", IndirectX}
	opcodes[0x31] = Instruction{"AND", IndirectY}
	// ASL
	opcodes[0x0A] = Instruction{"ASL", Accumulator}
	opcodes[0x06] = Instruction{"ASL", ZeroPage}
	opcodes[0x16] = Instruction{"ASL", ZeroPageX}
	opcodes[0x0E] = Instruction{"ASL", Absolute}
	opcodes[0x1E] = Instruction{"ASL", AbsoluteX}
	// BCC
	opcodes[0x90] = Instruction{"BCC", Relative}
	// BCS
	opcodes[0xB0] = Instruction{"BCS", Relative}
	// BEQ
	opcodes[0xF0] = Instruction{"BEQ", Relative}
	// BIT
	opcodes[0x24] = Instruction{"BIT", ZeroPage}
	opcodes[0x2C] = Instruction{"BIT", Absolute}
	// BMI
	opcodes[0x30] = Instruction{"BMI", Relative}
	// BNE
	opcodes[0xD0] = Instruction{"BNE", Relative}
	// BPL
	opcodes[0x10] = Instruction{"BPL", Relative}
	// BRK
	opcodes[0x00] = Instruction{"BRK", Implied}
	// BVC
	opcodes[0x50] = Instruction{"BVC", Relative}
	// BVS
	opcodes[0x70] = Instruction{"BVS", Relative}
	// CLC
	opcodes[0x18] = Instruction{"CLC", Implied}
	// CLD
	opcodes[0xD8] = Instruction{"CLD", Implied}
	// CLI
	opcodes[0x58] = Instruction{"CLI", Implied}
	// CLV
	opcodes[0xB8] = Instruction{"CLV", Implied}
	// CMP
	opcodes[0xC9] = Instruction{"CMP", Immediate}
	opcodes[0xC5] = Instruction{"CMP", ZeroPage}
	opcodes[0xD5] = Instruction{"CMP", ZeroPageX}
	opcodes[0xCD] = Instruction{"CMP", Absolute}
	opcodes[0xDD] = Instruction{"CMP", AbsoluteX}
	opcodes[0xD9] = Instruction{"CMP", AbsoluteY}
	opcodes[0xC1] = Instruction{"CMP", IndirectX}
	opcodes[0xD1] = Instruction{"CMP", IndirectY}
	// CPX
	opcodes[0xE0] = Instruction{"CPX", Immediate}
	opcodes[0xE4] = Instruction{"CPX", ZeroPage}
	opcodes[0xEC] = Instruction{"CPX", Absolute}
	// CPY
	opcodes[0xC0] = Instruction{"CPY", Immediate}
	opcodes[0xC4] = Instruction{"CPY", ZeroPage}
	opcodes[0xCC] = Instruction{"CPY", Absolute}
	// DEC
	opcodes[0xC6] = Instruction{"DEC", ZeroPage}
	opcodes[0xD6] = Instruction{"DEC", ZeroPageX}
	opcodes[0xCE] = Instruction{"DEC", Absolute}
	opcodes[0xDE] = Instruction{"DEC", AbsoluteX}
	// DEX
	opcodes[0xCA] = Instruction{"DEX", Implied}
	// DEY
	opcodes[0x88] = Instruction{"DEY", Implied}
	// EOR
	opcodes[0x49] = Instruction{"EOR", Immediate}
	opcodes[0x45] = Instruction{"EOR", ZeroPage}
	opcodes[0x55] = Instruction{"EOR", ZeroPageX}
	opcodes[0x4D] = Instruction{"EOR", Absolute}
	opcodes[0x5D] = Instruction{"EOR", AbsoluteX}
	opcodes[0x59] = Instruction{"EOR", AbsoluteY}
	opcodes[0x41] = Instruction{"EOR", IndirectX}
	opcodes[0x51] = Instruction{"EOR", IndirectY}
	// INC
	opcodes[0xE6] = Instruction{"INC", ZeroPage}
	opcodes[0xF6] = Instruction{"INC", ZeroPageX}
	opcodes[0xEE] = Instruction{"INC", Absolute}
	opcodes[0xFE] = Instruction{"INC", AbsoluteX}
	// INX
	opcodes[0xE8] = Instruction{"INX", Implied}
	// INY
	opcodes[0xC8] = Instruction{"INY", Implied}
	// JMP
	opcodes[0x4C] = Instruction{"JMP", Absolute}
	opcodes[0x6C] = Instruction{"JMP", Indirect}
	// JSR
	opcodes[0x20] = Instruction{"JSR", Absolute}
	// LDA
	opcodes[0xA9] = Instruction{"LDA", Immediate}
	opcodes[0xA5] = Instruction{"LDA", ZeroPage}
	opcodes[0xB5] = Instruction{"LDA", ZeroPageX}
	opcodes[0xAD] = Instruction{"LDA", Absolute}
	opcodes[0xBD] = Instruction{"LDA", AbsoluteX}
	opcodes[0xB9] = Instruction{"LDA", AbsoluteY}
	opcodes[0xA1] = Instruction{"LDA", IndirectX}
	opcodes[0xB1] = Instruction{"LDA", IndirectY}
	// LDX
	opcodes[0xA2] = Instruction{"LDX", Immediate}
	opcodes[0xA6] = Instruction{"LDX", ZeroPage}
	opcodes[0xB6] = Instruction{"LDX", ZeroPageY}
	opcodes[0xAE] = Instruction{"LDX", Absolute}
	opcodes[0xBE] = Instruction{"LDX", AbsoluteY}
	// LDY
	opcodes[0xA0] = Instruction{"LDY", Immediate}
	opcodes[0xA4] = Instruction{"LDY", ZeroPage}
	opcodes[0xB4] = Instruction{"LDY", ZeroPageX}
	opcodes[0xAC] = Instruction{"LDY", Absolute}
	opcodes[0xBC] = Instruction{"LDY", AbsoluteX}
	// LSR
	opcodes[0x4A] = Instruction{"LSR", Accumulator}
	opcodes[0x46] = Instruction{"LSR", ZeroPage}
	opcodes[0x56] = Instruction{"LSR", ZeroPageX}
	opcodes[0x4E] = Instruction{"LSR", Absolute}
	opcodes[0x5E] = Instruction{"LSR", AbsoluteX}
	// NOP
	opcodes[0xEA] = Instruction{"NOP", Implied}
	// ORA
	opcodes[0x09] = Instruction{"ORA", Immediate}
	opcodes[0x05] = Instruction{"ORA", ZeroPage}
	opcodes[0x15] = Instruction{"ORA", ZeroPageX}
	opcodes[0x0D] = Instruction{"ORA", Absolute}
	opcodes[0x1D] = Instruction{"ORA", AbsoluteX}
	opcodes[0x19] = Instruction{"ORA", AbsoluteY}
	opcodes[0x01] = Instruction{"ORA", IndirectX}
	opcodes[0x11] = Instruction{"ORA", IndirectY}
	// PHA
	opcodes[0x48] = Instruction{"PHA", Implied}
	// PHP
	opcodes[0x08] = Instruction{"PHP", Implied}
	// PLA
	opcodes[0x68] = Instruction{"PLA", Implied}
	// PLP
	opcodes[0x28] = Instruction{"PLP", Implied}
	// ROL
	opcodes[0x2A] = Instruction{"ROL", Accumulator}
	opcodes[0x26] = Instruction{"ROL", ZeroPage}
	opcodes[0x36] = Instruction{"ROL", ZeroPageX}
	opcodes[0x2E] = Instruction{"ROL", Absolute}
	opcodes[0x3E] = Instruction{"ROL", AbsoluteX}
	// ROR
	opcodes[0x6A] = Instruction{"ROR", Accumulator}
	opcodes[0x66] = Instruction{"ROR", ZeroPage}
	opcodes[0x76] = Instruction{"ROR", ZeroPageX}
	opcodes[0x6E] = Instruction{"ROR", Absolute}
	opcodes[0x7E] = Instruction{"ROR", AbsoluteX}
	// RTI
	opcodes[0x40] = Instruction{"RTI", Implied}
	// RTS
	opcodes[0x60] = Instruction{"RTS", Implied}
	// SBC
	opcodes[0xE9] = Instruction{"SBC", Immediate}
	opcodes[0xE5] = Instruction{"SBC", ZeroPage}
	opcodes[0xF5] = Instruction{"SBC", ZeroPageX}
	opcodes[0xED] = Instruction{"SBC", Absolute}
	opcodes[0xFD] = Instruction{"SBC", AbsoluteX}
	opcodes[0xF9] = Instruction{"SBC", AbsoluteY}
	opcodes[0xE1] = Instruction{"SBC", IndirectX}
	opcodes[0xF1] = Instruction{"SBC", IndirectY}
	// SEC
	opcodes[0x38] = Instruction{"SEC", Implied}
	// SED
	opcodes[0xF8] = Instruction{"SED", Implied}
	// SEI
	opcodes[0x78] = Instruction{"SEI", Implied}
	// STA
	opcodes[0x85] = Instruction{"STA", ZeroPage}
	opcodes[0x95] = Instruction{"STA", ZeroPageX}
	opcodes[0x8D] = Instruction{"STA", Absolute}
	opcodes[0x9D] = Instruction{"STA", AbsoluteX}
	opcodes[0x99] = Instruction{"STA", AbsoluteY}
	opcodes[0x81] = Instruction{"STA", IndirectX}
	opcodes[0x91] = Instruction{"STA", IndirectY}
	// STX
	opcodes[0x86] = Instruction{"STX", ZeroPage}
	opcodes[0x96] = Instruction{"STX", ZeroPageY}
	opcodes[0x8E] = Instruction{"STX", Absolute}
	// STY
	opcodes[0x84] = Instruction{"STY", ZeroPage}
	opcodes[0x94] = Instruction{"STY", ZeroPageX}
	opcodes[0x8C] = Instruction{"STY", Absolute}
	// TAX
	opcodes[0xAA] = Instruction{"TAX", Implied}
	// TAY
	opcodes[0xA8] = Instruction{"TAY", Implied}
	// TSX
	opcodes[0xBA] = Instruction{"TSX", Implied}
	// TXA
	opcodes[0x8A] = Instruction{"TXA", Implied}
	// TXS
	opcodes[0x9A] = Instruction{"TXS", Implied}
	// TYA
	opcodes[0x98] = Instruction{"TYA", Implied}
}
