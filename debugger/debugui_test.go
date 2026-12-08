package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The panels' drawing is checked by eye in the window. These tests only
// check that laying them out works without one, and leaves the Core alone.

func TestUpdateWithEveryPanelOpenLeavesTheConsoleAlone(t *testing.T) {
	var console nes.Console
	console.CPU.PC = 0x8000
	console.PPU.Scanline = 241
	console.PPU.Palette[0] = 0x0F
	console.PPU.OAM[0] = 0x10
	before := console

	d := debugger.Debugger{Controls: true, CPU: true, PPU: true, Palette: true, OAM: true}
	// Twice: debugui builds its windows on the first Update and reuses them
	// after, so both paths run.
	for tick := 1; tick <= 2; tick++ {
		if err := d.Update(&console); err != nil {
			t.Fatalf("tick %d: Update() = %v, want nil", tick, err)
		}
	}

	// A Console is comparable: its fields are values, arrays and
	// interfaces, so == compares all of its state at once.
	if console != before {
		t.Errorf("Update() changed the Console")
	}
}

func TestUpdateWithoutAConsoleReturnsNil(t *testing.T) {
	// A ROM that didn't load leaves the Frontend with no Console; the control
	// window still works, and the panels have nothing to show.
	d := debugger.Debugger{Controls: true, CPU: true, PPU: true, Palette: true, OAM: true}

	if err := d.Update(nil); err != nil {
		t.Fatalf("Update(nil) = %v, want nil", err)
	}
}
