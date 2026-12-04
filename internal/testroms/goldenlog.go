package testroms

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/seanscott00/kablaam-emu/nes"
)

// Trace is the state a golden log records before each instruction: the
// CPU's, and the PPU's position. Opcode bytes and disassembly are not part
// of it.
type Trace struct {
	PC            uint16
	A, X, Y       uint8
	P, SP         uint8
	Scanline, Dot int // nestest.log's PPU column
	CYC           uint64
}

// String formats t in nestest.log's state columns, with PC first.
func (t Trace) String() string {
	return fmt.Sprintf("PC:%04X A:%02X X:%02X Y:%02X P:%02X SP:%02X PPU:%3d,%3d CYC:%d",
		t.PC, t.A, t.X, t.Y, t.P, t.SP, t.Scanline, t.Dot, t.CYC)
}

// cpuOnly returns t without its PPU position, for comparing only the CPU's
// columns.
func (t Trace) cpuOnly() Trace {
	t.Scanline, t.Dot = 0, 0
	return t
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
		Scanline: c.PPU.Scanline, Dot: c.PPU.Dot,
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
// and $03 are $00. The PPU column (Scanline and Dot) is always parsed, but
// compared only when ppu is true.
//
// It stops at the first difference with a *LogMismatchError, and on the
// Console's error (such as a *cpu.UnknownOpcodeError) with that error
// wrapped. Nonzero result bytes are a *ResultError.
func GoldenLog(c *nes.Console, log io.Reader, lines int, ppu bool) error {
	c.CPU.PC = 0xC000
	sc := bufio.NewScanner(log)
	checked := 0
	for n := 1; (lines == 0 || n <= lines) && sc.Scan(); n++ {
		want, err := parseTrace(sc.Text())
		if err != nil {
			return fmt.Errorf("log line %d: %w", n, err)
		}
		// The error shows got's PPU column even when it isn't compared.
		got := traceOf(c)
		if got != want && (ppu || got.cpuOnly() != want.cpuOnly()) {
			return &LogMismatchError{Line: n, Want: want, Got: got}
		}
		if _, err := c.Step(); err != nil {
			return fmt.Errorf("log line %d: %w", n, err)
		}
		checked = n
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if lines != 0 && checked < lines {
		return fmt.Errorf("log has only %d lines, want %d", checked, lines)
	}
	if r := (ResultError{Official: c.Peek(0x02), Unofficial: c.Peek(0x03)}); r != (ResultError{}) {
		return &r
	}
	return nil
}

// parseTrace reads the state columns of one nestest.log line:
//
//	C000  4C F5 C5  JMP $C5F5   A:00 X:00 Y:00 P:24 SP:FD PPU:  0, 21 CYC:7
//
// Each field is parsed whole with strconv, not with Sscanf, whose %X and %d
// stop quietly at the first bad digit: "SP:FZ" would read as $0F.
func parseTrace(line string) (Trace, error) {
	var t Trace
	pc, _, _ := strings.Cut(line, " ")
	scanline, dot := ppuColumn(line)
	fields := []struct {
		name string
		text string
		base int
		bits int
	}{
		{"PC", pc, 16, 16},
		{"A", column(line, "A"), 16, 8},
		{"X", column(line, "X"), 16, 8},
		{"Y", column(line, "Y"), 16, 8},
		{"P", column(line, "P"), 16, 8},
		{"SP", column(line, "SP"), 16, 8},
		{"CYC", column(line, "CYC"), 10, 64},
		{"Scanline", scanline, 10, 16},
		{"Dot", dot, 10, 16},
	}
	vals := make([]uint64, len(fields))
	for i, f := range fields {
		v, err := strconv.ParseUint(f.text, f.base, f.bits)
		if err != nil {
			return t, fmt.Errorf("malformed %s in %q", f.name, line)
		}
		vals[i] = v
	}
	t.PC = uint16(vals[0])
	t.A, t.X, t.Y = uint8(vals[1]), uint8(vals[2]), uint8(vals[3])
	t.P, t.SP = uint8(vals[4]), uint8(vals[5])
	t.CYC = vals[6]
	t.Scanline, t.Dot = int(vals[7]), int(vals[8])
	return t, nil
}

// ppuColumn returns the Scanline and Dot of line's PPU column, which pads
// each to 3 digits: " PPU:  0, 21". They are "" when line has no such
// column.
func ppuColumn(line string) (scanline, dot string) {
	_, after, ok := strings.Cut(line, " PPU:")
	if !ok {
		return "", ""
	}
	scanline, rest, ok := strings.Cut(after, ",")
	if !ok {
		return "", ""
	}
	dot, _, _ = strings.Cut(strings.TrimLeft(rest, " "), " ")
	return strings.TrimLeft(scanline, " "), dot
}

// column returns the text after " key:" in line, up to the next space, or ""
// when line has no such column.
func column(line, key string) string {
	_, after, ok := strings.Cut(line, " "+key+":")
	if !ok {
		return ""
	}
	v, _, _ := strings.Cut(after, " ")
	return v
}
