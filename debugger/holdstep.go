package debugger

// This file is holding a step control to repeat it: the timing, which the
// step keys and the control row's step buttons share, and the buttons' side
// of it. The Frontend polls the keys, so their side is its runKeys.

import (
	"image"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// How a held step repeats, in 60 Hz ticks. The numbers are a starting point,
// to be tuned by feel: they are what the author's Windows keyboard settings
// come to, in the registry's HKCU\Control Panel\Keyboard. KeyboardDelay 1 is
// 500 ms, and KeyboardSpeed 31, the fastest, is about 30 repeats a second.
// Nothing reads the registry when the program runs.
const (
	holdStepDelay    = 30 // from the press, which steps at once, to the first repeat
	holdStepInterval = 2  // from one repeat to the next
)

// StepHold repeats a step while the control that started it is held. The
// zero StepHold is holding nothing.
type StepHold struct {
	step  func(*nes.Console) // the step to repeat; nil when nothing is held
	ticks int                // how many ticks it has been held for since the press
}

// Start holds step from this tick, the one its control was pressed on. The
// caller runs that first step itself. It replaces a step already held.
func (h *StepHold) Start(step func(*nes.Console)) { *h = StepHold{step: step} }

// Stop lets go of the step, if one is held. Only a Start holds one again.
func (h *StepHold) Stop() { *h = StepHold{} }

// Tick repeats the step on c when it is due. Call it on each tick after the
// Start, with whether the control is still held.
//
// It lets go when the control is released, and as soon as run is anything
// but paused after a step: stopped by a breakpoint or the CPU's error, or
// run, reset or paused by something else. So a held step never runs on
// through a breakpoint.
func (h *StepHold) Tick(run *RunControl, c *nes.Console, held bool) {
	if h.step == nil {
		return
	}
	if !held || !pausedAfterStep(run) {
		h.Stop()
		return
	}
	h.ticks++
	if h.ticks < holdStepDelay || (h.ticks-holdStepDelay)%holdStepInterval != 0 {
		return
	}
	h.step(c)
	if !pausedAfterStep(run) {
		h.Stop()
	}
}

// pausedAfterStep reports whether run is paused because a step finished.
func pausedAfterStep(run *RunControl) bool {
	return run.State() == Paused && run.Reason() == PausedAfterStep
}

// buttonHold is the mouse holding one of the control row's step buttons.
type buttonHold struct {
	StepHold
	rect image.Rectangle // the held button
}

// update runs a tick of the mouse against buttons, the step buttons as last
// laid out. A press on one holds it, and leaves the first step to the
// button's own click. It stays held while the mouse button is down and the
// cursor is on it: a press that slides onto a button, or back onto one it
// left, holds nothing.
func (h *buttonHold) update(run *RunControl, c *nes.Console, buttons []stepButton, in widget.Input) {
	if !in.Click {
		h.Tick(run, c, in.Held && in.Cursor.In(h.rect))
		return
	}
	h.Stop()
	for _, b := range buttons {
		if in.Cursor.In(b.rect) {
			h.Start(b.step)
			h.rect = b.rect
		}
	}
}

// stepButton is where one of the control row's step buttons is, and the step
// holding it repeats.
type stepButton struct {
	rect image.Rectangle
	step func(*nes.Console)
}
