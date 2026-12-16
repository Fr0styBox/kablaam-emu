// Package apu emulates the NES's audio processing unit, inside the 2A03 CPU
// chip. The Console drives it one step per CPU cycle (ADR 0002), and the CPU
// reaches it through its registers at $4000-$4017. So far it holds the frame
// counter: a sequence of CPU cycles, 4-step or 5-step, whose end sets the
// frame IRQ flag in 4-step mode. Its IRQ output is the flag; the Console
// copies it to the CPU's IRQ line (ADR 0003).
package apu

// Register numbers one of the APU's registers by its offset from $4000:
// StatusRegister is $4015, and so on. Mapping the CPU addresses onto them is
// the Console's job. Registers with no constant read as 0 and ignore writes.
type Register int

// The registers built so far.
const (
	Pulse1ControlRegister   Register = 0x00
	Pulse1LengthRegister    Register = 0x03
	Pulse2ControlRegister   Register = 0x04
	Pulse2LengthRegister    Register = 0x07
	TriangleControlRegister Register = 0x08
	TriangleLengthRegister  Register = 0x0B
	NoiseControlRegister    Register = 0x0C
	NoiseLengthRegister     Register = 0x0F
	StatusRegister          Register = 0x15 // $4015: read, the frame IRQ flag in bit 6
	FrameCounterRegister    Register = 0x17 // $4017: write, the frame counter's mode and IRQ inhibit
)

const (
	pulse12NoiseHaltBit = 0x20
	triangleHaltBit     = 0x80
)

// $4017 (frame counter) bits. Bits 0-5 are unused.
const (
	frameCounterIRQInhibit = 0x40 // bit 6: the frame IRQ flag is never set, and the write clears it
	frameCounterFiveStep   = 0x80 // bit 7: the restart runs the 5-step sequence, not the 4-step
)

// $4015 (status) bits, as read.
const (
	statusPulse1Flag   = 0x01
	statusPulse2Flag   = 0x02
	statusTriangleFlag = 0x04
	statusNoiseFlag    = 0x08
	statusIRQFlag      = 0x40 // bit 6: the frame IRQ flag
)

// The frame counter's timing, in CPU cycles. A $4017 write restarts the
// sequence 3 cycles later; the parity jitter that makes it 3 or 4 on
// hardware is Deferred. A sequence then runs FrameCycle from 0 to its mode's
// end cycle and wraps: 29830 cycles in 4-step mode, 37282 in 5-step. 4-step
// mode sets the frame IRQ flag on three cycles in a row, the last being the
// wrap to 0. These match blargg's apu_test 5-len_timing and
// 6-irq_flag_timing.
const (
	writeToRestartDelay    = 3
	step1EndCycle          = 7457
	step2EndCycle          = 14913
	step3EndCycle          = 22371
	fourStepModeEndCycle   = 29829
	fiveStepModeEndCycle   = 37281
	frameIRQSetFirstCycle  = 29828
	frameIRQSetSecondCycle = 29829
	frameIRQSetThirdCycle  = 0
)

// APU is the audio processing unit's state. The exported fields are state, so
// Tooling can save and inspect them (ADR 0003).
type APU struct {
	FrameCounter      byte // the last byte written to $4017; bit 6 acts at once, bit 7 at the next restart
	FiveStep          bool // the running sequence is 5-step, not 4-step: bit 7 of FrameCounter as of the last restart
	FrameCycle        int  // CPU cycles since the sequence restarted or wrapped, 0 to the mode's end cycle
	FrameRestartDelay int  // cycles until a $4017 write restarts the sequence, 1-3; 0 for none pending
	FrameIRQ          bool // the frame IRQ flag, $4015 bit 6: set at the end of a 4-step sequence, cleared by a $4015 read or the inhibit bit
	Pulse1Length      LengthCounter
	Pulse2Length      LengthCounter
	TriangleLength    LengthCounter
	NoiseLength       LengthCounter
}

// Advance runs the APU for cycles CPU cycles, one at a time, so that every
// event falls on its own cycle even when one call spans many, as an OAM DMA
// stall does.
//
// Each cycle is one of two things. A restart that falls due takes the whole
// cycle: FrameCycle goes to 0 and the new mode takes over, and no event
// fires, so a restart doesn't set the flag the way a wrap to 0 does.
// Otherwise the running sequence steps on, still in its old mode while a
// restart is pending, and the events of the cycle it reaches fire.
func (a *APU) Advance(cycles int) {
	for range cycles {
		// process restart
		if a.FrameRestartDelay > 0 {
			a.FrameRestartDelay--
			if a.FrameRestartDelay == 0 {
				a.FrameCycle = 0
				a.FiveStep = a.FrameCounter&frameCounterFiveStep != 0
				if a.FiveStep {
					a.clock()
				}
				continue
			}
		}
		// advance frame cycle
		if a.FrameCycle == a.lastCycle() {
			a.FrameCycle = 0
		} else {
			a.FrameCycle++
		}
		// cycle events
		if a.FrameCycle == step2EndCycle {
			a.clock()
		}
		switch {
		case !a.FiveStep:
			if a.FrameCycle == fourStepModeEndCycle {
				a.clock()
			}
			// The inhibit bit is read from FrameCounter, the latest write, since
			// it acts at once; the mode is the running sequence's.
			if a.FrameCounter&frameCounterIRQInhibit == 0 {
				switch a.FrameCycle {
				case frameIRQSetFirstCycle, frameIRQSetSecondCycle, frameIRQSetThirdCycle:
					a.FrameIRQ = true
				}
			}
		case a.FiveStep:
			if a.FrameCycle == fiveStepModeEndCycle {
				a.clock()
			}
		}
	}
}

func (a *APU) clock() {
	a.Pulse1Length.decrementCount()
	a.Pulse2Length.decrementCount()
	a.TriangleLength.decrementCount()
	a.NoiseLength.decrementCount()
}

// lastCycle returns the running sequence's end cycle, the FrameCycle it wraps
// to 0 after.
func (a *APU) lastCycle() int {
	if a.FiveStep {
		return fiveStepModeEndCycle
	}
	return fourStepModeEndCycle
}

// WriteRegister handles a CPU write to reg. A $4017 write is stored whole and
// starts the delay to the restart. Its inhibit bit acts at once, clearing the
// flag; its mode waits for the restart.
func (a *APU) WriteRegister(reg Register, v byte) {
	switch reg {
	case Pulse1ControlRegister:
		a.Pulse1Length.setHalt(v, pulse12NoiseHaltBit)
	case Pulse1LengthRegister:
		a.Pulse1Length.load(v)
	case Pulse2ControlRegister:
		a.Pulse2Length.setHalt(v, pulse12NoiseHaltBit)
	case Pulse2LengthRegister:
		a.Pulse2Length.load(v)
	case TriangleControlRegister:
		a.TriangleLength.setHalt(v, triangleHaltBit)
	case TriangleLengthRegister:
		a.TriangleLength.load(v)
	case NoiseControlRegister:
		a.NoiseLength.setHalt(v, pulse12NoiseHaltBit)
	case NoiseLengthRegister:
		a.NoiseLength.load(v)
	case StatusRegister:
		a.Pulse1Length.setEnable(v&statusPulse1Flag != 0)
		a.Pulse2Length.setEnable(v&statusPulse2Flag != 0)
		a.TriangleLength.setEnable(v&statusTriangleFlag != 0)
		a.NoiseLength.setEnable(v&statusNoiseFlag != 0)
	case FrameCounterRegister:
		a.FrameCounter = v
		a.FrameRestartDelay = writeToRestartDelay
		if v&frameCounterIRQInhibit != 0 {
			a.FrameIRQ = false
		}
	}
}

// ReadRegister handles a CPU read of reg. A $4015 read returns the frame IRQ
// flag in bit 6 and clears it. The other bits read 0 for now: bit 5 is open
// bus, which the APU leaves at 0, and the rest come with the channels.
func (a *APU) ReadRegister(reg Register) byte {
	switch reg {
	case StatusRegister:
		var status byte
		if a.FrameIRQ {
			status |= statusIRQFlag
			a.FrameIRQ = false
		}
		if a.Pulse1Length.Count != 0 {
			status |= statusPulse1Flag
		}
		if a.Pulse2Length.Count != 0 {
			status |= statusPulse2Flag
		}
		if a.TriangleLength.Count != 0 {
			status |= statusTriangleFlag
		}
		if a.NoiseLength.Count != 0 {
			status |= statusNoiseFlag
		}
		return status
	}
	return 0
}

// IRQ reports the APU's IRQ output: high while the frame IRQ flag is set. The
// Console copies it to the CPU's IRQ line after each catch-up.
func (a *APU) IRQ() bool {
	return a.FrameIRQ
}
