package debugger_test

import (
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The NMI rises as vblank starts, at Scanline 241 Dot 1.
const nmiScanline = 241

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
