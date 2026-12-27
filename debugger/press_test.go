package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// checkKey fails the test unless the control row's button with label looks
// want.
func checkKey(t *testing.T, d *debugger.Debugger, when, label string, want widget.ButtonState) {
	t.Helper()
	if got := debugger.ControlLook(d, label); got != want {
		t.Errorf("%s: %s looks %v, want %v", when, label, got, want)
	}
}

func TestControlRowKeyIsDownWhileTheMouseHoldsIt(t *testing.T) {
	var d debugger.Debugger
	c := newConsole(t, []byte{0xEA}) // NOP
	d.Run.Pause()
	updateDebugger(&d, c, widget.Input{})
	checkKey(t, &d, "before the press", "Run", widget.ButtonNormal)

	at := regionCentre(bottomRegion(t, &d, controlRun).Rect)
	updateDebugger(&d, c, widget.Input{Cursor: at, Click: true, Held: true})
	// The click has made Run disabled, but the key is still under the finger.
	checkKey(t, &d, "on the press", "Run", widget.ButtonPressed)
	checkKey(t, &d, "on the press", "Pause", widget.ButtonNormal)
	updateDebugger(&d, c, widget.Input{Cursor: at, Held: true})
	checkKey(t, &d, "while held", "Run", widget.ButtonPressed)

	updateDebugger(&d, c, widget.Input{Cursor: at})
	checkKey(t, &d, "once let go", "Run", widget.ButtonDisabled)
}
