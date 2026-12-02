package testroms

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/seanscott00/kablaam-emu/nes"
)

// Trace is the CPU state a golden log records before each instruction. The
// PPU columns, opcode bytes and disassembly are not part of it.
type Trace struct {
	PC      uint16
	A, X, Y uint8
	P, SP   uint8
	CYC     uint64
}

// String formats t in nestest.log's register columns, with PC first.
func (t Trace) String() string {
	return fmt.Sprintf("PC:%04X A:%02X X:%02X Y:%02X P:%02X SP:%02X CYC:%d",
		t.PC, t.A, t.X, t.Y, t.P, t.SP, t.CYC)
}

// LogMismatchError reports the first golden-log line whose state the Console
// doesn't match. Line counts from 1.
type LogMismatchError struct {
	Line      int
	Want, Got Trace
}

func (e *LogMismatchError) Error() string {
	return fmt.Sprintf("log line %d differs:\n  want %v\n  got  %v", e.Line, e.Want, e.Got)
}

// traceOf returns c's state in a golden log's terms.
func traceOf(c *nes.Console) Trace {
	return Trace{
		PC: c.CPU.PC,
		A:  c.CPU.A, X: c.CPU.X, Y: c.CPU.Y,
		P: c.CPU.P, SP: c.CPU.SP,
		CYC: c.Cycles,
	}
}

// ResultError reports nonzero result bytes after a golden-log run. nestest
// leaves the number of its first failing official test at $02 and of its
// first failing unofficial test at $03; $00 means all passed.
type ResultError struct {
	Official, Unofficial uint8 // $02 and $03
}

func (e *ResultError) Error() string {
	return fmt.Sprintf("result bytes $02=$%02X $03=$%02X, want $00 $00", e.Official, e.Unofficial)
}

// GoldenLog runs c from $C000 (nestest's automation mode) and compares the
// CPU state before each instruction with the matching line of log, which is
// in nestest.log's format. It checks the first lines lines, or all of log
// when lines is 0, running each line's instruction, then checks that $02
// and $03 are $00.
//
// It stops at the first difference with a *LogMismatchError, and on the
// Console's error (such as a *cpu.UnknownOpcodeError) with that error
// wrapped. Nonzero result bytes are a *ResultError.
func GoldenLog(c *nes.Console, log io.Reader, lines int) error {
	c.CPU.PC = 0xC000
	sc := bufio.NewScanner(log)
	for n := 1; (lines == 0 || n <= lines) && sc.Scan(); n++ {
		want, err := parseTrace(sc.Text())
		if err != nil {
			return fmt.Errorf("log line %d: %w", n, err)
		}
		if got := traceOf(c); got != want {
			return &LogMismatchError{Line: n, Want: want, Got: got}
		}
		if _, err := c.Step(); err != nil {
			return fmt.Errorf("log line %d: %w", n, err)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if r := (ResultError{Official: c.Peek(0x02), Unofficial: c.Peek(0x03)}); r != (ResultError{}) {
		return &r
	}
	return nil
}

// parseTrace reads the state columns of one nestest.log line:
//
//	C000  4C F5 C5  JMP $C5F5   A:00 X:00 Y:00 P:24 SP:FD PPU:  0, 21 CYC:7
func parseTrace(line string) (Trace, error) {
	var t Trace
	regs := strings.Index(line, " A:")
	cyc := strings.Index(line, " CYC:")
	if regs < 0 || cyc < 0 {
		return t, fmt.Errorf("malformed line %q", line)
	}
	// Not Sscanf: its %04X stops quietly at the first non-hex digit, so
	// "C0G2" would read as $00C0.
	pc, err := strconv.ParseUint(line[:4], 16, 16)
	if err != nil {
		return t, fmt.Errorf("malformed PC in %q: %w", line, err)
	}
	t.PC = uint16(pc)
	if _, err := fmt.Sscanf(line[regs+1:], "A:%02X X:%02X Y:%02X P:%02X SP:%02X",
		&t.A, &t.X, &t.Y, &t.P, &t.SP); err != nil {
		return t, fmt.Errorf("malformed registers in %q: %w", line, err)
	}
	if _, err := fmt.Sscanf(line[cyc+1:], "CYC:%d", &t.CYC); err != nil {
		return t, fmt.Errorf("malformed CYC in %q: %w", line, err)
	}
	return t, nil
}
