package frontend_test

// The programs the test ROMs run, as 6502 machine code at $8000.
var (
	loopForever   = []byte{0x4C, 0x00, 0x80} // JMP $8000
	unknownOpcode = []byte{0xEA, 0x02}       // NOP, then $02, which the CPU doesn't implement
)

// nromFile returns an iNES file for an NROM board with one 16 KiB PRG bank
// and CHR-RAM. program sits at $8000 and the reset vector points at it.
func nromFile(program []byte) []byte {
	header := []byte{'N', 'E', 'S', 0x1A, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	prg := make([]byte, 0x4000)
	copy(prg, program)
	// One bank is mirrored at $C000, so $FFFC-$FFFD is the bank's $3FFC.
	prg[0x3FFC], prg[0x3FFD] = 0x00, 0x80
	return append(header, prg...)
}
