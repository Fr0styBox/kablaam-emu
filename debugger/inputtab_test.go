package debugger_test

import (
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The Input tab's drawing is checked by eye with -shot. These tests drive it
// through Update, as the bottom tray's do, and read what it laid out: the
// regions the mouse can point at, and the lines of text it writes.

// The bottom tray's tabs, by name.
const (
	tabVideoMemory = "Video memory"
	tabInput       = "Input"
)

// openInputTab selects the Input tab, which takes a click on it.
func openInputTab(t *testing.T, d *debugger.Debugger, c *nes.Console) {
	t.Helper()
	clickBottom(t, d, c, tabInput)
	updateDebugger(d, c, widget.Input{}) // lay out the tab just opened
}

// inputText is every line the Input tab writes, joined, so a test can look
// for a phrase without caring which line it is on.
func inputText(d *debugger.Debugger) string {
	return strings.Join(debugger.InputTabText(d), "\n")
}

func TestTabsSwitchTheBottomTrayView(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(&d, console, widget.Input{})

	// The Video memory tab is the one open at first.
	if !hasBottomRegion(&d, "Nametables") {
		t.Fatal("the Video memory tab is not open at first: no nametables region")
	}
	if hasBottomRegion(&d, "Port 1 A") {
		t.Error("the Input tab's buttons show under the Video memory tab")
	}

	openInputTab(t, &d, console)
	if hasBottomRegion(&d, "Nametables") {
		t.Error("the nametables show under the Input tab")
	}
	if !hasBottomRegion(&d, "Port 1 A") {
		t.Error("the Input tab has no Port 1 A button")
	}

	clickBottom(t, &d, console, tabVideoMemory)
	updateDebugger(&d, console, widget.Input{})
	if !hasBottomRegion(&d, "Nametables") {
		t.Error("clicking Video memory didn't bring the nametables back")
	}
}

func TestTabsDontCoverTheControlRow(t *testing.T) {
	// The tabs sit at the control row's right end, so a wider tab must not
	// land on Go or the Run to Frame field.
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(&d, console, widget.Input{})

	row := []string{controlRun, controlPause, controlStepInstruction, controlStepScanline, controlStepFrame, controlFrameField, controlGo}
	for _, tab := range []string{tabVideoMemory, tabInput} {
		for _, name := range row {
			if tr, cr := bottomRegion(t, &d, tab).Rect, bottomRegion(t, &d, name).Rect; tr.Overlaps(cr) {
				t.Errorf("the %s tab %v overlaps %s %v", tab, tr, name, cr)
			}
		}
	}
	if tr, ir := bottomRegion(t, &d, tabVideoMemory).Rect, bottomRegion(t, &d, tabInput).Rect; tr.Overlaps(ir) {
		t.Errorf("the tabs overlap: %v and %v", tr, ir)
	}
}

func TestInputTabShowsHeldButtons(t *testing.T) {
	tests := []struct {
		name    string
		buttons nes.Buttons
		held    []string // the buttons lit
	}{
		{"none", 0, nil},
		{"A", nes.ButtonA, []string{"A"}},
		{"B and Start", nes.ButtonB | nes.ButtonStart, []string{"B", "Start"}},
		{"the D-pad's corner", nes.ButtonUp | nes.ButtonRight, []string{"Up", "Right"}},
		{"all", 0xFF, []string{"A", "B", "Select", "Start", "Up", "Down", "Left", "Right"}},
	}
	buttons := []string{"A", "B", "Select", "Start", "Up", "Down", "Left", "Right"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			console.Controllers[0].Buttons = tc.buttons
			var d debugger.Debugger
			openInputTab(t, &d, console)

			for _, b := range buttons {
				want := "Port 1 " + b + ": not held."
				if slicesContains(tc.held, b) {
					want = "Port 1 " + b + ": held."
				}
				if got := bottomRegion(t, &d, "Port 1 "+b).Explain.First; got != want {
					t.Errorf("Port 1 %s explains %q, want %q", b, got, want)
				}
			}
		})
	}
}

// slicesContains reports whether s has v.
func slicesContains(s []string, v string) bool {
	for _, e := range s {
		if e == v {
			return true
		}
	}
	return false
}

func TestInputTabNamesWhatIsInEachPort(t *testing.T) {
	tests := []struct {
		name       string
		connect2   bool
		want, deny []string
	}{
		{"port 2 empty", false, []string{"Port 1  Controller", "Port 2  Empty (reads 0)"}, nil},
		{"port 2 plugged in", true, []string{"Port 1  Controller", "Port 2  Controller"}, []string{"Empty"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			console.Controllers[1].Connected = tc.connect2
			var d debugger.Debugger
			openInputTab(t, &d, console)

			text := inputText(&d)
			for _, w := range tc.want {
				if !strings.Contains(text, w) {
					t.Errorf("the tab says %q, want it to say %q", text, w)
				}
			}
			for _, w := range tc.deny {
				if strings.Contains(text, w) {
					t.Errorf("the tab says %q, want it not to say %q", text, w)
				}
			}
		})
	}
}

func TestInputTabHasNoButtonsForAnEmptyPort(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	openInputTab(t, &d, console)

	if hasBottomRegion(&d, "Port 2 A") {
		t.Error("an empty port 2 has a button to point at")
	}
}

func TestInputTabShowsTheStrobeAndTheShiftRegister(t *testing.T) {
	tests := []struct {
		name   string
		strobe bool
		shift  uint8
		want   []string
	}{
		{"strobe low, next read 0", false, 0b1011_0010, []string{"$4016 strobe 0", "shift 1011 0010", "next read: 0"}},
		{"strobe low, next read 1", false, 0b0000_0001, []string{"$4016 strobe 0", "shift 0000 0001", "next read: 1"}},
		{"strobe high", true, 0b0000_0001, []string{"$4016 strobe 1", "shift 0000 0001", "next read: 1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			console.ControllerStrobe = tc.strobe
			console.Controllers[0].Shift = tc.shift
			var d debugger.Debugger
			openInputTab(t, &d, console)

			text := inputText(&d)
			for _, w := range tc.want {
				if !strings.Contains(text, w) {
					t.Errorf("the tab says %q, want it to say %q", text, w)
				}
			}
		})
	}
}

func TestInputTabReplayRow(t *testing.T) {
	tests := []struct {
		name   string
		replay debugger.ReplayStatus
		want   []string
	}{
		{"idle", debugger.ReplayStatus{}, []string{"No Replay"}},
		{"playing", debugger.ReplayStatus{
			Mode: debugger.ReplayPlaying, Name: "smb1-world-1-1.replay", Frame: 1204, Total: 3600, Checkpoints: []int{1800, 3000},
		}, []string{"Playing", "smb1-world-1-1.replay", "Frame 1 204/3 600", "checkpoints at 1 800, 3 000"}},
		{"recording", debugger.ReplayStatus{
			Mode: debugger.ReplayRecording, Name: "out.replay", Frame: 90, Checkpoints: []int{60},
		}, []string{"Recording", "out.replay", "Frame 90", "checkpoints at 60"}},
		{"playing without checkpoints", debugger.ReplayStatus{
			Mode: debugger.ReplayPlaying, Name: "a.replay", Frame: 1, Total: 10,
		}, []string{"Playing", "no checkpoints"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Replay = tc.replay
			openInputTab(t, &d, console)

			text := inputText(&d)
			for _, w := range tc.want {
				if !strings.Contains(text, w) {
					t.Errorf("the tab says %q, want it to say %q", text, w)
				}
			}
		})
	}
}

func TestInputTabTransportSaysWhyItCantAct(t *testing.T) {
	// Starting and stopping a Replay from the tab is a later issue, so each
	// button is dim and says what to do instead (no false affordances).
	tests := []struct {
		name   string
		mode   debugger.ReplayMode
		button string
		why    string
	}{
		{"Record", debugger.ReplayIdle, "Record", "-record"},
		{"Play", debugger.ReplayIdle, "Play", "-play"},
		{"Stop, idle", debugger.ReplayIdle, "Stop", "nothing is recording or playing"},
		{"Record, playing", debugger.ReplayPlaying, "Record", "-record"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Replay.Mode = tc.mode
			openInputTab(t, &d, console)

			r := bottomRegion(t, &d, tc.button)
			if r.Click != nil {
				t.Errorf("%s is clickable", tc.button)
			}
			if !r.Disabled {
				t.Errorf("%s isn't a disabled control, so the keyboard can't reach its explanation", tc.button)
			}
			if !strings.Contains(r.Explain.First+r.Explain.Second, tc.why) {
				t.Errorf("%s explains %q / %q, want it to mention %q", tc.button, r.Explain.First, r.Explain.Second, tc.why)
			}
		})
	}
}

func TestInputTabWithoutAROM(t *testing.T) {
	var d debugger.Debugger
	d.Update(nil, trays, widget.Input{})
	clickAt := regionCentre(bottomRegion(t, &d, tabInput).Rect)
	d.Update(nil, trays, widget.Input{Cursor: clickAt, Click: true})
	d.Update(nil, trays, widget.Input{})

	if got := inputText(&d); !strings.Contains(got, "No ROM loaded.") {
		t.Errorf("the tab says %q, want it to say no ROM is loaded", got)
	}
	if hasBottomRegion(&d, "Port 1 A") {
		t.Error("buttons show with no Console to read them from")
	}
}
