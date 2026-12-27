package frontend_test

import (
	"bytes"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

// The word PAUSED over the picture. These tests check when it shows. The tv
// package's check where, and nothing here reads the GPU.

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

func TestPausedOSDGoesAsTheTraysStartOut(t *testing.T) {
	g, _ := newTrayGame(t)
	g.RunControl().Pause()
	tick(t, g, 1)

	g.ToggleDebugger()
	for i := 1; i <= caseOpenTicks+3; i++ {
		tick(t, g, 1)
		if got, want := g.PausedOSDShows(), i <= caseTraysStartTick; got != want {
			t.Fatalf("opening, tick %d: PausedOSDShows() = %t, want %t: the TV has it until the trays start out", i, got, want)
		}
	}
	g.ToggleDebugger()
	for i := 1; i <= caseOpenTicks; i++ {
		tick(t, g, 1)
		if got, want := g.PausedOSDShows(), i >= traySlideTicks; got != want {
			t.Fatalf("shutting, tick %d: PausedOSDShows() = %t, want %t: it is back once the trays are in", i, got, want)
		}
	}
}

func TestPausedOSDIsInAShotOnlyWhenAsked(t *testing.T) {
	tests := []struct {
		name        string
		breakpoints []uint16
		reason      debugger.Reason
		paused      bool // the Shot's Paused
	}{
		{"paused at its Frame", nil, debugger.PausedAtFrame, false},
		{"stopped at a breakpoint", []uint16{0x8000}, debugger.PausedAtBreakpoint, false},
		{"paused at its Frame, and asked for", nil, debugger.PausedAtFrame, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 2, Breakpoints: tt.breakpoints, Paused: tt.paused, Out: &out}

			tickUntilReady(t, s)

			if got := s.Game.RunControl().Reason(); got != tt.reason {
				t.Fatalf("Reason() = %v, want %v", got, tt.reason)
			}
			if got := s.Game.PausedOSDShows(); got != tt.paused {
				t.Errorf("PausedOSDShows() = %t as the Shot captures, want %t", got, tt.paused)
			}
		})
	}
}

func TestPausedOSDSaysPAUSED(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))
	if got := g.OSD(); got != "" {
		t.Errorf("OSD() while running = %q, want none", got)
	}
	g.RunControl().Pause()
	tick(t, g, 1)
	if got := g.OSD(); got != "PAUSED" {
		t.Errorf("OSD() while paused = %q, want PAUSED", got)
	}
}
