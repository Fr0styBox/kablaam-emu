package ppu

const (
	dotsPerScanline   = 341
	scanlinesPerFrame = 262
	vblankLine        = 241
	vblankDot         = 1
	preRenderLine     = 261
)

type PPU struct {
	Scanline int
	Dot      int
	Frame    uint64
	VBlank   bool
}

func (p *PPU) Advance(dots int) {
	for range dots {
		if p.Scanline == vblankLine && p.Dot == vblankDot {
			p.VBlank = true
		}
		if p.Scanline == preRenderLine && p.Dot == vblankDot {
			p.VBlank = false
		}
		p.Dot++
		if p.Dot >= dotsPerScanline {
			p.Scanline++
			p.Dot = 0
			if p.Scanline >= scanlinesPerFrame {
				p.Frame++
				p.Scanline = 0
			}
		}

	}
}
