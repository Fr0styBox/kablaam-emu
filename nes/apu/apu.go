// Package apu emulates the NES's audio processing unit, inside the 2A03 CPU
// chip. The Console drives it one step per CPU cycle (ADR 0002), and the CPU
// reaches it through its registers at $4000-$4017. So far it holds the frame
// counter, a sequence of CPU cycles, 4-step or 5-step, whose end sets the
// frame IRQ flag in 4-step mode; the length counters of the pulse, triangle
// and noise channels, which its half-frame clocks count down; the envelopes
// of the pulse and noise channels, which its quarter-frame clocks run; the
// pulse channels' timers and duty waveforms, their sweep units, which the
// half-frame clocks run, and their output levels; the triangle channel's timer,
// waveform and output level, and its linear counter, which the quarter-frame
// clocks run; the noise channel's timer, shift register and output level; the
// DMC's sample reader, which fetches sample bytes through a MemoryReader, and
// its output level, which each sample bit moves up or down; and the state
// power-on and reset leave them in. Its IRQ output is the frame and DMC IRQ
// flags; the Console copies it to the CPU's IRQ line (ADR 0003).
package apu

// Register numbers one of the APU's registers by its offset from $4000:
// StatusRegister is $4015, and so on. Mapping the CPU addresses onto them is
// the Console's job. Registers with no constant read as 0 and ignore writes.
type Register int

// The registers built so far.
const (
	Pulse1ControlRegister   Register = 0x00 // $4000: write, the duty (bits 7-6), the length counter's halt bit (bit 5), also the envelope's loop flag, and the envelope's constant-volume bit (bit 4) and period (bits 3-0)
	Pulse1SweepRegister     Register = 0x01 // $4001: write, the sweep's enable (bit 7), period (bits 6-4), negate (bit 3) and shift (bits 2-0); any write restarts its divider at the next half-frame
	Pulse1TimerRegister     Register = 0x02 // $4002: write, the low 8 bits of the timer period
	Pulse1LengthRegister    Register = 0x03 // $4003: write, the length counter load (bits 7-3) and the timer period's high 3 bits (bits 2-0); any write restarts the envelope and the waveform
	Pulse2ControlRegister   Register = 0x04 // $4004: as $4000, for pulse 2
	Pulse2SweepRegister     Register = 0x05 // $4005: as $4001, for pulse 2
	Pulse2TimerRegister     Register = 0x06 // $4006: as $4002, for pulse 2
	Pulse2LengthRegister    Register = 0x07 // $4007: as $4003, for pulse 2
	TriangleControlRegister Register = 0x08 // $4008: write, the length counter's halt bit (bit 7), also the linear counter's control flag, and the linear counter's reload value (bits 6-0)
	TriangleTimerRegister   Register = 0x0A // $400A: as $4002, for the triangle
	TriangleLengthRegister  Register = 0x0B // $400B: write, the length counter load (bits 7-3) and the timer period's high 3 bits (bits 2-0); any write sets the linear counter's reload flag
	NoiseControlRegister    Register = 0x0C // $400C: as $4000, for noise, which has no duty
	NoisePeriodRegister     Register = 0x0E // $400E: write, noise's mode (bit 7) and the index of its timer period (bits 3-0)
	NoiseLengthRegister     Register = 0x0F // $400F: write, noise's length counter load (bits 7-3); any write restarts the envelope
	DMCControlRegister      Register = 0x10 // $4010: write, the DMC's IRQ enable (bit 7), loop (bit 6) and rate index (bits 3-0)
	DMCLevelRegister        Register = 0x11 // $4011: write, the DMC's output level (bits 6-0), set at once
	DMCAddressRegister      Register = 0x12 // $4012: write, the DMC sample's start address, in 64-byte steps from $C000
	DMCLengthRegister       Register = 0x13 // $4013: write, the DMC sample's length, in 16-byte steps plus one byte
	StatusRegister          Register = 0x15 // $4015: write, the channel enables; read, which counters are non-zero, whether a DMC sample is playing, and the IRQ flags
	FrameCounterRegister    Register = 0x17 // $4017: write, the frame counter's mode and IRQ inhibit
)

// $4015 (status) bits. Bits 0-3 are one per channel: written, they enable
// its length counter; read, they report its count non-zero. Bit 4 is the
// DMC's: written, it starts or stops the sample; read, it reports one
// playing. Bits 6 and 7 are only read.
const (
	statusPulse1Flag   = 0x01 // bit 0: pulse 1
	statusPulse2Flag   = 0x02 // bit 1: pulse 2
	statusTriangleFlag = 0x04 // bit 2: triangle
	statusNoiseFlag    = 0x08 // bit 3: noise
	statusDMCFlag      = 0x10 // bit 4: the DMC sample
	statusIRQFlag      = 0x40 // bit 6: the frame IRQ flag
	statusDMCIRQFlag   = 0x80 // bit 7: the DMC IRQ flag
)

// $4017 (frame counter) bits. Bits 0-5 are unused.
const (
	frameCounterIRQInhibit = 0x40 // bit 6: the frame IRQ flag is never set, and the write clears it
	frameCounterFiveStep   = 0x80 // bit 7: the restart runs the 5-step sequence, not the 4-step
)

// The frame counter's timing, in CPU cycles. A $4017 write restarts the
// sequence 3 cycles later; the parity jitter that makes it 3 or 4 on
// hardware is Deferred. A sequence then runs FrameCycle from 0 to its mode's
// end cycle and wraps: 29830 cycles in 4-step mode, 37282 in 5-step. Both
// modes share their first three steps. A quarter-frame clock, for the
// envelopes, falls on each of them and on the mode's end cycle; a half-frame
// clock, for the length counters and sweeps, joins it on step 2 and the end
// cycle. 4-step mode sets the frame IRQ flag on three cycles in a row, the last
// being the wrap to 0. These match blargg's apu_test 5-len_timing and
// 6-irq_flag_timing.
const (
	writeToRestartDelay = 3

	step1Cycle           = 7457
	step2Cycle           = 14913
	step3Cycle           = 22371
	fourStepModeEndCycle = 29829
	fiveStepModeEndCycle = 37281

	frameIRQSetFirstCycle  = 29828
	frameIRQSetSecondCycle = 29829
	frameIRQSetThirdCycle  = 0
)

// The 11-bit timer period of the pulses and the triangle, split over two
// registers: its low 8 bits are the whole of the timer register ($4002, $4006,
// $400A), and its high 3 are bits 2-0 of the length register ($4003, $4007,
// $400B).
const (
	timerPeriodHighBits = 0x7                                    // the length register's bits 2-0
	timerPeriodShift    = 8                                      // where the high bits sit in Period
	timerPeriodLowMask  = 0xFF                                   // Period's low byte
	timerPeriodHighMask = timerPeriodLowMask << timerPeriodShift // Period's high byte
)

// MemoryReader is the memory the DMC fetches its sample bytes from, the CPU's
// address space: the Console passes its CPU bus to Connect (ADR 0003).
type MemoryReader interface {
	Read(addr uint16) byte
}

// APU is the audio processing unit's state. The exported fields are state, so
// Tooling can save and inspect them (ADR 0003).
type APU struct {
	FrameCounter      byte // the last byte written to $4017; bit 6 acts at once, bit 7 at the next restart
	FiveStep          bool // the running sequence is 5-step, not 4-step: bit 7 of FrameCounter as of the last restart
	FrameCycle        int  // CPU cycles since the sequence restarted or wrapped, 0 to the mode's end cycle
	FrameRestartDelay int  // cycles until a $4017 write restarts the sequence, 1-3; 0 for none pending
	FrameIRQ          bool // the frame IRQ flag, $4015 bit 6: set at the end of a 4-step sequence, cleared by a $4015 read or the inhibit bit

	// The channels' length counters.
	Pulse1Length   LengthCounter
	Pulse2Length   LengthCounter
	TriangleLength LengthCounter
	NoiseLength    LengthCounter

	// The volume envelopes. The triangle has none. Each loops while its
	// channel's length counter has Halt set, the same register bit.
	Pulse1Envelope Envelope
	Pulse2Envelope Envelope
	NoiseEnvelope  Envelope

	// The pulse channels' waveforms: timer, duty and step.
	Pulse1 Pulse
	Pulse2 Pulse

	// The pulse channels' sweep units, which slide each pulse's Period up or
	// down and mute it at the ends of its range.
	Pulse1Sweep Sweep
	Pulse2Sweep Sweep

	// The triangle channel's waveform, and its linear counter, which silences
	// it as TriangleLength does.
	Triangle       Triangle
	TriangleLinear LinearCounter

	Noise Noise // the noise channel's waveform: timer and shift register

	DMC DMC // the delta modulation channel: sample reader, output timer and output level

	mem MemoryReader // the DMC's memory, set by Connect; wiring, not state, so PowerOn keeps it
}

// Connect gives the APU the memory its DMC reads samples from. Call it before
// Advance runs a sample, and again after loading a Save state, since the
// memory is wiring, not state.
func (a *APU) Connect(mem MemoryReader) { a.mem = mem }

// Advance runs the APU for cycles CPU cycles, one at a time, so that every
// event falls on its own cycle even when one call spans many, as an OAM DMA
// stall does. Each cycle runs the DMC, then the frame counter, then the pulse
// timers, then the triangle's, then noise's.
//
// It returns how many sample bytes the DMC fetched, so the Console can stall
// the CPU for each (ADR 0002). The APU doesn't run those stall cycles itself:
// the caller advances it through them, and they can hold fetches of their own.
//
// For the frame counter, each cycle is one of two things. A restart that falls due takes the whole
// cycle: FrameCycle goes to 0 and the new mode takes over, and no step's
// event fires, so a restart doesn't set the flag the way a wrap to 0 does. A
// restart into 5-step mode does clock a half-frame, and the quarter-frame that
// comes with it, as bit 7 of a $4017 write does on hardware. Otherwise the
// running sequence steps on, still in its old mode while a restart is pending,
// and the events of the cycle it reaches fire.
func (a *APU) Advance(cycles int) int {
	fetchCount := 0
	for range cycles {
		if a.cycleDMC() {
			fetchCount++
		}
		a.cycleFrame()
		a.cyclePulses()
		a.cycleTriangle()
		a.cycleNoise()
	}
	return fetchCount
}

// cycleDMC runs the DMC for one CPU cycle: the output timer, which may clock
// the output unit, then the memory reader, so a byte the output unit takes
// is replaced on the same cycle. It reports whether the reader fetched a byte.
func (a *APU) cycleDMC() bool {
	a.DMC.clockTimer()
	return a.DMC.refillBuffer(a.mem)
}

// cycleFrame runs the frame counter for one CPU cycle, as Advance describes.
func (a *APU) cycleFrame() {
	// process restart
	if a.FrameRestartDelay > 0 {
		a.FrameRestartDelay--
		if a.FrameRestartDelay == 0 {
			a.FrameCycle = 0
			a.FiveStep = a.FrameCounter&frameCounterFiveStep != 0
			if a.FiveStep {
				a.halfFrame()
			}
			return
		}
	}

	// advance frame cycle
	if a.FrameCycle == a.lastCycle() {
		a.FrameCycle = 0
	} else {
		a.FrameCycle++
	}

	// cycle events: steps 1 to 3 are the same in both modes, and the end
	// cycle is a half-frame only in the running mode. The 5-step one needs no
	// mode check, since a 4-step sequence wraps before reaching it.
	switch a.FrameCycle {
	case step1Cycle, step3Cycle:
		a.quarterFrame()
	case step2Cycle:
		a.halfFrame()
	case fourStepModeEndCycle:
		if !a.FiveStep {
			a.halfFrame()
		}
	case fiveStepModeEndCycle:
		a.halfFrame()
	}

	// The inhibit bit is read from FrameCounter, the latest write, since
	// it acts at once; the mode is the running sequence's.
	if !a.FiveStep && a.FrameCounter&frameCounterIRQInhibit == 0 {
		switch a.FrameCycle {
		case frameIRQSetFirstCycle, frameIRQSetSecondCycle, frameIRQSetThirdCycle:
			a.FrameIRQ = true
		}
	}
}

// quarterFrame clocks what the frame counter's quarter-frame steps clock: so
// far, the three envelopes and the triangle's linear counter. Each channel's
// Halt is also its envelope's loop flag, and the triangle's is its linear
// counter's control flag.
func (a *APU) quarterFrame() {
	a.Pulse1Envelope.clockQuarterFrame(a.Pulse1Length.Halt)
	a.Pulse2Envelope.clockQuarterFrame(a.Pulse2Length.Halt)
	a.NoiseEnvelope.clockQuarterFrame(a.NoiseLength.Halt)
	a.TriangleLinear.clockQuarterFrame(a.TriangleLength.Halt)
}

// halfFrame clocks what the frame counter's half-frame steps clock: so far,
// the four length counters and the two sweeps. Every half-frame is a
// quarter-frame too, so it runs quarterFrame as well. Each pulse's Period is
// updated before its sweep's divider is clocked, since an update needs the
// divider to be at 0 already, not to reach it on this clock.
func (a *APU) halfFrame() {
	a.quarterFrame()
	a.Pulse1Length.decrementCount()
	a.Pulse2Length.decrementCount()
	a.TriangleLength.decrementCount()
	a.NoiseLength.decrementCount()
	a.Pulse1.updatePeriod(a.Pulse1Sweep, pulse1OnesComplement)
	a.Pulse2.updatePeriod(a.Pulse2Sweep, pulse2OnesComplement)
	a.Pulse1Sweep.clockDivider()
	a.Pulse2Sweep.clockDivider()
}

// lastCycle returns the running sequence's end cycle, the FrameCycle it wraps
// to 0 after.
func (a *APU) lastCycle() int {
	if a.FiveStep {
		return fiveStepModeEndCycle
	}
	return fourStepModeEndCycle
}

// cyclePulses runs both pulse channels' timers for one CPU cycle. The frame
// counter doesn't stop them: they run on its restart cycles too.
func (a *APU) cyclePulses() {
	a.Pulse1.clockTimer()
	a.Pulse2.clockTimer()
}

// cycleTriangle runs the triangle's timer for one CPU cycle, on the frame
// counter's restart cycles too. It follows cycleFrame, so a count that reaches 0
// on this cycle already stops the waveform.
func (a *APU) cycleTriangle() {
	a.Triangle.clockTimer(a.TriangleLength.Count, a.TriangleLinear.Count)
}

// cycleNoise runs noise's timer for one CPU cycle, on the frame counter's restart
// cycles too.
func (a *APU) cycleNoise() {
	a.Noise.clockTimer()
}

// WriteRegister handles a CPU write to reg. A control register write sets its
// channel's halt bit; on the pulse and noise channels, the envelope's volume
// bits; and on the pulses, the duty. A length register write loads its
// channel's length counter, if enabled. Enabled or not, it also sets the
// envelope's Start flag and, on the pulses, sets the period's high bits and
// restarts the waveform; $4002 and $4006 set the period's low bits. $4001 and
// $4005 set the pulses' sweeps, which act at the next half-frame, though their
// muting follows the new bits at once. The triangle has no envelope: $4008 also
// sets its linear counter's reload value, and $400B, enabled or not, sets that
// counter's Reload flag and the period's high bits, but doesn't restart the
// waveform; $400A sets the period's low bits. $400E sets noise's mode and period,
// and no write restarts its waveform. $4010, $4012 and $4013 set the DMC's
// registers, and $4011 its output level, at once. A $4015 write enables or
// disables each channel's length counter, starts the DMC sample or stops it, and
// clears the DMC IRQ flag. A $4017 write is stored whole and starts the delay to
// the restart. Its inhibit bit acts at once, clearing the flag; its mode waits
// for the restart.
func (a *APU) WriteRegister(reg Register, v byte) {
	switch reg {
	case Pulse1ControlRegister:
		a.Pulse1Length.setHalt(v, pulse12NoiseHaltBit)
		a.Pulse1Envelope.writeControl(v)
		a.Pulse1.writeDuty(v)
	case Pulse1SweepRegister:
		a.Pulse1Sweep.writeControl(v)
	case Pulse1TimerRegister:
		a.Pulse1.writePeriodLow(v)
	case Pulse1LengthRegister:
		a.Pulse1Length.load(v)
		a.Pulse1Envelope.Start = true
		a.Pulse1.writePeriodHigh(v)
		a.Pulse1.restartWaveform()
	case Pulse2ControlRegister:
		a.Pulse2Length.setHalt(v, pulse12NoiseHaltBit)
		a.Pulse2Envelope.writeControl(v)
		a.Pulse2.writeDuty(v)
	case Pulse2SweepRegister:
		a.Pulse2Sweep.writeControl(v)
	case Pulse2TimerRegister:
		a.Pulse2.writePeriodLow(v)
	case Pulse2LengthRegister:
		a.Pulse2Length.load(v)
		a.Pulse2Envelope.Start = true
		a.Pulse2.writePeriodHigh(v)
		a.Pulse2.restartWaveform()
	case TriangleControlRegister:
		a.TriangleLength.setHalt(v, triangleHaltBit)
		a.TriangleLinear.writeControl(v)
	case TriangleTimerRegister:
		a.Triangle.writePeriodLow(v)
	case TriangleLengthRegister:
		a.TriangleLength.load(v)
		a.Triangle.writePeriodHigh(v)
		a.TriangleLinear.Reload = true
	case NoiseControlRegister:
		a.NoiseLength.setHalt(v, pulse12NoiseHaltBit)
		a.NoiseEnvelope.writeControl(v)
	case NoisePeriodRegister:
		a.Noise.writePeriod(v)
	case NoiseLengthRegister:
		a.NoiseLength.load(v)
		a.NoiseEnvelope.Start = true
	case DMCControlRegister:
		a.DMC.writeControl(v)
	case DMCLevelRegister:
		a.DMC.writeLevel(v)
	case DMCAddressRegister:
		a.DMC.SampleAddress = v
	case DMCLengthRegister:
		a.DMC.SampleLength = v
	case StatusRegister:
		a.Pulse1Length.setEnable(v&statusPulse1Flag != 0)
		a.Pulse2Length.setEnable(v&statusPulse2Flag != 0)
		a.TriangleLength.setEnable(v&statusTriangleFlag != 0)
		a.NoiseLength.setEnable(v&statusNoiseFlag != 0)
		if v&statusDMCFlag != 0 {
			a.DMC.startSample()
		} else {
			a.DMC.BytesRemaining = 0
		}
		a.DMC.IRQ = false
	case FrameCounterRegister:
		a.FrameCounter = v
		a.FrameRestartDelay = writeToRestartDelay
		if v&frameCounterIRQInhibit != 0 {
			a.FrameIRQ = false
		}
	}
}

// ReadRegister handles a CPU read of reg. A $4015 read returns, in bits 0-3,
// whether each channel's length counter is non-zero; in bit 4, whether a DMC
// sample is playing; the frame IRQ flag in bit 6, which it clears; and the
// DMC IRQ flag in bit 7, which it leaves. Bit 5 is open bus, which the APU
// leaves at 0.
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
		if a.DMC.BytesRemaining != 0 {
			status |= statusDMCFlag
		}
		if a.DMC.IRQ {
			status |= statusDMCIRQFlag
		}
		return status
	}
	return 0
}

// IRQ reports the APU's IRQ output: high while the frame IRQ flag or the DMC
// IRQ flag is set. The Console copies it to the CPU's IRQ line after each
// catch-up.
func (a *APU) IRQ() bool {
	return a.FrameIRQ || a.DMC.IRQ
}

// PowerOn sets the APU to its state at power-on, from any state, since a
// Replay can power-cycle a running Console: every field zero but noise's shift
// register, which starts at 1 (nesdev wiki, APU Noise), then $00 written to
// $4017, so the 4-step sequence with the frame IRQ enabled restarts 3 cycles
// later. The length counters start disabled and not halted. On hardware the
// write comes 9-12 cycles before the CPU's first instruction; running those
// cycles is the Console's job (apu_reset 4017_timing). The memory Connect set is
// kept, so a Console can connect before or after power-on.
func (a *APU) PowerOn() {
	*a = APU{mem: a.mem, Noise: Noise{ShiftRegister: noiseShiftRegisterPowerOn}}
	a.WriteRegister(FrameCounterRegister, 0x00)
}

// Reset applies the reset button to the APU. $4017's last value is written
// again, so the mode it holds restarts 3 cycles later; $00 is written to
// $4015, disabling the length counters and zeroing their counts, stopping
// the DMC sample and clearing the DMC IRQ flag; and the frame IRQ flag is
// cleared, even when the rewritten value doesn't inhibit it. The triangle's
// waveform goes back to step 0, a level of 15, and the DMC's output level keeps
// only its bit 0 (nesdev wiki, CPU power up state). Each Halt bit, each
// envelope, each pulse, each sweep and the rest of the triangle is kept: they
// belong to their channel's own registers, which reset leaves alone (apu_reset
// len_ctrs_enabled checks the triangle's Halt). Noise is kept too, its shift
// register included (nesdev wiki, APU Noise). As at power-on, the Console runs
// the cycles before the CPU's first instruction.
func (a *APU) Reset() {
	a.WriteRegister(FrameCounterRegister, a.FrameCounter)
	a.WriteRegister(StatusRegister, 0x00)
	a.FrameIRQ = false
	a.Triangle.Step = 0
	a.DMC.Level &= dmcLevelResetKeepBit
}

type Outputs struct {
	Pulse1   byte
	Pulse2   byte
	Triangle byte
	Noise    byte
	DMC      byte
}

func Mix(o Outputs) float32 {
	pulse := 95.88 / (8128/(float32(o.Pulse1)+float32(o.Pulse2)) + 100)
	tnd := 159.79 / (1/(float32(o.Triangle)/8227+float32(o.Noise)/12241+float32(o.DMC)/22638) + 100)
	return pulse + tnd
}

func (a *APU) Outputs() Outputs {
	return Outputs{
		Pulse1:   a.Pulse1Output(),
		Pulse2:   a.Pulse2Output(),
		Triangle: a.TriangleOutput(),
		Noise:    a.NoiseOutput(),
		DMC:      a.DMCOutput(),
	}
}

// Pulse1Output returns pulse 1's current level, 0-15: its envelope's volume on
// a high step of its waveform, or 0 on a low one, while its length counter's
// count is 0, or while its sweep mutes it. Reading it changes nothing.
func (a *APU) Pulse1Output() byte {
	return a.Pulse1.output(a.Pulse1Length.Count, a.Pulse1Envelope.Volume(), a.Pulse1Sweep, pulse1OnesComplement)
}

// Pulse2Output returns pulse 2's current level, as Pulse1Output does pulse 1's.
func (a *APU) Pulse2Output() byte {
	return a.Pulse2.output(a.Pulse2Length.Count, a.Pulse2Envelope.Volume(), a.Pulse2Sweep, pulse2OnesComplement)
}

// TriangleOutput returns the triangle's current level, 0-15: its waveform's
// current step. Unlike a pulse, a silent triangle holds its last level. Reading
// it changes nothing.
func (a *APU) TriangleOutput() byte {
	return a.Triangle.output()
}

// NoiseOutput returns noise's current level, 0-15: its envelope's volume while bit
// 0 of its shift register is clear, or 0 while it is set or while its length
// counter's count is 0. Reading it changes nothing.
func (a *APU) NoiseOutput() byte {
	return a.Noise.output(a.NoiseLength.Count, a.NoiseEnvelope.Volume())
}

// DMCOutput returns the DMC's current level, 0-127, where the other channels stop
// at 15. Like the triangle, a silent DMC holds its last level. Reading it changes
// nothing.
func (a *APU) DMCOutput() byte {
	return a.DMC.output()
}
