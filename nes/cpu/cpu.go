package cpu

import (
	"fmt"
)

type CPU struct {
	//  cpu registers
	A  uint8
	X  uint8
	Y  uint8
	SP uint8
	PC uint16
	P  uint8

	bus    Bus
	cycles int
}

const (
	FlagC    = 0x01
	FlagZ    = 0x02
	FlagI    = 0x04
	FlagD    = 0x08
	FlagB    = 0x10
	FlagV    = 0x40
	FlagN    = 0x80
	forRead  = false
	forWrite = true
)

type Bus interface {
	Read(addr uint16) uint8
	Write(addr uint16, v uint8)
}

type UnknownOpcodeError struct {
	Opcode uint8
	PC     uint16
}

func (e *UnknownOpcodeError) Error() string {
	return fmt.Sprintf("unknown op $%02X at pc $%04X", e.Opcode, e.PC)
}

func (c *CPU) Connect(bus Bus) {
	c.bus = bus
}

func (c *CPU) read(addr uint16) uint8 {
	c.cycles++
	return c.bus.Read(addr)
}

func (c *CPU) write(addr uint16, v uint8) {
	c.cycles++
	c.bus.Write(addr, v)
}

func (c *CPU) fetch() uint8 {
	v := c.read(c.PC)
	c.PC++
	return v
}

func (c *CPU) fetch16() uint16 {
	low := c.fetch()
	high := c.fetch()
	return uint16(low) | uint16(high)<<8
}

func (c *CPU) Step() (int, error) {
	defer func() { c.cycles = 0 }()
	pc := c.PC
	opcode := c.fetch()

	switch opcode {
	case 0xA9: // LDA immediate
		c.lda(c.immediate())
	case 0xA5: // LDA zero page
		c.lda(c.zeroPage())
	case 0xB5: // LDA zero page,X
		c.lda(c.zeroPageIndexed(c.X))
	case 0xAD: // LDA absolute
		c.lda(c.absolute())
	case 0xBD: // LDA absolute X
		c.lda(c.absoluteIndexed(c.X, forRead))
	case 0xB9: // LDA absolute Y
		c.lda(c.absoluteIndexed(c.Y, forRead))
	case 0xA1: // LDA indirect X
		c.lda(c.indirectX())
	case 0xB1: // LDA indirect Y
		c.lda(c.indirectY(forRead))
	case 0xA2: // LDX immediate
		c.ldx(c.immediate())
	case 0xA6: // LDX zero page
		c.ldx(c.zeroPage())
	case 0xB6: // LDX zero page Y
		c.ldx(c.zeroPageIndexed(c.Y))
	case 0xAE: // LDX absolute
		c.ldx(c.absolute())
	case 0xBE: // LDX absolute Y
		c.ldx(c.absoluteIndexed(c.Y, forRead))
	case 0xA0: // LDY immediate
		c.ldy(c.immediate())
	case 0xA4: // LDY zero page
		c.ldy(c.zeroPage())
	case 0xB4: // LDY zero page X
		c.ldy(c.zeroPageIndexed(c.X))
	case 0xAC: // LDY absolute
		c.ldy(c.absolute())
	case 0xBC: // LDY absolute X
		c.ldy(c.absoluteIndexed(c.X, forRead))
	case 0x85: // STA zero page
		c.sta(c.zeroPage())
	case 0x95: // STA zero page X
		c.sta(c.zeroPageIndexed(c.X))
	case 0x8D: // STA absolute
		c.sta(c.absolute())
	case 0x9D: // STA absolute X
		c.sta(c.absoluteIndexed(c.X, forWrite))
	case 0x99: // STA absolute Y
		c.sta(c.absoluteIndexed(c.Y, forWrite))
	case 0x81: // STA indirect X
		c.sta(c.indirectX())
	case 0x91: // STA indirect Y
		c.sta(c.indirectY(forWrite))
	case 0x86: // STX zero page
		c.stx(c.zeroPage())
	case 0x96: // STX zero page Y
		c.stx(c.zeroPageIndexed(c.Y))
	case 0x8E: // STX absolute
		c.stx(c.absolute())
	case 0x84: // STY zero page
		c.sty(c.zeroPage())
	case 0x94: // STY zero page X
		c.sty(c.zeroPageIndexed(c.X))
	case 0x8C: // STY absolute
		c.sty(c.absolute())
	default:
		c.PC = pc
		return 0, &UnknownOpcodeError{opcode, c.PC}
	}
	// update program counter
	return c.cycles, nil
}

func (c *CPU) setArithmeticFlags(value uint8) {
	if value == 0 {
		c.P |= FlagZ
	} else {
		c.P &^= FlagZ
	}
	var bit7 = value >> 7
	if bit7 == 1 {
		c.P |= FlagN
	} else {
		c.P &^= FlagN
	}
}

// addressing modes

func (c *CPU) immediate() uint16 {
	addr := c.PC // the operand byte is the data
	c.PC++
	return addr
}

func (c *CPU) zeroPage() uint16 {
	return uint16(c.fetch())
}

func (c *CPU) zeroPageIndexed(index uint8) uint16 {
	base := c.fetch()
	c.read(uint16(base))
	return uint16(base + index)
}

func (c *CPU) absolute() uint16 {
	return c.fetch16()
}

func (c *CPU) absoluteIndexed(index uint8, read_write bool) uint16 {
	base := c.fetch16()
	addr := base + uint16(index)
	if (base&0xFF00 != addr&0xFF00) || read_write {
		c.read(base&0xFF00 | addr&0x00FF)
	}
	return (addr)
}

func (c *CPU) indirectX() uint16 {
	operand := c.fetch()
	c.read(uint16(operand))
	low := c.read(uint16(operand+c.X) & 0xFF)
	high := c.read(uint16(operand+c.X+1) & 0xFF)
	return uint16(low) | uint16(high)<<8
}

func (c *CPU) indirectY(read_write bool) uint16 {
	operand := c.fetch()
	pointerLow := c.read(uint16(operand))
	pointerHigh := c.read(uint16(operand+1) & 0xFF)
	base := (uint16(pointerLow) | uint16(pointerHigh)<<8)
	addr := (uint16(pointerLow) | uint16(pointerHigh)<<8) + uint16(c.Y)
	if base&0xFF00 != addr&0xFF00 || read_write {
		c.read(base&0xFF00 | addr&0x00FF)
	}
	return addr
}

// operations

func (c *CPU) lda(addr uint16) {
	c.A = c.read(addr)
	c.setArithmeticFlags(c.A)
}

func (c *CPU) ldx(addr uint16) {
	c.X = c.read(addr)
	c.setArithmeticFlags(c.X)
}

func (c *CPU) ldy(addr uint16) {
	c.Y = c.read(addr)
	c.setArithmeticFlags(c.Y)
}

func (c *CPU) sta(addr uint16) {
	c.write(addr, c.A)
}

func (c *CPU) stx(addr uint16) {
	c.write(addr, c.X)
}

func (c *CPU) sty(addr uint16) {
	c.write(addr, c.Y)
}
