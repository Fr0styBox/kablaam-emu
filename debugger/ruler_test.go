package debugger_test

import (
	"image"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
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
		{debugger.RegisterWriteTick | debugger.SpriteZeroHitTick, "RegisterWriteTick|SpriteZeroHitTick"},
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
			want: []debugger.Tick{
				{Scanline: 0, Events: debugger.RegisterWriteTick, Writes: debugger.RegisterWrites{ppu.CtrlRegister: 1}}, // the program's STA $2000
				{Scanline: nmiScanline, Events: debugger.NMITick},
			},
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
			name:    "register writes on one Scanline share a tick that counts them",
			program: registerWrites,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				for range 4 {
					r.StepInstruction(c)
				}
			},
			want: []debugger.Tick{{
				Scanline: 0,
				Events:   debugger.RegisterWriteTick,
				// An array literal can key its elements by index too.
				Writes: debugger.RegisterWrites{ppu.MaskRegister: 2, ppu.ScrollRegister: 1},
			}},
		},
		{
			// The step ends several Scanlines on, after the DMA's stall,
			// but the writes take effect where the instruction started.
			name:    "an OAM DMA is 256 writes to OAMDATA",
			program: oamDMA,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepInstruction(c)
				r.StepInstruction(c)
			},
			want: []debugger.Tick{{Scanline: 0, Events: debugger.RegisterWriteTick, Writes: debugger.RegisterWrites{ppu.OAMDataRegister: 256}}},
		},
		{
			// A PPU replaced, as by loading a Save state, comes without
			// the observer, which is wiring (ADR 0009).
			name:    "writes still tick once the PPU has lost its observer",
			program: registerWrites,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepInstruction(c)
				c.PPU.Observe(nil)
				r.StepInstruction(c)
			},
			want: []debugger.Tick{{Scanline: 0, Events: debugger.RegisterWriteTick, Writes: debugger.RegisterWrites{ppu.MaskRegister: 1}}},
		},
		{
			// A loaded Save state can put the PPU in another Frame
			// between Steps; the next Step's writes are that Frame's.
			name:    "writes tick in the Frame the PPU was moved to",
			program: registerWrites,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepInstruction(c)
				c.PPU.Frame += 5
				r.StepInstruction(c)
			},
			want: []debugger.Tick{{Scanline: 0, Events: debugger.RegisterWriteTick, Writes: debugger.RegisterWrites{ppu.MaskRegister: 1}}},
		},
		{
			// The flag stays set for the rest of the Frame, but only the
			// Scanline it was first seen on ticks.
			name: "a sprite 0 hit",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				setUpSpriteZeroHit(c)
				r.RunFrame(c) // Frame 0, ending a few Dots into Frame 1's Scanline 0
			},
			want: []debugger.Tick{{Scanline: spriteZeroY + 1, Events: debugger.SpriteZeroHitTick}},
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

// spriteZeroY is where setUpSpriteZeroHit puts sprite 0. The PPU draws a
// sprite from Scanline Y+1.
const spriteZeroY = 50

// setUpSpriteZeroHit makes c's PPU find a sprite 0 hit on the first
// Scanline sprite 0 is drawn on, Scanline spriteZeroY+1: every background
// pixel is opaque and sprite 0 is opaque too. The flag then stays set until
// the pre-render Scanline.
func setUpSpriteZeroHit(c *nes.Console) {
	const (
		opaque       = 0x01 // a tile with every pixel colour 1
		maskRendered = 0x1E // background and sprites on, left column shown
	)
	// The cartridge has CHR RAM, written through $2006 and $2007: the
	// tile's first bit plane all set, its second all clear.
	c.PPU.WriteRegister(ppu.AddressRegister, 0x00)
	c.PPU.WriteRegister(ppu.AddressRegister, opaque*16)
	for _, row := range [16]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF} {
		c.PPU.WriteRegister(ppu.DataRegister, row)
	}
	for i := range c.PPU.Nametables {
		c.PPU.Nametables[i] = opaque
	}
	copy(c.PPU.OAM[:], []byte{spriteZeroY, opaque, 0x00, 100})
	c.PPU.Mask = maskRendered
}
