package frontend_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

// A Replay that finishes pauses the Console on its last event's Frame.

// newReplayEndGame returns a Game playing a Replay of presses.
func newReplayEndGame(t *testing.T, presses ...replay.Press) *frontend.Game {
	t.Helper()
	g, _ := newTrayGame(t, 500, 100)
	r := playbackReplay(t, presses...)
	if err := g.Play(replayName, r.ROMHash, r); err != nil {
		t.Fatalf("Play: %v", err)
	}
	return g
}

// wantReplayEnd checks that g has stopped playing and is paused, saying the
// Replay finished, at the PPU's Frame frame.
func wantReplayEnd(t *testing.T, g *frontend.Game, frame uint64) {
	t.Helper()
	if g.Playing() {
		t.Error("Playing() = true, want the Replay finished")
	}
	run := g.RunControl()
	if run.State() != debugger.Paused || run.Reason() != debugger.PausedAtReplayEnd {
		t.Errorf("run control is %v, %v, want Paused, PausedAtReplayEnd", run.State(), run.Reason())
	}
	if got := g.Console.PPU.Frame; got != frame {
		t.Errorf("PPU.Frame = %d, want %d", got, frame)
	}
}

func TestReplayEndPausesOnItsLastEventsFrame(t *testing.T) {
	tests := []struct {
		name    string
		presses []replay.Press
		ticks   int    // Frames run before the last event's begins
		frame   uint64 // the PPU's Frame it pauses on
	}{
		{"a checkpoint", []replay.Press{{Frame: 1, Kind: replay.Buttons}, {Frame: 3, Kind: replay.Checkpoint, Label: "final"}}, 3, 3},
		{"a button press", []replay.Press{{Frame: 3, Kind: replay.Buttons, Buttons: nes.ButtonA}}, 3, 3},
		{"a reset", []replay.Press{{Frame: 3, Kind: replay.Reset}}, 3, 3},
		{"a power cycle, which starts the PPU's Frames again", []replay.Press{{Frame: 3, Kind: replay.Power}}, 3, 0},
		{"a checkpoint after a power cycle", []replay.Press{{Frame: 2, Kind: replay.Power}, {Frame: 5, Kind: replay.Checkpoint, Label: "final"}}, 5, 3},
		{"at power-on", []replay.Press{{Frame: 0, Kind: replay.Buttons}}, 0, 0},
		{"no events at all", nil, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newReplayEndGame(t, tt.presses...)

			tick(t, g, tt.ticks)
			if !g.Playing() || g.RunControl().State() != debugger.Running {
				t.Fatalf("after %d ticks: Playing() = %t, %v, want it still playing and running", tt.ticks, g.Playing(), g.RunControl().State())
			}
			tick(t, g, 1)
			wantReplayEnd(t, g, tt.frame)

			tick(t, g, 3)
			wantReplayEnd(t, g, tt.frame)
		})
	}
}

func TestReplayEndAppliesItsLastEvent(t *testing.T) {
	g := newReplayEndGame(t, replay.Press{Frame: 1, Kind: replay.Power})
	first := g.Console

	tick(t, g, 2)

	if g.Console == first {
		t.Error("the Console is the same, want the last event's power cycle to have replaced it")
	}
}

func TestReplayEndFromTheInputTabPauses(t *testing.T) {
	g := frontend.NewGame(playbackROM)
	file := writeTestReplay(t, playbackReplay(t, replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "final"}))

	g.ReplayActions().Play(file)
	tick(t, g, 3)

	wantReplayEnd(t, g, 2)
}

func TestReplayEndReachedByStepping(t *testing.T) {
	g := newReplayEndGame(t, replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "final"})
	tick(t, g, 1)
	run := g.RunControl()
	run.Pause()
	tick(t, g, 1)

	run.StepFrame(g.Console) // Frame 2 begins, and the next tick finds it
	tick(t, g, 1)

	wantReplayEnd(t, g, 2)
}

func TestReplayEndHoldsAgainstAStepOnItsTick(t *testing.T) {
	g := newReplayEndGame(t, replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "final"})
	tick(t, g, 3)

	// A click on a step button lands as the tick's last work, after the
	// Replay finished.
	g.RunControl().StepFrame(g.Console)
	wantReplayEnd(t, g, 2)

	tick(t, g, 1)
	g.RunControl().StepFrame(g.Console)
	if got := g.Console.PPU.Frame; got != 3 {
		t.Errorf("PPU.Frame = %d after a step on the next tick, want 3", got)
	}
	if got := g.RunControl().Reason(); got != debugger.PausedAfterStep {
		t.Errorf("Reason() = %v after a step on the next tick, want PausedAfterStep", got)
	}
}

func TestReplayEndThenResumeHandsOverTheController(t *testing.T) {
	// The Replay ends with A and Right held, and the player's own hands are
	// off the keyboard: no button may stay down.
	g := newReplayEndGame(t, replay.Press{Frame: 2, Kind: replay.Buttons, Buttons: nes.ButtonA | nes.ButtonRight})
	tick(t, g, 4)
	wantReplayEnd(t, g, 2)

	g.RunControl().Resume()
	tick(t, g, 1)

	if got := g.Console.PPU.Frame; got != 3 {
		t.Errorf("PPU.Frame = %d a tick after Resume, want 3", got)
	}
	if got := g.Console.Controllers[0].Buttons; got != 0 {
		t.Errorf("buttons = %08b after Resume, want none held", got)
	}
}

func TestReplayStoppedFromTheInputTabCarriesOn(t *testing.T) {
	g := newReplayEndGame(t, replay.Press{Frame: 100, Kind: replay.Checkpoint, Label: "final"})
	tick(t, g, 2)

	g.ReplayActions().Stop()
	tick(t, g, 2)

	if got := g.RunControl().State(); got != debugger.Running {
		t.Errorf("State() = %v after Stop, want Running: Stop isn't a finish", got)
	}
	if got := g.Console.PPU.Frame; got != 4 {
		t.Errorf("PPU.Frame = %d after Stop, want 4, a Frame a tick", got)
	}
}
