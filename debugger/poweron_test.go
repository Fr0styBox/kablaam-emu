package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The first ROM chosen with the Debugger open halts at power-on
// (docs/design/ui.md, 4.10).

func TestHaltAtPowerOnHoldsTheConsoleUntilRun(t *testing.T) {
	c := newConsole(t, loop)
	var r debugger.RunControl
	r.HaltAtPowerOn()

	before := c.Cycles
	r.RunFrame(c)
	if c.Cycles != before {
		t.Errorf("RunFrame ran %d cycles, want none while halted", c.Cycles-before)
	}
	if got := r.Reason(); got != debugger.PausedAtPowerOn {
		t.Errorf("Reason() = %v, want PausedAtPowerOn", got)
	}
	want := "Halted at power-on, before the first instruction. PC came from the reset vector at $FFFC."
	if got := r.Status(c); got != want {
		t.Errorf("Status() = %q, want %q", got, want)
	}

	r.Resume()
	r.RunFrame(c)
	if c.PPU.Frame != 1 {
		t.Errorf("after Resume, PPU.Frame = %d, want 1", c.PPU.Frame)
	}
}

func TestControlsAreDimWithNoROMAndSayWhy(t *testing.T) {
	var d debugger.Debugger
	d.Update(nil, trays, widget.Input{})
	for _, name := range []string{"Run", "Pause", "Step one instruction", "Step one Scanline", "Step one Frame", "Run to Frame", "Go", "Grid"} {
		r := bottomRegion(t, &d, name)
		if r.Click != nil {
			t.Errorf("%s works with no ROM, want it dim", name)
		}
		if want := name + ": no ROM loaded."; r.Explain.First != want {
			t.Errorf("%s says %q, want %q", name, r.Explain.First, want)
		}
	}
}
