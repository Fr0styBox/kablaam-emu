package testroms

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/nes"
)

// zeroPagePass is the result byte of a zero-page ROM that passed; any other
// value is the number of the test that failed.
const zeroPagePass = 1

// ZeroPageError reports a zero-page ROM whose result byte, at Addr, was not
// 1 once its frame budget had run. Value is the ROM's error code, listed in
// its readme.
type ZeroPageError struct {
	Addr  uint16
	Value uint8
}

func (e *ZeroPageError) Error() string {
	return fmt.Sprintf("result $%02X = $%02X, want $%02X", e.Addr, e.Value, zeroPagePass)
}

// ZeroPage runs c as one of blargg's PPU test ROMs that report in zero page,
// for frames frames counted from now, then reads its result byte at addr:
// $F0 for blargg_ppu_tests_2005, $F8 for sprite_hit_tests_2005 and
// sprite_overflow_tests. 1 is a pass and returns nil; any other value is a
// *ZeroPageError.
//
// It always runs the whole budget, since these ROMs have no "done" mark:
// each test stores its own code in the result byte before it runs, so the
// byte holds a failure code while the ROM is still working.
//
// The Console's error (such as a *cpu.UnknownOpcodeError) stops the run and
// is returned wrapped, naming the frame it happened in.
func ZeroPage(c *nes.Console, addr uint16, frames int) error {
	start := c.Cycles
	limit := start + uint64(frames)*CyclesPerFrame
	for c.Cycles < limit {
		if _, err := c.Step(); err != nil {
			return fmt.Errorf("frame %d: %w", (c.Cycles-start)/CyclesPerFrame, err)
		}
	}
	if v := c.Peek(addr); v != zeroPagePass {
		return &ZeroPageError{Addr: addr, Value: v}
	}
	return nil
}
