package frontend_test

import (
	"image"
	"io"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The plate over the picture that says what went wrong (docs/design/ui.md,
// 4.11). Nothing here reads the GPU.

const stoppedText = "The game stopped: it used an instruction this emulator doesn't run (opcode $02 at $8001)."

// newStoppedPlayer is a player at a game stopped on an unknown opcode.
func newStoppedPlayer(t *testing.T) *stripPlayer {
	t.Helper()
	g := frontend.NewGame(nromFile(unknownOpcode))
	w := &fakeWindow{}
	g.SetWindow(w)
	return newStripPlayer(t, g, w)
}

// clickPlate clicks the plate's button with label.
func clickPlate(p *stripPlayer, label string) {
	p.t.Helper()
	for _, c := range p.g.PlateControls() {
		if c.Label == label {
			p.move(middle(c.Rect))
			p.do(widget.Input{Click: true, Held: true})
			return
		}
	}
	p.t.Fatalf("no plate button %q among %q", label, plateLabels(p.g))
}

func TestStoppedGameShowsItsPlate(t *testing.T) {
	p := newStoppedPlayer(t)
	if got := p.g.PlateText(); got != stoppedText {
		t.Errorf("the plate says %q, want %q", got, stoppedText)
	}
	if got, want := plateLabels(p.g), "Reset, Choose a ROM, Open the Debugger"; got != want {
		t.Errorf("the plate's buttons = %s, want %s", got, want)
	}
	for _, c := range p.g.PlateControls() {
		if !c.Enabled {
			t.Errorf("%s is dim, want it to work", c.Label)
		}
	}
	if got := p.g.PlateNote(); got != "" {
		t.Errorf("the plate's note = %q, want none", got)
	}

	// The Debugger's own message says it there (4.11).
	p.g.ToggleDebugger()
	p.still(1)
	if got := p.g.PlateText(); got != "" {
		t.Errorf("with the trays out the plate says %q, want none", got)
	}
}

func TestStoppedPlateButtons(t *testing.T) {
	t.Run("Reset runs again", func(t *testing.T) {
		p := newStoppedPlayer(t)
		clickPlate(p, "Reset")
		if got := p.g.RunControl().State(); got != debugger.Running {
			t.Errorf("State() = %v, want Running", got)
		}
		if got := p.g.PlateText(); got != "" {
			t.Errorf("the plate says %q, want it gone", got)
		}
	})
	t.Run("Choose a ROM opens the browser", func(t *testing.T) {
		p := newStoppedPlayer(t)
		p.g.ROMFolder = romFolder(t)
		clickPlate(p, "Choose a ROM")
		if !p.g.BrowserOpen() {
			t.Error("the ROM browser didn't open")
		}
	})
	t.Run("Open the Debugger opens it", func(t *testing.T) {
		p := newStoppedPlayer(t)
		clickPlate(p, "Open the Debugger")
		p.still(traySlideTicks)
		if got := sideTrayOut(p.g); got != 400 {
			t.Errorf("the right tray is %d pixels out, want 400", got)
		}
	})
}

func TestStoppedPlateSaysWhyAButtonIsDim(t *testing.T) {
	t.Run("while a Replay records", func(t *testing.T) {
		g := frontend.NewGame(nromFile(unknownOpcode))
		w := &fakeWindow{}
		g.SetWindow(w)
		g.SetLog(io.Discard)
		if err := g.StartRecording(filepath.Join(t.TempDir(), "out.replay")); err != nil {
			t.Fatalf("StartRecording: %v", err)
		}
		p := newStripPlayer(t, g, w)
		for _, c := range p.g.PlateControls() {
			if c.Enabled {
				t.Errorf("%s works, want it dim: a Replay can't reproduce it", c.Label)
			}
		}
		want := "Reset: a Replay is recording, and can't reproduce it. F7 stops the recording."
		if got := p.g.PlateNote(); got != want {
			t.Errorf("the plate's note = %q, want %q", got, want)
		}
	})
	t.Run("while a Replay plays", func(t *testing.T) {
		g := frontend.NewGame(nromFile(unknownOpcode))
		w := &fakeWindow{}
		g.SetWindow(w)
		r := &replay.Replay{ROMHash: "x", Presses: []replay.Press{{Frame: 90, Kind: replay.Checkpoint, Label: "final"}}}
		if err := g.Play("a.replay", "x", r); err != nil {
			t.Fatalf("Play: %v", err)
		}
		p := newStripPlayer(t, g, w)
		if cs := p.g.PlateControls(); len(cs) != 3 || cs[0].Enabled || !cs[1].Enabled || !cs[2].Enabled {
			t.Errorf("PlateControls() = %+v, want only Reset dim", cs)
		}
		want := "Reset: a Replay is playing, and a reset would desync it."
		if got := p.g.PlateNote(); got != want {
			t.Errorf("the plate's note = %q, want %q", got, want)
		}
	})
}

func TestLaunchingABadROMShowsItsPlate(t *testing.T) {
	g, w := newIdleGame()
	g.Launch("bad.nes", badROM)
	p := newStripPlayer(t, g, w)
	for _, view := range []string{"in the Console view", "in the Debugger view"} {
		if got := g.PlateText(); got != badROMText {
			t.Errorf("%s the plate says %q, want %q", view, got, badROMText)
		}
		// There is nothing behind it to close it for.
		if got := plateLabels(g); got != "Choose a ROM" {
			t.Errorf("%s its buttons = %s, want only Choose a ROM", view, got)
		}
		openDropTrays(p)
	}
}

func TestNoPlateWithNothingWrong(t *testing.T) {
	for _, running := range []bool{false, true} {
		p := newDropPlayer(t, running)
		p.still(5)
		if got := p.g.PlateText(); got != "" {
			t.Errorf("running = %t: the plate says %q, want none", running, got)
		}
	}
}

func TestPlateIsAtTheTopOfThePicture(t *testing.T) {
	for _, window := range []image.Point{{X: 1568, Y: 994}, {X: 1920, Y: 1080}, {X: 640, Y: 480}, {X: 256, Y: 240}, {X: 256, Y: 900}, {X: 1600, Y: 240}} {
		t.Run(window.String(), func(t *testing.T) {
			p := newStoppedPlayer(t)
			tickAt(t, p.g, window, 1)
			picture, plate := p.g.View().Picture, p.g.PlateRect()
			if !plate.In(picture) {
				t.Errorf("the plate %v runs off the picture %v", plate, picture)
			}
			if above, below := plate.Min.Y-picture.Min.Y, picture.Max.Y-plate.Max.Y; above > below {
				t.Errorf("the plate %v is %d px from the top of %v and %d from its foot, want it nearer the top", plate, above, picture, below)
			}
			cs := p.g.PlateControls()
			for i, c := range cs {
				if c.Rect.Empty() || !c.Rect.In(plate) {
					t.Errorf("%s at %v is off the plate %v", c.Label, c.Rect, plate)
				}
				if i > 0 && c.Rect.Min.X < cs[i-1].Rect.Max.X {
					t.Errorf("%s at %v lands on %s", c.Label, c.Rect, cs[i-1].Label)
				}
			}
		})
	}
}

func TestDebuggersChooseAROMOpensTheBrowser(t *testing.T) {
	p := newStoppedPlayer(t)
	p.g.ROMFolder = romFolder(t)
	openDropTrays(p)
	p.g.DebuggerChooseROM()
	if !p.g.BrowserOpen() {
		t.Error("the ROM browser didn't open")
	}
}
