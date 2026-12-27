package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The Frontend can swap the Console for another ROM's, or for none, while the
// trays show. The buttons last laid out are the old one's, so a click on the
// first tick after must not reach it.
func TestAClickAsTheConsoleChangesDoesNothing(t *testing.T) {
	tests := []struct {
		name string
		next *nes.Console
	}{
		{"for another ROM's", newConsole(t, loop)},
		{"for none", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := newConsole(t, loop)
			var d debugger.Debugger
			updateDebugger(&d, old, widget.Input{})
			at := regionCentre(bottomRegion(t, &d, controlStepInstruction).Rect)

			d.Run = debugger.RunControl{}
			updateDebugger(&d, tt.next, widget.Input{Cursor: at, Click: true, Held: true})
			holdStepKeep(&d, tt.next, at, holdStepLong)

			checkHoldSteps(t, &d, "after the Console changed", 0)
			if got := d.Run.State(); got != debugger.Running {
				t.Errorf("State() = %v, want Running", got)
			}
		})
	}
}
