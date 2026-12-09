// Package debugger is the Debugger: panels in the Frontend's window that show
// the Core's state (ADR 0007), and run control, which decides how far the
// Console runs (run.go). Its panels only read the Core's exported state, and
// run control drives the Console only through Step, so neither changes how
// the Core emulates.
//
// This file turns that state into what each panel shows, as plain values the
// tests can check; panel drawing lives in debugui.go.
package debugger

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"unicode"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// CPULines is the CPU panel's text: the registers in hex, P with each flag
// decoded, and the Console's CPU cycle count.
func CPULines(c *cpu.CPU, cycles uint64) []string {
	return []string{
		fmt.Sprintf("PC $%04X  SP $%02X", c.PC, c.SP),
		fmt.Sprintf("A $%02X  X $%02X  Y $%02X", c.A, c.X, c.Y),
		fmt.Sprintf("P $%02X  %s", c.P, flags(c.P)),
		fmt.Sprintf("Cycles %d", cycles),
	}
}

// pFlags is P's flags from bit 7 down, as flags shows them. Bit 5 has no flag
// behind it, so its letter is '-' either way.
const pFlags = "NV-BDIZC"

// flags decodes P as "NV-BDIZC", with a set flag in upper case and a clear
// one in lower case.
func flags(p uint8) string {
	var b strings.Builder
	for i, name := range pFlags {
		if p&(0x80>>i) == 0 {
			name = unicode.ToLower(name) // leaves '-' as it is
		}
		b.WriteRune(name)
	}
	return b.String()
}

// The bits of the PPU's Ctrl ($2000) and Mask ($2001) that the PPU panel
// decodes. The ppu package keeps its own copies unexported; these follow the
// hardware, not that package.
const (
	ctrlNametable      = 0x03 // bits 0-1: the base nametable, $2000 + $400 each
	ctrlIncrement32    = 0x04 // a $2007 access adds 32 to V, not 1
	ctrlSpritePatterns = 0x08 // 8x8 sprites' patterns are at $1000, not $0000
	ctrlBGPatterns     = 0x10 // the background's patterns are at $1000, not $0000
	ctrlSprite8x16     = 0x20 // sprites are 8x16, not 8x8; they ignore bit 3
	ctrlNMI            = 0x80 // NMI at the start of vblank

	maskGreyscale   = 0x01
	maskBGLeft      = 0x02 // show the background in pixels 0-7
	maskSpritesLeft = 0x04 // show sprites in pixels 0-7
	maskBG          = 0x08
	maskSprites     = 0x10
	maskEmphasisR   = 0x20
	maskEmphasisG   = 0x40
	maskEmphasisB   = 0x80

	nametableBase = 0x2000
	nametableSize = 0x400

	// V and T's fields, yyy NN YYYYY XXXXX: fine Y, nametable, coarse Y and
	// coarse X.
	vramCoarseX        = 0x1F
	vramCoarseY        = 0x03E0
	vramCoarseYShift   = 5
	vramNametable      = 0x0C00
	vramNametableShift = 10
	vramFineY          = 0x7000
	vramFineYShift     = 12
)

// PPULines is the PPU panel's text: where the PPU is in its Frame, Ctrl and
// Mask with their bits decoded, V and T split into their fields, and X and W.
func PPULines(p *ppu.PPU) []string {
	return []string{
		fmt.Sprintf("Scanline %d  Dot %d  Frame %d", p.Scanline, p.Dot, p.Frame),
		fmt.Sprintf("Ctrl $%02X  NMI %s  Nametable $%04X  V += %d",
			p.Ctrl, onOff(p.Ctrl&ctrlNMI), nametableBase+int(p.Ctrl&ctrlNametable)*nametableSize,
			pick(p.Ctrl&ctrlIncrement32, 32, 1)),
		fmt.Sprintf("BG patterns $%04X  Sprites %s", pick(p.Ctrl&ctrlBGPatterns, 0x1000, 0x0000), spritePatterns(p.Ctrl)),
		fmt.Sprintf("Mask $%02X  BG %s, left %s  Sprites %s, left %s",
			p.Mask, onOff(p.Mask&maskBG), onOff(p.Mask&maskBGLeft), onOff(p.Mask&maskSprites), onOff(p.Mask&maskSpritesLeft)),
		fmt.Sprintf("Greyscale %s  Emphasis %c%c%c", onOff(p.Mask&maskGreyscale),
			pick(p.Mask&maskEmphasisR, 'R', '-'), pick(p.Mask&maskEmphasisG, 'G', '-'), pick(p.Mask&maskEmphasisB, 'B', '-')),
		vramLine("V", p.V),
		vramLine("T", p.T),
		fmt.Sprintf("X %d  W %d", p.X, latch(p.W)),
	}
}

// spritePatterns describes where sprites take their patterns from: Ctrl bit 3
// for 8x8 sprites, and each tile number's bit 0 for 8x16 ones.
func spritePatterns(ctrl byte) string {
	if ctrl&ctrlSprite8x16 != 0 {
		return "8x16, tile bit 0 picks patterns"
	}
	return fmt.Sprintf("$%04X 8x8", pick(ctrl&ctrlSpritePatterns, 0x1000, 0x0000))
}

// vramLine shows V or T, named name, in hex and split into its fields.
func vramLine(name string, addr uint16) string {
	return fmt.Sprintf("%s $%04X  NT %d  coarse X %d Y %d  fine Y %d", name, addr,
		addr&vramNametable>>vramNametableShift, addr&vramCoarseX,
		addr&vramCoarseY>>vramCoarseYShift, addr&vramFineY>>vramFineYShift)
}

// pick returns ifSet when bit, already masked out of its byte, is set, and
// ifClear when it isn't.
func pick[T any](bit byte, ifSet, ifClear T) T {
	if bit != 0 {
		return ifSet
	}
	return ifClear
}

// onOff shows a register bit, already masked out of its byte, as on or off.
func onOff(bit byte) string { return pick(bit, "on", "off") }

// latch shows W as the hardware's latch bit: 0 before a first write, 1 after.
func latch(w bool) int {
	if w {
		return 1
	}
	return 0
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
	var swatches [paletteEntries]Swatch
	for i := range swatches {
		entry := i
		if entry%colorsPerPalette == 0 {
			entry &^= spritePalettes
		}
		v := p.Palette[entry] & colorBits
		swatches[i] = Swatch{Value: v, RGBA: palette.RGBA(uint16(v))}
	}
	return swatches
}

// OAM holds 64 sprites of 4 bytes: Y, tile, attributes, X.
const (
	spriteCount    = 64
	bytesPerSprite = 4
)

// OAMRows is the OAM panel's table: one row per sprite, its number and then
// its four bytes, raw.
func OAMRows(p *ppu.PPU) []string {
	rows := make([]string, 0, spriteCount)
	for sprite := range spriteCount {
		b := p.OAM[sprite*bytesPerSprite:][:bytesPerSprite]
		rows = append(rows, fmt.Sprintf("%2d  Y $%02X  Tile $%02X  Attr $%02X  X $%02X", sprite, b[0], b[1], b[2], b[3]))
	}
	return rows
}

// BreakpointsLine is the Run panel's list of breakpoints: their PCs in hex,
// in the order given.
func BreakpointsLine(pcs []uint16) string {
	if len(pcs) == 0 {
		return "Breakpoints: none"
	}
	var b strings.Builder
	b.WriteString("Breakpoints:")
	for _, pc := range pcs {
		fmt.Fprintf(&b, " $%04X", pc)
	}
	return b.String()
}

// ParsePC reads a PC typed into the Run panel: hex, with or without a
// leading $, with spaces around it ignored. It reports false for anything
// that isn't a 16-bit address.
func ParsePC(text string) (uint16, bool) {
	digits := strings.TrimPrefix(strings.TrimSpace(text), "$")
	// ParseUint takes no sign, so "-1" fails, and bitSize 16 rejects
	// anything above $FFFF.
	pc, err := strconv.ParseUint(digits, 16, 16)
	if err != nil {
		return 0, false
	}
	return uint16(pc), true
}
