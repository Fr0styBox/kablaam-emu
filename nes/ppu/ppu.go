package ppu

type PPU struct {
	Scanline int
	Dot      int
	Frame    uint64
	VBlank   bool
}

func (p *PPU) Advance(dots int) {
	p.Dot += dots
	if p.Dot >= 0x155 {
		newLines := p.Dot / 0x155
		p.Dot %= 0x155
		p.Scanline += newLines
		if p.Scanline >= 0x106 {
			p.Scanline %= 0x106
			p.Frame++
		}

	}
}
