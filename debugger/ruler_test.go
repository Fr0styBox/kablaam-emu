package debugger_test

import (
	"image"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The NMI rises as vblank starts, at Scanline 241 Dot 1.
const nmiScanline = 241

func TestRulerRowLinesUpWithThePicture(t *testing.T) {
	// Each row is as tall as the picture's pixel rows at that scale, and
	// vblank's rows carry straight on below the picture's last.
	tests := []struct {
		scale, scanline int
		want            image.Rectangle
	}{
		{3, 0, image.Rect(0, 0, debugger.RulerWidth, 3)},
		{3, 1, image.Rect(0, 3, debugger.RulerWidth, 6)},
		{3, 239, image.Rect(0, 717, debugger.RulerWidth, 720)}, // the last row the picture draws
		{3, 240, image.Rect(0, 720, debugger.RulerWidth, 723)}, // vblank's band starts under the picture
		{3, 261, image.Rect(0, 783, debugger.RulerWidth, 786)}, // the pre-render Scanline
		{2, 239, image.Rect(0, 478, debugger.RulerWidth, 480)},
	}
	for _, tt := range tests {
		if got := debugger.RulerRow(tt.scale, tt.scanline); got != tt.want {
			t.Errorf("RulerRow(%d, %d) = %v, want %v", tt.scale, tt.scanline, got, tt.want)
		}
	}
}

func TestEventString(t *testing.T) {
	tests := []struct {
		e    debugger.Event
		want string
	}{
		{0, "none"},
		{debugger.NMITick, "NMITick"},
		{debugger.NMITick | debugger.BreakpointTick, "NMITick|BreakpointTick"},
		{debugger.BreakpointTick | 0x80, "BreakpointTick|Event(0x80)"},
	}
	for _, tt := range tests {
		if got := tt.e.String(); got != tt.want {
			t.Errorf("Event(%#x).String() = %q, want %q", uint8(tt.e), got, tt.want)
		}
	}
}

func TestRulerTicks(t *testing.T) {
	// The loop program passes $8002 every 21 Dots from Dot 33, so a
	// breakpoint there stops run control on Scanline 0 first.
	tests := []struct {
		name    string
		program []byte                                       // loop when nil
		actions func(r *debugger.RunControl, c *nes.Console) // what the user does, from power-on
		want    []debugger.Tick
	}{
		{
			name:    "nothing happened",
			actions: func(r *debugger.RunControl, c *nes.Console) { r.RunFrame(c) },
		},
		{
			name: "a breakpoint hit",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RunFrame(c)
			},
			want: []debugger.Tick{{Scanline: 0, Events: debugger.BreakpointTick}},
		},
		{
			name: "two hits on one Scanline share a tick",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RunFrame(c)
				r.Resume()
				r.RunFrame(c)
			},
			want: []debugger.Tick{{Scanline: 0, Events: debugger.BreakpointTick}},
		},
		{
			name:    "this Frame's NMI once the beam has reached it",
			program: nmiLoop,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				for c.PPU.Scanline <= nmiScanline {
					r.StepScanline(c)
				}
			},
			want: []debugger.Tick{{Scanline: nmiScanline, Events: debugger.NMITick}},
		},
		{
			// The step stops a few Dots into Frame 1, so the beam is at
			// Scanline 0 and everything below it is still Frame 0's.
			name:    "last Frame's NMI below the beam",
			program: nmiLoop,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepScanline(c) // the program turns the NMI on in its first two instructions
				r.StepFrame(c)
			},
			want: []debugger.Tick{{Scanline: nmiScanline, Events: debugger.NMITick}},
		},
		{
			name: "last Frame's tick clears once the beam reaches its Scanline",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RunFrame(c)
				r.RemoveBreakpoint(0x8002)
				r.StepFrame(c) // a few Dots into Frame 1's Scanline 0
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newConsole(t, tt.program)
			var r debugger.RunControl
			tt.actions(&r, c)

			if got := r.Ruler().Ticks(c.PPU.Scanline); !slices.Equal(got, tt.want) {
				t.Errorf("Ticks(%d) = %v, want %v", c.PPU.Scanline, got, tt.want)
			}
		})
	}
}
