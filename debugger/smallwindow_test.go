package debugger_test

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The trays in a window too short for all of them, down to the 514 pixels
// the picture at 1x and the bottom tray need.

// traysInHeight is the trays in a window 1568 wide and height high, with the
// picture at scale.
func traysInHeight(height, scale int) debugger.Trays {
	return debugger.Trays{
		Left:   image.Rect(0, 0, 376, height),
		Right:  image.Rect(1168, 0, 1568, height),
		Bottom: image.Rect(400, height-274, 1168, height),
		Scale:  scale,
	}
}

// hasRegion reports whether something in rs has an explanation starting with
// first.
func hasRegion(rs widget.Regions, first string) bool {
	return slices.ContainsFunc(rs, func(r widget.Region) bool { return strings.HasPrefix(r.Explain.First, first) })
}

func TestPPUTrayLeavesOutPanelsThatDontFit(t *testing.T) {
	tests := []struct {
		name             string
		height           int
		palette, sprites bool
		note             string
	}{
		{"the window it starts at", 994, true, true, ""},
		{"just room for the sprites at 8x16", 793, true, true, ""},
		{"a pixel short of the sprites", 792, true, false, "Make the window taller for the sprites."},
		{"just room for the palette and the note", 549, true, false, "Make the window taller for the sprites."},
		{"a pixel short of the palette", 548, false, false, "Make the window taller for the palette and sprites."},
		{"the shortest", 514, false, false, "Make the window taller for the palette and sprites."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			console := newConsole(t, nil)
			console.PPU.Ctrl |= 0x20 // 8x16 sprites, the taller
			var d debugger.Debugger
			trays := traysInHeight(tt.height, 1)
			d.Update(console, trays, widget.Input{})

			regions := debugger.PPUTrayRegions(&d)
			if got := hasRegion(regions, "$3F00"); got != tt.palette {
				t.Errorf("palette shown = %t, want %t", got, tt.palette)
			}
			if got := hasRegion(regions, "Sprite #63:"); got != tt.sprites {
				t.Errorf("sprites shown = %t, want %t", got, tt.sprites)
			}
			if got := debugger.PPUTrayNote(&d); got != tt.note {
				t.Errorf("note = %q, want %q", got, tt.note)
			}
			explainTop := tt.height - widget.ExplainHeight
			for _, r := range regions {
				if r.Rect.Max.Y > explainTop {
					t.Errorf("%q at %v runs past the explain line's top, %d", r.Explain.First, r.Rect, explainTop)
				}
			}
		})
	}
}

func TestPPUTrayPanelsDontFlickerWithTheSpriteSize(t *testing.T) {
	// A game can switch between 8x8 and 8x16 sprites as it runs. In a window
	// with room for only the smaller, the panel stays out for both.
	console := newConsole(t, nil)
	var d debugger.Debugger
	for _, ctrl := range []byte{0x00, 0x20} {
		console.PPU.Ctrl = ctrl
		d.Update(console, traysInHeight(760, 2), widget.Input{})
		if hasRegion(debugger.PPUTrayRegions(&d), "Sprite #0:") {
			t.Errorf("Ctrl $%02X: sprites shown, want them left out", ctrl)
		}
	}
}

func TestCPUTrayFitsTheShortestWindow(t *testing.T) {
	console := newConsole(t, nil)
	var d debugger.Debugger
	for pc := uint16(0x9000); pc < 0x9010; pc++ { // more than the list shows
		d.Run.AddBreakpoint(pc)
	}
	d.Update(console, traysInHeight(514, 1), widget.Input{})

	explainTop := 514 - widget.ExplainHeight
	for _, r := range debugger.CPUTrayRegions(&d) {
		if r.Rect.Max.Y > explainTop {
			t.Errorf("%q at %v runs past the explain line's top, %d", r.Explain.First, r.Rect, explainTop)
		}
	}
}

func TestCaptionAt1xSaysHowToGet2x(t *testing.T) {
	tests := []struct {
		name    string
		console *nes.Console
		scale   int
		want    string
	}{
		{"1x", newConsole(t, nil), 1, "Make the window larger for 2x."},
		{"1x with no ROM", nil, 1, "Make the window larger for 2x."},
		{"2x", newConsole(t, nil), 2, ""},
		{"3x", newConsole(t, nil), 3, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d debugger.Debugger
			d.Update(tt.console, traysInHeight(514, tt.scale), widget.Input{})
			if got := strings.Join(debugger.CaptionHint(&d), " "); got != tt.want {
				t.Errorf("hint = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResizingDropsKeyboardFocus(t *testing.T) {
	// Focus finds its control by where it was. A resize moves them all, so
	// kept focus would land on another, and Enter would press that.
	console := newConsole(t, nil)
	var d debugger.Debugger
	d.Update(console, traysInHeight(994, 3), widget.Input{})
	step := bottomRegion(t, &d, controlStepScanline).Rect
	d.Update(console, traysInHeight(994, 3), widget.Input{Cursor: step.Min, Click: true})
	d.Update(console, traysInHeight(994, 3), widget.Input{})
	if r, ok := debugger.Focused(&d); !ok || r.Rect != step {
		t.Fatalf("focus = %v, %t, want the step button clicked, %v", r.Rect, ok, step)
	}

	d.Update(console, traysInHeight(800, 2), widget.Input{})
	if r, ok := debugger.Focused(&d); ok {
		t.Errorf("after the resize %q has focus, want nothing focused", r.Explain.First)
	}
}

func TestResetIsClearOfTheHintAt1x(t *testing.T) {
	// An error's message, with Reset under it, is the tallest the column gets.
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	d.Run.RunFrame(console)
	d.Update(console, traysInHeight(514, 1), widget.Input{})

	reset := bottomRegion(t, &d, "Reset").Rect
	caption := bottomRegion(t, &d, "Picture caption").Rect // the hint's included
	if reset.Overlaps(caption) {
		t.Errorf("Reset %v lands on the caption and its hint %v", reset, caption)
	}
}
