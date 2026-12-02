package testroms

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/nes"
)

// CyclesPerFrame is how many CPU cycles the judges count as one frame, until
// the PPU milestone adds a frame counter: an NTSC frame is 29,780.5 cycles.
const CyclesPerFrame = 29781

// resetDelay is how long Status6000 waits after a $81 before pressing reset:
// blargg asks for at least 100 ms, which is 6 frames.
const resetDelay = 6 * CyclesPerFrame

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
// Status6000 presses 6 frames later; $00 is a pass and returns nil; any
// other code is a *StatusError with the text at $6004.
//
// Running out of frames is a *BudgetError. The Console's error (such as a
// *cpu.UnknownOpcodeError) stops the run and is returned wrapped, naming the
// frame it happened in.
func Status6000(c *nes.Console, frames int) error {
	start := c.Cycles
	limit := start + uint64(frames)*CyclesPerFrame
	var (
		resetAt  uint64 // when to press reset for the $81 at $6000; 0 before it is seen
		answered bool   // reset was pressed for that $81, which stays until the ROM writes another status
	)
	for c.Cycles < limit {
		if hasSignature(c) {
			status := c.Peek(0x6000)
			if status != 0x81 {
				answered = false
			}
			switch status {
			case 0x80:
			case 0x81:
				switch {
				case answered:
				case resetAt == 0:
					resetAt = c.Cycles + resetDelay
				case c.Cycles >= resetAt:
					c.Reset()
					resetAt, answered = 0, true
				}
			case 0x00:
				return nil
			default:
				return &StatusError{Code: status, Text: text6004(c)}
			}
		}
		if _, err := c.Step(); err != nil {
			return fmt.Errorf("frame %d: %w", (c.Cycles-start)/CyclesPerFrame, err)
		}
	}
	budget := &BudgetError{Frames: frames}
	if hasSignature(c) {
		budget.Text = text6004(c)
	}
	return budget
}

// hasSignature reports whether $6001-$6003 hold DE B0 61, blargg's mark that
// $6000 and the text at $6004 are valid.
func hasSignature(c *nes.Console) bool {
	return c.Peek(0x6001) == 0xDE && c.Peek(0x6002) == 0xB0 && c.Peek(0x6003) == 0x61
}

// text6004 returns the zero-terminated text at $6004, cut at the end of
// PRG-RAM if the ROM never terminated it.
func text6004(c *nes.Console) string {
	var b []byte
	for addr := uint16(0x6004); addr < 0x8000 && c.Peek(addr) != 0; addr++ {
		b = append(b, c.Peek(addr))
	}
	return string(b)
}
