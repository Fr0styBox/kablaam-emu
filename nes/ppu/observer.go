package ppu

type Observer interface {
	RegisterWritten(reg Register, v byte, scanline, dot int)
	ScanlineDrawn(scanline int, v uint16, x byte)
}

func (p *PPU) Observe(o Observer) {
	p.observer = o
}

func (p *PPU) reportRegisterWritten(reg Register, v byte, scanline, dot int) {
	if p.observer != nil {
		p.observer.RegisterWritten(reg, v, scanline, dot)
	}
}
