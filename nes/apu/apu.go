package apu

type Register int

const (
	StatusRegister       Register = 0x15
	FrameCounterRegister Register = 0x17
)

const (
	frameCounterIRQInhibit = 0x40
	frameCounterFiveStep   = 0x80
)

const (
	statusIRQFlag = 0x40
)

const (
	writeToRestartDelay    = 3
	fiveStepModeEndCycle   = 37281
	fourStepModeEndCycle   = 29829
	frameIRQSetFirstCycle  = 29828
	frameIRQSetSecondCycle = 29829
	frameIRQSetThirdCycle  = 0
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
		if a.FrameRestartDelay > 0 {
			a.FrameRestartDelay--
			if a.FrameRestartDelay == 0 {
				a.FrameCycle = 0
				a.FiveStep = a.FrameCounter&frameCounterFiveStep != 0
				continue
			}
		}
		if a.FrameCycle == a.lastCycle() {
			a.FrameCycle = 0
		} else {
			a.FrameCycle++
		}
		if !a.FiveStep && a.FrameCounter&frameCounterIRQInhibit == 0 {
			switch a.FrameCycle {
			case frameIRQSetFirstCycle, frameIRQSetSecondCycle, frameIRQSetThirdCycle:
				a.FrameIRQ = true
			}
		}
	}
}

func (a *APU) lastCycle() int {
	if a.FiveStep {
		return fiveStepModeEndCycle
	}
	return fourStepModeEndCycle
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

func (a *APU) ReadRegister(reg Register) byte {
	switch reg {
	case StatusRegister:
		var status byte
		if a.FrameIRQ {
			status |= statusIRQFlag
			a.FrameIRQ = false
		}
		return status
	}
	return 0
}

func (a *APU) IRQ() bool {
	return a.FrameIRQ
}
