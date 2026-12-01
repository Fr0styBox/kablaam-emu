package cartridge

import (
	"errors"
	"fmt"
)

// The iNES file layout: a 16-byte header, an optional 512-byte trainer, then
// PRG-ROM in 16 KiB banks and CHR-ROM in 8 KiB banks. Anything after CHR-ROM
// is ignored.
const (
	// Flag 6 (header byte 6). Its upper nibble is the mapper number's
	// low nibble.
	flag6Nametable   = 0x01 // set: Vertical mirroring; clear: Horizontal
	flag6Battery     = 0x02 // PRG-RAM is a Battery save
	flag6Trainer     = 0x04 // a 512-byte trainer sits before PRG-ROM
	flag6Alternative = 0x08 // four-screen nametables; not used yet

	prgBankSize = 0x4000
	chrBankSize = 0x2000
	headerSize  = 16
	trainerSize = 512
)

// Header is what an iNES header says about a cartridge. It describes the
// file; Load decides whether the Mapper it names can be built.
type Header struct {
	PRGBanks  int // PRG-ROM size in 16 KiB banks
	CHRBanks  int // CHR-ROM size in 8 KiB banks; 0 means the board has CHR-RAM
	Mapper    int // iNES mapper number: 0 is NROM
	Mirroring Mirroring
	Battery   bool // PRG-RAM keeps its contents across power cycles
	Trainer   bool // the file holds 512 trainer bytes before PRG-ROM
}

// Errors from ParseHeader and Load. Check them with errors.Is: Load wraps
// ErrBankCount with the count it rejected.
var (
	ErrBadMagic  = errors.New("cartridge: bad magic number in rom")
	ErrTruncated = errors.New("cartridge: rom is truncated")
	ErrBankCount = errors.New("cartridge: incorrect number of banks")
)

// UnsupportedMapperError is Load's error for a mapper number the Core doesn't
// emulate (ADR 0003). Mapper is the number from the header.
type UnsupportedMapperError struct {
	Mapper int
}

func (e *UnsupportedMapperError) Error() string {
	return fmt.Sprintf("cartridge: unsupported mapper %d", e.Mapper)
}

// ParseHeader decodes the 16-byte iNES header at the start of rom. It returns
// ErrTruncated when rom is shorter than the header and ErrBadMagic when rom
// doesn't start with "NES\x1A". It doesn't check that rom holds the banks the
// header declares; Load does.
//
// Only the iNES 1.0 fields are read. An NES 2.0 header reads the same way for
// mapper numbers up to 255.
func ParseHeader(rom []byte) (Header, error) {
	if len(rom) < headerSize {
		return Header{}, ErrTruncated
	}
	if string(rom[0:4]) != "NES\x1A" {
		return Header{}, ErrBadMagic
	}

	h := Header{
		PRGBanks: int(rom[4]),
		CHRBanks: int(rom[5]),
		Battery:  rom[6]&flag6Battery != 0,
		Trainer:  rom[6]&flag6Trainer != 0,
	}
	if rom[6]&flag6Nametable != 0 {
		h.Mirroring = Vertical
	}
	// The mapper number is split across two bytes: flag 7's upper nibble
	// is its upper nibble, and flag 6's upper nibble is its lower one.
	h.Mapper = int(rom[7]&0xF0 | rom[6]>>4)
	return h, nil
}

// Load builds the Mapper for the iNES file rom. Only mapper 0 (NROM) is
// emulated so far; any other number is an *UnsupportedMapperError. Load
// returns ParseHeader's errors, ErrBankCount for a bank count NROM can't
// hold, and ErrTruncated when rom is shorter than its header declares.
//
// The Mapper keeps slices of rom without copying them, so the caller must not
// change rom afterwards.
func Load(rom []byte) (Mapper, error) {
	h, err := ParseHeader(rom)
	if err != nil {
		return nil, err
	}
	if h.Mapper != 0 {
		return nil, &UnsupportedMapperError{Mapper: h.Mapper}
	}
	// NROM's limits. A 0-bank PRG would also make ReadPRG divide by zero.
	if h.PRGBanks != 1 && h.PRGBanks != 2 {
		return nil, fmt.Errorf("%w: NROM has %d PRG banks, want 1 or 2", ErrBankCount, h.PRGBanks)
	}
	if h.CHRBanks > 1 {
		return nil, fmt.Errorf("%w: NROM has %d CHR banks, want 0 or 1", ErrBankCount, h.CHRBanks)
	}

	// The trainer is skipped: no NROM game needs it.
	prgStart := headerSize
	if h.Trainer {
		prgStart = headerSize + trainerSize
	}
	prgSize := h.PRGBanks * prgBankSize
	chrSize := h.CHRBanks * chrBankSize
	prgEnd := prgStart + prgSize
	chrEnd := prgEnd + chrSize
	// The check must come before slicing: rom[a:b] succeeds for any b up
	// to cap(rom), so a short slice with spare capacity wouldn't panic and
	// would read bytes that aren't in the file.
	if len(rom) < chrEnd {
		return nil, ErrTruncated
	}
	// The third index caps each slice's capacity at its length, so an
	// append can never write into the bytes that follow it in rom.
	prg := rom[prgStart:prgEnd:prgEnd]
	chr := rom[prgEnd:chrEnd:chrEnd]
	return NewNROM(prg, chr, h.Mirroring), nil
}
