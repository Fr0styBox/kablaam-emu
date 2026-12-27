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

// BottomTrayRegions returns what the mouse can point at in the bottom tray,
// as the last Update laid it out.
func BottomTrayRegions(d *Debugger) widget.Regions { return d.bottom.order }

// BottomTrayMessage returns the bottom tray's state message, as the last
// Update laid it out, a line at a time.
func BottomTrayMessage(d *Debugger) []string {
	var lines []string
	for _, t := range d.bottom.layout.message {
		lines = append(lines, t.text)
	}
	return lines
}

// FocusOrder returns every control keyboard focus moves through, in order,
// as the last Update laid them out.
func FocusOrder(d *Debugger) widget.Regions {
	var order widget.Regions
	for _, r := range d.focusOrder() {
		if r.Click != nil || r.Disabled {
			order = append(order, r)
		}
	}
	return order
}

// Focused returns the control with keyboard focus, if any.
func Focused(d *Debugger) (widget.Region, bool) { return d.focus.Focused(d.focusOrder()) }

// InputTabText returns the lines of text the Input tab wrote, as the last
// Update laid them out.
func InputTabText(d *Debugger) []string {
	var lines []string
	for _, t := range d.bottom.layout.input.text {
		lines = append(lines, t.text)
	}
	return lines
}

// PPUTrayNote returns what the PPU tray says about the panels it left out, as
// the last Update laid it out, or "" when they all fit.
func PPUTrayNote(d *Debugger) string { return d.ppu.layout.note.text }

// CaptionHint returns the lines above the picture caption that say how to get
// the picture larger, as the last Update laid them out.
func CaptionHint(d *Debugger) []string {
	var lines []string
	for _, t := range d.bottom.layout.hint {
		lines = append(lines, t.text)
	}
	return lines
}

// ControlLook returns how the control row's button with label looks, as the
// last Update left it.
func ControlLook(d *Debugger, label string) widget.ButtonState {
	for _, c := range d.bottom.layout.controls {
		if c.label == label {
			return d.bottom.look(c)
		}
	}
	panic("no control labelled " + label)
}
