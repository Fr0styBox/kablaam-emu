package debugger_test

import (
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The bottom tray's drawing is checked by eye with -shot. Like the side
// trays', these tests drive it through Update with the mouse and keys,
// finding what to point at by the regions it laid out last tick.

// bottomRegion returns the bottom tray's region named name: the one whose
// explanation starts with name and then "," or ":", as every control's
// does ("Pause, F5: ...", or "Pause: paused already."). It fails the test
// if there isn't exactly one.
func bottomRegion(t *testing.T, d *debugger.Debugger, name string) widget.Region {
	t.Helper()
	var found []widget.Region
	for _, r := range debugger.BottomTrayRegions(d) {
		if strings.HasPrefix(r.Explain.First, name+",") || strings.HasPrefix(r.Explain.First, name+":") {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d bottom tray regions are named %q, want 1", len(found), name)
	}
	return found[0]
}

// hasBottomRegion reports whether the bottom tray has a region named name.
func hasBottomRegion(d *debugger.Debugger, name string) bool {
	for _, r := range debugger.BottomTrayRegions(d) {
		if strings.HasPrefix(r.Explain.First, name+",") || strings.HasPrefix(r.Explain.First, name+":") {
			return true
		}
	}
	return false
}

// clickBottom clicks the bottom tray's control named name: one tick to lay
// the tray out, and one to click.
func clickBottom(t *testing.T, d *debugger.Debugger, c *nes.Console, name string) {
	t.Helper()
	updateDebugger(t, d, c, widget.Input{})
	at := regionCentre(bottomRegion(t, d, name).Rect)
	updateDebugger(t, d, c, widget.Input{Cursor: at, Click: true})
}

// The control row's buttons, by name.
const (
	runButton       = "Run"
	pauseButton     = "Pause"
	stepInstruction = "Step one instruction"
	stepScanline    = "Step one Scanline"
	stepFrame       = "Step one Frame"
	frameField      = "Run to Frame"
	goButton        = "Go"
	resetButton     = "Reset"
	gridButton      = "Grid"
)

func TestControlRowButtonsDriveRunControl(t *testing.T) {
	tests := []struct {
		name   string
		paused bool // pause first, so Run can be pressed
		button string
		want   string // Status after the click
	}{
		{"Pause", false, pauseButton, "Paused by you."},
		{"Run", true, runButton, "Running."},
		{"Step one instruction", false, stepInstruction, "Paused after one instruction."},
		{"Step one Scanline", false, stepScanline, "Paused after one Scanline."},
		{"Step one Frame", false, stepFrame, "Paused after one Frame."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			if tc.paused {
				d.Run.Pause()
			}

			clickBottom(t, &d, console, tc.button)

			if got := d.Run.Status(console); got != tc.want {
				t.Errorf("Status() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestControlRowDisablesWhatCantWork(t *testing.T) {
	// A control that can't work now can't be clicked, and its explanation
	// says why (no false affordances).
	all := []string{runButton, pauseButton, stepInstruction, stepScanline, stepFrame, frameField, goButton}
	tests := []struct {
		name    string
		program []byte
		setup   func(r *debugger.RunControl, c *nes.Console)
		enabled []string
	}{
		{"running", loop, func(*debugger.RunControl, *nes.Console) {},
			[]string{pauseButton, stepInstruction, stepScanline, stepFrame, frameField}},
		{"paused", loop, func(r *debugger.RunControl, _ *nes.Console) { r.Pause() },
			[]string{runButton, stepInstruction, stepScanline, stepFrame, frameField}},
		{"stopped", unknownOpcode, func(r *debugger.RunControl, c *nes.Console) { r.RunFrame(c) }, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, tc.program)
			var d debugger.Debugger
			tc.setup(&d.Run, console)

			updateDebugger(t, &d, console, widget.Input{})

			for _, name := range all {
				r := bottomRegion(t, &d, name)
				want := false
				for _, e := range tc.enabled {
					want = want || e == name
				}
				if got := r.Click != nil; got != want {
					t.Errorf("%s clickable = %t, want %t (%q)", name, got, want, r.Explain.First)
				}
			}
		})
	}
}

func TestControlRowWithoutAROM(t *testing.T) {
	var d debugger.Debugger
	if err := d.Update(nil, trays, widget.Input{}); err != nil {
		t.Fatalf("Update(nil) = %v, want nil", err)
	}
	for _, name := range []string{runButton, pauseButton, stepInstruction, frameField, goButton} {
		r := bottomRegion(t, &d, name)
		if r.Click != nil {
			t.Errorf("%s is clickable with no ROM loaded", name)
		}
		if !strings.Contains(r.Explain.First, "no ROM loaded") {
			t.Errorf("%s explains %q, want it to say no ROM is loaded", name, r.Explain.First)
		}
	}
}

// typeIntoField clicks the Run to Frame field and types keys into it, one
// tick each: a string of characters, or "\b" for Backspace.
func typeIntoField(t *testing.T, d *debugger.Debugger, c *nes.Console, keys ...string) {
	t.Helper()
	clickBottom(t, d, c, frameField)
	for _, k := range keys {
		in := widget.Input{Chars: []rune(k)}
		if k == "\b" {
			in = widget.Input{Backspace: true}
		}
		updateDebugger(t, d, c, in)
	}
}

func TestRunToFrameField(t *testing.T) {
	tests := []struct {
		name   string
		keys   []string
		submit func(t *testing.T, d *debugger.Debugger, c *nes.Console)
		want   string
	}{
		{"Go runs to the Frame typed", []string{"12"}, clickGo, "Running to Frame 12."},
		{"Enter in the field is Go", []string{"12"}, pressEnter, "Running to Frame 12."},
		{"typed a key at a time", []string{"1", "2"}, clickGo, "Running to Frame 12."},
		{"Backspace deletes the last digit", []string{"12", "\b"}, clickGo, "Running to Frame 1."},
		{"only digits are typed", []string{"a1-2 "}, clickGo, "Running to Frame 12."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Run.Pause()

			typeIntoField(t, &d, console, tc.keys...)
			tc.submit(t, &d, console)

			if got := d.Run.Status(console); got != tc.want {
				t.Errorf("Status() = %q, want %q", got, tc.want)
			}
		})
	}
}

// clickGo clicks Go.
func clickGo(t *testing.T, d *debugger.Debugger, c *nes.Console) {
	t.Helper()
	clickBottom(t, d, c, goButton)
}

// pressEnter presses Enter, with whatever has focus.
func pressEnter(t *testing.T, d *debugger.Debugger, c *nes.Console) {
	t.Helper()
	updateDebugger(t, d, c, widget.Input{Enter: true})
}

func TestGoIsDisabledUntilAFrameAheadIsTyped(t *testing.T) {
	// The Console starts in Frame 0, so Frame 0 has started already.
	tests := []struct {
		name    string
		keys    []string
		enabled bool
	}{
		{"nothing typed", nil, false},
		{"a Frame that has started", []string{"0"}, false},
		{"a Frame ahead", []string{"1"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Run.Pause()

			typeIntoField(t, &d, console, tc.keys...)

			if got := bottomRegion(t, &d, goButton).Click != nil; got != tc.enabled {
				t.Errorf("Go clickable = %t, want %t", got, tc.enabled)
			}
		})
	}
}

func TestTypingWithoutTheFieldFocusedDoesNothing(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()
	updateDebugger(t, &d, console, widget.Input{})

	updateDebugger(t, &d, console, widget.Input{Chars: []rune("5")})

	if bottomRegion(t, &d, goButton).Click != nil {
		t.Errorf("Go is clickable after typing with the field unfocused, want nothing typed")
	}
}

func TestEnterRunsWhenPaused(t *testing.T) {
	// docs/design/ui.md, 4.9: Run is the default button while paused, so
	// Enter runs when nothing has focus.
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()
	updateDebugger(t, &d, console, widget.Input{})

	updateDebugger(t, &d, console, widget.Input{Enter: true})

	if got := d.Run.State(); got != debugger.Running {
		t.Errorf("State() = %v, want Running", got)
	}
}

// tabTo presses Tab until the focused control's explanation starts with
// name, failing the test if a lap of every control never gets there.
func tabTo(t *testing.T, d *debugger.Debugger, c *nes.Console, name string) {
	t.Helper()
	updateDebugger(t, d, c, widget.Input{})
	for range debugger.FocusOrder(d) {
		updateDebugger(t, d, c, widget.Input{Tab: true})
		if r, ok := debugger.Focused(d); ok && strings.HasPrefix(r.Explain.First, name) {
			return
		}
	}
	t.Fatalf("Tab never focused %q", name)
}

func TestEnterPressesTheFocusedControl(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger

	tabTo(t, &d, console, pauseButton)
	updateDebugger(t, &d, console, widget.Input{Enter: true})

	if got := d.Run.Status(console); got != "Paused by you." {
		t.Errorf("Status() = %q, want %q", got, "Paused by you.")
	}
}

func TestFocusCrossesEveryTrayInReadingOrder(t *testing.T) {
	// Focus runs through the CPU tray, then the bottom tray, then the PPU
	// tray: left to right, as the trays sit.
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	order := debugger.FocusOrder(&d)
	firstOf := func(prefix string) int {
		for i, r := range order {
			if strings.HasPrefix(r.Explain.First, prefix) {
				return i
			}
		}
		t.Fatalf("no control explains %q...", prefix)
		return 0
	}
	gutter := firstOf("Breakpoint gutter")
	pause := firstOf(pauseButton)
	grid := firstOf(gridButton)
	sprite := firstOf("Sprite #")
	if gutter != 0 || !(gutter < pause && pause < grid && grid < sprite) {
		t.Errorf("order: gutter %d, Pause %d, Grid %d, first sprite %d; want them in that order, gutter first",
			gutter, pause, grid, sprite)
	}
	if last := order[len(order)-1].Explain.First; !strings.HasPrefix(last, "Sprite #63") {
		t.Errorf("last focused = %q, want sprite #63", last)
	}
}

func TestBottomTrayExplainsInTheSideTrays(t *testing.T) {
	// The bottom tray has no explain line of its own: the run controls
	// explain in the CPU tray's, and video memory in the PPU tray's.
	tests := []struct {
		name     string
		region   string
		explains func(*debugger.Debugger) (widget.Explanation, bool)
	}{
		{"a run control, in the CPU tray", pauseButton, debugger.CPUTrayExplains},
		{"video memory, in the PPU tray", "Nametables", debugger.PPUTrayExplains},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			updateDebugger(t, &d, console, widget.Input{})
			r := bottomRegion(t, &d, tc.region)

			updateDebugger(t, &d, console, widget.Input{Cursor: regionCentre(r.Rect)})

			if got, _ := tc.explains(&d); got != r.Explain {
				t.Errorf("explain line shows %q, want %q", got.First, r.Explain.First)
			}
		})
	}
}

func TestPaletteGroupPicksThePatternTablesPalette(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger

	clickBottom(t, &d, console, "Palette SPR 2")

	if got := bottomRegion(t, &d, "Palette SPR 2").Explain.Second; got != "The pattern tables are drawn in it." {
		t.Errorf("SPR 2 explains %q, want it picked", got)
	}
	if got := bottomRegion(t, &d, "Palette BG 0").Explain.Second; got != "Click to draw the pattern tables in it." {
		t.Errorf("BG 0 explains %q, want it no longer picked", got)
	}
	if got := bottomRegion(t, &d, "Pattern table $1000").Explain.Second; got != "Drawn in palette SPR 2." {
		t.Errorf("the pattern table explains %q, want it drawn in SPR 2", got)
	}
}

func TestGridButtonCyclesTheGrid(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger

	clickBottom(t, &d, console, gridButton)

	if d.Grid != debugger.GridTiles {
		t.Errorf("Grid = %v, want tiles", d.Grid)
	}
}

func TestResetButtonRecoversFromAStop(t *testing.T) {
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})
	if hasBottomRegion(&d, resetButton) {
		t.Fatalf("Reset shows while running, want it only once stopped")
	}
	d.Run.RunFrame(console)

	clickBottom(t, &d, console, resetButton)

	if got := d.Run.State(); got != debugger.Paused {
		t.Errorf("State() = %v, want Paused", got)
	}
}

func TestBottomTrayMessageIsTheStatus(t *testing.T) {
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	d.Run.RunFrame(console)

	updateDebugger(t, &d, console, widget.Input{})

	got := strings.Join(debugger.BottomTrayMessage(&d), " ")
	if want := d.Run.Status(console); got != want {
		t.Errorf("message = %q, want the status %q", got, want)
	}
}
