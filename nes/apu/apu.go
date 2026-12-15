package apu

type Register int

const FrameCounterRegister Register = 0x17

const interruptInhibitFlag = 0x40

type APU struct {
	FrameCounter      byte
	FiveStep          bool
	FrameCycle        int
	FrameRestartDelay int
	FrameIRQ          bool
}

func (a *APU) WriteRegister(reg Register, v byte) {
	switch reg {
	case FrameCounterRegister:
		a.FrameCounter = v
		a.FrameRestartDelay = 3
		if v&interruptInhibitFlag != 0 {
			a.FrameIRQ = false
		}
	}
}
