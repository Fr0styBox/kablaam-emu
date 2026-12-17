package nes

type Buttons uint8

const (
	controller1 = 0
	controller2 = 1

	controller1Address  = 0x4016
	controller2Address  = 0x4017
	controllerStrobeBit = 0x1

	shiftBit0ShiftingOutMask = 0x1
	shiftBit7ShiftingIn      = 0x80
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

func (c *Controller) storeButtons() {
	c.Shift = uint8(c.Buttons)
}
