package debugger

import "image/color"

// The design's colours that the Debugger draws in, from its tokens
// (docs/design/ui.md, 2). A channel colour says which chip a mark belongs
// to, and is never used for text.
var (
	wellColour = color.RGBA{0x1B, 0x23, 0x29, 0xFF} // recessed areas: the raster ruler's strip
	ruleColour = color.RGBA{0x4C, 0x5B, 0x67, 0xFF} // dividers: where vblank starts on the ruler
	ch1Colour  = color.RGBA{0xE8, 0xC5, 0x47, 0xFF} // ch1, the CPU: breakpoint hits
	ch2Colour  = color.RGBA{0x4F, 0xC3, 0xD9, 0xFF} // ch2, the PPU: the beam, register writes and sprite 0 hits
)
