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
	return n.prg[addr-0x8000]
}

func (n *NROM) WritePRG(addr uint16, value uint8) {}
