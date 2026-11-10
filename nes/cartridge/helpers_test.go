package cartridge_test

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
