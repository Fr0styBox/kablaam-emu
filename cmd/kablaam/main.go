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
// went high and where a breakpoint stopped it. The picture caption, in the
// PPU memory tray, names the picture's scale, and its # button cycles a grid
// over the picture: off, tiles, pixels, tiles and pixels.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: kablaam <rom.nes>")
		os.Exit(2)
	}
	path := os.Args[1]
	rom, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ebiten.SetWindowSize(frontend.WindowWidth, frontend.WindowHeight)
	ebiten.SetWindowTitle("kablaam - " + filepath.Base(path))
	if err := ebiten.RunGame(frontend.NewGame(rom)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
