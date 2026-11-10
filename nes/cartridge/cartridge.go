// Package cartridge emulates NES cartridges: the Mapper hardware that maps a
// game's PRG and CHR memory into the CPU's and PPU's address spaces.
package cartridge

import (
	"errors"
	"fmt"
)

// Mapper is a cartridge as the console sees it. The CPU side takes full CPU
// addresses, $4020-$FFFF, the range the console's memory map hands to the
// cartridge. The PPU side takes pattern-table addresses, $0000-$1FFF; the PPU
// keeps its nametables and palette itself and asks Mirroring how to lay the
// nametables out (ADR 0003).
type Mapper interface {
	ReadPRG(addr uint16) uint8
	WritePRG(addr uint16, v uint8)
	ReadCHR(addr uint16) uint8
	WriteCHR(addr uint16, v uint8)
	Mirroring() Mirroring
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

const (
	flag6Nametable   = 0x01
	flag6battery     = 0x02
	flag6Trainer     = 0x04
	flag6Alternative = 0x08
)

type Header struct {
	PRGBanks  int
	CHRBanks  int
	Mapper    int
	Mirroring Mirroring
	Battery   bool
	Trainer   bool
}

var ErrBadMagic = errors.New("bad magic number in rom")
var ErrTruncated = errors.New("rom is truncated")
var ErrBankCount = errors.New("incorrect number of banks")

func ParseHeader(rom []byte) (Header, error) {
	if len(rom) < 16 {
		return Header{}, ErrTruncated
	}
	if string(rom[0:4]) != "NES\x1A" {
		return Header{}, ErrBadMagic
	}

	h := Header{PRGBanks: int(rom[4]), CHRBanks: int(rom[5]), Battery: rom[6]&flag6battery != 0, Trainer: rom[6]&flag6Trainer != 0}
	if rom[6]&0x01 != 0 {
		h.Mirroring = Vertical
	}
	h.Mapper = int(rom[7]&0xF0 | rom[6]>>4)
	return h, nil
}

func Load(rom []byte) (Mapper, error) {
	h, err := ParseHeader(rom)
	if err != nil {
		return nil, err
	}
	if h.Mapper != 0 {
		return nil, &UnsupportedMapperError{Mapper: h.Mapper}
	}
	if h.PRGBanks != 1 && h.PRGBanks != 2 || h.CHRBanks > 1 {
		return nil, ErrBankCount
	}
	trainerOffset := 512
	prgStart := 16
	if h.Trainer {
		prgStart = 16 + trainerOffset
	}
	prgSize := h.PRGBanks * 0x4000
	chrSize := h.CHRBanks * 0x2000
	if len(rom) < prgStart+prgSize+chrSize {
		return nil, ErrTruncated
	}
	prg := rom[prgStart : prgStart+prgSize]
	chr := rom[prgStart+prgSize : prgStart+prgSize+chrSize]
	return NewNROM(prg, chr, h.Mirroring), nil
}

type UnsupportedMapperError struct {
	Mapper int
}

func (e *UnsupportedMapperError) Error() string {
	return fmt.Sprintf("unsupported mapper %d", e.Mapper)
}
