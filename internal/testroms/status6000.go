package testroms

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/nes"
)

// Where a blargg ROM reports in PRG-RAM, and the status codes it writes.
const (
	statusAddr = 0x6000 // status code, valid once the signature is there
	textAddr   = 0x6004 // zero-terminated text, as the ROM prints it

	statusPass       = 0x00
	statusRunning    = 0x80
	statusResetAsked = 0x81 // press reset after at least 100 ms
)

// resetDelay is how long Status6000 waits after a $81 before pressing reset:
// blargg asks for at least 100 ms, which is 178,977.3 cycles at the NTSC
// CPU's 1,789,773 Hz, so just over 6 frames.
const resetDelay = 178_978

// StatusError reports a blargg ROM that finished with a nonzero result code,
// and the text it left at $6004.
type StatusError struct {
	Code uint8
	Text string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("status $%02X: %q", e.Code, e.Text)
}

// BudgetError reports a blargg ROM that was still running when its frame
// budget ran out, and the text it had left at $6004 so far.
type BudgetError struct {
	Frames int
	Text   string
}

func (e *BudgetError) Error() string {
	return fmt.Sprintf("ran past %d frames: %q", e.Frames, e.Text)
}

// Status6000 runs c as a blargg test ROM that reports through $6000, for at
// most frames frames counted from now. Until $6001-$6003 hold DE B0 61, $6000
// means nothing. After that, $80 means running; $81 asks for a reset, which
// Status6000 presses 100 ms later; $00 is a pass and returns nil; any other
// code is a *StatusError with the text at $6004.
//
// Running out of frames is a *BudgetError. The Console's error (such as a
// *cpu.UnknownOpcodeError) stops the run and is returned wrapped, naming the
// frame it happened in.
func Status6000(c *nes.Console, frames int) error {
	start := c.Cycles
	limit := start + uint64(frames)*CyclesPerFrame
	var reset resetButton
	for c.Cycles < limit {
		if hasSignature(c) {
			status := c.Peek(statusAddr)
			reset.watch(c, status)
			switch status {
			case statusRunning, statusResetAsked:
			case statusPass:
				return nil
			default:
				return &StatusError{Code: status, Text: text(c)}
			}
		}
		if _, err := c.Step(); err != nil {
			return fmt.Errorf("frame %d: %w", (c.Cycles-start)/CyclesPerFrame, err)
		}
	}
	budget := &BudgetError{Frames: frames}
	if hasSignature(c) {
		budget.Text = text(c)
	}
	return budget
}

// resetButton presses reset once for each $81 a ROM writes, resetDelay after
// first seeing it. The $81 stays at $6000 after the reset until the ROM
// writes its next status, and that is not a second request.
type resetButton struct {
	at      uint64 // when to press it; 0 while no $81 is seen
	pressed bool   // pressed for the $81 at $6000
}

// watch is called with each status the ROM shows, before c runs on.
func (r *resetButton) watch(c *nes.Console, status uint8) {
	switch {
	case status != statusResetAsked:
		*r = resetButton{}
	case r.pressed:
	case r.at == 0:
		r.at = c.Cycles + resetDelay
	case c.Cycles >= r.at:
		c.Reset()
		r.pressed = true
	}
}

// hasSignature reports whether $6001-$6003 hold DE B0 61, blargg's mark that
// $6000 and the text at $6004 are valid.
func hasSignature(c *nes.Console) bool {
	return c.Peek(0x6001) == 0xDE && c.Peek(0x6002) == 0xB0 && c.Peek(0x6003) == 0x61
}

// text returns the zero-terminated text at $6004, cut at the end of PRG-RAM
// if the ROM never terminated it.
func text(c *nes.Console) string {
	var b []byte
	for addr := uint16(textAddr); addr < 0x8000 && c.Peek(addr) != 0; addr++ {
		b = append(b, c.Peek(addr))
	}
	return string(b)
}
