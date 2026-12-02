package ppu

const (
	dotsPerScanline   = 341
	scanlinesPerFrame = 262
	vblankStart       = 241
	vblankStartDot    = 1
	vblankEnd         = 261
)

type PPU struct {
	Scanline int
	Dot      int
	Frame    uint64
	VBlank   bool
}

func (p *PPU) Advance(dots int) {
	for range dots {
		if p.Scanline == vblankStart && p.Dot == vblankStartDot {
			p.VBlank = true
		}
		if p.Scanline == vblankEnd && p.Dot == vblankStartDot {
			p.VBlank = false
		}
		p.Dot++
		if p.Dot == dotsPerScanline {
			p.Scanline++
			p.Dot = 0
		}
		if p.Scanline == scanlinesPerFrame {
			p.Frame++
			p.Scanline = 0
		}
	}
}
