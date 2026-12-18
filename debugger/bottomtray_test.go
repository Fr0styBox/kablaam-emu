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

// bottomRegionNamed reports whether r is named name: its explanation
// starts with name and then "," or ":", as every control's does
// ("Pause, F5: ...", or "Pause: paused already.").
func bottomRegionNamed(r widget.Region, name string) bool {
	return strings.HasPrefix(r.Explain.First, name+",") || strings.HasPrefix(r.Explain.First, name+":")
}

// bottomRegion returns the bottom tray's region named name, failing the
// test if there isn't exactly one.
func bottomRegion(t *testing.T, d *debugger.Debugger, name string) widget.Region {
	t.Helper()
	var found []widget.Region
	for _, r := range debugger.BottomTrayRegions(d) {
		if bottomRegionNamed(r, name) {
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
		if bottomRegionNamed(r, name) {
			return true
		}
	}
	return false
}

// clickBottom clicks the bottom tray's control named name: one tick to lay
// the tray out, and one to click.
func clickBottom(t *testing.T, d *debugger.Debugger, c *nes.Console, name string) {
	t.Helper()
	updateDebugger(d, c, widget.Input{})
	at := regionCentre(bottomRegion(t, d, name).Rect)
	updateDebugger(d, c, widget.Input{Cursor: at, Click: true})
}

// The control row's buttons, by name.
const (
	controlRun             = "Run"
	controlPause           = "Pause"
	controlStepInstruction = "Step one instruction"
	controlStepScanline    = "Step one Scanline"
	controlStepFrame       = "Step one Frame"
	controlFrameField      = "Run to Frame"
	controlGo              = "Go"
	controlReset           = "Reset"
	controlGrid            = "Grid"
)

func TestControlRowButtonsDriveRunControl(t *testing.T) {
	tests := []struct {
		name   string
		paused bool // pause first, so Run can be pressed
		button string
		want   string // Status after the click
	}{
		{"Pause", false, controlPause, "Paused by you."},
		{"Run", true, controlRun, "Running"},
		{"Step one instruction", false, controlStepInstruction, "Paused after one instruction."},
		{"Step one Scanline", false, controlStepScanline, "Paused after one Scanline."},
		{"Step one Frame", false, controlStepFrame, "Paused after one Frame."},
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
	all := []string{controlRun, controlPause, controlStepInstruction, controlStepScanline, controlStepFrame, controlFrameField, controlGo}
	tests := []struct {
		name    string
		program []byte
		setup   func(r *debugger.RunControl, c *nes.Console)
		enabled []string
	}{
		{"running", loop, func(*debugger.RunControl, *nes.Console) {},
			[]string{controlPause, controlStepInstruction, controlStepScanline, controlStepFrame, controlFrameField}},
		{"paused", loop, func(r *debugger.RunControl, _ *nes.Console) { r.Pause() },
			[]string{controlRun, controlStepInstruction, controlStepScanline, controlStepFrame, controlFrameField}},
		{"stopped", unknownOpcode, func(r *debugger.RunControl, c *nes.Console) { r.RunFrame(c) }, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, tc.program)
			var d debugger.Debugger
			tc.setup(&d.Run, console)

			updateDebugger(&d, console, widget.Input{})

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
	d.Update(nil, trays, widget.Input{})
	for _, name := range []string{controlRun, controlPause, controlStepInstruction, controlFrameField, controlGo} {
		r := bottomRegion(t, &d, name)
		if r.Click != nil {
			t.Errorf("%s is clickable with no ROM loaded", name)
		}
		if !strings.Contains(r.Explain.First, "no ROM loaded") {
			t.Errorf("%s explains %q, want it to say no ROM is loaded", name, r.Explain.First)
		}
	}
}

// typeIntoFrameField clicks the Run to Frame field and types keys into it, one
// tick each: a string of characters, or "\b" for Backspace.
func typeIntoFrameField(t *testing.T, d *debugger.Debugger, c *nes.Console, keys ...string) {
	t.Helper()
	clickBottom(t, d, c, controlFrameField)
	for _, k := range keys {
		in := widget.Input{Chars: []rune(k)}
		if k == "\b" {
			in = widget.Input{Backspace: true}
		}
		updateDebugger(d, c, in)
	}
}

func TestRunToFrameField(t *testing.T) {
	tests := []struct {
		name   string
		keys   []string
		submit func(t *testing.T, d *debugger.Debugger, c *nes.Console)
		want   string
	}{
		{"Go runs to the Frame typed", []string{"12"}, clickControlRowGo, "Running to Frame 12"},
		{"Enter in the field is Go", []string{"12"}, pressEnterInDebugger, "Running to Frame 12"},
		{"typed a key at a time", []string{"1", "2"}, clickControlRowGo, "Running to Frame 12"},
		{"Backspace deletes the last digit", []string{"12", "\b"}, clickControlRowGo, "Running to Frame 1"},
		{"only digits are typed", []string{"a1-2 "}, clickControlRowGo, "Running to Frame 12"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Run.Pause()

			typeIntoFrameField(t, &d, console, tc.keys...)
			tc.submit(t, &d, console)

			if got := d.Run.Status(console); got != tc.want {
				t.Errorf("Status() = %q, want %q", got, tc.want)
			}
		})
	}
}

// clickControlRowGo clicks Go.
func clickControlRowGo(t *testing.T, d *debugger.Debugger, c *nes.Console) {
	t.Helper()
	clickBottom(t, d, c, controlGo)
}

// pressEnterInDebugger presses Enter, with whatever has focus.
func pressEnterInDebugger(t *testing.T, d *debugger.Debugger, c *nes.Console) {
	t.Helper()
	updateDebugger(d, c, widget.Input{Enter: true})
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

			typeIntoFrameField(t, &d, console, tc.keys...)

			if got := bottomRegion(t, &d, controlGo).Click != nil; got != tc.enabled {
				t.Errorf("Go clickable = %t, want %t", got, tc.enabled)
			}
		})
	}
}

func TestTypingWithoutTheFieldFocusedDoesNothing(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()
	updateDebugger(&d, console, widget.Input{})

	updateDebugger(&d, console, widget.Input{Chars: []rune("5")})

	if bottomRegion(t, &d, controlGo).Click != nil {
		t.Errorf("Go is clickable after typing with the field unfocused, want nothing typed")
	}
}

func TestEnterRunsWhenPaused(t *testing.T) {
	// docs/design/ui.md, 4.9: Run is the default button while paused, so
	// Enter runs when nothing has focus.
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()
	updateDebugger(&d, console, widget.Input{})

	updateDebugger(&d, console, widget.Input{Enter: true})

	if got := d.Run.State(); got != debugger.Running {
		t.Errorf("State() = %v, want Running", got)
	}
}

// tabToControl presses Tab until the focused control's explanation starts with
// name, failing the test if a lap of every control never gets there.
func tabToControl(t *testing.T, d *debugger.Debugger, c *nes.Console, name string) {
	t.Helper()
	updateDebugger(d, c, widget.Input{})
	for range debugger.FocusOrder(d) {
		updateDebugger(d, c, widget.Input{Tab: true})
		if r, ok := debugger.Focused(d); ok && strings.HasPrefix(r.Explain.First, name) {
			return
		}
	}
	t.Fatalf("Tab never focused %q", name)
}

func TestEnterPressesTheFocusedControl(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger

	tabToControl(t, &d, console, controlPause)
	updateDebugger(&d, console, widget.Input{Enter: true})

	if got := d.Run.Status(console); got != "Paused by you." {
		t.Errorf("Status() = %q, want %q", got, "Paused by you.")
	}
}

func TestFocusCrossesEveryTrayInReadingOrder(t *testing.T) {
	// Focus runs through the CPU tray, then the bottom tray, then the PPU
	// tray: left to right, as the trays sit.
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(&d, console, widget.Input{})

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
	pause := firstOf(controlPause)
	grid := firstOf(controlGrid)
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
		want     string // the explanation's first sentence
	}{
		{"a run control, in the CPU tray", controlPause, debugger.CPUTrayExplains,
			"Pause, F5: stop before the next Frame."},
		{"video memory, in the PPU tray", "Nametables", debugger.PPUTrayExplains,
			"Nametables, $2000-$2FFF, at half size: the background's four screens."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			updateDebugger(&d, console, widget.Input{})
			r := bottomRegion(t, &d, tc.region)

			updateDebugger(&d, console, widget.Input{Cursor: regionCentre(r.Rect)})

			if got, _ := tc.explains(&d); got.First != tc.want {
				t.Errorf("explain line shows %q, want %q", got.First, tc.want)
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

	clickBottom(t, &d, console, controlGrid)

	if d.Grid != debugger.GridTiles {
		t.Errorf("Grid = %v, want tiles", d.Grid)
	}
}

func TestResetButtonRecoversFromAStop(t *testing.T) {
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	updateDebugger(&d, console, widget.Input{})
	if hasBottomRegion(&d, controlReset) {
		t.Fatalf("Reset shows while running, want it only once stopped")
	}
	d.Run.RunFrame(console)

	clickBottom(t, &d, console, controlReset)

	if got := d.Run.State(); got != debugger.Paused {
		t.Errorf("State() = %v, want Paused", got)
	}
}

func TestBottomTrayMessageIsTheStatus(t *testing.T) {
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	d.Run.RunFrame(console)

	updateDebugger(&d, console, widget.Input{})

	got := strings.Join(debugger.BottomTrayMessage(&d), " ")
	want := "Stopped: unknown opcode $02 at $8001. This emulator runs official 6502 opcodes only."
	if got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}

func TestFocusStaysOnRunOnceItRuns(t *testing.T) {
	// Run turns itself off when pressed, but keeps focus: a second Enter
	// presses nothing, rather than the Pause beside it.
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()

	tabToControl(t, &d, console, controlRun)
	pressEnterInDebugger(t, &d, console)
	pressEnterInDebugger(t, &d, console)

	if got := d.Run.State(); got != debugger.Running {
		t.Errorf("State() = %v, want Running", got)
	}
	if r, ok := debugger.Focused(&d); !ok || !bottomRegionNamed(r, controlRun) {
		t.Errorf("Focused() = %q, %t, want Run", r.Explain.First, ok)
	}
}

// A Replay can't reproduce a reset, so the Reset button stays, dimmed, and
// says why while one plays.
func TestResetIsDisabledWhileAReplayPlays(t *testing.T) {
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	d.Run.RunFrame(console)
	d.Replay = debugger.ReplayStatus{Mode: debugger.ReplayPlaying, Name: "smb.replay", Total: 100}

	updateDebugger(&d, console, widget.Input{})

	reset := bottomRegion(t, &d, controlReset)
	if reset.Click != nil {
		t.Error("Reset is clickable while a Replay plays, want it dimmed: a reset would desync the Replay")
	}
	if !strings.Contains(reset.Explain.First+reset.Explain.Second, "Replay") {
		t.Errorf("Reset explains %q %q, want the reason: a Replay is playing", reset.Explain.First, reset.Explain.Second)
	}
}
