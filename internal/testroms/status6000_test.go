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
// write them. Each is a run of 6502 instructions; romAt places them.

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

// romAt powers on a Console whose program, the parts in order, starts at the
// reset vector, $C000, and ends in a JMP to itself, so the CPU spins there
// forever.
func romAt(parts ...[]uint8) *nes.Console {
	prog := concat(parts...)
	prog = append(prog, spin(0xC000+uint16(len(prog)))...)
	cart := &flatCart{}
	copy(cart.prg[0xC000:], prog)
	cart.prg[0xFFFC], cart.prg[0xFFFD] = 0x00, 0xC0 // reset vector: $C000
	return nes.New(cart)
}

func TestStatus6000Passes(t *testing.T) {
	c := romAt(store(0x6000, 0x80), signature(), store(0x6000, 0x00))

	if err := testroms.Status6000(c, 2); err != nil {
		t.Fatalf("Status6000 error: %v", err)
	}
}

// spin is a JMP to its own address, at, so the CPU waits there for ever.
func spin(at uint16) []uint8 {
	return []uint8{0x4C, uint8(at), uint8(at >> 8)}
}

func TestStatus6000ResetsWhenAsked(t *testing.T) {
	// First boot: $6100 is 0, so set it and ask for a reset with $81. After
	// the reset, $6100 is 1 (PRG-RAM survives a soft reset), so pass.
	ask := concat(store(0x6100, 1), store(0x6000, 0x80), signature(), store(0x6000, 0x81))
	boot := []uint8{
		0xAD, 0x00, 0x61, // C000 LDA $6100
		0xD0, uint8(len(ask) + 3), // C003 BNE past ask and its spin
	}
	c := romAt(boot, ask, spin(0xC005+uint16(len(ask))), store(0x6000, 0x00))

	if err := testroms.Status6000(c, 10); err != nil {
		t.Fatalf("Status6000 error: %v", err)
	}
	// blargg asks for at least 100 ms before the reset: 6 frames. The ROM
	// passes a few instructions after it.
	if lo, hi := uint64(6*testroms.CyclesPerFrame), uint64(7*testroms.CyclesPerFrame); c.Cycles < lo || c.Cycles >= hi {
		t.Errorf("Cycles = %d, want the reset between %d and %d", c.Cycles, lo, hi)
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
	work := []uint8{
		0xA2, 0x00, // LDX #$00
		0xA0, 0x00, // LDY #$00
		0x88,       // loop: DEY
		0xD0, 0xFD, // BNE loop
		0xCA,       // DEX
		0xD0, 0xFA, // BNE loop: 256*256 passes, about 11 frames
	}
	c := romAt(boot, ask, spin(0xC00A+uint16(len(ask))), work, store(0x6000, 0x00))

	if err := testroms.Status6000(c, 30); err != nil {
		t.Fatalf("Status6000 error: %v", err)
	}
	if boots := c.Peek(0x6100); boots != 2 {
		t.Errorf("ROM booted %d times, want 2 (one reset)", boots)
	}
}

func TestStatus6000StopsOnUnknownOpcode(t *testing.T) {
	work := []uint8{
		0xA2, 0x00, // C000 LDX #$00
		0xA0, 0x00, // C002 LDY #$00
		0x88,       // C004 loop: DEY
		0xD0, 0xFD, // C005 BNE loop
		0xCA,       // C007 DEX
		0xD0, 0xFA, // C008 BNE loop: 328,707 cycles in all, 11.04 frames
		0x02, // C00A: $02 is an unofficial opcode (JAM) the CPU doesn't implement
	}

	err := testroms.Status6000(romAt(work), 30)

	var unknown *cpu.UnknownOpcodeError
	if !errors.As(err, &unknown) {
		t.Fatalf("Status6000 error = %v, want a *cpu.UnknownOpcodeError", err)
	}
	if want := (cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0xC00A}); *unknown != want {
		t.Errorf("UnknownOpcodeError = %+v, want %+v", *unknown, want)
	}
	if !strings.Contains(err.Error(), "frame 11") {
		t.Errorf("Status6000 error = %q, want it to name frame 11", err)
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

func TestStatus6000FailsOnErrorCode(t *testing.T) {
	c := romAt(store(0x6000, 0x80), signature(), text("BRK failed"), store(0x6000, 0x03))

	err := testroms.Status6000(c, 2)

	var status *testroms.StatusError
	if !errors.As(err, &status) {
		t.Fatalf("Status6000 error = %v, want a *StatusError", err)
	}
	if want := (testroms.StatusError{Code: 0x03, Text: "BRK failed"}); *status != want {
		t.Errorf("StatusError = %+v, want %+v", *status, want)
	}
}

func TestStatus6000FailsPastFrameBudget(t *testing.T) {
	c := romAt(store(0x6000, 0x80), signature(), text("still running"))

	err := testroms.Status6000(c, 3)

	var budget *testroms.BudgetError
	if !errors.As(err, &budget) {
		t.Fatalf("Status6000 error = %v, want a *BudgetError", err)
	}
	if want := (testroms.BudgetError{Frames: 3, Text: "still running"}); *budget != want {
		t.Errorf("BudgetError = %+v, want %+v", *budget, want)
	}
	// The budget is counted from power-on's 7 cycles, and the last
	// instruction may run a few cycles past it.
	if limit := uint64(7 + 3*testroms.CyclesPerFrame); c.Cycles < limit || c.Cycles > limit+7 {
		t.Errorf("Cycles = %d, want just past %d", c.Cycles, limit)
	}
}

func TestStatus6000IgnoresStatusBeforeSignature(t *testing.T) {
	// Without DE B0 61 at $6001, $6000 and $6004 are whatever PRG-RAM
	// holds, so this ROM's $00 is not a pass and its text is not reported.
	c := romAt(text("garbage"), store(0x6000, 0x00))

	err := testroms.Status6000(c, 1)

	var budget *testroms.BudgetError
	if !errors.As(err, &budget) {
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
