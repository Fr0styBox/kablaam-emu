package frontend_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// The idle TV, power on and power off (docs/design/ui.md, 4.2 and 4.4). A tick
// is 1/60 s: 120 ms of snow is 7 of them, 320 ms to the power-on is 19, and
// the channel number goes 1 s after the cut, at 67.
const (
	cutTick     = 7
	powerOnTick = 19
	osdGoneTick = 67
)

// badROM is a file that isn't a ROM.
var badROM = []byte("not an iNES file, but longer than its header")

// newIdleGame returns a Game with no ROM, whose window is a fakeWindow.
func newIdleGame() (*frontend.Game, *fakeWindow) {
	g := frontend.NewIdleGame()
	w := &fakeWindow{}
	g.SetWindow(w)
	return g, w
}

// choose chooses rom, failing the test if it is refused.
func choose(t *testing.T, g *frontend.Game, name string, rom []byte) {
	t.Helper()
	if err := g.ChooseROM(name, rom); err != nil {
		t.Fatalf("ChooseROM(%q) = %v, want nil", name, err)
	}
}

// checkTV fails the test unless the TV shows signal, with osd written on it
// and the prompt over it as given.
func checkTV(t *testing.T, g *frontend.Game, signal frontend.Signal, osd string, prompt bool) {
	t.Helper()
	if got := g.Signal(); got != signal {
		t.Errorf("Signal() = %v, want %v", got, signal)
	}
	if got := g.OSD(); got != osd {
		t.Errorf("OSD() = %q, want %q", got, osd)
	}
	if got := g.PromptShows(); got != prompt {
		t.Errorf("PromptShows() = %t, want %t", got, prompt)
	}
}

func TestIdleTVShowsChannel3AndThePrompt(t *testing.T) {
	g, w := newIdleGame()
	tick(t, g, 100)

	checkTV(t, g, frontend.SignalSnow, "3", true)
	if g.Console != nil {
		t.Error("Console is set, want nil with no ROM")
	}
	if err := g.Err(); err != nil {
		t.Errorf("Err() = %v, want nil: having no ROM isn't an error", err)
	}
	if w.title != "kablaam" {
		t.Errorf("window title = %q, want kablaam", w.title)
	}
}

func TestDebuggerOpensWithNoROM(t *testing.T) {
	g, _ := newIdleGame()
	g.ToggleDebugger()
	tick(t, g, caseOpenTicks+rulerFadeTicks)

	if got := sideTrayOut(g); got != 400 {
		t.Errorf("the right tray is %d pixels out, want 400", got)
	}
	if !g.PromptShows() {
		t.Error("PromptShows() = false, want the prompt in the picture's empty well")
	}
}

func TestChoosingAROMCutsToBlackThenPowersOn(t *testing.T) {
	g, w := newIdleGame()
	tick(t, g, 10)
	choose(t, g, "smb.nes", nromFile(loopForever))

	for n := 1; n <= osdGoneTick; n++ {
		tick(t, g, 1)
		signal, osd := frontend.SignalSnow, "3"
		if n >= cutTick {
			signal = frontend.SignalBlack
		}
		if n >= powerOnTick {
			signal = frontend.SignalGame
		}
		if n >= osdGoneTick {
			osd = ""
		}
		checkTV(t, g, signal, osd, false)
		if on := g.Console != nil; on != (n >= powerOnTick) {
			t.Errorf("Console set = %t, want it from tick %d", on, powerOnTick)
		}
		if t.Failed() {
			t.Fatalf("at tick %d after choosing", n)
		}
	}
	// The tick that powers it on runs its first Frame.
	if got, want := g.Console.PPU.Frame, uint64(osdGoneTick-powerOnTick+1); got != want {
		t.Errorf("PPU.Frame = %d, want %d, one a tick since the power-on", got, want)
	}
	if w.title != "kablaam - smb.nes" {
		t.Errorf("window title = %q, want kablaam - smb.nes", w.title)
	}
}

func TestChoosingAROMThatDoesNotLoadChangesNothing(t *testing.T) {
	t.Run("on the idle TV", func(t *testing.T) {
		g, _ := newIdleGame()
		if err := g.ChooseROM("bad.nes", badROM); !errors.Is(err, cartridge.ErrBadMagic) {
			t.Errorf("ChooseROM = %v, want one wrapping cartridge.ErrBadMagic", err)
		}
		tick(t, g, powerOnTick)
		checkTV(t, g, frontend.SignalSnow, "3", true)
	})
	t.Run("while a game runs", func(t *testing.T) {
		g, w := newTrayGame(t)
		g.SetTitle("kablaam - smb.nes")
		tick(t, g, 3)
		console := g.Console
		if err := g.ChooseROM("bad.nes", badROM); !errors.Is(err, cartridge.ErrBadMagic) {
			t.Errorf("ChooseROM = %v, want one wrapping cartridge.ErrBadMagic", err)
		}
		tick(t, g, 1)
		checkTV(t, g, frontend.SignalGame, "", false)
		if g.Console != console || g.Console.PPU.Frame != 4 {
			t.Error("the game didn't play on, want it left as it was")
		}
		if w.title != "kablaam - smb.nes" {
			t.Errorf("window title = %q, want the running game's", w.title)
		}
	})
}

func TestChoosingAROMWhileOneRunsPowersItOffFirst(t *testing.T) {
	g, _ := newTrayGame(t)
	g.RunControl().AddBreakpoint(0x9000)
	g.RunControl().Pause()
	tick(t, g, 3)
	old := g.Console

	choose(t, g, "next.nes", nromFile([]byte{0xEA, 0x4C, 0x00, 0x80})) // NOP, JMP $8000

	checkTV(t, g, frontend.SignalSnow, "3", false)
	if g.Console != nil {
		t.Error("the old Console is still there, want it powered off")
	}
	if g.Picture() != nil {
		t.Error("Picture() is the old game's, want none until the new one draws")
	}
	tick(t, g, powerOnTick)
	checkTV(t, g, frontend.SignalGame, "3", false)
	if g.Console == nil || g.Console == old {
		t.Fatal("want a new Console once it powers on")
	}
	if got := g.Console.PPU.Frame; got != 1 {
		t.Errorf("PPU.Frame = %d, want 1: the old game's pause doesn't hold the new one", got)
	}
	if got := g.RunControl().Breakpoints(); len(got) != 0 {
		t.Errorf("Breakpoints() = %v, want none: they were the old ROM's", got)
	}
}

func TestChoosingAnotherROMDuringThePowerOnStartsItAgain(t *testing.T) {
	g, w := newIdleGame()
	choose(t, g, "first.nes", nromFile(loopForever))
	tick(t, g, powerOnTick-1)
	choose(t, g, "second.nes", nromFile(loopForever))

	tick(t, g, powerOnTick-1)
	checkTV(t, g, frontend.SignalBlack, "3", false)
	tick(t, g, 1)
	checkTV(t, g, frontend.SignalGame, "3", false)
	if w.title != "kablaam - second.nes" {
		t.Errorf("window title = %q, want kablaam - second.nes", w.title)
	}
}

func TestChoosingAROMClearsALoadError(t *testing.T) {
	g := frontend.NewGame(badROM)
	choose(t, g, "smb.nes", nromFile(loopForever))
	tick(t, g, powerOnTick)

	if err := g.Err(); err != nil {
		t.Errorf("Err() = %v, want nil", err)
	}
	checkTV(t, g, frontend.SignalGame, "3", false)
}

func TestChoosingAROMInTheDebuggerPowersOnAtOnce(t *testing.T) {
	// There is no TV to cut to black.
	g, _ := newTrayGame(t)
	g.ToggleDebugger()
	tick(t, g, caseOpenTicks)
	old := g.Console

	choose(t, g, "next.nes", nromFile(loopForever))
	tick(t, g, 1)

	if g.Console == nil || g.Console == old || g.Console.PPU.Frame != 1 {
		t.Errorf("Console = %p, want a new one that has run a Frame", g.Console)
	}
}

func TestChoosingAROMWhileRecordingIsRefused(t *testing.T) {
	g, _, _ := newFeedbackGame(t)
	tick(t, g, 2)
	console := g.Console

	if err := g.ChooseROM("next.nes", nromFile(loopForever)); err == nil {
		t.Error("ChooseROM = nil, want an error: a Replay can't change ROM")
	}
	tick(t, g, 1)
	if !g.Recording() || g.Console != console || g.Console.PPU.Frame != 3 {
		t.Error("the recording didn't go on, want it untouched")
	}
}

func TestChoosingAROMEndsAReplayPlaying(t *testing.T) {
	g := newReplayEndGame(t, replay.Press{Frame: 90, Kind: replay.Checkpoint, Label: "final"})
	tick(t, g, 2)
	choose(t, g, "next.nes", nromFile(loopForever))
	tick(t, g, 1)

	if g.Playing() {
		t.Error("Playing() = true, want the old ROM's Replay ended")
	}
}

func TestPowerOffCutsToTheIdleTV(t *testing.T) {
	tests := []struct {
		name  string
		ticks int // since the ROM was chosen
	}{
		{"during the snow", cutTick - 1},
		{"during the black", powerOnTick - 1},
		{"while the channel number shows", powerOnTick},
		{"in the middle of a game", osdGoneTick + 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w := newIdleGame()
			choose(t, g, "smb.nes", nromFile(loopForever))
			tick(t, g, tt.ticks)

			if err := g.PowerOff(); err != nil {
				t.Fatalf("PowerOff() = %v, want nil", err)
			}
			checkTV(t, g, frontend.SignalSnow, "3", true)
			tick(t, g, osdGoneTick)
			checkTV(t, g, frontend.SignalSnow, "3", true)
			if g.Console != nil {
				t.Error("Console is set, want nil with the power off")
			}
			if w.title != "kablaam" {
				t.Errorf("window title = %q, want kablaam", w.title)
			}
		})
	}
}

func TestIdleTitleHasTheVersion(t *testing.T) {
	g, w := newIdleGame()
	g.Version = "v1"
	steps := []struct {
		name string
		do   func(t *testing.T)
		want string
	}{
		{"no ROM yet", func(*testing.T) {}, "kablaam v1"},
		{"a ROM chosen", func(t *testing.T) { choose(t, g, "smb.nes", nromFile(loopForever)) }, "kablaam - smb.nes"},
		{"the power off", func(t *testing.T) {
			if err := g.PowerOff(); err != nil {
				t.Fatalf("PowerOff() = %v, want nil", err)
			}
		}, "kablaam v1"},
	}
	for _, s := range steps { // in order, on one Game
		t.Run(s.name, func(t *testing.T) {
			s.do(t)
			tick(t, g, 1)
			if w.title != s.want {
				t.Errorf("window title = %q, want %q", w.title, s.want)
			}
		})
	}
}

func TestPowerOffStopsTheSound(t *testing.T) {
	g, s := newSoundGame(dmcAt64)
	tick(t, g, 2)
	if err := g.PowerOff(); err != nil {
		t.Fatalf("PowerOff() = %v, want nil", err)
	}
	tick(t, g, 3)

	if len(s.frames) != 2 {
		t.Errorf("%d Frames of sound pushed, want only the 2 from before the power off", len(s.frames))
	}
}

func TestPowerOffWhileRecordingSavesTheReplay(t *testing.T) {
	g, _ := newTrayGame(t)
	g.SetLog(io.Discard)
	file := filepath.Join(t.TempDir(), "out.replay")
	if err := g.StartRecording(file); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	tick(t, g, 3)

	if err := g.PowerOff(); err != nil {
		t.Fatalf("PowerOff() = %v, want nil", err)
	}

	checkTV(t, g, frontend.SignalSnow, "3", true)
	f, err := os.Open(file)
	if err != nil {
		t.Fatalf("the Replay wasn't written: %v", err)
	}
	defer f.Close()
	r, err := replay.Parse(f)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if want := (replay.Press{Frame: 3, Kind: replay.Checkpoint, Label: "final"}); len(r.Presses) != 1 || r.Presses[0] != want {
		t.Errorf("the Replay's presses = %+v, want only %+v", r.Presses, want)
	}
}

func TestPowerOffStaysOnIfTheReplayCannotBeWritten(t *testing.T) {
	g, _ := newTrayGame(t)
	g.SetLog(io.Discard)
	if err := g.StartRecording(t.TempDir()); err != nil { // a folder, which can't be written as a file
		t.Fatalf("StartRecording: %v", err)
	}
	tick(t, g, 1)

	if err := g.PowerOff(); err == nil {
		t.Error("PowerOff() = nil, want the error from writing the Replay")
	}
	checkTV(t, g, frontend.SignalGame, "", false)
}

func TestLaunchGoesStraightToTheCut(t *testing.T) {
	g, w := newIdleGame()
	g.Launch("smb.nes", nromFile(loopForever))

	checkTV(t, g, frontend.SignalBlack, "3", false)
	tick(t, g, powerOnTick-cutTick-1)
	checkTV(t, g, frontend.SignalBlack, "3", false)
	tick(t, g, 1)
	checkTV(t, g, frontend.SignalGame, "3", false)
	if w.title != "kablaam - smb.nes" {
		t.Errorf("window title = %q, want kablaam - smb.nes", w.title)
	}
}

func TestLaunchKeepsABadROMsError(t *testing.T) {
	g, w := newIdleGame()
	g.Launch("bad.nes", badROM)
	tick(t, g, powerOnTick)

	if err := g.Err(); !errors.Is(err, cartridge.ErrBadMagic) {
		t.Errorf("Err() = %v, want one wrapping cartridge.ErrBadMagic, for the window to show", err)
	}
	checkTV(t, g, frontend.SignalBlack, "", false)
	if w.title != "kablaam - bad.nes" {
		t.Errorf("window title = %q, want kablaam - bad.nes", w.title)
	}
}
