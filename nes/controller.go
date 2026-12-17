package nes

type Buttons uint8

const (
	controller1Address  = 0x4016
	controllerStrobeBit = 0x1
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
