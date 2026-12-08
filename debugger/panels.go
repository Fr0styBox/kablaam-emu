// Package debugger is the Debugger: panels in the Frontend's window that show
// the Core's state (ADR 0007). It only reads the Core's exported state, so
// opening a panel never changes how the Core emulates.
//
// This file turns that state into what each panel shows, as plain values the
// tests can check; panel drawing lives in debugui.go.
package debugger

import (
	"fmt"
	"image/color"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// CPULines is the CPU panel's text: the registers in hex, P with each flag
// decoded, and the Console's CPU cycle count.
func CPULines(c cpu.CPU, cycles uint64) []string {
	return []string{
		fmt.Sprintf("PC $%04X  SP $%02X", c.PC, c.SP),
		fmt.Sprintf("A $%02X  X $%02X  Y $%02X", c.A, c.X, c.Y),
		fmt.Sprintf("P $%02X  %s", c.P, flags(c.P)),
		fmt.Sprintf("Cycles %d", cycles),
	}
}

// The bits of the PPU's Ctrl ($2000) and Mask ($2001) that the PPU panel
// decodes. The ppu package keeps its own copies unexported; these follow the
// hardware, not that package.
const (
	ctrlNametable      = 0x03 // bits 0-1: the base nametable, $2000 + $400 each
	ctrlIncrement32    = 0x04 // a $2007 access adds 32 to V, not 1
	ctrlSpritePatterns = 0x08 // 8x8 sprites' patterns are at $1000, not $0000
	ctrlBGPatterns     = 0x10 // the background's patterns are at $1000, not $0000
	ctrlSprite8x16     = 0x20 // sprites are 8x16, not 8x8
	ctrlNMI            = 0x80 // NMI at the start of vblank

	maskGreyscale = 0x01
	maskBGLeft    = 0x02 // show the background in pixels 0-7
	maskSpLeft    = 0x04 // show sprites in pixels 0-7
	maskBG        = 0x08
	maskSprites   = 0x10
	maskEmphasisR = 0x20
	maskEmphasisG = 0x40
	maskEmphasisB = 0x80

	nametableBase = 0x2000
	nametableSize = 0x400
)

// PPULines is the PPU panel's text: where the PPU is in its Frame, Ctrl and
// Mask with their bits decoded, and the scroll registers V, T, X and W.
func PPULines(p *ppu.PPU) []string {
	increment, sprites, size := 1, 0x0000, "8x8"
	if p.Ctrl&ctrlIncrement32 != 0 {
		increment = 32
	}
	if p.Ctrl&ctrlSpritePatterns != 0 {
		sprites = 0x1000
	}
	if p.Ctrl&ctrlSprite8x16 != 0 {
		size = "8x16"
	}
	bg := 0x0000
	if p.Ctrl&ctrlBGPatterns != 0 {
		bg = 0x1000
	}
	emphasis := []byte("---")
	for i, bit := range []byte{maskEmphasisR, maskEmphasisG, maskEmphasisB} {
		if p.Mask&bit != 0 {
			emphasis[i] = "RGB"[i]
		}
	}
	w := 0
	if p.W {
		w = 1
	}
	return []string{
		fmt.Sprintf("Scanline %d  Dot %d  Frame %d", p.Scanline, p.Dot, p.Frame),
		fmt.Sprintf("Ctrl $%02X  NMI %s  Nametable $%04X  V += %d",
			p.Ctrl, onOff(p.Ctrl&ctrlNMI), nametableBase+int(p.Ctrl&ctrlNametable)*nametableSize, increment),
		fmt.Sprintf("BG patterns $%04X  Sprites $%04X %s", bg, sprites, size),
		fmt.Sprintf("Mask $%02X  BG %s, left %s  Sprites %s, left %s",
			p.Mask, onOff(p.Mask&maskBG), onOff(p.Mask&maskBGLeft), onOff(p.Mask&maskSprites), onOff(p.Mask&maskSpLeft)),
		fmt.Sprintf("Greyscale %s  Emphasis %s", onOff(p.Mask&maskGreyscale), emphasis),
		fmt.Sprintf("V $%04X  T $%04X  X %d  W %d", p.V, p.T, p.X, w),
	}
}

// Palette RAM's layout, as the PPU reads it.
const (
	paletteEntries   = 32   // $3F00-$3F1F: four background palettes, then four sprite palettes
	colorsPerPalette = 4    // colour 0 of each palette, then its three colours
	spritePalettes   = 0x10 // the entry bit that picks the sprite palettes
	colorBits        = 0x3F // palette RAM holds 6 bits: one of the 64 colours
)

// Swatch is one palette entry as the palette panel shows it: the colour
// number the entry holds, and that colour in RGB.
type Swatch struct {
	Value byte
	RGBA  color.RGBA
}

// Swatches is the palette panel's 32 entries, $3F00-$3F1F, as the PPU reads
// them: a sprite palette's colour 0 has no byte of its own, so it shows the
// backdrop or background colour 0 it shares.
func Swatches(p *ppu.PPU) [paletteEntries]Swatch {
	var s [paletteEntries]Swatch
	for i := range s {
		entry := i
		if entry%colorsPerPalette == 0 {
			entry &^= spritePalettes
		}
		v := p.Palette[entry] & colorBits
		s[i] = Swatch{Value: v, RGBA: palette.RGBA(uint16(v))}
	}
	return s
}

// OAM holds 64 sprites of 4 bytes: Y, tile, attributes, X.
const (
	sprites        = 64
	bytesPerSprite = 4
)

// OAMRows is the OAM panel's table: one row per sprite, its number and then
// its four bytes, raw.
func OAMRows(p *ppu.PPU) []string {
	rows := make([]string, 0, sprites)
	for s := range sprites {
		b := p.OAM[s*bytesPerSprite:][:bytesPerSprite]
		rows = append(rows, fmt.Sprintf("%2d  Y $%02X  Tile $%02X  Attr $%02X  X $%02X", s, b[0], b[1], b[2], b[3]))
	}
	return rows
}

// onOff shows a register bit, already masked out of its byte, as on or off.
func onOff(bit byte) string {
	if bit != 0 {
		return "on"
	}
	return "off"
}

// pFlags names P's bits from bit 7 down. Bit 5 has no flag behind it, so it
// is always shown as '-'.
var pFlags = [8]byte{'N', 'V', '-', 'B', 'D', 'I', 'Z', 'C'}

// flags decodes P as "NV-BDIZC", with a set flag in upper case and a clear
// one in lower case.
func flags(p uint8) string {
	var s [8]byte
	for i, name := range pFlags {
		bit := uint8(0x80) >> i
		switch {
		case name == '-':
			s[i] = '-'
		case p&bit != 0:
			s[i] = name
		default:
			s[i] = name + 'a' - 'A'
		}
	}
	return string(s[:])
}
