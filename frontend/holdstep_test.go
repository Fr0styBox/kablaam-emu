package frontend_test

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

// holdStepLong is how many ticks a hold lasts that would repeat many times.
const holdStepLong = 90

// holdStepPress runs the tick key goes down on, with others already held.
func holdStepPress(g *frontend.Game, key ebiten.Key, others ...ebiten.Key) {
	g.HoldStepTick(heldKeys(key), heldKeys(append(others, key)...))
}

// holdStepKeep runs n ticks with keys still down.
func holdStepKeep(g *frontend.Game, n int, keys ...ebiten.Key) {
	for range n {
		g.HoldStepTick(heldKeys(), heldKeys(keys...))
	}
}

// checkHoldSteps checks how many steps have run in all.
func checkHoldSteps(t *testing.T, g *frontend.Game, when string, want uint64) {
	t.Helper()
	if got, _ := g.RunControl().LastStep(); got != want {
		t.Errorf("%s: %d steps have run, want %d", when, got, want)
	}
}

func TestHoldingAStepKeyRepeatsIt(t *testing.T) {
	keys := []struct {
		name   string
		key    ebiten.Key
		status string
	}{
		{"F10", ebiten.KeyF10, "Paused after one instruction."},
		{"F11", ebiten.KeyF11, "Paused after one Scanline."},
		{"F12", ebiten.KeyF12, "Paused after one Frame."},
	}
	for _, tc := range keys {
		for _, playing := range []bool{false, true} {
			name := tc.name + " in normal play"
			if playing {
				name = tc.name + " while a Replay plays"
			}
			t.Run(name, func(t *testing.T) {
				g, speaker := newSoundGame(loopForever)
				if playing {
					r := playbackReplay(t, replay.Press{Frame: 1000, Kind: replay.Buttons})
					if err := g.Play(replayName, playbackHash(t), r); err != nil {
						t.Fatalf("Play() = %v, want nil", err)
					}
				}

				holdStepPress(g, tc.key)
				checkHoldSteps(t, g, "on the press", 1)
				holdStepKeep(g, 29, tc.key)
				checkHoldSteps(t, g, "29 ticks on", 1)
				holdStepKeep(g, 1, tc.key)
				checkHoldSteps(t, g, "30 ticks on", 2)
				holdStepKeep(g, 1, tc.key)
				checkHoldSteps(t, g, "31 ticks on", 2)
				holdStepKeep(g, 11, tc.key)
				checkHoldSteps(t, g, "42 ticks on", 8)
				if got := g.RunControl().Status(g.Console); got != tc.status {
					t.Errorf("Status() = %q, want %q", got, tc.status)
				}

				holdStepKeep(g, 1) // released
				holdStepKeep(g, holdStepLong)
				checkHoldSteps(t, g, "after the release", 8)
				if n := len(speaker.frames); n != 0 {
					t.Errorf("the steps played %d Frames of sound, want none", n)
				}
			})
		}
	}
}

func TestAHeldStepKeyStopsAtABreakpoint(t *testing.T) {
	g := frontend.NewGame(nromFile([]byte{0xEA, 0xEA, 0x4C, 0x00, 0x80})) // NOP, NOP, JMP $8000
	g.RunControl().AddBreakpoint(0x8002)

	holdStepPress(g, ebiten.KeyF10)
	holdStepKeep(g, holdStepLong, ebiten.KeyF10)

	checkHoldSteps(t, g, "after a long hold", 2)
	if got, want := g.RunControl().Reason(), debugger.PausedAtBreakpoint; got != want {
		t.Errorf("Reason() = %v, want %v", got, want)
	}
}

func TestAHeldStepKeyStopsOnTheCPUsError(t *testing.T) {
	g := frontend.NewGame(nromFile(unknownOpcode))

	holdStepPress(g, ebiten.KeyF10)
	holdStepKeep(g, holdStepLong, ebiten.KeyF10)

	checkHoldSteps(t, g, "after a long hold", 2) // NOP, and the step that hit $02
	if g.Err() == nil {
		t.Error("Err() = nil, want the CPU's error")
	}
}

func TestAnotherKeyTakesOverFromAHeldStep(t *testing.T) {
	t.Run("F5 runs the Console, and the hold doesn't pause it again", func(t *testing.T) {
		g := frontend.NewGame(nromFile(loopForever))
		holdStepPress(g, ebiten.KeyF10)

		holdStepPress(g, ebiten.KeyF5, ebiten.KeyF10)
		holdStepKeep(g, holdStepLong, ebiten.KeyF5, ebiten.KeyF10)

		checkHoldSteps(t, g, "after a long hold", 1)
		if got := g.RunControl().State(); got != debugger.Running {
			t.Errorf("State() = %v, want Running: F5 acts once per press", got)
		}
	})
	t.Run("a second step key repeats in place of the first", func(t *testing.T) {
		g := frontend.NewGame(nromFile(loopForever))
		holdStepPress(g, ebiten.KeyF10)

		holdStepPress(g, ebiten.KeyF11, ebiten.KeyF10)
		holdStepKeep(g, 30, ebiten.KeyF10, ebiten.KeyF11)

		checkHoldSteps(t, g, "30 ticks after the second press", 3)
		if got, want := g.RunControl().Status(g.Console), "Paused after one Scanline."; got != want {
			t.Errorf("Status() = %q, want %q", got, want)
		}
	})
}

func TestStepKeysDoNothingWhileRecording(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))
	if err := g.Record(recordHash); err != nil {
		t.Fatalf("Record() = %v, want nil", err)
	}

	holdStepPress(g, ebiten.KeyF10)
	holdStepKeep(g, holdStepLong, ebiten.KeyF10)

	checkHoldSteps(t, g, "after a long hold", 0)
}
