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
	// oamDMA is LDA #$00 at $8000, STA $4014 at $8002, which copies page 0
	// into OAM, and JMP $8005 at $8005.
	oamDMA = []byte{0xA9, 0x00, 0x8D, 0x14, 0x40, 0x4C, 0x05, 0x80}
	// registerWrites is LDA #$00 at $8000, then STA $2001, STA $2001 and
	// STA $2005, then JMP $800B: three PPU register writes, all on
	// Scanline 0.
	registerWrites = []byte{
		0xA9, 0x00,
		0x8D, 0x01, 0x20,
		0x8D, 0x01, 0x20,
		0x8D, 0x05, 0x20,
		0x4C, 0x0B, 0x80,
	}
	// nmiLoop is LDA #$80 at $8000 and STA $2000 at $8002, which turn on the
	// NMI at vblank, then JMP $8005 at $8005. Its NMI handler at nmiHandler
	// is RTI. A slice literal can key an element by its index, as
	// nmiHandler - 0x8000 does here; the elements between are zero.
	nmiLoop = []byte{
		0xA9, 0x80, 0x8D, 0x00, 0x20, 0x4C, 0x05, 0x80,
		nmiHandler - 0x8000: 0x40,
	}
)

// nmiHandler is where every test cartridge's NMI vector points.
const nmiHandler = 0x8010

// newConsole powers on a Console with an NROM cartridge holding program at
// $8000, or loop if program is nil. The reset vector points at $8000 and the
// NMI vector at nmiHandler. Power-on leaves PC at $8000 and the PPU at
// Scanline 0 Dot 21 of Frame 0.
func newConsole(t *testing.T, program []byte) *nes.Console {
	t.Helper()

	if program == nil {
		program = loop
	}
	header := []byte{'N', 'E', 'S', 0x1A, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	prg := make([]byte, 0x4000)
	copy(prg, program)
	// One bank is mirrored at $C000, so $FFFA-$FFFD is the bank's
	// $3FFA-$3FFD.
	prg[0x3FFA], prg[0x3FFB] = nmiHandler&0xFF, nmiHandler>>8
	prg[0x3FFC], prg[0x3FFD] = 0x00, 0x80
	cart, err := cartridge.Load(append(header, prg...))
	if err != nil {
		t.Fatalf("cartridge.Load() = %v, want nil", err)
	}
	return nes.New(cart)
}
