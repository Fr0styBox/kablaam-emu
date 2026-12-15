package apu

type Register int

const FrameCounterRegister Register = 0x17

const (
	frameCounterIRQInhibit = 0x40

	writeToRestartDelay = 3
)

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
		a.FrameRestartDelay = writeToRestartDelay
		if v&frameCounterIRQInhibit != 0 {
			a.FrameIRQ = false
		}
	}
}
