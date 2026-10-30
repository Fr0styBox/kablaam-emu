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

	bus Bus
}

const (
	FlagC = 0x01
	FlagZ = 0x02
	FlagI = 0x04
	FlagD = 0x08
	FlagB = 0x10
	FlagV = 0x40
	FlagN = 0x80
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

func (c *CPU) Step() (int, error) {
	cycles := 0
	opcode := c.bus.Read(c.PC)
	switch opcode {
	//	LDA
	case 0xA9:
		var value, opLength uint8
		switch opcode {
		case 0xA9:
			value = c.bus.Read(c.PC + 0x1)
			opLength = 2
			cycles = 2
		}

		c.lda(value)

		// set arithmetic flags in P register
		c.setArithmeticFlags(value)

		// update program counter
		c.PC += uint16(opLength)
	//LDX
	case 0xA2:
		var value, opLength uint8
		switch opcode {
		//Immediate
		case 0xA2:
			value = c.bus.Read(c.PC + 0x1)
			opLength = 2
			cycles = 2
		}

		c.ldx(value)

		// set arithmetic flags in P register
		c.setArithmeticFlags(value)

		// update program counter
		c.PC += uint16(opLength)
	//LDY
	case 0xA0:
		var value, opLength uint8
		switch opcode {
		//Immediate
		case 0xA0:
			value = c.bus.Read(c.PC + 0x1)
			opLength = 2
			cycles = 2
		}

		c.ldy(value)

		// set arithmetic flags in P register
		c.setArithmeticFlags(value)

		// update program counter
		c.PC += uint16(opLength)
	default:
		return cycles, &UnknownOpcodeError{opcode, c.PC}
	}
	return cycles, nil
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

func (c *CPU) lda(v uint8) {
	c.A = v
}

func (c *CPU) ldx(v uint8) {
	c.X = v
}

func (c *CPU) ldy(v uint8) {
	c.Y = v
}
