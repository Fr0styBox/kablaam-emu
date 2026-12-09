package debugger_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// The programs the run control tests run, as 6502 machine code at $8000.
var (
	// loop is NOP at $8000, NOP at $8001 and JMP $8000 at $8002: 2, 2 and 3
	// cycles, so one pass round it is 7 cycles, 21 Dots.
	loop = []byte{0xEA, 0xEA, 0x4C, 0x00, 0x80}
	// unknownOpcode is NOP, then $02, which the CPU doesn't implement.
	unknownOpcode = []byte{0xEA, 0x02}
)

// newConsole powers on a Console with an NROM cartridge holding program at
// $8000, which the reset vector points at. Power-on leaves PC at $8000 and
// the PPU at Scanline 0 Dot 21 of Frame 0.
func newConsole(t *testing.T, program []byte) *nes.Console {
	t.Helper()

	header := []byte{'N', 'E', 'S', 0x1A, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	prg := make([]byte, 0x4000)
	copy(prg, program)
	// One bank is mirrored at $C000, so $FFFC-$FFFD is the bank's $3FFC.
	prg[0x3FFC], prg[0x3FFD] = 0x00, 0x80
	cart, err := cartridge.Load(append(header, prg...))
	if err != nil {
		t.Fatalf("cartridge.Load() = %v, want nil", err)
	}
	return nes.New(cart)
}
