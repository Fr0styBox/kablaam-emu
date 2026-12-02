package ppu

const (
	dotsPerScanline   = 341
	scanlinesPerFrame = 262
)

type PPU struct {
	Scanline int
	Dot      int
	Frame    uint64
	VBlank   bool
}

func (p *PPU) Advance(dots int) {
	p.Dot += dots
	newLines := p.Dot / dotsPerScanline
	p.Dot %= dotsPerScanline
	p.Scanline += newLines
	if p.Scanline >= scanlinesPerFrame {
		p.Scanline %= scanlinesPerFrame
		p.Frame++
	}

}
