package frontend_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

// The TV's own sounds (docs/design/ui.md, 4.2 and 4.4): static on channel 3,
// and a click as the power goes on or off.

// newTVSoundsGame returns a Game on the idle TV, and what it is heard by.
func newTVSoundsGame() (*frontend.Game, *fakeSpeaker) {
	g, _ := newIdleGame()
	s := &fakeSpeaker{}
	g.PlaySound(s)
	return g, s
}

// checkTVSounds fails the test unless the static is on or off as given, and the
// TV has clicked so many times.
func checkTVSounds(t *testing.T, when string, s *fakeSpeaker, static bool, clicks int) {
	t.Helper()
	if s.static != static {
		t.Errorf("%s: static on = %t, want %t", when, s.static, static)
	}
	if s.clicks != clicks {
		t.Errorf("%s: %d clicks so far, want %d", when, s.clicks, clicks)
	}
}

func TestPowerOnClicksAsTheStaticStops(t *testing.T) {
	g, s := newTVSoundsGame()
	tick(t, g, 10)
	checkTVSounds(t, "on channel 3", s, true, 0)

	choose(t, g, "smb.nes", nromFile(loopForever))
	tick(t, g, cutTick-1)
	checkTVSounds(t, "before the cut", s, true, 0)
	tick(t, g, 1)
	checkTVSounds(t, "at the cut to black", s, false, 1)
	tick(t, g, osdGoneTick)
	checkTVSounds(t, "in the game", s, false, 1)
}

func TestPowerOffClicksAsTheStaticStarts(t *testing.T) {
	g, s := newTVSoundsGame()
	g.Launch("smb.nes", nromFile(loopForever))
	tick(t, g, 1)
	checkTVSounds(t, "launched with a ROM, at the cut", s, false, 1)
	tick(t, g, osdGoneTick)

	if err := g.PowerOff(); err != nil {
		t.Fatalf("PowerOff() = %v, want nil", err)
	}
	tick(t, g, 1)
	checkTVSounds(t, "powered off", s, true, 2)
	tick(t, g, 100)
	checkTVSounds(t, "a while after", s, true, 2)
}

func TestStripPowerOffIsHeardOnItsTick(t *testing.T) {
	p, s := newVolumeGame(t)
	p.click("Power off")
	checkTVSounds(t, "on the press", s, true, 1)
}

func TestChoosingAnotherROMClicksOffThenOn(t *testing.T) {
	g, s := newTVSoundsGame()
	g.Launch("first.nes", nromFile(loopForever))
	tick(t, g, osdGoneTick)
	choose(t, g, "second.nes", nromFile(loopForever))

	tick(t, g, 1)
	checkTVSounds(t, "the old game goes off", s, true, 2)
	tick(t, g, cutTick-1)
	checkTVSounds(t, "the new one comes on", s, false, 3)
}

func TestARunThatStartsPoweredOnDoesNotClick(t *testing.T) {
	// So -record and -play sound as they did.
	g := newReplayEndGame(t, replay.Press{Frame: 90, Kind: replay.Checkpoint, Label: "final"})
	s := &fakeSpeaker{}
	g.PlaySound(s)
	tick(t, g, 5)
	checkTVSounds(t, "a Replay playing", s, false, 0)
}

func TestTVIsNotHeardInTheDebugger(t *testing.T) {
	g, s := newTVSoundsGame()
	tick(t, g, 1)
	g.ToggleDebugger()
	tick(t, g, 1)
	checkTVSounds(t, "as the trays open", s, false, 0)
	tick(t, g, traySlideTicks)

	choose(t, g, "smb.nes", nromFile(loopForever)) // powers on at once
	tick(t, g, 1)
	checkTVSounds(t, "powered on in the Debugger", s, false, 0)

	g.ToggleDebugger()
	tick(t, g, traySlideTicks+5)
	checkTVSounds(t, "back at the TV, with the game on", s, false, 0)
}

func TestTVSoundsSwitchLeavesTheGameHeard(t *testing.T) {
	g, s := newTVSoundsGame()
	if !g.TVSounds {
		t.Error("TVSounds = false, want it on to begin with")
	}
	tick(t, g, 1)
	g.TVSounds = false
	tick(t, g, 1)
	checkTVSounds(t, "switched off on channel 3", s, false, 0)

	choose(t, g, "smb.nes", nromFile(loopForever))
	tick(t, g, osdGoneTick)
	if want := osdGoneTick - powerOnTick + 1; len(s.frames) != want {
		t.Errorf("%d Frames of the game heard, want %d", len(s.frames), want)
	}
	if err := g.PowerOff(); err != nil {
		t.Fatalf("PowerOff() = %v, want nil", err)
	}
	tick(t, g, 1)
	checkTVSounds(t, "after power on and off", s, false, 0)

	g.TVSounds = true
	tick(t, g, 1)
	checkTVSounds(t, "switched on again", s, true, 0)
}
