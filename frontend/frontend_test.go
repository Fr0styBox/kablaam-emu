package frontend_test

import (
	"errors"
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

func TestNewGameLoadsTheROM(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))

	if err := g.Err(); err != nil {
		t.Fatalf("Err() = %v, want nil", err)
	}
	if got := g.Console.CPU.PC; got != 0x8000 {
		t.Errorf("Console.CPU.PC = $%04X, want $8000, the reset vector", got)
	}
}

func TestNewGameKeepsABadROMsError(t *testing.T) {
	g := frontend.NewGame([]byte("not an iNES file, but longer than its header"))

	if err := g.Err(); !errors.Is(err, cartridge.ErrBadMagic) {
		t.Errorf("Err() = %v, want one wrapping cartridge.ErrBadMagic", err)
	}
	if g.Console != nil {
		t.Errorf("Console = %p, want nil when the ROM doesn't load", g.Console)
	}
}

func TestUpdateRunsOneFramePerTick(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))

	for tick := 1; tick <= 3; tick++ {
		if err := g.Update(); err != nil {
			t.Fatalf("tick %d: Update() = %v, want nil", tick, err)
		}
		if got := g.Console.PPU.Frame; got != uint64(tick) {
			t.Errorf("tick %d: PPU.Frame = %d, want %d", tick, got, tick)
		}
	}
	if err := g.Err(); err != nil {
		t.Errorf("Err() = %v, want nil", err)
	}
}

func TestUpdateCatchesUpAFramePerExtraTick(t *testing.T) {
	// When the Frontend falls behind, Ebitengine calls Update up to 5 times
	// before one Draw (maxCatchUpTicks, in v2.10.6's internal/clock). Each
	// of those ticks must run a Frame of its own, and the picture Draw then
	// shows must be the last one's.
	const catchUpTicks = 5
	g := frontend.NewGame(nromFile(loopForever))

	// The program never turns the background on, so each Frame is all
	// backdrop, palette entry 0: a new backdrop each tick tells the Frames
	// apart.
	backdrops := [catchUpTicks]uint8{0x16, 0x1A, 0x12, 0x28, 0x14}
	for tick, backdrop := range backdrops {
		g.Console.PPU.Palette[0] = backdrop
		if err := g.Update(); err != nil {
			t.Fatalf("tick %d: Update() = %v, want nil", tick+1, err)
		}
	}

	if got := g.Console.PPU.Frame; got != catchUpTicks {
		t.Errorf("PPU.Frame after %d ticks = %d, want %d", catchUpTicks, got, catchUpTicks)
	}
	picture := g.Picture()
	if picture == nil {
		t.Fatalf("Picture() = nil, want the last Frame's picture")
	}
	last := backdrops[catchUpTicks-1]
	if got, want := picture.RGBAAt(0, 0), palette.RGBA(uint16(last)); got != want {
		t.Errorf("Picture() at (0, 0) = %v, want the last Frame's backdrop %v", got, want)
	}
}

func TestUpdateStopsAtAnUnknownOpcode(t *testing.T) {
	g := frontend.NewGame(nromFile(unknownOpcode))

	// Update returns nil even on the CPU's error: a non-nil error would make
	// Ebitengine close the window before it could show the error.
	if err := g.Update(); err != nil {
		t.Fatalf("Update() = %v, want nil", err)
	}
	opErr, ok := errors.AsType[*cpu.UnknownOpcodeError](g.Err())
	if !ok {
		t.Fatalf("Err() = %v, want one wrapping a *cpu.UnknownOpcodeError", g.Err())
	}
	if opErr.Opcode != 0x02 || opErr.PC != 0x8001 {
		t.Errorf("Err() wraps opcode $%02X at $%04X, want $02 at $8001", opErr.Opcode, opErr.PC)
	}

	// Later ticks leave the Console where the error stopped it.
	stoppedCPU, stoppedCycles := g.Console.CPU, g.Console.Cycles
	if err := g.Update(); err != nil {
		t.Fatalf("second Update() = %v, want nil", err)
	}
	if g.Console.CPU != stoppedCPU || g.Console.Cycles != stoppedCycles {
		t.Errorf("second Update() moved the Console: CPU %+v, Cycles %d, want CPU %+v, Cycles %d",
			g.Console.CPU, g.Console.Cycles, stoppedCPU, stoppedCycles)
	}
}

func TestUpdateRunsNoFrameWhilePaused(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))
	g.RunControl().Pause()
	paused := *g.Console

	for tick := 1; tick <= 3; tick++ {
		if err := g.Update(); err != nil {
			t.Fatalf("tick %d: Update() = %v, want nil", tick, err)
		}
	}
	// Comparing whole Consoles works because the copy and g.Console share
	// their wiring: the copy's bus still points at g.Console.
	if *g.Console != paused {
		t.Errorf("Update() while paused moved the Console: Frame %d, Cycles %d, want Frame %d, Cycles %d",
			g.Console.PPU.Frame, g.Console.Cycles, paused.PPU.Frame, paused.Cycles)
	}
	if err := g.Err(); err != nil {
		t.Errorf("Err() = %v, want nil", err)
	}
}

func TestUpdateKeepsAStepsError(t *testing.T) {
	// A step, from the control row or a key, can hit the CPU's error too.
	g := frontend.NewGame(nromFile(unknownOpcode))
	g.RunControl().StepFrame(g.Console)

	if err := g.Update(); err != nil {
		t.Fatalf("Update() = %v, want nil", err)
	}
	if _, ok := errors.AsType[*cpu.UnknownOpcodeError](g.Err()); !ok {
		t.Errorf("Err() = %v, want one wrapping a *cpu.UnknownOpcodeError", g.Err())
	}
}

func TestResetClearsTheError(t *testing.T) {
	// The error's Reset button recovers from the stop, so the error that
	// stopped emulation goes with it.
	g := frontend.NewGame(nromFile(unknownOpcode))
	if err := g.Update(); err != nil {
		t.Fatalf("Update() = %v, want nil", err)
	}

	g.RunControl().Reset(g.Console)
	if err := g.Update(); err != nil {
		t.Fatalf("Update() after Reset = %v, want nil", err)
	}

	if err := g.Err(); err != nil {
		t.Errorf("Err() = %v, want nil after Reset", err)
	}
}

func TestUpdateWithoutAROMDoesNothing(t *testing.T) {
	g := frontend.NewGame(nil)
	loadErr := g.Err()

	if err := g.Update(); err != nil {
		t.Fatalf("Update() = %v, want nil", err)
	}
	// == rather than errors.Is: the very same error value must be kept.
	if g.Err() != loadErr {
		t.Errorf("Err() = %v, want the load error %v kept", g.Err(), loadErr)
	}
}

func TestPictureIsTheFrameBufferInColour(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))
	if g.Picture() != nil {
		t.Fatalf("Picture() before the first Update = non-nil, want nil")
	}

	// The program never turns the background on, so the PPU draws every
	// pixel in the backdrop colour, palette entry 0.
	const red = 0x16
	g.Console.PPU.Palette[0] = red
	if err := g.Update(); err != nil {
		t.Fatalf("Update() = %v, want nil", err)
	}

	got := g.Picture()
	if got == nil {
		t.Fatalf("Picture() = nil, want the Frame's picture")
	}
	wantBounds := image.Rect(0, 0, palette.Width, palette.Height)
	if got.Bounds() != wantBounds {
		t.Fatalf("Picture().Bounds() = %v, want %v", got.Bounds(), wantBounds)
	}
	want := palette.RGBA(red)
	right, bottom := palette.Width-1, palette.Height-1
	for _, corner := range []image.Point{{0, 0}, {right, 0}, {0, bottom}, {right, bottom}} {
		if c := got.RGBAAt(corner.X, corner.Y); c != want {
			t.Errorf("Picture() at %v = %v, want the backdrop %v", corner, c, want)
		}
	}
}
