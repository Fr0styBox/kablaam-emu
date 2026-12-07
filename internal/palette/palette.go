// Package palette turns the PPU's frame buffer, which holds palette indices
// plus emphasis bits (ADR 0003), into RGB. The Test-ROM harness and the
// Frontend share it, so a PNG and the window show the same colours.
package palette

import (
	"image"
	"image/color"
)

// The frame buffer's size: Width pixels by Height Scanlines.
const (
	Width  = 256
	Height = 240
)

// A frame buffer entry holds a colour in bits 0-5 and Mask's emphasis bits
// in bits 6-8.
const (
	colorBits      = 0x3F  // one of the 64 colours the PPU can draw
	emphasizeRed   = 0x040 // Mask bit 5
	emphasizeGreen = 0x080 // Mask bit 6
	emphasizeBlue  = 0x100 // Mask bit 7
)

// colors is the NTSC 2C02's 64 colours as 0xRRGGBB, in the PPU's order: four
// rows of brightness, each 16 hues. Its columns $D-$F are black, apart from
// the greys at $2D and $3D.
var colors = [64]uint32{
	0x666666, 0x002A88, 0x1412A7, 0x3B00A4, 0x5C007E, 0x6E0040, 0x6C0600, 0x561D00,
	0x333500, 0x0B4800, 0x005200, 0x004F08, 0x00404D, 0x000000, 0x000000, 0x000000,
	0xADADAD, 0x155FD9, 0x4240FF, 0x7527FE, 0xA01ACC, 0xB71E7B, 0xB53120, 0x994E00,
	0x6B6D00, 0x388700, 0x0C9300, 0x008F32, 0x007C8D, 0x000000, 0x000000, 0x000000,
	0xFFFEFF, 0x64B0FF, 0x9290FF, 0xC676FF, 0xF36AFF, 0xFE6ECC, 0xFE8170, 0xEA9E22,
	0xBCBE00, 0x88D800, 0x5CE430, 0x45E082, 0x48CDDE, 0x4F4F4F, 0x000000, 0x000000,
	0xFFFEFF, 0xC0DFFF, 0xD3D2FF, 0xE8C8FF, 0xFBC2FF, 0xFEC4EA, 0xFECCC5, 0xF7D8A5,
	0xE4E594, 0xCFEF96, 0xBDF4AB, 0xB3F3CC, 0xB5EBF2, 0xB8B8B8, 0x000000, 0x000000,
}

// RGBA returns the colour of pixel, a frame buffer entry.
//
// Each emphasis bit dims the two channels it doesn't name to 3/4, close to
// the attenuation the 2C02 applies to the video signal. A channel is dimmed
// once, however many other bits are set, so with all three set the whole
// colour is 3/4 as bright.
func RGBA(pixel uint16) color.RGBA {
	rgb := colors[pixel&colorBits]
	return color.RGBA{
		R: emphasize(uint8(rgb>>16), pixel&(emphasizeGreen|emphasizeBlue) != 0),
		G: emphasize(uint8(rgb>>8), pixel&(emphasizeRed|emphasizeBlue) != 0),
		B: emphasize(uint8(rgb), pixel&(emphasizeRed|emphasizeGreen) != 0),
		A: 0xFF,
	}
}

// emphasize returns channel, dimmed to 3/4 if dim.
func emphasize(channel uint8, dim bool) uint8 {
	if !dim {
		return channel
	}
	return uint8(uint16(channel) * 3 / 4)
}

// Image returns frame, a PPU frame buffer indexed [y][x], as an RGBA image.
// Its Pix holds the bytes R, G, B, A for each pixel, row by row, as a
// window's texture upload expects.
func Image(frame *[Height][Width]uint16) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	for y, row := range frame {
		for x, pixel := range row {
			img.SetRGBA(x, y, RGBA(pixel))
		}
	}
	return img
}
