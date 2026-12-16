package debugger_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The CPU tray's drawing is checked by eye with -shot. These tests drive it
// through Update with the mouse, finding what to point at by the regions the
// tray laid out last tick, as the mouse finds them by what was drawn.

// cpuTrayRegion returns the CPU tray's region that explains e, failing the test
// if there isn't exactly one.
func cpuTrayRegion(t *testing.T, d *debugger.Debugger, e widget.Explanation) image.Rectangle {
	t.Helper()
	var found []image.Rectangle
	for _, r := range debugger.CPUTrayRegions(d) {
		if r.Explain == e {
			found = append(found, r.Rect)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d regions explain %q / %q, want 1", len(found), e.First, e.Second)
	}
	return found[0]
}

// regionCentre is the middle of r, where the tests point the mouse.
func regionCentre(r image.Rectangle) image.Point {
	return r.Min.Add(r.Max).Div(2)
}

// updateDebugger runs one tick of the Debugger, failing the test on an error.
func updateDebugger(t *testing.T, d *debugger.Debugger, c *nes.Console, in widget.Input) {
	t.Helper()
	if err := d.Update(c, trays, in); err != nil {
		t.Fatalf("Update() = %v, want nil", err)
	}
}

// The gutter's explanations for $8002's line, with and without a
// breakpoint there. loop's lines are NOP $8000, NOP $8001, JMP $8002.
var (
	gutter8002 = widget.Explanation{
		First:  "Breakpoint gutter, $8002.",
		Second: "Click to stop here before this instruction runs.",
	}
	gutter8002Set = widget.Explanation{
		First:  "Breakpoint at $8002.",
		Second: "Click the gutter to clear it.",
	}
	listed8002 = widget.Explanation{
		First:  "Breakpoint at $8002.",
		Second: "Click to clear it.",
	}
)

func TestCPUTrayGutterClickTogglesABreakpoint(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	at := regionCentre(cpuTrayRegion(t, &d, gutter8002))
	updateDebugger(t, &d, console, widget.Input{Cursor: at, Click: true})
	if !d.Run.HasBreakpoint(0x8002) {
		t.Fatalf("after the first click, HasBreakpoint($8002) = false, want true")
	}
	// The same place now explains the breakpoint it set.
	if got := regionCentre(cpuTrayRegion(t, &d, gutter8002Set)); got != at {
		t.Errorf("the set gutter is at %v, want %v", got, at)
	}

	updateDebugger(t, &d, console, widget.Input{Cursor: at, Click: true})
	if d.Run.HasBreakpoint(0x8002) {
		t.Errorf("after the second click, HasBreakpoint($8002) = true, want false")
	}
}

func TestCPUTrayBreakpointListClickClears(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.AddBreakpoint(0x8002)
	updateDebugger(t, &d, console, widget.Input{})

	at := regionCentre(cpuTrayRegion(t, &d, listed8002))
	updateDebugger(t, &d, console, widget.Input{Cursor: at, Click: true})

	if d.Run.HasBreakpoint(0x8002) {
		t.Errorf("HasBreakpoint($8002) = true after clicking its entry, want false")
	}
}

func TestCPUTrayDisassemblyShowsTheCodeAroundPC(t *testing.T) {
	// Power-on leaves PC at $8000. Each line explains its instruction, and
	// has a gutter of its own.
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	for _, e := range []widget.Explanation{
		{First: "NOP: do nothing.", Second: "Implied: the instruction names what it works on."},
		{First: "JMP $8000: jump.", Second: "Absolute: a two-byte address."},
		{First: "Breakpoint gutter, $8000.", Second: "Click to stop here before this instruction runs."},
		{First: "Breakpoint gutter, $8001.", Second: "Click to stop here before this instruction runs."},
		gutter8002,
	} {
		t.Run(e.First, func(t *testing.T) {
			found := false
			for _, r := range debugger.CPUTrayRegions(&d) {
				found = found || r.Explain == e
			}
			if !found {
				t.Errorf("no region explains %q", e.First)
			}
		})
	}
}

func TestCPUTrayExplainLine(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	a := widget.Explanation{First: "A: accumulator.", Second: "Loads, arithmetic and logic mostly go through A."}
	x := widget.Explanation{First: "X: index register.", Second: "Added to an address in indexed modes; often a counter."}
	overA := regionCentre(cpuTrayRegion(t, &d, a))
	overX := regionCentre(cpuTrayRegion(t, &d, x))

	updateDebugger(t, &d, console, widget.Input{Cursor: overA})
	if got, pinned := debugger.CPUTrayExplains(&d); got != a || pinned {
		t.Errorf("hovering A: explains %q, pinned %t; want %q, false", got.First, pinned, a.First)
	}

	updateDebugger(t, &d, console, widget.Input{Cursor: overA, RightClick: true})
	updateDebugger(t, &d, console, widget.Input{Cursor: overX})
	if got, pinned := debugger.CPUTrayExplains(&d); got != a || !pinned {
		t.Errorf("pinned on A, hovering X: explains %q, pinned %t; want %q, true", got.First, pinned, a.First)
	}

	updateDebugger(t, &d, console, widget.Input{Cursor: overX, Escape: true})
	if got, pinned := debugger.CPUTrayExplains(&d); got != x || pinned {
		t.Errorf("after Esc, hovering X: explains %q, pinned %t; want %q, false", got.First, pinned, x.First)
	}
}

// loadA is LDA #$10 at $8000, then JMP $8002: one instruction that changes
// A, and a loop that changes nothing.
var loadA = []byte{0xA9, 0x10, 0x4C, 0x02, 0x80}

func TestCPUTrayFlashesWhatAStepChanged(t *testing.T) {
	console := newConsole(t, loadA)
	var d debugger.Debugger
	d.Run.Pause()
	updateDebugger(t, &d, console, widget.Input{})

	d.Run.StepInstruction(console)
	updateDebugger(t, &d, console, widget.Input{})

	// PC changes on every step, and ▶ already marks it, so it never
	// flashes; nor does Cycles. X didn't change.
	tests := []struct {
		field string
		want  float64
	}{
		{"A", 1},
		{"X", 0},
		{"PC", 0},
		{"Cycles", 0},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			if got := debugger.CPUTrayFlash(&d, tt.field); got != tt.want {
				t.Errorf("flash = %v, want %v", got, tt.want)
			}
		})
	}

	// Half of FlashTicks later, A's flash has eased to a quarter.
	for range widget.FlashTicks / 2 {
		updateDebugger(t, &d, console, widget.Input{})
	}
	if got, want := debugger.CPUTrayFlash(&d, "A"), 0.25; got != want {
		t.Errorf("A's flash half way = %v, want %v", got, want)
	}
}

func TestCPUTrayDoesNotFlashWhileRunning(t *testing.T) {
	// Running, every register changes every Frame: flashing them all would
	// only pulse.
	console := newConsole(t, loadA)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	d.Run.RunFrame(console)
	updateDebugger(t, &d, console, widget.Input{})

	if console.CPU.A != 0x10 {
		t.Fatalf("A = $%02X after a Frame, want $10", console.CPU.A)
	}
	if got := debugger.CPUTrayFlash(&d, "A"); got != 0 {
		t.Errorf("A's flash while running = %v, want 0", got)
	}
}

func TestCPUTrayDoesNotFlashWhenARunStops(t *testing.T) {
	// A run that stops at a Frame or a breakpoint changed its registers
	// over a whole Frame, not one step: the flash is for steps.
	console := newConsole(t, loadA)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	d.Run.RunToFrame(console, 1)
	d.Run.RunFrame(console)
	updateDebugger(t, &d, console, widget.Input{})

	if d.Run.State() != debugger.Paused || console.CPU.A != 0x10 {
		t.Fatalf("after RunToFrame(1): %v, A = $%02X; want Paused, $10", d.Run.State(), console.CPU.A)
	}
	if got := debugger.CPUTrayFlash(&d, "A"); got != 0 {
		t.Errorf("A's flash after the run stopped = %v, want 0", got)
	}
}

func TestCPUTrayFlashesOnlyWhatTheLastStepChanged(t *testing.T) {
	// The tray updates only while the trays show. With them shut, a run
	// changes A, then a step changes only PC: reopened, the tray flashes
	// what that step changed, not what the run did.
	console := newConsole(t, loadA)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	d.Run.RunFrame(console) // trays shut: no Update; LDA #$10 runs
	d.Run.StepInstruction(console)
	updateDebugger(t, &d, console, widget.Input{})

	if console.CPU.A != 0x10 {
		t.Fatalf("A = $%02X, want $10", console.CPU.A)
	}
	if got := debugger.CPUTrayFlash(&d, "A"); got != 0 {
		t.Errorf("A's flash = %v, want 0: the step only jumped", got)
	}
}
