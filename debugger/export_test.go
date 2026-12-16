package debugger

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// CompileGridShader compiles the grid overlay's Kage shader, so the external
// tests can check it compiles without a window to draw it in.
func CompileGridShader() (*ebiten.Shader, error) { return newGridShader() }

// TileEdgeMask returns the tile grid's edge mask for r's record, as the
// grid overlay's shader reads it: RGBA, a Dot to a pixel.
func TileEdgeMask(r *RunControl) []byte {
	pix := make([]byte, tileEdgeMaskBytes)
	fillTileEdgeMask(pix, r.TileGrid())
	return pix
}

// CPUTrayRegions returns what the mouse can point at in the CPU tray, as
// the last Update laid it out.
func CPUTrayRegions(d *Debugger) widget.Regions { return d.cpu.regions }

// CPUTrayExplains returns what the CPU tray's explain line shows, and
// whether it is pinned.
func CPUTrayExplains(d *Debugger) (widget.Explanation, bool) { return d.cpu.explain.Shown() }

// CPUTrayFlash returns how strongly the Registers panel's field named name
// flashes, as of the last Update: from 0 (not at all) to 1.
func CPUTrayFlash(d *Debugger, name string) float64 {
	for f, info := range cpuFieldInfo {
		if info.name == name {
			return d.cpu.flash.strengthOf(f)
		}
	}
	panic("no field named " + name)
}

// Flags and GroupDigits are how the CPU tray writes P's flags and Cycles.
var (
	Flags       = flags
	GroupDigits = groupDigits
)

// PPUTrayRegions returns what the mouse can point at in the PPU tray, as
// the last Update laid it out.
func PPUTrayRegions(d *Debugger) widget.Regions { return d.ppu.regions }

// PPUTrayExplains returns what the PPU tray's explain line shows, and
// whether it is pinned.
func PPUTrayExplains(d *Debugger) (widget.Explanation, bool) { return d.ppu.explain.Shown() }

// PPUTrayFlash returns how strongly the PPU tray's field named name
// flashes, as of the last Update: from 0 (not at all) to 1.
func PPUTrayFlash(d *Debugger, name string) float64 {
	for f, info := range ppuFieldInfo {
		if info.name == name {
			return d.ppu.flash.strengthOf(f)
		}
	}
	panic("no field named " + name)
}

// CtrlDetail, MaskDetail and VRAMDetail are how the PPU tray decodes Ctrl,
// Mask, and V and T.
var (
	CtrlDetail = ctrlDetail
	MaskDetail = maskDetail
	VRAMDetail = vramDetail
)
