package testroms_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// flatCart is a cartridge with a flat 64 KiB PRG space indexed by full CPU
// address. The PPU side is unused.
type flatCart struct {
	prg [0x10000]uint8
}

func (c *flatCart) ReadPRG(addr uint16) uint8      { return c.prg[addr] }
func (c *flatCart) WritePRG(addr uint16, v uint8)  { c.prg[addr] = v }
func (c *flatCart) ReadCHR(addr uint16) uint8      { return 0 }
func (c *flatCart) WriteCHR(addr uint16, v uint8)  {}
func (c *flatCart) Mirroring() cartridge.Mirroring { return cartridge.Horizontal }
func (c *flatCart) A12(high bool, dots uint64)     {}

// program is a tiny stand-in for nestest at $C000, where the golden-log judge
// starts. The CPU tests already cover these instructions.
var program = []uint8{
	0xA9, 0x01, // C000 LDA #$01
	0xA2, 0x02, // C002 LDX #$02
	0x85, 0x02, // C004 STA $02
	0xEA, // C006 NOP
}

// goodLog is program's trace in nestest.log's format, written by hand from the
// 6502's documented cycle counts: power-on leaves P $24, SP $FD and CYC 7.
var goodLog = []string{
	"C000  A9 01     LDA #$01                        A:00 X:00 Y:00 P:24 SP:FD PPU:  0, 21 CYC:7",
	"C002  A2 02     LDX #$02                        A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9",
	"C004  85 02     STA $02 = 00                    A:01 X:02 Y:00 P:24 SP:FD PPU:  0, 33 CYC:11",
	"C006  EA        NOP                             A:01 X:02 Y:00 P:24 SP:FD PPU:  0, 42 CYC:14",
}

// newConsole powers on a Console whose cartridge holds prog at $C000.
func newConsole(prog []uint8) *nes.Console {
	cart := &flatCart{}
	copy(cart.prg[0xC000:], prog)
	return nes.New(cart)
}

func TestGoldenLogPasses(t *testing.T) {
	// goodLog's PPU columns are the Console's: power-on leaves the PPU at
	// Scanline 0 Dot 21, and each CPU cycle is 3 Dots.
	for _, ppu := range []bool{false, true} {
		t.Run(fmt.Sprintf("ppu=%v", ppu), func(t *testing.T) {
			c := newConsole(program)
			log := strings.Join(goodLog[:2], "\n") + "\n"

			if err := testroms.GoldenLog(c, strings.NewReader(log), 0, ppu); err != nil {
				t.Fatalf("GoldenLog error: %v", err)
			}
		})
	}
}

func TestGoldenLogIgnoresPPUColumnsWhenOff(t *testing.T) {
	// Line 2's Scanline and Dot are wrong, but the PPU flag is off.
	log := goodLog[0] + "\n" +
		"C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU: 99,  9 CYC:9"

	if err := testroms.GoldenLog(newConsole(program), strings.NewReader(log), 0, false); err != nil {
		t.Fatalf("GoldenLog error: %v", err)
	}
}

func TestGoldenLogStopsAtFirstMismatch(t *testing.T) {
	// Each row breaks one field of goodLog's line 2. Line 3 is broken too,
	// so a judge that doesn't stop at the first mismatch reports line 3.
	// The PPU flag is on only for the rows that break a PPU column.
	tests := []struct {
		name string
		line string // replaces goodLog[1]
		ppu  bool
		want testroms.Trace
	}{
		{"PC", "C003  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9", false, testroms.Trace{PC: 0xC003, A: 0x01, P: 0x24, SP: 0xFD, Dot: 27, CYC: 9}},
		{"A", "C002  A2 02     LDX #$02   A:02 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9", false, testroms.Trace{PC: 0xC002, A: 0x02, P: 0x24, SP: 0xFD, Dot: 27, CYC: 9}},
		{"X", "C002  A2 02     LDX #$02   A:01 X:01 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9", false, testroms.Trace{PC: 0xC002, A: 0x01, X: 0x01, P: 0x24, SP: 0xFD, Dot: 27, CYC: 9}},
		{"Y", "C002  A2 02     LDX #$02   A:01 X:00 Y:01 P:24 SP:FD PPU:  0, 27 CYC:9", false, testroms.Trace{PC: 0xC002, A: 0x01, Y: 0x01, P: 0x24, SP: 0xFD, Dot: 27, CYC: 9}},
		{"P", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:26 SP:FD PPU:  0, 27 CYC:9", false, testroms.Trace{PC: 0xC002, A: 0x01, P: 0x26, SP: 0xFD, Dot: 27, CYC: 9}},
		{"SP", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FC PPU:  0, 27 CYC:9", false, testroms.Trace{PC: 0xC002, A: 0x01, P: 0x24, SP: 0xFC, Dot: 27, CYC: 9}},
		{"CYC", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:10", false, testroms.Trace{PC: 0xC002, A: 0x01, P: 0x24, SP: 0xFD, Dot: 27, CYC: 10}},
		{"Scanline", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  1, 27 CYC:9", true, testroms.Trace{PC: 0xC002, A: 0x01, P: 0x24, SP: 0xFD, Scanline: 1, Dot: 27, CYC: 9}},
		{"Dot", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0,340 CYC:9", true, testroms.Trace{PC: 0xC002, A: 0x01, P: 0x24, SP: 0xFD, Dot: 340, CYC: 9}},
	}
	got := testroms.Trace{PC: 0xC002, A: 0x01, P: 0x24, SP: 0xFD, Dot: 27, CYC: 9}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := strings.Join([]string{goodLog[0], tt.line, "C004  bad line"}, "\n")

			err := testroms.GoldenLog(newConsole(program), strings.NewReader(log), 0, tt.ppu)

			mismatch, ok := errors.AsType[*testroms.LogMismatchError](err)
			if !ok {
				t.Fatalf("GoldenLog error = %v, want a *LogMismatchError", err)
			}
			if mismatch.Line != 2 {
				t.Errorf("Line = %d, want 2", mismatch.Line)
			}
			if mismatch.Want != tt.want {
				t.Errorf("Want = %+v, want %+v", mismatch.Want, tt.want)
			}
			if mismatch.Got != got {
				t.Errorf("Got = %+v, want %+v", mismatch.Got, got)
			}
		})
	}
}

func TestLogMismatchErrorShowsBothLines(t *testing.T) {
	err := &testroms.LogMismatchError{
		Line: 2,
		Want: testroms.Trace{PC: 0xC002, A: 0x02, P: 0x24, SP: 0xFD, Dot: 27, CYC: 9},
		Got:  testroms.Trace{PC: 0xC002, A: 0x01, P: 0x24, SP: 0xFD, Scanline: 241, Dot: 7, CYC: 9},
	}

	// The PPU columns are padded to 3 digits, as in nestest.log.
	want := "log line 2 differs:\n" +
		"  want PC:C002 A:02 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9\n" +
		"  got  PC:C002 A:01 X:00 Y:00 P:24 SP:FD PPU:241,  7 CYC:9"
	if got := err.Error(); got != want {
		t.Errorf("Error() =\n%s\nwant\n%s", got, want)
	}
}

func TestGoldenLogChecksOnlyLinesAsked(t *testing.T) {
	// Line 3 is malformed and its STA would fail the result bytes; checking
	// 2 lines must reach neither.
	log := strings.Join([]string{goodLog[0], goodLog[1], "C004  bad line", goodLog[3]}, "\n")

	if err := testroms.GoldenLog(newConsole(program), strings.NewReader(log), 2, false); err != nil {
		t.Fatalf("GoldenLog error: %v", err)
	}
}

func TestGoldenLogChecksResultBytes(t *testing.T) {
	// program ends STA $02 with A = $01; storeTo swaps STA's operand, which
	// the judge ignores in the log, to aim it at $02 or $03.
	tests := []struct {
		name    string
		storeTo uint8
		want    testroms.ResultError
	}{
		{"official tests failed", 0x02, testroms.ResultError{Official: 0x01}},
		{"unofficial tests failed", 0x03, testroms.ResultError{Unofficial: 0x01}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog := append([]uint8(nil), program...)
			prog[5] = tt.storeTo
			log := strings.Join(goodLog, "\n")

			err := testroms.GoldenLog(newConsole(prog), strings.NewReader(log), 0, false)

			result, ok := errors.AsType[*testroms.ResultError](err)
			if !ok {
				t.Fatalf("GoldenLog error = %v, want a *ResultError", err)
			}
			if *result != tt.want {
				t.Errorf("ResultError = %+v, want %+v", *result, tt.want)
			}
		})
	}
}

func TestGoldenLogStopsOnUnknownOpcode(t *testing.T) {
	prog := []uint8{0x02} // C000: $02 is an unofficial opcode (JAM) the CPU doesn't implement
	log := strings.Join(goodLog, "\n")

	err := testroms.GoldenLog(newConsole(prog), strings.NewReader(log), 0, false)

	unknown, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
	if !ok {
		t.Fatalf("GoldenLog error = %v, want a *cpu.UnknownOpcodeError", err)
	}
	if want := (cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0xC000}); *unknown != want {
		t.Errorf("UnknownOpcodeError = %+v, want %+v", *unknown, want)
	}
	if !strings.Contains(err.Error(), "log line 1") {
		t.Errorf("GoldenLog error = %q, want it to name log line 1", err)
	}
}

func TestGoldenLogRejectsMalformedLine(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{"no registers", "C002  A2 02     LDX #$02"},
		{"no CYC", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 27"},
		{"bad PC", "C0G2  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9"},
		{"bad register", "C002  A2 02     LDX #$02   A:01 X:0Z Y:00 P:24 SP:FD PPU:  0, 27 CYC:9"},
		{"bad last register", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FZ PPU:  0, 27 CYC:9"},
		{"bad CYC", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 27 CYC:9x"},
		{"no PPU", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD CYC:9"},
		{"no Dot", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0 CYC:9"},
		{"bad Scanline", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU: -1, 27 CYC:9"},
		{"bad Dot", "C002  A2 02     LDX #$02   A:01 X:00 Y:00 P:24 SP:FD PPU:  0, 2x CYC:9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := goodLog[0] + "\n" + tt.line

			err := testroms.GoldenLog(newConsole(program), strings.NewReader(log), 0, false)

			_, isMismatch := errors.AsType[*testroms.LogMismatchError](err)
			if err == nil || isMismatch {
				t.Fatalf("GoldenLog error = %v, want a parse error", err)
			}
			if !strings.Contains(err.Error(), "log line 2") {
				t.Errorf("GoldenLog error = %q, want it to name log line 2", err)
			}
		})
	}
}

func TestGoldenLogRejectsShortLog(t *testing.T) {
	// Asked to check 3 lines of a 2-line log: a truncated log must not pass.
	log := strings.Join(goodLog[:2], "\n")

	err := testroms.GoldenLog(newConsole(program), strings.NewReader(log), 3, false)

	if err == nil || !strings.Contains(err.Error(), "2 lines") {
		t.Fatalf("GoldenLog error = %v, want one saying the log has only 2 lines", err)
	}
}
