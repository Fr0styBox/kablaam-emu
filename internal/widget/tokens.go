// Package widget is the Frontend's small kit of custom widgets (ADR 0007,
// UI substrate), drawn with Ebitengine's vector and text/v2 packages: the
// design's tokens from docs/design/ui.md, section 2, and the pieces the
// Debugger's trays are built from. Wells, channel spines, panel names,
// buttons and value fields that flash; hit regions; and the explain line,
// with hover and pin.
//
// Drawing is immediate: a tray draws itself each frame and adds a Region for
// each thing the mouse can point at or click, and the next tick's Input is
// handled against those regions. Input is a plain value, so the logic can be
// tested without a window.
package widget

import "image/color"

// hex is the colour written as 0xRRGGBB, opaque.
func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xFF}
}

// The shared frame's colours.
var (
	Bezel = hex(0x34414C) // tray surface, the instrument's body
	Well  = hex(0x1B2329) // recessed areas: value fields, the picture's surround
	Rule  = hex(0x4C5B67) // dividers, outlines of controls
	Silk  = hex(0xD3DADF) // text and labels
	Dim   = hex(0xA1AEB6) // secondary text: field names, captions, disabled controls
	Fault = hex(0xE5584F) // errors only
)

// The four channels. A channel colour says which chip a value belongs to,
// and is never used for text, state or decoration.
var (
	Ch1 = hex(0xE8C547) // yellow: the NES's CPU
	Ch2 = hex(0x4FC3D9) // cyan: the PPU
	Ch3 = hex(0xD46BB3) // magenta: the APU
	Ch4 = hex(0x7CC46A) // green: the cartridge and controllers
)

// The TV's on-screen display: what a TV of the time writes over its picture,
// such as the channel number, and PAUSED. The green is a terminal's, and isn't
// Ch4, which is a chip's.
var (
	OSDGreen  = hex(0x33FF66)
	OSDShadow = hex(0x0B1A10) // one font pixel down and right of the text
)

// Ch3Unlit is Ch3 as an LED's plastic looks with no light behind it. The Audio
// tab's channel LEDs are the one place a channel colour shows state
// (docs/design/ui.md, 2, Colour).
var Ch3Unlit = hex(0x744665)

// Layout and shape, in window pixels.
const (
	Unit       = 8 // the layout unit, an NES tile; padding inside a panel
	PanelGap   = 2 * Unit
	SpineWidth = 4 // a tray's channel spine
	Radius     = 3 // the corners of things you press
)

// Mix blends a toward b by t, from 0 (all a) to 1 (all b).
func Mix(a, b color.RGBA, t float64) color.RGBA {
	lerp := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B), 0xFF}
}
