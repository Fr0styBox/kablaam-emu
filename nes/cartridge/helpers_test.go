package cartridge_test

// inesHeader returns a 16-byte iNES header: the "NES\x1A" magic, the PRG
// bank count (16 KiB units), the CHR bank count (8 KiB units), flags 6 and
// flags 7. Bytes 8-15 are zero.
func inesHeader(prgBanks, chrBanks, flags6, flags7 uint8) []uint8 {
	return []uint8{'N', 'E', 'S', 0x1A, prgBanks, chrBanks, flags6, flags7, 0, 0, 0, 0, 0, 0, 0, 0}
}

// prgImage returns a zeroed PRG-ROM image of size bytes with the marker bytes
// placed at their offsets.
func prgImage(size int, markers map[int]uint8) []uint8 {
	prg := make([]uint8, size)
	for off, v := range markers {
		prg[off] = v
	}
	return prg
}

// chrImage returns a zeroed 8 KiB CHR-ROM image with the marker bytes placed
// at their offsets.
func chrImage(markers map[int]uint8) []uint8 {
	return prgImage(0x2000, markers)
}
