// Package cartridge emulates NES cartridges: the Mapper hardware that maps a
// game's PRG and CHR memory into the CPU's and PPU's address spaces.
package cartridge

// Mapper is a cartridge as the console sees it. The CPU side takes full CPU
// addresses, $4020-$FFFF, the range the console's memory map hands to the
// cartridge.
type Mapper interface {
	ReadPRG(addr uint16) uint8
	WritePRG(addr uint16, v uint8)
	ReadCHR(addr uint16) uint8
	WriteCHR(addr uint16, v uint8)
	Mirroring() Mirroring
}

type Mirroring int

const (
	Horizontal Mirroring = iota
	Vertical
)

// NROM is mapper 0: no bank switching. A 16 KiB PRG-ROM image appears at both
// $8000 and $C000; a 32 KiB image fills $8000-$FFFF. 8 KiB of PRG-RAM is
// always present at $6000-$7FFF.
//
// PRGRAM is state, so a Save state carries it. The ROM bytes are wiring
// (ADR 0003): a Save state doesn't hold a copy of the game.
type NROM struct {
	PRGRAM [0x2000]uint8
	CHRRAM [0x2000]uint8

	prg       []uint8
	chr       []uint8
	mirroring Mirroring
}

// NewNROM returns an NROM over the PRG-ROM image prg, which must be 16 or
// 32 KiB. It keeps prg without copying it, so the caller must not change it
// afterwards.
func NewNROM(prg, chr []uint8, mirroring Mirroring) *NROM {
	return &NROM{prg: prg, chr: chr, mirroring: mirroring}
}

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

func (n *NROM) ReadCHR(addr uint16) uint8 {
	if len(n.chr) == 0 {
		return n.CHRRAM[addr]
	}
	return n.chr[addr]
}

func (n *NROM) WriteCHR(addr uint16, v uint8) {
	if len(n.chr) == 0 {
		n.CHRRAM[addr] = v
	}
}
