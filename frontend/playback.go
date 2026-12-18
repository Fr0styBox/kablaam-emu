package frontend

import (
	"errors"
	"fmt"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

// player steps through a Replay's presses as the Frames begin.
type player struct {
	replay *replay.Replay
	next   int         // the first press not yet applied
	held   nes.Buttons // port 1's buttons as of the last Buttons press
	base   int         // the replay Frame the Console's current power-on is
	start  uint64      // the PPU Frame the Console was in at base
}

// Play plays r on the Game's Console, from its power-on: Frames count from
// the PPU's Frame now, so call it before the first Update. Each press is
// applied as its Frame begins, as PlayGame does (internal/testroms): Buttons
// are held until the next Buttons press, across power cycles and resets, a
// Power press builds a new Console on the same cartridge, and Reset resets
// it. Checkpoints are ignored; judging them is the test harness's job.
//
// While it plays, live input is ignored, and the pause and step keys and the
// Debugger's trays are shut, since a Replay can't reproduce them. When the
// last press's Frame begins, Playing turns false and the keyboard and
// gamepads work again: the Console carries on from where the Replay left it.
//
// romHash is the headerless SHA-256 of the ROM the Game was made with. Play
// refuses, and says why, a Replay that pins another, or a Game with no
// Console, or one that is recording.
func (g *Game) Play(romHash string, r *replay.Replay) error {
	switch {
	case g.Console == nil:
		return errors.New("play: no ROM is loaded")
	case g.recorder != nil:
		return errors.New("play: a run can't record and play a Replay at once")
	case r.ROMHash != romHash:
		return fmt.Errorf("play: the ROM's headerless SHA-256 is %s, but the Replay pins %s: it was recorded on another ROM", romHash, r.ROMHash)
	}
	g.player = &player{replay: r, start: g.Console.PPU.Frame}
	return nil
}

// Playing reports whether a Replay is still being played.
func (g *Game) Playing() bool { return g.player != nil }

// play applies the presses due at the start of this Frame and returns the
// buttons port 1 holds for it. When it applies the last press, the Replay is
// over.
func (g *Game) play() nes.Buttons {
	p := g.player
	frame := p.base + int(g.Console.PPU.Frame-p.start)
	for ; p.next < len(p.replay.Presses) && p.replay.Presses[p.next].Frame <= frame; p.next++ {
		switch press := p.replay.Presses[p.next]; press.Kind {
		case replay.Buttons:
			p.held = press.Buttons
		case replay.Power:
			g.Console = nes.New(g.cart)
			p.base, p.start = frame, g.Console.PPU.Frame
		case replay.Reset:
			g.Console.Reset()
		case replay.Checkpoint:
		}
	}
	if p.next == len(p.replay.Presses) {
		g.player = nil
	}
	return p.held
}
