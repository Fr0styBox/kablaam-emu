package debugger

import "github.com/seanscott00/kablaam-emu/internal/widget"

// The design's colours that the Debugger draws in, from its tokens
// (docs/design/ui.md, 2). A channel colour says which chip a mark belongs
// to, and is never used for text.
var (
	wellColour = widget.Well // recessed areas: the raster ruler's strip
	ruleColour = widget.Rule // where vblank starts on the ruler
	ch1Colour  = widget.Ch1  // ch1, the CPU: breakpoint hits
	ch2Colour  = widget.Ch2  // ch2, the PPU: the beam, register writes and sprite 0 hits
)
