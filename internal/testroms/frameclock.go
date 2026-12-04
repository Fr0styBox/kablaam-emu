package testroms

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/nes"
)

// frameClock counts a judge's frame budget on the PPU's Frame counter, from
// the Frame the Console is in when the judge starts.
type frameClock struct {
	c     *nes.Console
	start uint64 // the PPU Frame the budget starts in
	limit uint64 // the PPU Frame whose start ends the budget
}

func newFrameClock(c *nes.Console, frames int) frameClock {
	return frameClock{c: c, start: c.PPU.Frame, limit: c.PPU.Frame + uint64(frames)}
}

// hasFramesLeft reports whether the budget has frames left: it runs out as
// Frame limit begins.
func (f frameClock) hasFramesLeft() bool {
	return f.c.PPU.Frame < f.limit
}

// step runs one instruction. The Console's error (such as a
// *cpu.UnknownOpcodeError) comes back wrapped, naming the frame of the
// budget it happened in, counted from 0.
func (f frameClock) step() error {
	if _, err := f.c.Step(); err != nil {
		return fmt.Errorf("frame %d: %w", f.c.PPU.Frame-f.start, err)
	}
	return nil
}
