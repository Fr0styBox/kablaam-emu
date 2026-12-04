package testroms_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// The fake ROMs below are built from these pieces, as blargg's shell would
// write them. Each is a run of 6502 instructions; bootROM places them.

// store is LDA #v; STA addr.
func store(addr uint16, v uint8) []uint8 {
	return []uint8{0xA9, v, 0x8D, uint8(addr), uint8(addr >> 8)}
}

// signature writes DE B0 61 to $6001-$6003, which marks $6000 as valid.
func signature() []uint8 {
	var b []uint8
	for i, v := range []uint8{0xDE, 0xB0, 0x61} {
		b = append(b, store(0x6001+uint16(i), v)...)
	}
	return b
}

// text writes s and its terminating zero from $6004.
func text(s string) []uint8 {
	var b []uint8
	for i, v := range append([]uint8(s), 0) {
		b = append(b, store(0x6004+uint16(i), v)...)
	}
	return b
}

// spin is a JMP to its own address, at, so the CPU waits there for ever.
func spin(at uint16) []uint8 {
	return []uint8{0x4C, uint8(at), uint8(at >> 8)}
}

// delay counts X and Y down through 256*256 passes: 328,707 cycles, about
// 11 frames. It is 10 bytes long.
func delay() []uint8 {
	return []uint8{
		0xA2, 0x00, // LDX #$00
		0xA0, 0x00, // LDY #$00
		0x88,       // loop: DEY
		0xD0, 0xFD, // BNE loop
		0xCA,       // DEX
		0xD0, 0xFA, // BNE loop
	}
}

// concat joins runs of instructions into one.
func concat(parts ...[]uint8) []uint8 {
	var b []uint8
	for _, p := range parts {
		b = append(b, p...)
	}
	return b
}

// bootROM powers on a Console whose program, the parts in order, starts at
// the reset vector, $C000, and ends in a spin.
func bootROM(parts ...[]uint8) *nes.Console {
	prog := concat(parts...)
	prog = append(prog, spin(0xC000+uint16(len(prog)))...)
	cart := &flatCart{}
	copy(cart.prg[0xC000:], prog)
	cart.prg[0xFFFC], cart.prg[0xFFFD] = 0x00, 0xC0 // reset vector: $C000
	return nes.New(cart)
}

func TestStatus6000Passes(t *testing.T) {
	c := bootROM(store(0x6000, 0x80), signature(), store(0x6000, 0x00))

	if err := testroms.Status6000(c, 2); err != nil {
		t.Fatalf("Status6000 error: %v", err)
	}
}

func TestStatus6000ResetsWhenAsked(t *testing.T) {
	// First boot: $6100 is 0, so set it and ask for a reset with $81. After
	// the reset, $6100 is 1 (PRG-RAM survives a soft reset), so pass.
	ask := concat(store(0x6100, 1), store(0x6000, 0x80), signature(), store(0x6000, 0x81))
	boot := []uint8{
		0xAD, 0x00, 0x61, // C000 LDA $6100
		0xD0, uint8(len(ask) + 3), // C003 BNE past ask and its spin
	}
	c := bootROM(boot, ask, spin(0xC005+uint16(len(ask))), store(0x6000, 0x00))

	if err := testroms.Status6000(c, 10); err != nil {
		t.Fatalf("Status6000 error: %v", err)
	}
	// blargg asks for at least 100 ms before the reset: 178,977.3 cycles at
	// 1,789,773 Hz, just over 6 Frames. The ROM passes a few instructions
	// after it.
	if lo := uint64(178_978); c.Cycles < lo || c.PPU.Frame >= 7 {
		t.Errorf("Cycles = %d, Frame = %d; want the reset after %d cycles, before Frame 7", c.Cycles, c.PPU.Frame, lo)
	}
}

func TestStatus6000ResetsOncePerRequest(t *testing.T) {
	// Each boot counts itself at $6100. After the reset, $6000 still holds
	// the $81 that asked for it while the ROM works for about 11 frames, as
	// a slow test would before writing its next status. That $81 is not a
	// second request.
	ask := concat(store(0x6000, 0x80), signature(), store(0x6000, 0x81))
	boot := []uint8{
		0xEE, 0x00, 0x61, // C000 INC $6100
		0xAD, 0x00, 0x61, // C003 LDA $6100
		0xC9, 0x01, // C006 CMP #$01
		0xD0, uint8(len(ask) + 3), // C008 BNE past ask and its spin
	}
	c := bootROM(boot, ask, spin(0xC00A+uint16(len(ask))), delay(), store(0x6000, 0x00))

	if err := testroms.Status6000(c, 30); err != nil {
		t.Fatalf("Status6000 error: %v", err)
	}
	if boots := c.Peek(0x6100); boots != 2 {
		t.Errorf("ROM booted %d times, want 2 (one reset)", boots)
	}
}

func TestStatus6000StopsOnUnknownOpcode(t *testing.T) {
	// The delay ends at $C00A after 328,707 cycles, 11.04 frames, on $02:
	// an unofficial opcode (JAM) the CPU doesn't implement.
	err := testroms.Status6000(bootROM(delay(), []uint8{0x02}), 30)

	unknown, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
	if !ok {
		t.Fatalf("Status6000 error = %v, want a *cpu.UnknownOpcodeError", err)
	}
	if want := (cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0xC00A}); *unknown != want {
		t.Errorf("UnknownOpcodeError = %+v, want %+v", *unknown, want)
	}
	if !strings.Contains(err.Error(), "frame 11") {
		t.Errorf("Status6000 error = %q, want it to name frame 11", err)
	}
}

func TestStatus6000FailsOnErrorCode(t *testing.T) {
	c := bootROM(store(0x6000, 0x80), signature(), text("BRK failed"), store(0x6000, 0x03))

	err := testroms.Status6000(c, 2)

	status, ok := errors.AsType[*testroms.StatusError](err)
	if !ok {
		t.Fatalf("Status6000 error = %v, want a *StatusError", err)
	}
	if want := (testroms.StatusError{Code: 0x03, Text: "BRK failed"}); *status != want {
		t.Errorf("StatusError = %+v, want %+v", *status, want)
	}
}

func TestStatus6000FailsPastFrameBudget(t *testing.T) {
	c := bootROM(store(0x6000, 0x80), signature(), text("still running"))

	err := testroms.Status6000(c, 3)

	budget, ok := errors.AsType[*testroms.BudgetError](err)
	if !ok {
		t.Fatalf("Status6000 error = %v, want a *BudgetError", err)
	}
	if want := (testroms.BudgetError{Frames: 3, Text: "still running"}); *budget != want {
		t.Errorf("BudgetError = %+v, want %+v", *budget, want)
	}
	checkStoppedAtFrame(t, c, 3)
}

// checkStoppedAtFrame checks that a judge stopped c as Frame frame began:
// the PPU's Frame counter reads frame, and it is on Scanline 0 no further in
// than one instruction can run past the boundary (7 cycles, 21 Dots).
func checkStoppedAtFrame(t *testing.T, c *nes.Console, frame uint64) {
	t.Helper()
	if c.PPU.Frame != frame || c.PPU.Scanline != 0 || c.PPU.Dot > 21 {
		t.Errorf("PPU at Frame %d Scanline %d Dot %d, want Frame %d Scanline 0 Dot 0-21",
			c.PPU.Frame, c.PPU.Scanline, c.PPU.Dot, frame)
	}
}

func TestStatus6000IgnoresStatusBeforeSignature(t *testing.T) {
	// Without DE B0 61 at $6001, $6000 and $6004 are whatever PRG-RAM
	// holds, so this ROM's $00 is not a pass and its text is not reported.
	c := bootROM(text("garbage"), store(0x6000, 0x00))

	err := testroms.Status6000(c, 1)

	budget, ok := errors.AsType[*testroms.BudgetError](err)
	if !ok {
		t.Fatalf("Status6000 error = %v, want a *BudgetError", err)
	}
	if want := (testroms.BudgetError{Frames: 1}); *budget != want {
		t.Errorf("BudgetError = %+v, want %+v", *budget, want)
	}
}

func TestBudgetErrorShowsFramesAndText(t *testing.T) {
	err := &testroms.BudgetError{Frames: 600, Text: "still running"}

	want := `ran past 600 frames: "still running"`
	if got := err.Error(); got != want {
		t.Errorf("Error() = %s, want %s", got, want)
	}
}

func TestStatusErrorShowsCodeAndText(t *testing.T) {
	err := &testroms.StatusError{Code: 0x03, Text: "BRK failed\n"}

	want := `status $03: "BRK failed\n"`
	if got := err.Error(); got != want {
		t.Errorf("Error() = %s, want %s", got, want)
	}
}
