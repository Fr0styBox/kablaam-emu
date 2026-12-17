package nes

type Buttons uint8

const (
	controller1 = 0
	controller2 = 1

	controllerStrobeRegister = 0x4016
	controllerStrobeBit      = 0x1

	controller1Address = 0x4016
	controller2Address = 0x4017

	shiftOutBit = 0x1
	shiftInBit  = 0x80
)

const (
	ButtonA Buttons = 1 << iota
	ButtonB
	ButtonSelect
	ButtonStart
	ButtonUp
	ButtonDown
	ButtonLeft
	ButtonRight
)

type Controller struct {
	Connected bool
	Buttons   Buttons
	Shift     uint8
}

func (c *Controller) loadButtons() {
	if c.Connected {
		c.Shift = uint8(c.Buttons)
	}
}

func (c *Controller) readBitD0(controllerStrobe bool) uint8 {
	if !c.Connected {
		return 0
	}
	if controllerStrobe {
		c.loadButtons()
		return c.Shift & shiftOutBit
	}
	outBit := c.Shift & shiftOutBit
	c.Shift >>= 1
	c.Shift |= shiftInBit
	return outBit
}
