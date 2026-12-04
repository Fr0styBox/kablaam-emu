package cartridge

// NROM is mapper 0: no bank switching. A 16 KiB PRG-ROM image appears at both
// $8000 and $C000; a 32 KiB image fills $8000-$FFFF. 8 KiB of PRG-RAM is
// always present at $6000-$7FFF. On the PPU side, $0000-$1FFF is 8 KiB of
// CHR-ROM, or 8 KiB of CHR-RAM when the cartridge has no CHR-ROM. Mirroring
// is fixed by the board's wiring.
//
// PRGRAM and CHRRAM are state, so a Save state carries them. The ROM bytes
// and the mirroring are wiring (ADR 0003): a Save state doesn't hold a copy
// of the game.
type NROM struct {
	PRGRAM [0x2000]uint8
	CHRRAM [0x2000]uint8

	prg       []uint8
	chr       []uint8
	mirroring Mirroring
}

// NewNROM returns an NROM over the PRG-ROM image prg, which must be 16 or
// 32 KiB, and the CHR-ROM image chr, which must be 8 KiB or empty. An empty
// chr (nil or zero-length) gives the cartridge CHR-RAM instead. mirroring is
// the board's fixed nametable layout. NewNROM keeps prg and chr without
// copying them, so the caller must not change them afterwards.
func NewNROM(prg, chr []uint8, mirroring Mirroring) *NROM {
	return &NROM{prg: prg, chr: chr, mirroring: mirroring}
}

// Mirroring returns the nametable layout NewNROM was given; NROM can't change
// it at runtime.
func (n *NROM) Mirroring() Mirroring {
	return n.mirroring
}

// ReadPRG returns the byte the cartridge puts on the CPU bus at addr.
// $4020-$5FFF is unmapped and reads 0; real hardware returns open bus there.
func (n *NROM) ReadPRG(addr uint16) uint8 {
	// The cases are checked in order, so each one's upper bound is the
	// case above it.
	switch {
	case addr >= 0x8000:
		// The modulo mirrors a 16 KiB image into $C000-$FFFF and leaves
		// a 32 KiB image flat.
		return n.prg[int(addr-0x8000)%len(n.prg)]
	case addr >= 0x6000:
		return n.PRGRAM[int(addr-0x6000)]
	}
	return 0
}

// WritePRG stores v in PRG-RAM when addr is in $6000-$7FFF. Writes anywhere
// else are ignored: PRG-ROM is read-only, and NROM has no registers to write.
func (n *NROM) WritePRG(addr uint16, v uint8) {
	switch {
	case addr >= 0x6000 && addr <= 0x7FFF:
		n.PRGRAM[int(addr-0x6000)] = v
	}
}

// ReadCHR returns the pattern-table byte at addr, from CHR-ROM or, on a
// cartridge without it, from CHRRAM. addr must be below $2000: the PPU
// handles $2000 and up itself, so a larger addr is a caller bug and panics.
func (n *NROM) ReadCHR(addr uint16) uint8 {
	// Checking the length, not nil, also catches the zero-length slice the
	// iNES loader cuts from a file with no CHR-ROM.
	if len(n.chr) == 0 {
		return n.CHRRAM[addr]
	}
	return n.chr[addr]
}

// WriteCHR stores v in CHRRAM on a cartridge without CHR-ROM. With CHR-ROM
// the write is ignored, since ROM is read-only. addr must be below $2000, as
// for ReadCHR.
func (n *NROM) WriteCHR(addr uint16, v uint8) {
	if len(n.chr) == 0 {
		n.CHRRAM[addr] = v
	}
}

// A12 does nothing: NROM has no hardware that watches the A12 line.
func (n *NROM) A12(high bool, dots uint64) {}
