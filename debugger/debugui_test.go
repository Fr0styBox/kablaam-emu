package debugger_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// The panels' drawing is checked by eye in the window. These tests only
// check that laying them out works without one, and leaves the Core alone.

// trays is where the Frontend puts the trays: full height either side of a
// 768x720 picture, the left one leaving room for the raster ruler, and the
// bottom one between them, under the picture.
var trays = debugger.Trays{
	Left:   image.Rect(0, 0, 400-24, 720+274),
	Right:  image.Rect(400+768, 0, 400+768+400, 720+274),
	Bottom: image.Rect(400, 720, 400+768, 720+274),
}

func TestUpdateLeavesTheConsoleAlone(t *testing.T) {
	// The PPU memory views read CHR and the nametables through the
	// cartridge, so the Console needs one plugged in.
	var console nes.Console
	console.Connect(cartridge.NewNROM(make([]byte, 0x4000), nil, cartridge.Vertical))
	console.CPU.PC = 0x8000
	console.PPU.Scanline = 241
	console.PPU.Palette[0] = 0x0F
	console.PPU.OAM[0] = 0x10
	before := console

	// The trays' sections all start expanded, so every panel is laid out.
	var d debugger.Debugger
	// Twice: debugui builds its windows on the first Update and reuses them
	// after, so both paths run.
	for tick := 1; tick <= 2; tick++ {
		if err := d.Update(&console, trays, widget.Input{}); err != nil {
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
	// A ROM that didn't load leaves the Frontend with no Console; the trays
	// still open, and the panels have nothing to show.
	var d debugger.Debugger

	if err := d.Update(nil, trays, widget.Input{}); err != nil {
		t.Fatalf("Update(nil) = %v, want nil", err)
	}
}
