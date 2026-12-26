package debugger_test

import (
	"image"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The held steps' timing, in ticks after the press: the step repeats at 30,
// 32, 34, and so on. A long hold is one that would repeat many times.
const (
	holdStepFirstRepeat = 30
	holdStepLong        = 90
)

// holdStepErrorProgram is three NOPs, then $02, which the CPU doesn't
// implement.
var holdStepErrorProgram = []byte{0xEA, 0xEA, 0xEA, 0x02}

// holdStepPress lays the trays out and presses the mouse button on the
// bottom tray's control named name. It returns where the cursor is.
func holdStepPress(t *testing.T, d *debugger.Debugger, c *nes.Console, name string) image.Point {
	t.Helper()
	updateDebugger(d, c, widget.Input{})
	at := regionCentre(bottomRegion(t, d, name).Rect)
	updateDebugger(d, c, widget.Input{Cursor: at, Click: true, Held: true})
	return at
}

// holdStepKeep runs n ticks with the mouse button still down at at.
func holdStepKeep(d *debugger.Debugger, c *nes.Console, at image.Point, n int) {
	for range n {
		updateDebugger(d, c, widget.Input{Cursor: at, Held: true})
	}
}

// checkHoldSteps checks how many steps have run in all.
func checkHoldSteps(t *testing.T, d *debugger.Debugger, when string, want uint64) {
	t.Helper()
	if got, _ := d.Run.LastStep(); got != want {
		t.Errorf("%s: %d steps have run, want %d", when, got, want)
	}
}

func TestHoldingAStepButtonRepeatsIt(t *testing.T) {
	tests := []struct {
		button string
		status string
	}{
		{controlStepInstruction, "Paused after one instruction."},
		{controlStepScanline, "Paused after one Scanline."},
		{controlStepFrame, "Paused after one Frame."},
	}
	for _, tc := range tests {
		t.Run(tc.button, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger

			at := holdStepPress(t, &d, console, tc.button)
			checkHoldSteps(t, &d, "on the press", 1)
			holdStepKeep(&d, console, at, holdStepFirstRepeat-1)
			checkHoldSteps(t, &d, "29 ticks on", 1)
			holdStepKeep(&d, console, at, 1)
			checkHoldSteps(t, &d, "30 ticks on", 2)
			holdStepKeep(&d, console, at, 1)
			checkHoldSteps(t, &d, "31 ticks on", 2)
			holdStepKeep(&d, console, at, 1)
			checkHoldSteps(t, &d, "32 ticks on", 3)
			holdStepKeep(&d, console, at, 10)
			checkHoldSteps(t, &d, "42 ticks on", 8)

			if got := d.Run.Status(console); got != tc.status {
				t.Errorf("Status() = %q, want %q", got, tc.status)
			}
		})
	}
}

func TestAHeldStepStops(t *testing.T) {
	// Each row interrupts a hold that has stepped twice, on the press and at
	// its first repeat, then goes on holding: nothing more may step.
	tests := []struct {
		name      string
		interrupt func(d *debugger.Debugger, c *nes.Console, at image.Point)
	}{
		{"on release", func(d *debugger.Debugger, c *nes.Console, at image.Point) {
			updateDebugger(d, c, widget.Input{Cursor: at})
		}},
		{"when the cursor leaves the button, even if it comes back", func(d *debugger.Debugger, c *nes.Console, _ image.Point) {
			updateDebugger(d, c, widget.Input{Held: true})
		}},
		{"when the Console is run", func(d *debugger.Debugger, _ *nes.Console, _ image.Point) {
			d.Run.Resume()
		}},
		{"when the Console is reset", func(d *debugger.Debugger, c *nes.Console, _ image.Point) {
			d.Run.Reset(c)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			at := holdStepPress(t, &d, console, controlStepInstruction)
			holdStepKeep(&d, console, at, holdStepFirstRepeat)
			checkHoldSteps(t, &d, "before the interruption", 2)

			tc.interrupt(&d, console, at)
			holdStepKeep(&d, console, at, holdStepLong)

			checkHoldSteps(t, &d, "after it", 2)
		})
	}
}

func TestAHeldStepStopsAtABreakpoint(t *testing.T) {
	tests := []struct {
		name       string
		breakpoint uint16
		wantSteps  uint64
		wantStatus string
	}{
		{"the first step reaches", 0x8001, 1, "Paused: breakpoint at $8001."},
		{"a repeat reaches", 0x8002, 2, "Paused: breakpoint at $8002."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Run.AddBreakpoint(tc.breakpoint)

			at := holdStepPress(t, &d, console, controlStepInstruction)
			holdStepKeep(&d, console, at, holdStepLong)

			checkHoldSteps(t, &d, "after a long hold", tc.wantSteps)
			if got := d.Run.Status(console); got != tc.wantStatus {
				t.Errorf("Status() = %q, want %q", got, tc.wantStatus)
			}

			// A new press steps off the breakpoint.
			holdStepPress(t, &d, console, controlStepInstruction)
			checkHoldSteps(t, &d, "after a new press", tc.wantSteps+1)
		})
	}
}

func TestAHeldStepStopsOnTheCPUsError(t *testing.T) {
	console := newConsole(t, holdStepErrorProgram)
	var d debugger.Debugger

	at := holdStepPress(t, &d, console, controlStepInstruction)
	holdStepKeep(&d, console, at, holdStepLong)

	// Three NOPs, and the step that hit $02.
	checkHoldSteps(t, &d, "after a long hold", 4)
	if got := d.Run.State(); got != debugger.Stopped {
		t.Errorf("State() = %v, want Stopped", got)
	}

	// Reset recovers the Console, but not the hold.
	d.Run.Reset(console)
	holdStepKeep(&d, console, at, holdStepLong)
	checkHoldSteps(t, &d, "after a reset, still held", 4)
}

func TestAPressSlidOntoAStepButtonDoesNothing(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(&d, console, widget.Input{})
	at := regionCentre(bottomRegion(t, &d, controlStepInstruction).Rect)

	updateDebugger(&d, console, widget.Input{Click: true, Held: true}) // on no control
	holdStepKeep(&d, console, at, holdStepLong)

	checkHoldSteps(t, &d, "after sliding on", 0)
}

func TestAStepFromKeyboardFocusDoesNotRepeat(t *testing.T) {
	tests := []struct {
		name  string
		press widget.Input
	}{
		{"Enter", widget.Input{Enter: true}},
		{"Space", widget.Input{Space: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			tabToControl(t, &d, console, controlStepInstruction)

			updateDebugger(&d, console, tc.press)
			for range holdStepLong {
				updateDebugger(&d, console, widget.Input{})
			}

			checkHoldSteps(t, &d, "long after the press", 1)
		})
	}
}

func TestHoldingAnotherButtonActsOnce(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger

	at := holdStepPress(t, &d, console, controlGrid)
	want := d.Grid
	holdStepKeep(&d, console, at, holdStepLong)

	if d.Grid != want {
		t.Errorf("Grid = %v after holding [#], want %v, as the press left it", d.Grid, want)
	}
}

func TestStepButtonsExplainHolding(t *testing.T) {
	for _, button := range []string{controlStepInstruction, controlStepScanline, controlStepFrame} {
		t.Run(button, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			updateDebugger(&d, console, widget.Input{})
			at := regionCentre(bottomRegion(t, &d, button).Rect)

			updateDebugger(&d, console, widget.Input{Cursor: at})

			got, _ := debugger.CPUTrayExplains(&d)
			if want := "Hold to repeat."; !strings.HasPrefix(got.Second, want) {
				t.Errorf("the explain line's second sentence is %q, want it to start %q", got.Second, want)
			}
		})
	}
}
