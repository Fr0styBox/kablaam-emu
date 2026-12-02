package nes

import (
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

const (
	ramMask = 0x7FF

	ioStart   = 0x2000
	cartStart = 0x4020
)

type Console struct {
	CPU    cpu.CPU
	RAM    [0x800]uint8
	Cycles uint64

	cart cartridge.Mapper
}

type cpuBus struct {
	c *Console
}

func (b cpuBus) Read(addr uint16) uint8 {
	switch {
	case addr < ioStart:
		return b.c.RAM[addr&ramMask]
	case addr < cartStart:
		return 0
	default:
		return b.c.cart.ReadPRG(addr)
	}
}

func (b cpuBus) Write(addr uint16, v uint8) {
	switch {
	case addr < ioStart:
		b.c.RAM[addr&ramMask] = v
	case addr < cartStart:
	default:
		b.c.cart.WritePRG(addr, v)
	}
}

func (c *Console) Connect(cart cartridge.Mapper) {
	c.cart = cart
	c.CPU.Connect(cpuBus{c})
}

func (c *Console) Step() (int, error) {
	cycles, err := c.CPU.Step()
	if err != nil {
		return 0, err
	}
	c.Cycles += uint64(cycles)
	return cycles, nil
}

func (c *Console) Peek(addr uint16) uint8 {
	switch {
	case addr < ioStart:

		return c.RAM[addr&ramMask]
	case addr < cartStart:
		return 0
	default:
		return c.cart.ReadPRG(addr)
	}
}
