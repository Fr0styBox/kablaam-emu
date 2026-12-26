package frontend

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

// player steps through a Replay's presses as the Frames begin.
type player struct {
	replay *replay.Replay
	name   string      // the Replay's file name, for the Debugger's Input tab
	next   int         // the first press not yet applied
	held   nes.Buttons // port 1's buttons as of the last Buttons press
	base   int         // the replay Frame the Console's current power-on is
	start  uint64      // the PPU Frame the Console was in at base
	total  int         // the Frame of the Replay's last press
	checks []int       // the Frames of its checkpoints
}

// Play plays r on the Game's Console, from its power-on: Frames count from
// the PPU's Frame now, so call it before the first Update. Each press is
// applied as its Frame begins, as PlayGame does (internal/testroms): Buttons
// are held until the next Buttons press, across power cycles and resets, a
// Power press builds a new Console on the same cartridge, and Reset resets
// it. Checkpoints are ignored; judging them is the test harness's job.
//
// While it plays, live input is ignored, but the Debugger's trays and the
// pause and step keys work, so a Replay can be watched step by step: the
// presses still apply once per Frame, as each Frame begins, however the
// Console was paused or stepped. The Debugger's Reset is dimmed, since a
// Replay can't reproduce it. When the last press's Frame begins, the press is
// applied, Playing turns false and emulation pauses there, before the Frame
// runs, with PausedAtReplayEnd as its reason. The keyboard and gamepads work
// again, so resuming takes over from where the Replay left the Console.
//
// name is the Replay's file name, which the Debugger's Input tab shows.
// romHash is the headerless SHA-256 of the ROM the Game was made with. Play
// refuses, and says why, a Replay that pins another, or a Game with no
// Console, or one that is recording.
func (g *Game) Play(name, romHash string, r *replay.Replay) error {
	switch {
	case g.Console == nil:
		return errors.New("play: no ROM is loaded")
	case g.recorder != nil:
		return errors.New("play: a run can't record and play a Replay at once")
	case r.ROMHash != romHash:
		return fmt.Errorf("play: the ROM's headerless SHA-256 is %s, but the Replay pins %s: it was recorded on another ROM", romHash, r.ROMHash)
	}
	p := &player{replay: r, name: name, start: g.Console.PPU.Frame}
	for _, press := range r.Presses {
		p.total = max(p.total, press.Frame)
		if press.Kind == replay.Checkpoint {
			p.checks = append(p.checks, press.Frame)
		}
	}
	g.player = p
	return nil
}

// Playing reports whether a Replay is still being played.
func (g *Game) Playing() bool { return g.player != nil }

// play applies the presses due at the start of this Frame and returns the
// buttons port 1 holds for it. When it applies the last press, the Replay is
// over, and it pauses emulation.
func (g *Game) play() nes.Buttons {
	p := g.player
	frame := p.base + int(g.Console.PPU.Frame-p.start)
	for ; p.next < len(p.replay.Presses) && p.replay.Presses[p.next].Frame <= frame; p.next++ {
		switch press := p.replay.Presses[p.next]; press.Kind {
		case replay.Buttons:
			p.held = press.Buttons
		case replay.Power:
			g.powerOn()
			p.base, p.start = frame, g.Console.PPU.Frame
		case replay.Reset:
			g.Console.Reset()
		case replay.Checkpoint:
		}
	}
	if p.next == len(p.replay.Presses) {
		g.player = nil
		g.debugger.Run.EndReplay()
	}
	return p.held
}

// replayStatus is what the Debugger's Input tab shows of the Replay being
// played: where it is, how long it runs, and its checkpoints. With no Replay
// playing it is the zero value, idle.
func (g *Game) replayStatus() debugger.ReplayStatus {
	p := g.player
	switch {
	case g.recorder != nil:
		return debugger.ReplayStatus{
			Mode:        debugger.ReplayRecording,
			Name:        filepath.Base(g.recordFile),
			Frame:       int(g.recordFrame()),
			Checkpoints: g.recorder.Checkpoints(),
			Message:     g.replayMessage,
		}
	case p == nil:
		return debugger.ReplayStatus{Message: g.replayMessage}
	}
	return debugger.ReplayStatus{
		Mode:        debugger.ReplayPlaying,
		Name:        p.name,
		Frame:       p.base + int(g.Console.PPU.Frame-p.start),
		Total:       p.total,
		Checkpoints: p.checks,
		Message:     g.replayMessage,
	}
}
