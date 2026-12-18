package frontend_test

import (
	"reflect"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
)

// playbackROM is the ROM the playback tests play on.
var playbackROM = nromFile(loopForever)

// playbackReplay returns a Replay pinned to playbackROM with the presses.
func playbackReplay(t *testing.T, presses ...replay.Press) *replay.Replay {
	t.Helper()
	return &replay.Replay{ROMHash: playbackHash(t), Presses: presses}
}

// playbackHash is playbackROM's headerless SHA-256.
func playbackHash(t *testing.T) string {
	t.Helper()
	hash, err := testroms.HeaderlessSHA256(playbackROM)
	if err != nil {
		t.Fatalf("HeaderlessSHA256: %v", err)
	}
	return hash
}

// replayName is the file name the playback tests give their Replays.
const replayName = "smb.replay"

func updateOnce(t *testing.T, g *frontend.Game) {
	t.Helper()
	if err := g.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestGamePlayRefusesAMismatchedROM(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t)
	r.ROMHash = recordHash // some other ROM's pin

	err := g.Play(replayName, playbackHash(t), r)

	if err == nil {
		t.Fatal("Play = nil, want an error: the ROM isn't the one the Replay pins")
	}
	if g.Playing() {
		t.Error("Playing() = true after a refused Replay")
	}
}

func TestGamePlayRefusesAROMThatDidNotLoad(t *testing.T) {
	g := frontend.NewGame([]byte("not an iNES file, but longer than its header"))
	r := playbackReplay(t)

	if err := g.Play(replayName, r.ROMHash, r); err == nil {
		t.Error("Play = nil, want an error: there is no Console to play on")
	}
}

func TestGamePlayRefusesWhileRecording(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	if err := g.Record(recordHash); err != nil {
		t.Fatalf("Record: %v", err)
	}

	if err := g.Play(replayName, recordHash, playbackReplay(t)); err == nil {
		t.Error("Play = nil, want an error: a run can't record and play at once")
	}
}

func TestGamePlayAppliesButtonsAtTheirFrames(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t,
		replay.Press{Frame: 1, Kind: replay.Buttons, Buttons: nes.ButtonRight | nes.ButtonA},
		replay.Press{Frame: 3, Kind: replay.Buttons},
		replay.Press{Frame: 5, Kind: replay.Checkpoint, Label: "final"},
	)
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}

	want := []nes.Buttons{0, nes.ButtonRight | nes.ButtonA, nes.ButtonRight | nes.ButtonA, 0, 0}
	for frame, w := range want {
		updateOnce(t, g)
		if got := g.Console.Controllers[0].Buttons; got != w {
			t.Errorf("Frame %d: buttons = %08b, want %08b", frame, got, w)
		}
	}
}

func TestGamePlayEndsAtTheLastPress(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t, replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "final"})
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if !g.Playing() {
		t.Fatal("Playing() = false before the first Update")
	}

	updateOnce(t, g)
	updateOnce(t, g)
	if !g.Playing() {
		t.Error("Playing() = false at Frame 1, before the last press")
	}
	updateOnce(t, g)

	if g.Playing() {
		t.Error("Playing() = true once the last press's Frame began")
	}
}

func TestGamePlayAPowerPressStartsTheConsoleAgain(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t,
		replay.Press{Frame: 3, Kind: replay.Power},
		replay.Press{Frame: 5, Kind: replay.Checkpoint, Label: "final"},
	)
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}
	first := g.Console

	for range 3 {
		updateOnce(t, g)
	}
	if g.Console != first {
		t.Fatal("Console changed before the power press's Frame")
	}
	updateOnce(t, g)

	if g.Console == first {
		t.Error("Console is the same after a power press, want a new one")
	}
	if got := g.Console.PPU.Frame; got != 1 {
		t.Errorf("PPU Frame = %d, want 1: the new Console ran one Frame since power-on", got)
	}
}

func TestGamePlayHoldsButtonsAcrossAPowerPress(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t,
		replay.Press{Frame: 0, Kind: replay.Buttons, Buttons: nes.ButtonStart},
		replay.Press{Frame: 2, Kind: replay.Power},
		replay.Press{Frame: 4, Kind: replay.Checkpoint, Label: "final"},
	)
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}

	for range 3 {
		updateOnce(t, g)
	}

	if got := g.Console.Controllers[0].Buttons; got != nes.ButtonStart {
		t.Errorf("buttons = %08b, want %08b: the player's hand doesn't let go at a power cycle", got, nes.ButtonStart)
	}
}

func TestGamePlayLetsTheDebuggerOpen(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t, replay.Press{Frame: 1000, Kind: replay.Checkpoint, Label: "final"})
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}

	g.ToggleDebugger()
	tick(t, g, traySlideTicks+1)

	if w, h := layout(g); w == closedWidth || h == closedHeight {
		t.Errorf("Layout() = %d, %d, want trays open: a Replay can be watched from the Debugger", w, h)
	}
}

// A press applies once per Frame, as the Frame begins, however the user
// paused or stepped: stepping inside a Frame neither applies the next
// Frame's press early nor drops it.
func TestGamePlayAPausedStepInsideAFrameLeavesPressesAlone(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t,
		replay.Press{Frame: 2, Kind: replay.Buttons, Buttons: nes.ButtonA},
		replay.Press{Frame: 9, Kind: replay.Checkpoint, Label: "final"},
	)
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}
	updateOnce(t, g) // Frame 1 has begun
	run := g.RunControl()
	run.Pause()

	for i := range 5 {
		run.StepInstruction(g.Console)
		updateOnce(t, g)
		if got := g.Console.Controllers[0].Buttons; got != 0 {
			t.Fatalf("step %d inside Frame 1: buttons = %08b, want 0: Frame 2's press isn't due yet", i+1, got)
		}
	}

	run.StepFrame(g.Console) // Frame 2 begins
	updateOnce(t, g)

	if got := g.Console.Controllers[0].Buttons; got != nes.ButtonA {
		t.Errorf("after Frame 2 began: buttons = %08b, want %08b", got, nes.ButtonA)
	}
}

func TestGamePlayReportsItselfToTheInputTab(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t,
		replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "a"},
		replay.Press{Frame: 7, Kind: replay.Checkpoint, Label: "final"},
	)
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}

	tick(t, g, 3)

	want := debugger.ReplayStatus{Mode: debugger.ReplayPlaying, Name: replayName, Frame: 3, Total: 7, Checkpoints: []int{2, 7}}
	if got := g.ReplayStatus(); !reflect.DeepEqual(got, want) {
		t.Errorf("ReplayStatus() = %+v, want %+v", got, want)
	}
}

func TestGamePlayStopsReportingWhenTheReplayEnds(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	r := playbackReplay(t, replay.Press{Frame: 1, Kind: replay.Checkpoint, Label: "final"})
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}

	tick(t, g, 3)

	if got := g.ReplayStatus().Mode; got != debugger.ReplayIdle {
		t.Errorf("Mode = %v, want ReplayIdle: the Replay is over", got)
	}
}
