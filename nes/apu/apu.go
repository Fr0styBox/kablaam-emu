package apu

type Register int

const FrameCounterRegister Register = 0x17

const (
	frameCounterIRQInhibit        = 0x40
	frameCounterExternalSynchMode = 0x80
)
const (
	writeToRestartDelay = 3
	fiveStepModeCycles  = 37282
)

type APU struct {
	FrameCounter      byte
	FiveStep          bool
	FrameCycle        int
	FrameRestartDelay int
	FrameIRQ          bool
}

func (a *APU) Advance(cycles int) {
	for range cycles {
		a.FrameCycle++
		if a.FrameCycle == fiveStepModeCycles && a.FiveStep {
			a.FrameCycle = 0
		}
		if a.FrameRestartDelay > 0 {
			a.FrameRestartDelay--
			if a.FrameRestartDelay == 0 {
				a.FrameCycle = 0
				a.FiveStep = a.FrameCounter&frameCounterExternalSynchMode != 0
			}
		}
	}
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
