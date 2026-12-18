package frontend_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

// The Input tab's transport: the actions the Frontend gives the Debugger.
// They restart the Console from power-on, and they read and write files, in
// a temp folder here.

// runFrames runs n Updates, a Frame each.
func runFrames(t *testing.T, g *frontend.Game, n int) {
	t.Helper()
	for range n {
		updateOnce(t, g)
	}
}

// writeTestReplay writes r to a new file in a temp folder and returns its path.
func writeTestReplay(t *testing.T, r *replay.Replay) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "in.replay")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := r.Write(f); err != nil {
		t.Fatalf("Write: %v", err)
	}
	return file
}

func TestTransportRecordRestartsAndStopWritesTheFile(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	runFrames(t, g, 5)
	file := filepath.Join(t.TempDir(), "sub", "out.replay")
	a := g.ReplayActions()

	a.Record(file)
	if !g.Recording() {
		t.Fatalf("Recording() = false after Record; the Replay row says %q", g.ReplayStatus().Message)
	}
	if got := g.Console.PPU.Frame; got != 0 {
		t.Errorf("the Console is at Frame %d after Record, want 0: a Replay counts from power-on", got)
	}
	updateOnce(t, g) // the Replay row follows the tick
	if got := g.ReplayStatus().Mode; got != debugger.ReplayRecording {
		t.Errorf("the Replay row's mode = %v, want recording", got)
	}
	runFrames(t, g, 2)
	a.Stop()
	updateOnce(t, g)

	if g.Recording() {
		t.Error("Recording() = true after Stop")
	}
	f, err := os.Open(file)
	if err != nil {
		t.Fatalf("Stop didn't write the file: %v", err)
	}
	defer f.Close()
	got, err := replay.Parse(f)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := replay.Replay{ROMHash: playbackHash(t), Presses: []replay.Press{{Frame: 3, Kind: replay.Checkpoint, Label: "final"}}}
	if got.ROMHash != want.ROMHash || len(got.Presses) != 1 || got.Presses[0] != want.Presses[0] {
		t.Errorf("the Replay = %+v, want %+v", got, want)
	}
	if msg := g.ReplayStatus().Message; !strings.Contains(msg, "Saved") {
		t.Errorf("the Replay row says %q after Stop, want it to say the file was saved", msg)
	}
}

func TestTransportRecordShutsTheTraysAndKeepsBreakpoints(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	g.ToggleDebugger()
	g.RunControl().AddBreakpoint(0x8000)

	g.ReplayActions().Record(filepath.Join(t.TempDir(), "out.replay"))

	tick(t, g, traySlideTicks+1)
	if w, h := layout(g); w != closedWidth || h != closedHeight {
		t.Errorf("Layout() = %d, %d, want %d, %d: the trays shut when recording starts", w, h, closedWidth, closedHeight)
	}
	if !g.RunControl().HasBreakpoint(0x8000) {
		t.Error("the restart lost the breakpoint at $8000")
	}
}

func TestTransportRecordRefusesAFileThatExists(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	file := writeTestReplay(t, playbackReplay(t))

	why := g.ReplayActions().CheckRecord(file)

	if !strings.Contains(why, "exists") {
		t.Errorf("CheckRecord(existing file) = %q, want it to say the file exists", why)
	}
	if why := g.ReplayActions().CheckRecord(file + ".new"); why != "" {
		t.Errorf("CheckRecord(new file) = %q, want none", why)
	}
}

func TestTransportPlayChecks(t *testing.T) {
	other := playbackReplay(t)
	other.ROMHash = recordHash
	notReplay := filepath.Join(t.TempDir(), "junk.replay")
	if err := os.WriteFile(notReplay, []byte("not a replay\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		file string
		why  string // what CheckPlay's answer contains; "" means it passes
	}{
		{"a Replay of this ROM", writeTestReplay(t, playbackReplay(t, replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "final"})), ""},
		{"a Replay of another ROM", writeTestReplay(t, other), "another ROM"},
		{"a file that isn't a Replay", notReplay, "junk.replay"},
		{"a file that isn't there", filepath.Join(t.TempDir(), "none.replay"), "none.replay"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := frontend.NewGame(playbackROM)

			why := g.ReplayActions().CheckPlay(tt.file)

			if (tt.why == "") != (why == "") || !strings.Contains(why, tt.why) {
				t.Errorf("CheckPlay = %q, want %q", why, tt.why)
			}
		})
	}
}

func TestTransportPlayRestartsAndStopEndsIt(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	runFrames(t, g, 5)
	file := writeTestReplay(t, playbackReplay(t, replay.Press{Frame: 100, Kind: replay.Checkpoint, Label: "final"}))
	a := g.ReplayActions()

	a.Play(file)
	if !g.Playing() {
		t.Fatalf("Playing() = false after Play; the Replay row says %q", g.ReplayStatus().Message)
	}
	if got := g.Console.PPU.Frame; got != 0 {
		t.Errorf("the Console is at Frame %d after Play, want 0", got)
	}
	updateOnce(t, g)
	st := g.ReplayStatus()
	if st.Mode != debugger.ReplayPlaying || st.Name != filepath.Base(file) || st.Total != 100 {
		t.Errorf("the Replay row = %+v, want playing %s of 100 Frames", st, filepath.Base(file))
	}

	a.Stop()
	if g.Playing() {
		t.Error("Playing() = true after Stop")
	}
}

func TestTransportPlayLeavesThingsAloneWhenItRefuses(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	runFrames(t, g, 5)
	before := g.Console.PPU.Frame
	other := playbackReplay(t)
	other.ROMHash = recordHash

	g.ReplayActions().Play(writeTestReplay(t, other))
	after := g.Console.PPU.Frame
	updateOnce(t, g) // the Replay row follows the tick

	if g.Playing() {
		t.Error("Playing() = true for a Replay of another ROM")
	}
	if after != before {
		t.Errorf("the Console moved from Frame %d to %d though Play refused", before, after)
	}
	if msg := g.ReplayStatus().Message; !strings.Contains(msg, "another ROM") {
		t.Errorf("the Replay row says %q, want why Play refused", msg)
	}
}
