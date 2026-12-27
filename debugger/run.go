package debugger

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// The run control's keys. F1 is ToggleKey.
const (
	PauseKey           = ebiten.KeyF5  // pause, or resume
	StepInstructionKey = ebiten.KeyF10 // step one instruction
	StepScanlineKey    = ebiten.KeyF11 // step one Scanline
	StepFrameKey       = ebiten.KeyF12 // step one Frame
)

// State is whether run control lets the Console run.
type State int

const (
	Running State = iota // the Frontend runs a Frame each tick
	Paused               // no Frames run; the steps still do
	Stopped              // the CPU returned an error: nothing runs again
)

// String names s, as the constant does.
func (s State) String() string {
	switch s {
	case Running:
		return "Running"
	case Paused:
		return "Paused"
	case Stopped:
		return "Stopped"
	default:
		return fmt.Sprintf("State(%d)", int(s))
	}
}

// Reason is why run control paused.
type Reason int

const (
	PausedByUser       Reason = iota // Pause, or TogglePause
	PausedAfterStep                  // a step finished
	PausedAtBreakpoint               // the next instruction's PC is a breakpoint
	PausedAtFrame                    // the Frame RunToFrame ran to has started
	PausedAfterReset                 // Reset reset the Console
	PausedAtReplayEnd                // the Replay being played finished
	PausedAtPowerOn                  // HaltAtPowerOn held it before its first instruction
)

// String names r, as the constant does.
func (r Reason) String() string {
	switch r {
	case PausedByUser:
		return "PausedByUser"
	case PausedAfterStep:
		return "PausedAfterStep"
	case PausedAtBreakpoint:
		return "PausedAtBreakpoint"
	case PausedAtFrame:
		return "PausedAtFrame"
	case PausedAfterReset:
		return "PausedAfterReset"
	case PausedAtReplayEnd:
		return "PausedAtReplayEnd"
	case PausedAtPowerOn:
		return "PausedAtPowerOn"
	default:
		return fmt.Sprintf("Reason(%d)", int(r))
	}
}

// RunControl decides how far the Console runs: a Frame per tick while
// running, nothing while paused (ADR 0006), or one instruction, Scanline or
// Frame per step. It also keeps the PC breakpoints, which stop the Console
// before the instruction at their PC runs.
//
// It drives the Console only through Step, one instruction at a time, and
// checks the breakpoints after each, when PC holds the next instruction's
// address. When a reset or interrupt is pending, the next Step runs that
// instead of the instruction at PC, so a breakpoint there waits: it stops
// once the handler returns to it, and only then.
//
// The zero RunControl is running, with no breakpoints.
type RunControl struct {
	state       State
	reason      Reason
	held        bool   // whether EndReplay's pause holds against every action until NextTick
	toFrame     uint64 // the Frame RunToFrame runs to, while running; 0 means none, since Frame 0 is never ahead
	breakpoints map[uint16]bool
	err         error     // the CPU's error that stopped emulation
	ruler       Ruler     // what the Steps did, for the raster ruler
	scope       Scope     // the sound the Steps made, for the Audio tab's traces
	tileGrid    TileGrid  // the scroll each visible Scanline was last drawn with, for the tile grid
	steps       uint64    // how many steps have started
	beforeStep  StepStart // the Console as the last step found it
	stepSize    string    // what the last step ran, in Status's words: "instruction", "Scanline" or "Frame"
}

// StepStart is what the Debugger shows of the Console as a step found it:
// the CPU, the APU, and the PPU's registers. It copies only those, not the
// whole PPU, whose frame buffer alone is over 100 KiB.
type StepStart struct {
	CPU cpu.CPU
	APU apu.APU
	PPU PPURegisters
}

// PPURegisters is the PPU's registers as the PPU tray shows them.
type PPURegisters struct {
	Ctrl, Mask byte
	V, T       uint16
	X          byte
	W          bool
}

// registersOf copies p's registers.
func registersOf(p *ppu.PPU) PPURegisters {
	return PPURegisters{Ctrl: p.Ctrl, Mask: p.Mask, V: p.V, T: p.T, X: p.X, W: p.W}
}

// Ruler returns the raster ruler's record of what run control's Steps did.
func (r *RunControl) Ruler() *Ruler { return &r.ruler }

// TileGrid returns the tile grid's record of the scroll each visible
// Scanline was last drawn with.
func (r *RunControl) TileGrid() *TileGrid { return &r.tileGrid }

// WatchAudio records the sound of everything run control runs from now on,
// for the Audio tab's traces, and forgets what it had recorded. batch is the
// one the Console collects into (Console.CollectAudio): run control copies
// what each run adds to it, so the caller can empty it between runs. Call it
// again when the Console is replaced, so no trace runs on from the old one.
func (r *RunControl) WatchAudio(batch *[]apu.Outputs) { r.scope = Scope{batch: batch} }

// AudioCycles returns how many CPU cycles of sound have been recorded since
// WatchAudio.
func (r *RunControl) AudioCycles() int { return r.scope.cycles }

// LastStep returns how many steps have started, and the Console as the last
// of them found it, so the Debugger can show what that step changed.
func (r *RunControl) LastStep() (steps uint64, before StepStart) { return r.steps, r.beforeStep }

// State returns whether the Console is running, paused or stopped.
func (r *RunControl) State() State { return r.state }

// Reason returns why run control paused. It means nothing unless State is
// Paused.
func (r *RunControl) Reason() Reason { return r.reason }

// Err returns the CPU's error that stopped emulation, or nil while it can
// still run.
func (r *RunControl) Err() error { return r.err }

// RunFrame runs one Frame, as Console.RunFrame does, if run control is
// running; otherwise it does nothing. The Frontend calls it once per tick.
// A breakpoint stops it early and pauses, and so does the start of the
// Frame RunToFrame runs to. The CPU's error stops it, and emulation, for
// good.
func (r *RunControl) RunFrame(c *nes.Console) {
	if r.state != Running {
		return
	}
	frame := c.PPU.Frame
	if r.run(c, func() bool { return c.PPU.Frame != frame }) && r.toFrame != 0 && c.PPU.Frame >= r.toFrame {
		r.pause(PausedAtFrame)
	}
}

// StepInstruction pauses and runs one Step: an instruction, or a pending
// reset or interrupt instead.
func (r *RunControl) StepInstruction(c *nes.Console) {
	r.step(c, "instruction", func() bool { return true })
}

// StepScanline pauses and runs until the PPU moves on to another Scanline:
// it stops after the Step whose Dots get there, usually a Dot or a few in.
// An OAM DMA's stall is part of its Step, so a step over one ends several
// Scanlines on.
func (r *RunControl) StepScanline(c *nes.Console) {
	scanline := c.PPU.Scanline
	r.step(c, "Scanline", func() bool { return c.PPU.Scanline != scanline })
}

// StepFrame pauses and runs until the next Frame starts, stopping where
// Console.RunFrame does.
func (r *RunControl) StepFrame(c *nes.Console) {
	frame := c.PPU.Frame
	r.step(c, "Frame", func() bool { return c.PPU.Frame != frame })
}

// RunToFrame runs the Console, a Frame per RunFrame, until Frame n starts,
// then pauses. It does nothing if Frame n has started already.
func (r *RunControl) RunToFrame(c *nes.Console, n uint64) {
	if r.held || r.state == Stopped || n <= c.PPU.Frame {
		return
	}
	r.state, r.toFrame = Running, n
}

// Pause stops the Console running Frames, if it is running.
func (r *RunControl) Pause() {
	if r.state == Running {
		r.pause(PausedByUser)
	}
}

// Resume runs Frames again, if run control is paused. It doesn't keep a
// RunToFrame the pause interrupted.
func (r *RunControl) Resume() {
	if r.state == Paused && !r.held {
		r.state = Running
	}
}

// EndReplay pauses because the Replay being played has finished, whether run
// control was running or paused already. A stop on the CPU's error stays a
// stop.
//
// The pause holds until NextTick: resuming, stepping and RunToFrame do
// nothing. A key or a click that lands on the same tick would otherwise move
// the Console on, and replace the reason, before the window had shown it.
func (r *RunControl) EndReplay() {
	if r.state == Stopped {
		return
	}
	r.pause(PausedAtReplayEnd)
	r.held = true
}

// NextTick lets go of a pause EndReplay is holding, so resuming and stepping
// work again. The Frontend calls it as each tick begins.
func (r *RunControl) NextTick() { r.held = false }

// TogglePause pauses if running and resumes if paused. PauseKey calls it.
func (r *RunControl) TogglePause() {
	switch r.state {
	case Running:
		r.Pause()
	case Paused:
		r.Resume()
	}
}

// Reset resets the Console, as the reset button does, and pauses before the
// first instruction the reset vector points at. It is how emulation recovers
// from a stop: it forgets the CPU's error, and run control can run again.
func (r *RunControl) Reset(c *nes.Console) {
	c.Reset()
	r.err = nil
	r.pause(PausedAfterReset)
}

// HaltAtPowerOn pauses before a Console just powered on has run an instruction,
// so that all of the game can be watched. Call it before the first RunFrame.
func (r *RunControl) HaltAtPowerOn() { r.pause(PausedAtPowerOn) }

// Status is the control row's state message (docs/design/ui.md, 4.8, 4.9
// and 4.11): running, as a bare state the way 4.8 writes it, or paused and
// why, or stopped and why, each in a sentence.
func (r *RunControl) Status(c *nes.Console) string {
	switch r.state {
	case Running:
		if r.toFrame != 0 {
			return fmt.Sprintf("Running to Frame %d", r.toFrame)
		}
		return "Running"
	case Stopped:
		if op, ok := errors.AsType[*cpu.UnknownOpcodeError](r.err); ok {
			return fmt.Sprintf("Stopped: unknown opcode $%02X at $%04X. This emulator runs official 6502 opcodes only.", op.Opcode, op.PC)
		}
		return "Stopped: " + r.err.Error() + "."
	}
	switch r.reason {
	case PausedAfterStep:
		return "Paused after one " + r.stepSize + "."
	case PausedAtBreakpoint:
		return fmt.Sprintf("Paused: breakpoint at $%04X.", c.CPU.PC)
	case PausedAtFrame:
		return fmt.Sprintf("Paused: reached Frame %d.", c.PPU.Frame)
	case PausedAtReplayEnd:
		return "Paused: the Replay finished."
	case PausedAfterReset:
		return fmt.Sprintf("Paused after a reset. PC came from the reset vector at $%04X.", resetVector)
	case PausedAtPowerOn:
		return fmt.Sprintf("Halted at power-on, before the first instruction. PC came from the reset vector at $%04X.", resetVector)
	default:
		return "Paused by you."
	}
}

// resetVector is where the CPU reads PC from on a reset.
const resetVector = 0xFFFC

// AddBreakpoint sets a breakpoint at pc.
func (r *RunControl) AddBreakpoint(pc uint16) {
	if r.breakpoints == nil {
		r.breakpoints = make(map[uint16]bool)
	}
	r.breakpoints[pc] = true
}

// RemoveBreakpoint clears the breakpoint at pc, if there is one.
func (r *RunControl) RemoveBreakpoint(pc uint16) {
	delete(r.breakpoints, pc) // delete on a nil map does nothing
}

// ToggleBreakpoint sets a breakpoint at pc if there is none, and clears it
// if there is. It reports whether one is set now.
func (r *RunControl) ToggleBreakpoint(pc uint16) bool {
	if r.HasBreakpoint(pc) {
		r.RemoveBreakpoint(pc)
		return false
	}
	r.AddBreakpoint(pc)
	return true
}

// HasBreakpoint reports whether there is a breakpoint at pc.
func (r *RunControl) HasBreakpoint(pc uint16) bool {
	return r.breakpoints[pc] // a nil map reads as empty
}

// Breakpoints returns the breakpoints' PCs, lowest first.
func (r *RunControl) Breakpoints() []uint16 {
	return slices.Sorted(maps.Keys(r.breakpoints))
}

// step pauses, for a step, and runs until done.
func (r *RunControl) step(c *nes.Console, size string, done func() bool) {
	if r.held || r.state == Stopped {
		return
	}
	r.pause(PausedAfterStep)
	r.stepSize = size
	r.steps++
	r.beforeStep = StepStart{CPU: c.CPU, APU: c.APU, PPU: registersOf(&c.PPU)}
	r.run(c, done)
}

// run Steps the Console until done reports true after a Step. A breakpoint
// at the next instruction pauses it first, and the CPU's error stops it. It
// reports whether done ended it.
//
// It attaches its PPU observer first, every time: the observer is wiring a
// replaced PPU doesn't keep (ADR 0009), so a PPU replaced since the last
// run, as by loading a Save state, gets it back.
func (r *RunControl) run(c *nes.Console, done func() bool) bool {
	c.PPU.Observe(runObserver{&r.ruler, &r.tileGrid, &c.PPU})
	r.scope.begin()
	defer r.scope.end() // however the run ends
	for {
		r.ruler.before(c)
		if _, err := c.Step(); err != nil {
			r.state, r.err = Stopped, err
			return false
		}
		r.ruler.after(c)
		if r.HasBreakpoint(c.CPU.PC) && !interruptPending(&c.CPU) {
			r.ruler.mark(c, BreakpointTick)
			r.pause(PausedAtBreakpoint)
			return false
		}
		if done() {
			return true
		}
	}
}

// interruptPending reports whether the CPU's next Step takes a reset or an
// interrupt rather than running the instruction at PC. It follows the CPU's
// own check: a reset or NMI always wins, and an IRQ when I allows it, the I
// from before the last instruction if that one changed it (IRQDelay).
func interruptPending(c *cpu.CPU) bool {
	irqAllowed := c.P&cpu.FlagI == 0
	if c.IRQDelay {
		irqAllowed = !irqAllowed
	}
	return c.Reset || c.NMI || (c.IRQ && irqAllowed)
}

// pause pauses for reason, forgetting any Frame RunToFrame was running to.
func (r *RunControl) pause(reason Reason) {
	r.state, r.reason, r.toFrame = Paused, reason, 0
}

// runObserver is the PPU observer run control attaches before it Steps
// (ADR 0009). It tells the Ruler of the register writes a Step makes, and
// records the scroll each visible Scanline is drawn with for the tile grid.
type runObserver struct {
	ruler    *Ruler
	tileGrid *TileGrid
	ppu      *ppu.PPU // the PPU it is attached to, whose Mask says whether the background is drawn
}

// RegisterWritten records the write on the Scanline it takes effect on.
func (o runObserver) RegisterWritten(reg ppu.Register, _ byte, scanline, _ int) {
	o.ruler.write(reg, scanline)
}

// ScanlineDrawn records the V and fine X scanline is drawn with, and
// whether its background is drawn at all.
func (o runObserver) ScanlineDrawn(scanline int, v uint16, x byte) {
	o.tileGrid.drawn(scanline, v, x, o.ppu.Mask&maskBackground != 0)
}

// maskBackground is Mask's bit 3, set while the PPU draws the background.
// It mirrors the PPU's own constant, which the PPU doesn't export.
const maskBackground = 0x08
