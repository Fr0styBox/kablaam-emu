package ppu

// Observer receives the events Tooling can't work out from the PPU's state
// (ADR 0009). The Debugger's raster ruler ticks the Scanlines where registers
// were written, and its tile grid follows the scroll each Scanline was drawn
// with. The calls run inside WriteRegister and Advance, so an Observer
// should only record what it is told.
type Observer interface {
	// RegisterWritten reports a write of v to reg, at the Scanline and Dot
	// it takes effect at: the PPU's position when the CPU instruction
	// starts, since the PPU catches up after it (ADR 0002). Every write is
	// reported, $2002's included, with v as written, before an attribute
	// byte loses bits 2-4. An OAM DMA arrives as 256 $2004 writes.
	RegisterWritten(reg Register, v byte, scanline, dot int)

	// ScanlineDrawn reports a visible Scanline as its Dot 0 draws it whole,
	// with the V and fine X the draw reads. V is as the hardware holds it
	// then: its coarse X is two tiles past the first tile drawn, as the
	// prefetch on the Scanline before left it.
	ScanlineDrawn(scanline int, v uint16, x byte)
}

// Observe attaches o to the PPU, replacing any observer already attached.
// Pass a literal nil to detach: a nil pointer of o's own type gets past the
// nil check, and the first event calls its method. The observer is wiring,
// not state, so a Save state doesn't carry it, and Tooling attaches it again
// after a load, as it calls Connect again.
func (p *PPU) Observe(o Observer) {
	p.observer = o
}

// reportRegisterWritten tells the observer, if one is attached, of a write
// of v to reg at the PPU's position.
func (p *PPU) reportRegisterWritten(reg Register, v byte) {
	if p.observer != nil {
		p.observer.RegisterWritten(reg, v, p.Scanline, p.Dot)
	}
}

// reportScanlineDrawn tells the observer, if one is attached, that Scanline
// is about to be drawn, with V and X as the draw will read them.
func (p *PPU) reportScanlineDrawn() {
	if p.observer != nil {
		p.observer.ScanlineDrawn(p.Scanline, p.V, p.X)
	}
}
