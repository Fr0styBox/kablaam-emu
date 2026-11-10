package cartridge

type Mapper interface {
	ReadPRG(addr uint16) uint8
	WritePRG(addr uint16, v uint8)
}

type NROM struct {
	PRGRAM [0x2000]uint8

	prg []uint8
}

func NewNROM(prg []uint8) *NROM {
	return &NROM{prg: prg}
}

func (n *NROM) ReadPRG(addr uint16) uint8 {
	switch {
	case addr >= 0x8000:
		return n.prg[int(addr-0x8000)%len(n.prg)]
	case addr >= 0x6000:
		return n.PRGRAM[int(addr-0x6000)]
	}
	return 0
}

func (n *NROM) WritePRG(addr uint16, v uint8) {
	switch {
	case addr >= 0x6000 && addr <= 0x7FFF:
		n.PRGRAM[int(addr-0x6000)] = v
	}
}
