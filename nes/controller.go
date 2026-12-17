package nes

// Buttons is the state of a standard controller's eight buttons, one bit
// each, set while the button is held. Tooling sets it: the Frontend from the
// keyboard or a gamepad, Replays and the harness's input scripts from their
// files.
type Buttons uint8

// The controller ports, as indices into Console.Controllers and the CPU
// addresses that read them.
const (
	controller1 = 0
	controller2 = 1

	// A $4016 write drives the strobe for both ports from bit 0. $4017
	// writes are the APU's frame counter's, so it has no strobe of its own.
	controllerStrobeRegister = 0x4016
	controllerStrobeBit      = 0x1

	// Each read returns one button, on D0. D1-D7 read 0 (open bus is
	// deferred, docs/plan/milestones.md).
	controller1Address = 0x4016
	controller2Address = 0x4017

	// The shift register moves right: bit 0 is the next button out, and
	// bit 7 is where a 1 comes in behind them.
	shiftOutBit = 0x1
	shiftInBit  = 0x80
)

// The buttons in the order reads return them, so a shift register loaded
// with Buttons sends A first and Right eighth.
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

// Controller is one controller port and the standard controller in it. The
// fields are state, like the Console's (ADR 0003): Tooling sets Connected and
// Buttons, and the Debugger's Input tab shows Shift. The strobe is the
// Console's, since one wire drives both ports.
type Controller struct {
	Connected bool    // a controller is plugged in; an empty port reads 0
	Buttons   Buttons // the buttons held now
	Shift     uint8   // the shift register: bit 0 is the next read's button, and held buttons are 1 bits
}

// loadButtons copies the buttons into the shift register, as the
// controller does throughout the time the strobe is high. An empty port has
// no shift register, so its Shift is left as it is.
func (c *Controller) loadButtons() {
	if c.Connected {
		c.Shift = uint8(c.Buttons)
	}
}

// readBitD0 returns the next button, 1 if held, for a read of the port's
// address. While the strobe is high the register keeps reloading, so every
// read returns A as held now and nothing shifts. Otherwise the register moves
// right one and a 1 comes in at bit 7, so reads after the eighth return 1, as
// a standard controller's do: on hardware the controller shifts in 0s on a
// line the console inverts.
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
