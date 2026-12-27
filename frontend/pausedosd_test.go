package frontend_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

// The word PAUSED over the picture. These tests check when it shows and
// where; its look is in internal/widget, and nothing here reads the GPU.

func TestPausedOSDShowsOnlyWhilePaused(t *testing.T) {
	tests := []struct {
		name    string
		program []byte
		act     func(g *frontend.Game)
		want    bool
	}{
		{"running", loopForever, func(g *frontend.Game) {}, false},
		{"paused by the user", loopForever, func(g *frontend.Game) { g.RunControl().Pause() }, true},
		{"after a step", loopForever, func(g *frontend.Game) { g.RunControl().StepScanline(g.Console) }, true},
		{"at a breakpoint", loopForever, func(g *frontend.Game) { g.RunControl().AddBreakpoint(0x8000) }, true},
		{"at the Frame run to", loopForever, func(g *frontend.Game) { g.RunControl().RunToFrame(g.Console, 1) }, true},
		{"resumed", loopForever, func(g *frontend.Game) { g.RunControl().Pause(); g.RunControl().Resume() }, false},
		{"stopped on an error, which shows instead", unknownOpcode, func(g *frontend.Game) {}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := frontend.NewGame(nromFile(tt.program))

			tt.act(g)
			tick(t, g, 1)

			if got := g.PausedOSDShows(); got != tt.want {
				t.Errorf("PausedOSDShows() = %t, want %t (run control is %v)", got, tt.want, g.RunControl().State())
			}
		})
	}
}

func TestPausedOSDShowsWhenAReplayFinishes(t *testing.T) {
	g := newReplayEndGame(t, replay.Press{Frame: 2, Kind: replay.Checkpoint, Label: "final"})

	tick(t, g, 2)
	if g.PausedOSDShows() {
		t.Error("PausedOSDShows() = true while the Replay plays, want false")
	}
	tick(t, g, 1)
	if !g.PausedOSDShows() {
		t.Error("PausedOSDShows() = false once the Replay finished, want true")
	}
}

func TestPausedOSDWithoutAROM(t *testing.T) {
	g := frontend.NewGame(nil)
	tick(t, g, 1)

	if g.PausedOSDShows() {
		t.Error("PausedOSDShows() = true with no ROM, want only the load error shown")
	}
}

func TestPausedOSDHidesWhileTheTraysShow(t *testing.T) {
	g, _ := newTrayGame(t)
	g.RunControl().Pause()
	tick(t, g, 1)

	g.ToggleDebugger()
	for i := range traySlideTicks + 3 {
		tick(t, g, 1)
		if g.PausedOSDShows() {
			t.Fatalf("opening, tick %d: PausedOSDShows() = true, want false from the first", i+1)
		}
	}
	g.ToggleDebugger()
	for i := range traySlideTicks - 1 {
		tick(t, g, 1)
		if g.PausedOSDShows() {
			t.Fatalf("shutting, tick %d: PausedOSDShows() = true, want false until they are shut", i+1)
		}
	}
	tick(t, g, 1)
	if !g.PausedOSDShows() {
		t.Error("PausedOSDShows() = false with the trays shut again, want true: it is still paused")
	}
}

func TestPausedOSDIsNeverInAShot(t *testing.T) {
	tests := []struct {
		name        string
		breakpoints []uint16
		reason      debugger.Reason
	}{
		{"paused at its Frame", nil, debugger.PausedAtFrame},
		{"stopped at a breakpoint", []uint16{0x8000}, debugger.PausedAtBreakpoint},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 2, Breakpoints: tt.breakpoints, Out: &out}

			tickUntilReady(t, s)

			if got := s.Game.RunControl().Reason(); got != tt.reason {
				t.Fatalf("Reason() = %v, want %v", got, tt.reason)
			}
			if s.Game.PausedOSDShows() {
				t.Error("PausedOSDShows() = true as the Shot captures, want it left out")
			}
		})
	}
}

func TestPausedOSDSitsAtThePicturesTopRight(t *testing.T) {
	// The word is 126 x 24. It sits 12 of the NES's pixels in from the
	// picture's top and right edges, wherever and however large that is.
	tests := []struct {
		name          string
		picture, want image.Rectangle
	}{
		{"3x", image.Rect(0, 0, 768, 720), image.Rect(768-36-126, 36, 768-36, 60)},
		{"4x, centred", image.Rect(272, 17, 1296, 977), image.Rect(1296-48-126, 17+48, 1296-48, 17+72)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.PausedOSDRect(tt.picture); got != tt.want {
				t.Errorf("PausedOSDRect(%v) = %v, want %v", tt.picture, got, tt.want)
			}
		})
	}
}
