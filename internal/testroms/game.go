package testroms

import (
	"errors"
	"fmt"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// PlayGame plays r, a Replay, on rom, an iNES file, from deterministic
// power-on, and checks each of its checkpoints. name, the game's name, names
// the PNGs written for the checkpoints that fail: <dir>/<name>-<label>.png
// (see CheckFrame).
//
// It refuses a rom whose headerless SHA-256 (see replay.HeaderlessSHA256)
// isn't the one r pins, before running anything.
//
// A press is applied as its Frame begins, counted from 0 at power-on and
// carrying on through power cycles and resets, which is how a recording
// counts. Buttons are held until the next Buttons press, across power cycles
// and resets as a player's hand is. A Power press builds a new Console on the
// same cartridge, so the cartridge's PRG-RAM, a Battery save, survives it; a
// Reset press is Console.Reset. (Only NROM exists so far; a mapper with
// registers or IRQ state will need a fresh cartridge here, with its PRG-RAM
// carried over.) A checkpoint hashes the picture of the last
// Frame completed, as the frame-hash judge does, and a checkpoint that fails
// doesn't stop the run: every failure comes back, joined, each a
// *FrameHashError. The run ends at the last press.
//
// The Console's error (such as a *cpu.UnknownOpcodeError) stops the run and
// is returned wrapped, naming the frame it happened in.
func PlayGame(rom []byte, r *replay.Replay, dir, name string) error {
	got, err := replay.HeaderlessSHA256(rom)
	if err != nil {
		return err
	}
	if got != r.ROMHash {
		return fmt.Errorf("ROM's headerless SHA-256 is %s, the replay pins %s", got, r.ROMHash)
	}
	cart, err := cartridge.Load(rom)
	if err != nil {
		return err
	}

	c := nes.New(cart)
	var held nes.Buttons
	base := 0            // the replay frame the Console's Frame 0 is
	start := c.PPU.Frame // the PPU Frame the Console was in at base
	var failures []error
	for next := 0; next < len(r.Presses); {
		frame := base + int(c.PPU.Frame-start)
		for ; next < len(r.Presses) && r.Presses[next].Frame <= frame; next++ {
			press := r.Presses[next]
			switch press.Kind {
			case replay.Buttons:
				held = press.Buttons
			case replay.Power:
				c = nes.New(cart)
				base, start = frame, c.PPU.Frame
			case replay.Reset:
				c.Reset()
			case replay.Checkpoint:
				checkErr := CheckFrame(&c.PPU.FrameBuffer, press.Hash, dir, name+"-"+press.Label)
				if checkErr != nil {
					failures = append(failures, fmt.Errorf("checkpoint %s, frame %d: %w", press.Label, press.Frame, checkErr))
				}
			default:
				return fmt.Errorf("frame %d: unknown press kind %d", press.Frame, press.Kind)
			}
			// A new Console starts with no buttons held; the player's hand
			// doesn't let go at a power cycle.
			c.Controllers[0].Buttons = held
		}
		if next == len(r.Presses) {
			break
		}
		if _, err := c.Step(); err != nil {
			return fmt.Errorf("frame %d: %w", frame, err)
		}
	}
	return errors.Join(failures...)
}
