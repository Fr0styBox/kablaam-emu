package cartridge

import (
	"errors"
	"fmt"
)

const (
	flag6Nametable   = 0x01
	flag6Battery     = 0x02
	flag6Trainer     = 0x04
	flag6Alternative = 0x08

	prgBankSize = 0x4000
	chrBankSize = 0x2000
	headerSize  = 16
	trainerSize = 512
)

type Header struct {
	PRGBanks  int
	CHRBanks  int
	Mapper    int
	Mirroring Mirroring
	Battery   bool
	Trainer   bool
}

var (
	ErrBadMagic  = errors.New("cartridge: bad magic number in rom")
	ErrTruncated = errors.New("cartridge: rom is truncated")
	ErrBankCount = errors.New("cartridge: incorrect number of banks")
)

type UnsupportedMapperError struct {
	Mapper int
}

func (e *UnsupportedMapperError) Error() string {
	return fmt.Sprintf("cartridge: unsupported mapper %d", e.Mapper)
}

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
	if h.PRGBanks != 1 && h.PRGBanks != 2 {
		return nil, fmt.Errorf("%w: NROM has %d PRG banks, want 1 or 2", ErrBankCount, h.PRGBanks)
	}
	if h.CHRBanks > 1 {
		return nil, fmt.Errorf("%w: NROM has %d CHR banks, want 0 or 1", ErrBankCount, h.CHRBanks)
	}

	prgStart := headerSize
	if h.Trainer {
		prgStart = headerSize + trainerSize
	}
	prgSize := h.PRGBanks * prgBankSize
	chrSize := h.CHRBanks * chrBankSize
	prgEnd := prgStart + prgSize
	chrEnd := prgEnd + chrSize
	if len(rom) < chrEnd {
		return nil, ErrTruncated
	}
	prg := rom[prgStart:prgEnd:prgEnd]
	chr := rom[prgEnd:chrEnd:chrEnd]
	return NewNROM(prg, chr, h.Mirroring), nil
}
