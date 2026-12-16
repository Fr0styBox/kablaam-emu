package debugger_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The PPU tray's drawing is checked by eye with -shot. Like the CPU tray's,
// these tests drive it through Update with the mouse, finding what to point
// at by the regions it laid out last tick.

// regionExplaining returns the region in rs that explains e, failing the
// test if there isn't exactly one.
func regionExplaining(t *testing.T, rs widget.Regions, e widget.Explanation) image.Rectangle {
	t.Helper()
	var found []image.Rectangle
	for _, r := range rs {
		if r.Explain == e {
			found = append(found, r.Rect)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d regions explain %q / %q, want 1", len(found), e.First, e.Second)
	}
	return found[0]
}

// The explain line for some of the PPU tray's fields.
var (
	explainCtrl = widget.Explanation{
		First:  "PPUCTRL $2000: PPU control.",
		Second: "Bit 7 turns on the NMI at the start of vblank.",
	}
	explainW = widget.Explanation{
		First:  "W: the write toggle for $2005 and $2006.",
		Second: "0 before a first write, 1 after; reading $2002 clears it.",
	}
)

func TestPPUTrayExplainsItsFields(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	for _, e := range []widget.Explanation{
		{First: "PPU: the 2C02, which draws the picture, on channel 2.", Second: "Cyan marks anything that comes from the PPU."},
		{First: "Scanline: the row the PPU is on, 0-261.", Second: "0-239 are drawn, 241-260 are vblank, 261 readies the next Frame."},
		{First: "Dot: the PPU's clock within the Scanline, 0-340.", Second: "Three Dots to each CPU cycle."},
		{First: "Frame: which picture the PPU is on, from 0 at power-on.", Second: "About 60 a second on an NTSC NES."},
		explainCtrl,
		{First: "PPUMASK $2001: PPU mask.", Second: "Turns the background and sprites on and off, and tints the picture."},
		{First: "V: the PPU's current address.", Second: "$2007 reads and writes it; while drawing, it is the scroll."},
		{First: "T: the PPU's temporary address.", Second: "$2000, $2005 and $2006 writes build it; it is copied into V."},
		{First: "X: fine X scroll, 0-7.", Second: "Which pixel of the first tile each Scanline starts at."},
		explainW,
	} {
		t.Run(e.First, func(t *testing.T) {
			regionExplaining(t, debugger.PPUTrayRegions(&d), e)
		})
	}

	// Hovering explains it in the PPU tray's own line; the CPU tray's still
	// shows its hint.
	updateDebugger(t, &d, console, widget.Input{Cursor: regionCentre(regionExplaining(t, debugger.PPUTrayRegions(&d), explainCtrl))})
	if got, pinned := debugger.PPUTrayExplains(&d); got != explainCtrl || pinned {
		t.Errorf("hovering PPUCTRL: the PPU tray explains %q, pinned %t; want %q, false", got.First, pinned, explainCtrl.First)
	}
	if got, _ := debugger.CPUTrayExplains(&d); got.First != "Point at anything to see what it is." {
		t.Errorf("hovering PPUCTRL: the CPU tray explains %q, want its hint", got.First)
	}
}

// readStatus is LDA $2002 at $8000, which clears W, then JMP $8003.
var readStatus = []byte{0xAD, 0x02, 0x20, 0x4C, 0x03, 0x80}

func TestPPUTrayFlashesWhatAStepChanged(t *testing.T) {
	console := newConsole(t, readStatus)
	console.PPU.W = true // after a first $2005 write
	var d debugger.Debugger
	d.Run.Pause()
	updateDebugger(t, &d, console, widget.Input{})

	d.Run.StepInstruction(console)
	updateDebugger(t, &d, console, widget.Input{})

	if console.PPU.W {
		t.Fatalf("W = 1 after LDA $2002, want 0")
	}
	// Timing changes on every step, so it never flashes; PPUCTRL didn't
	// change.
	tests := []struct {
		field string
		want  float64
	}{
		{"W", 1},
		{"PPUCTRL", 0},
		{"Scanline", 0},
		{"Dot", 0},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			if got := debugger.PPUTrayFlash(&d, tt.field); got != tt.want {
				t.Errorf("flash = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPPUTrayDoesNotFlashWhileRunning(t *testing.T) {
	console := newConsole(t, readStatus)
	console.PPU.W = true
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	d.Run.RunFrame(console)
	updateDebugger(t, &d, console, widget.Input{})

	if console.PPU.W {
		t.Fatalf("W = 1 after a Frame of LDA $2002, want 0")
	}
	if got := debugger.PPUTrayFlash(&d, "W"); got != 0 {
		t.Errorf("W's flash while running = %v, want 0", got)
	}
}

func TestPPUTraySpriteClickSelects(t *testing.T) {
	console := newConsole(t, loop)
	copy(console.PPU.OAM[12*4:], []byte{120, 0x3A, 0x01, 88}) // sprite 12: Y, tile, attributes, X
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	// Sprite 0 starts selected. Power-on leaves OAM zero.
	sprite0 := widget.Explanation{First: "Sprite #0: Y 0, X 0, tile $00.", Second: "Its details are below."}
	sprite12 := widget.Explanation{First: "Sprite #12: Y 120, X 88, tile $3A.", Second: "Click to show its details below."}
	regionExplaining(t, debugger.PPUTrayRegions(&d), sprite0)
	at := regionCentre(regionExplaining(t, debugger.PPUTrayRegions(&d), sprite12))

	updateDebugger(t, &d, console, widget.Input{Cursor: at, Click: true})

	sprite0.Second = "Click to show its details below."
	sprite12.Second = "Its details are below."
	if got := regionCentre(regionExplaining(t, debugger.PPUTrayRegions(&d), sprite12)); got != at {
		t.Errorf("the selected sprite 12 is at %v, want %v", got, at)
	}
	regionExplaining(t, debugger.PPUTrayRegions(&d), sprite0)
}

func TestPPUTrayExplainsEachSwatch(t *testing.T) {
	console := newConsole(t, loop)
	console.PPU.Palette[0x00] = 0x0F
	console.PPU.Palette[0x04] = 0x21
	console.PPU.Palette[0x05] = 0x16
	console.PPU.Palette[0x1F] = 0x30
	var d debugger.Debugger
	updateDebugger(t, &d, console, widget.Input{})

	// A colour 0 is drawn only as the backdrop: a background palette's
	// own is never drawn, and a sprite palette's shares a background
	// palette's byte and is transparent.
	tests := []struct {
		name string
		want widget.Explanation
	}{
		{"the backdrop", widget.Explanation{
			First:  "$3F00: the backdrop, background palette 0's colour 0.",
			Second: "Colour $0F, drawn wherever no tile or sprite pixel is.",
		}},
		{"a background palette's colour 0", widget.Explanation{
			First:  "$3F04: background palette 1, colour 0.",
			Second: "Colour $21, never drawn: the backdrop shows instead.",
		}},
		{"a background colour", widget.Explanation{
			First:  "$3F05: background palette 1, colour 1.",
			Second: "Colour $16.",
		}},
		{"a sprite palette's colour 0", widget.Explanation{
			First:  "$3F14: sprite palette 1, colour 0.",
			Second: "Colour $21, $3F04's byte. A sprite's colour 0 is transparent.",
		}},
		{"a sprite colour", widget.Explanation{
			First:  "$3F1F: sprite palette 3, colour 3.",
			Second: "Colour $30.",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regionExplaining(t, debugger.PPUTrayRegions(&d), tt.want)
		})
	}
}
