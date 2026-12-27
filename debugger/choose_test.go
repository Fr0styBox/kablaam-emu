package debugger_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

const controlChooseROM = "Choose a ROM"

// newStoppedChooseDebugger is a Debugger whose Console stopped on an unknown
// opcode, laid out in trays, and a count of the times it asked for a ROM.
func newStoppedChooseDebugger(t *testing.T, trays debugger.Trays) (*debugger.Debugger, *int) {
	t.Helper()
	console := newConsole(t, unknownOpcode)
	chosen := 0
	d := &debugger.Debugger{ChooseROM: func() { chosen++ }}
	d.Run.RunFrame(console)
	d.Update(console, trays, widget.Input{})
	d.Update(console, trays, widget.Input{Cursor: middleOf(bottomRegion(t, d, controlChooseROM).Rect), Click: true})
	return d, &chosen
}

func middleOf(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }

func TestAnErrorOffersToChooseAROM(t *testing.T) {
	_, chosen := newStoppedChooseDebugger(t, traysInHeight(994, 3))
	if *chosen != 1 {
		t.Errorf("a click on Choose a ROM asked for one %d times, want 1", *chosen)
	}
}

func TestErrorButtonsFitTheirColumn(t *testing.T) {
	// The tray is at its shortest text room at 1x, with the hint above the caption.
	trays := traysInHeight(514, 1)
	d, _ := newStoppedChooseDebugger(t, trays)
	reset, choose := bottomRegion(t, d, controlReset).Rect, bottomRegion(t, d, controlChooseROM).Rect
	caption := bottomRegion(t, d, "Picture caption").Rect
	if choose.Overlaps(reset) || choose.Overlaps(caption) {
		t.Errorf("Choose a ROM %v lands on Reset %v or the caption %v", choose, reset, caption)
	}
	if right := trays.Bottom.Max.X - widget.Unit; choose.Max.X > right {
		t.Errorf("Choose a ROM %v runs past the column's edge, %d", choose, right)
	}
}

func TestChooseAROMIsOnlyBesideAnError(t *testing.T) {
	var d debugger.Debugger
	d.ChooseROM = func() {}
	updateDebugger(&d, newConsole(t, loop), widget.Input{})
	if hasBottomRegion(&d, controlChooseROM) {
		t.Error("Choose a ROM shows while running, want it only once stopped")
	}
}
