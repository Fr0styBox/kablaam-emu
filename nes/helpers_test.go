package nes_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// fakeCart is a cartridge with a flat 64 KiB PRG space, indexed by full CPU
// address, so a byte placed at $8000 is the byte the Console must read at
// $8000, and a write that reaches the cartridge shows up in prg at the address
// the CPU used. The PPU side is unused here.
type fakeCart struct {
	prg [0x10000]uint8
}

func (c *fakeCart) ReadPRG(addr uint16) uint8     { return c.prg[addr] }
func (c *fakeCart) WritePRG(addr uint16, v uint8) { c.prg[addr] = v }

func (c *fakeCart) ReadCHR(addr uint16) uint8      { return 0 }
func (c *fakeCart) WriteCHR(addr uint16, v uint8)  {}
func (c *fakeCart) Mirroring() cartridge.Mirroring { return cartridge.Horizontal }
func (c *fakeCart) A12(high bool, dots uint64)     {}

// consoleStepTest is one table row for a Console test: a starting Console and
// cartridge, one Step, and the expected result.
type consoleStepTest struct {
	name     string
	start    nes.Console
	cart     map[uint16]uint8 // bytes to place in the cartridge besides the program
	program  []uint8          // placed in the cartridge at start.CPU.PC
	want     func(c *nes.Console)
	cycles   int
	wantErr  *cpu.UnknownOpcodeError // the error Step should return; nil means none
	wantCart map[uint16]uint8        // bytes Step should write to the cartridge; every other byte must stay the same
}

// checkConsoleStep sets up tt's cartridge, connects tt.start to it, runs one
// Step and expects the Console to end as tt.start changed by tt.want, after
// tt.cycles cycles, and the cartridge to end as it started changed by
// tt.wantCart.
func checkConsoleStep(t *testing.T, tt consoleStepTest) {
	t.Helper()

	cart := &fakeCart{}
	for addr, v := range tt.cart {
		cart.prg[addr] = v
	}
	copy(cart.prg[tt.start.CPU.PC:], tt.program)
	wantPRG := cart.prg
	for addr, v := range tt.wantCart {
		wantPRG[addr] = v
	}

	got := tt.start
	got.Connect(cart)
	// Copied after Connect, so the wiring Connect sets up matches.
	want := got
	if tt.want != nil {
		tt.want(&want)
	}

	cycles, err := got.Step()
	if tt.wantErr == nil {
		if err != nil {
			t.Fatalf("Step error = %v, want none", err)
		}
	} else {
		gotErr, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
		if !ok {
			t.Fatalf("Step error = %v, want *cpu.UnknownOpcodeError", err)
		}
		if *gotErr != *tt.wantErr {
			t.Errorf("Step error = %+v, want %+v", *gotErr, *tt.wantErr)
		}
	}
	if cycles != tt.cycles {
		t.Errorf("Step returned %d cycles, want %d", cycles, tt.cycles)
	}
	if got != want {
		t.Errorf("Console mismatch:\n%s", consoleDiff(got, want))
	}
	if cart.prg != wantPRG {
		t.Errorf("cartridge PRG mismatch:\n%s", memDiff(cart.prg[:], wantPRG[:]))
	}
}

// consoleDiff lists the differences between two Consoles: the CPU's
// registers, the RAM bytes, the cycle total and the PPU. If it lists nothing, the
// Consoles differ only in unexported wiring.
func consoleDiff(got, want nes.Console) string {
	d := stateDiff(got, want)
	if d == "" {
		return " (only unexported fields differ)\n"
	}
	return d
}

// stateDiff lists the differences between two Consoles' exported state, and
// returns "" when it matches. It ignores the unexported wiring, so it can
// compare a Console built by nes.New with a struct literal.
func stateDiff(got, want nes.Console) string {
	var b strings.Builder
	if d := testdiff.Fields(got.CPU, want.CPU); d != "" {
		fmt.Fprintf(&b, " CPU:\n%s", d)
	}
	if d := memDiff(got.RAM[:], want.RAM[:]); d != "" {
		fmt.Fprintf(&b, " RAM:\n%s", d)
	}
	if d := testdiff.Fields(got.PPU, want.PPU); d != "" {
		fmt.Fprintf(&b, " PPU:\n%s", d)
	}
	if got.Cycles != want.Cycles {
		fmt.Fprintf(&b, " Cycles: got %d, want %d\n", got.Cycles, want.Cycles)
	}
	return b.String()
}

// memDiff lists the offsets where two memory images of the same length differ.
func memDiff(got, want []uint8) string {
	var b strings.Builder
	for addr := range got {
		if got[addr] != want[addr] {
			fmt.Fprintf(&b, "  $%04X: got $%02X, want $%02X\n", addr, got[addr], want[addr])
		}
	}
	return b.String()
}
