package testroms

import (
	"errors"
	"fmt"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

// ReportOnly runs c, a ROM whose result is a screen for a human to read (as
// AccuracyCoin's scorecard is), for frames PPU Frames counted from the one c
// is in, applying input to port 1 on the way. It then writes the picture to
// <dir>/<name>.png (see WritePNG) and returns the file's path. It judges
// nothing: the harness skips the entry whatever it returns.
//
// input holds Buttons presses in frame order. A press is applied as its Frame
// begins, counted from 0 at the start of the run, and held until the next
// one. A press at or after frames never lands. Any other kind of press is an
// error, found before the run starts, since the harness doesn't yet play
// power cycles, resets or checkpoints.
//
// The Console's error (such as a *cpu.UnknownOpcodeError) stops the run and
// is returned wrapped, naming the frame it happened in. The picture it had
// reached is still written, and its path returned with the error.
func ReportOnly(c *nes.Console, frames int, input []replay.Press, dir, name string) (string, error) {
	for _, press := range input {
		if press.Kind != replay.Buttons {
			return "", fmt.Errorf("frame %d: report-only judge can't play press kind %d", press.Frame, press.Kind)
		}
	}
	clock := newFrameClock(c, frames)
	next := 0 // the first press not yet applied
	for clock.hasFramesLeft() {
		frame := int(c.PPU.Frame - clock.start)
		for next < len(input) && input[next].Frame <= frame {
			press := input[next]
			c.Controllers[0].Buttons = press.Buttons
			next++
		}
		if err := clock.step(); err != nil {
			path, pngErr := WritePNG(dir, name, &c.PPU.FrameBuffer)
			return path, errors.Join(err, pngErr)
		}
	}
	return WritePNG(dir, name, &c.PPU.FrameBuffer)
}
