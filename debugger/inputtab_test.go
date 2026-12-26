package debugger_test

import (
	"reflect"
	"slices"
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
	for _, tab := range []string{tabVideoMemory, tabAudio, tabInput} {
		for _, name := range row {
			if tr, cr := bottomRegion(t, &d, tab).Rect, bottomRegion(t, &d, name).Rect; tr.Overlaps(cr) {
				t.Errorf("the %s tab %v overlaps %s %v", tab, tr, name, cr)
			}
		}
	}
	video, audio, input := bottomRegion(t, &d, tabVideoMemory).Rect, bottomRegion(t, &d, tabAudio).Rect, bottomRegion(t, &d, tabInput).Rect
	if video.Max.X >= audio.Min.X || audio.Max.X >= input.Min.X {
		t.Errorf("the tabs are at %v, %v and %v, want Video, Audio, Input with gaps between", video, audio, input)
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
				if slices.Contains(tc.held, b) {
					want = "Port 1 " + b + ": held."
				}
				if got := bottomRegion(t, &d, "Port 1 "+b).Explain.First; got != want {
					t.Errorf("Port 1 %s explains %q, want %q", b, got, want)
				}
			}
		})
	}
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

// replayCalls records what the transport asked of its actions.
type replayCalls struct {
	record, play []string
	stops        int
}

// fakeReplayActions returns actions that record their calls in c and refuse
// the files in refuse, each with the reason it maps to.
func fakeReplayActions(c *replayCalls, refuseRecord, refusePlay map[string]string) debugger.ReplayActions {
	return debugger.ReplayActions{
		CheckRecord: func(file string) string { return refuseRecord[file] },
		CheckPlay:   func(file string) string { return refusePlay[file] },
		Record:      func(file string) { c.record = append(c.record, file) },
		Play:        func(file string) { c.play = append(c.play, file) },
		Stop:        func() { c.stops++ },
	}
}

// typeReplayFile clicks the Replay file field and types name into it.
func typeReplayFile(t *testing.T, d *debugger.Debugger, c *nes.Console, name string) {
	t.Helper()
	clickBottom(t, d, c, "Replay file")
	updateDebugger(d, c, widget.Input{Chars: []rune(name)})
	updateDebugger(d, c, widget.Input{})
}

func TestInputTabTransportSaysWhyItCantAct(t *testing.T) {
	// A button that can't act is dim, reachable by the keyboard, and says why
	// (no false affordances).
	const file = "smb.replay"
	var calls replayCalls
	actions := fakeReplayActions(&calls,
		map[string]string{"old.replay": "old.replay exists already"},
		map[string]string{"other.replay": "it was recorded on another ROM"})
	tests := []struct {
		name    string
		actions debugger.ReplayActions
		mode    debugger.ReplayMode
		file    string // typed in the field first
		button  string
		why     string
	}{
		{"Record without a file", actions, debugger.ReplayIdle, "", "Record", "type a file name"},
		{"Play without a file", actions, debugger.ReplayIdle, "", "Play", "type a file name"},
		{"Record onto a file that exists", actions, debugger.ReplayIdle, "old.replay", "Record", "old.replay exists already"},
		{"Play a Replay of another ROM", actions, debugger.ReplayIdle, "other.replay", "Play", "another ROM"},
		{"Stop with nothing running", actions, debugger.ReplayIdle, file, "Stop", "nothing is recording or playing"},
		{"Record while playing", actions, debugger.ReplayPlaying, file, "Record", "playing"},
		{"Play while playing", actions, debugger.ReplayPlaying, file, "Play", "playing"},
		{"Play while recording", actions, debugger.ReplayRecording, file, "Play", "recording"},
		{"Record with no Frontend", debugger.ReplayActions{}, debugger.ReplayIdle, file, "Record", "Frontend"},
		{"Stop with no Frontend", debugger.ReplayActions{}, debugger.ReplayPlaying, file, "Stop", "Frontend"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.ReplayActions = tc.actions
			d.Replay.Mode = tc.mode
			openInputTab(t, &d, console)
			typeReplayFile(t, &d, console, tc.file)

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

func TestInputTabTransportActs(t *testing.T) {
	const file = "run.replay"
	tests := []struct {
		name   string
		mode   debugger.ReplayMode
		button string
		want   replayCalls
	}{
		{"Record", debugger.ReplayIdle, "Record", replayCalls{record: []string{file}}},
		{"Play", debugger.ReplayIdle, "Play", replayCalls{play: []string{file}}},
		{"Stop a playback", debugger.ReplayPlaying, "Stop", replayCalls{stops: 1}},
		{"Stop a recording", debugger.ReplayRecording, "Stop", replayCalls{stops: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var calls replayCalls
			var d debugger.Debugger
			d.ReplayActions = fakeReplayActions(&calls, nil, nil)
			d.Replay.Mode = tc.mode
			openInputTab(t, &d, console)
			typeReplayFile(t, &d, console, file)

			clickBottom(t, &d, console, tc.button)

			if !reflect.DeepEqual(calls, tc.want) {
				t.Errorf("after clicking %s the actions were called %+v, want %+v", tc.button, calls, tc.want)
			}
		})
	}
}

func TestInputTabStopNamesItsKeyWhileRecording(t *testing.T) {
	console := newConsole(t, loop)
	var calls replayCalls
	var d debugger.Debugger
	d.ReplayActions = fakeReplayActions(&calls, nil, nil)
	d.Replay.Mode = debugger.ReplayRecording
	openInputTab(t, &d, console)

	if got := bottomRegion(t, &d, "Stop").Explain.First; !strings.Contains(got, "F7") {
		t.Errorf("Stop explains %q, want it to name F7", got)
	}
}

func TestInputTabFileFieldTakesTyping(t *testing.T) {
	tests := []struct {
		name  string
		input []widget.Input
		want  string // the field's text, as the Play button's call shows it
	}{
		{"typed characters", []widget.Input{{Chars: []rune("a/b.replay")}}, "a/b.replay"},
		{"backspace takes one away", []widget.Input{{Chars: []rune("abc")}, {Backspace: true}}, "ab"},
		{"control characters are ignored", []widget.Input{{Chars: []rune("a\x7fb\n")}}, "ab"},
		{"it stops taking characters when full", []widget.Input{{Chars: []rune(strings.Repeat("x", 40))}}, strings.Repeat("x", 32)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var calls replayCalls
			var d debugger.Debugger
			d.ReplayActions = fakeReplayActions(&calls, nil, nil)
			openInputTab(t, &d, console)
			clickBottom(t, &d, console, "Replay file")
			for _, in := range tc.input {
				updateDebugger(&d, console, in)
			}
			updateDebugger(&d, console, widget.Input{})

			clickBottom(t, &d, console, "Play")

			if want := []string{tc.want}; !reflect.DeepEqual(calls.play, want) {
				t.Errorf("Play was called with %q, want %q", calls.play, want)
			}
		})
	}
}

func TestInputTabFileFieldIsInTheFocusOrder(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	openInputTab(t, &d, console)

	field := bottomRegion(t, &d, "Replay file")
	if !slices.ContainsFunc(debugger.FocusOrder(&d), func(r widget.Region) bool { return r.Rect == field.Rect }) {
		t.Error("the keyboard can't reach the Replay file field")
	}
}

func TestInputTabShowsTheReplayMessage(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Replay.Message = "Saved out.replay"
	openInputTab(t, &d, console)

	if got := inputText(&d); !strings.Contains(got, "Saved out.replay") {
		t.Errorf("the tab says %q, want it to say the message", got)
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
