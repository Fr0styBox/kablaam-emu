// Package cartridge emulates NES cartridges: the Mapper hardware that maps a
// game's PRG and CHR memory into the CPU's and PPU's address spaces. Load
// builds a Mapper from an iNES file.
package cartridge

// Mapper is a cartridge as the console sees it. The CPU side takes full CPU
// addresses, $4020-$FFFF, the range the console's memory map hands to the
// cartridge. The PPU side takes pattern-table addresses, $0000-$1FFF; the PPU
// keeps its nametables and palette itself and asks Mirroring how to lay the
// nametables out (ADR 0003).
//
// A12 is the PPU's report of a change of the A12 line: its new level, and the
// PPU's running Dot count when it changed. MMC3 counts Scanlines on its rising
// edges; other Mappers ignore it (ADR 0005).
type Mapper interface {
	ReadPRG(addr uint16) uint8
	WritePRG(addr uint16, v uint8)
	ReadCHR(addr uint16) uint8
	WriteCHR(addr uint16, v uint8)
	Mirroring() Mirroring
	A12(high bool, dots uint64)
}

// Mirroring is how the cartridge wires the PPU's 2 KiB of nametable memory
// into its four nametable slots, $2000, $2400, $2800 and $2C00.
type Mirroring int

const (
	// Horizontal shares one nametable between $2000 and $2400 and the
	// other between $2800 and $2C00. It is the zero value, matching iNES
	// flag 6 bit 0 = 0.
	Horizontal Mirroring = iota
	// Vertical shares one nametable between $2000 and $2800 and the
	// other between $2400 and $2C00.
	Vertical
)
