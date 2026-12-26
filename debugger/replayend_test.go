package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
)

// replayEndStatus is the state message once a Replay has finished.
const replayEndStatus = "Paused: the Replay finished."

func TestEndReplayPauses(t *testing.T) {
	tests := []struct {
		name   string
		before func(r *debugger.RunControl, c *nes.Console)
	}{
		{"while running", func(r *debugger.RunControl, c *nes.Console) {}},
		{"while running to a Frame", func(r *debugger.RunControl, c *nes.Console) { r.RunToFrame(c, 9) }},
		{"paused by the user", func(r *debugger.RunControl, c *nes.Console) { r.Pause() }},
		{"paused after a step", func(r *debugger.RunControl, c *nes.Console) { r.StepFrame(c) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newConsole(t, nil)
			var r debugger.RunControl
			tt.before(&r, c)
			at := positionOf(c)

			r.EndReplay()
			r.RunFrame(c)

			if r.State() != debugger.Paused || r.Reason() != debugger.PausedAtReplayEnd {
				t.Errorf("%v, %v, want Paused, PausedAtReplayEnd", r.State(), r.Reason())
			}
			if got := r.Status(c); got != replayEndStatus {
				t.Errorf("Status() = %q, want %q", got, replayEndStatus)
			}
			if got := positionOf(c); got != at {
				t.Errorf("the Console moved to %+v, want it held at %+v", got, at)
			}
		})
	}
}

func TestEndReplayLeavesAnErrorStopped(t *testing.T) {
	c := newConsole(t, unknownOpcode)
	var r debugger.RunControl
	r.RunFrame(c)

	r.EndReplay()

	if r.State() != debugger.Stopped || r.Err() == nil {
		t.Errorf("State() = %v, Err() = %v, want Stopped with the CPU's error", r.State(), r.Err())
	}
}

// An action on the tick the Replay finishes would replace the reason before
// anyone saw it, so it does nothing. The next tick it works.
func TestEndReplayHoldsForItsTick(t *testing.T) {
	tests := []struct {
		name string
		act  func(r *debugger.RunControl, c *nes.Console)
	}{
		{"step an instruction", (*debugger.RunControl).StepInstruction},
		{"step a Scanline", (*debugger.RunControl).StepScanline},
		{"step a Frame", (*debugger.RunControl).StepFrame},
		{"resume", func(r *debugger.RunControl, c *nes.Console) { r.Resume() }},
		{"the pause key", func(r *debugger.RunControl, c *nes.Console) { r.TogglePause() }},
		{"run to a Frame", func(r *debugger.RunControl, c *nes.Console) { r.RunToFrame(c, 9) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newConsole(t, nil)
			var r debugger.RunControl
			at := positionOf(c)
			r.EndReplay()

			tt.act(&r, c)
			r.RunFrame(c)

			if got := positionOf(c); got != at || r.Status(c) != replayEndStatus {
				t.Errorf("on the same tick: at %+v, %q, want %+v, %q", got, r.Status(c), at, replayEndStatus)
			}

			r.NextTick()
			tt.act(&r, c)
			r.RunFrame(c)

			if got := positionOf(c); got == at {
				t.Errorf("on the next tick: still at %+v, want the Console to have moved", got)
			}
		})
	}
}
