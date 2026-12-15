// Command kablaam plays an NES ROM in a window (ADR 0007).
//
//	go run ./cmd/kablaam path/to/game.nes
//
// It is video only for now: no input until milestone 7, no audio until
// milestone 8. A ROM that doesn't load, or an opcode the CPU doesn't
// implement, is shown in the window, which stays open until it is closed.
//
// F1 slides the Debugger's trays open around the picture, and shut again:
// the CPU's on the left, the PPU's on the right, and the PPU's memory below.
// The CPU's tray starts with the Run panel. Its keys work with the trays
// shut too: F5 pauses and resumes, F10 steps an instruction, F11 a
// Scanline and F12 a Frame. The tray ends with the Disassembly panel, the
// code around PC; clicking a line there sets or clears a breakpoint at it.
// Down the picture's left edge, the raster ruler marks the Scanline the PPU
// is on, with vblank's Scanlines below the picture, and ticks where the NMI
// went high, where a breakpoint stopped it, where the CPU wrote a PPU
// register and where the sprite 0 hit flag was set. The picture caption, in the
// PPU memory tray, names the picture's scale, and its # button cycles a grid
// over the picture: off, tiles, pixels, tiles and pixels.
//
// With -shot, it saves a screenshot instead and exits:
//
//	go run ./cmd/kablaam -shot out.png -frames 90 -debugger path/to/game.nes
//
// It runs the ROM to the start of Frame -frames (60 if not given), pauses
// there, and saves the window's contents as a PNG: the picture, any error
// over it, and with -debugger the trays all the way open, but not the
// window's frame. It counts Frames, not seconds, so the same command gives
// the same picture each time, and it runs them as fast as it can rather than
// at 60 a second. The window opens without taking focus. The flags go before
// the ROM.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend"
)

const usage = "usage: kablaam [-shot out.png [-frames n] [-debugger]] <rom.nes>"

// options is what the command line asks for.
type options struct {
	rom      string
	shot     string // the PNG to save the screenshot to; "" plays the ROM instead
	frames   uint64 // the Frame the screenshot is taken at the start of
	debugger bool   // whether the screenshot shows the Debugger's trays
}

// parseArgs reads the command line's arguments, without the program name.
func parseArgs(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("kablaam", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error and usage itself
	fs.StringVar(&o.shot, "shot", "", "save a screenshot to this PNG and exit")
	fs.Uint64Var(&o.frames, "frames", 60, "take the screenshot at the start of this Frame")
	fs.BoolVar(&o.debugger, "debugger", false, "open the Debugger's trays for the screenshot")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() != 1 {
		return options{}, errors.New("want exactly one ROM, after any flags")
	}
	o.rom = fs.Arg(0)
	if o.shot == "" {
		var err error
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "frames" || f.Name == "debugger" {
				err = fmt.Errorf("-%s needs -shot", f.Name)
			}
		})
		if err != nil {
			return options{}, err
		}
	}
	if o.frames == 0 {
		return options{}, errors.New("-frames must be 1 or more: Frame 0 never starts")
	}
	return o, nil
}

func main() {
	o, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	rom, err := os.ReadFile(o.rom)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := run(o, rom); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run opens the window and plays rom, or takes the screenshot o asks for.
func run(o options, rom []byte) error {
	ebiten.SetWindowSize(frontend.WindowWidth, frontend.WindowHeight)
	ebiten.SetWindowTitle("kablaam - " + filepath.Base(o.rom))
	game := frontend.NewGame(rom)
	if o.shot == "" {
		return ebiten.RunGame(game)
	}

	// The PNG goes to memory first, so the file is only written, or an old
	// one replaced, once there is a screenshot to put in it.
	var buf bytes.Buffer
	shot := &frontend.Shot{Game: game, Frame: o.frames, Debugger: o.debugger, Out: &buf}
	// The Shot counts ticks, not seconds, so it needn't wait for the clock:
	// one tick per drawn frame, with no vsync, runs as fast as it can.
	ebiten.SetVsyncEnabled(false)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGameWithOptions(shot, &ebiten.RunGameOptions{InitUnfocused: true}); err != nil {
		return err
	}
	if buf.Len() == 0 {
		return errors.New("window closed before the screenshot was taken")
	}
	return os.WriteFile(o.shot, buf.Bytes(), 0o644)
}
