package frontend_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// shotTick runs n of the Shot's ticks, failing the test on an error.
func shotTick(t *testing.T, s *frontend.Shot, n int) {
	t.Helper()
	for range n {
		if err := s.Update(); err != nil {
			t.Fatalf("Update() = %v, want nil", err)
		}
	}
}

func TestShotRunsToItsFrameAndStops(t *testing.T) {
	var out bytes.Buffer
	s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 3, Out: &out}

	shotTick(t, s, 2)
	if s.Ready() {
		t.Errorf("Ready() after Frame 2 = true, want false until Frame 3")
	}
	shotTick(t, s, 1)
	if !s.Ready() {
		t.Errorf("Ready() after Frame 3 = false, want true")
	}
	shotTick(t, s, 5)
	if got := s.Game.Console.PPU.Frame; got != 3 {
		t.Errorf("PPU.Frame after 8 ticks = %d, want it held at 3", got)
	}
}

func TestShotWaitsForTheTraysToOpen(t *testing.T) {
	// The trays take 18 ticks to slide open, longer than the 2 Frames, so
	// the Shot waits for them with emulation paused at Frame 2.
	g, _ := newTrayGame(t, 500, 100)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 2, Debugger: true, Out: &out}

	shotTick(t, s, traySlideTicks-1)
	if s.Ready() {
		t.Errorf("Ready() a tick before the trays open = true, want false while they slide")
	}
	for i := 0; !s.Ready(); i++ {
		if i == 60 {
			t.Fatalf("Ready() still false a second after the trays opened")
		}
		shotTick(t, s, 1)
	}
	if got := g.RulerAlpha(); got != 1 {
		t.Errorf("RulerAlpha() once Ready = %v, want 1, the raster ruler all the way faded in", got)
	}
	if got, want := layoutWidth(s), openWidth; got != want {
		t.Errorf("Layout width = %d, want %d, the trays all the way open", got, want)
	}
	if got := g.Console.PPU.Frame; got != 2 {
		t.Errorf("PPU.Frame = %d, want it held at 2", got)
	}
}

func TestShotCapturesAnErrorBeforeItsFrame(t *testing.T) {
	// Emulation that can't reach the Frame shows its error, so the Shot
	// captures that instead of waiting for good.
	tests := []struct {
		name string
		rom  []byte
	}{
		{"ROM that doesn't load", []byte("not an iNES file, but longer than its header")},
		{"CPU stopped by an unknown opcode", nromFile(unknownOpcode)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			s := &frontend.Shot{Game: frontend.NewGame(tt.rom), Frame: 60, Out: &out}

			shotTick(t, s, 1)
			if !s.Ready() {
				t.Errorf("Ready() = false, want true once emulation can't run")
			}
		})
	}
}

func TestShotWritesThePNGAndCloses(t *testing.T) {
	var out bytes.Buffer
	s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 1, Out: &out}
	shotTick(t, s, 1)

	screen := image.NewRGBA(image.Rect(0, 0, 4, 2))
	screen.SetRGBA(3, 1, color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xFF})
	s.SetScreen(screen)
	if err := s.Update(); !errors.Is(err, ebiten.Termination) {
		t.Fatalf("Update() after the capture = %v, want ebiten.Termination, which closes the window", err)
	}

	got, err := png.Decode(&out)
	if err != nil {
		t.Fatalf("decoding Out: %v", err)
	}
	if got.Bounds() != screen.Bounds() {
		t.Errorf("PNG bounds = %v, want the screen's %v", got.Bounds(), screen.Bounds())
	}
	if px, want := color.RGBAModel.Convert(got.At(3, 1)), screen.RGBAAt(3, 1); px != want {
		t.Errorf("PNG at (3, 1) = %v, want the screen's %v", px, want)
	}
}

func TestShotReportsAFailedWrite(t *testing.T) {
	s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 1, Out: failingWriter{}}
	shotTick(t, s, 1)

	s.SetScreen(image.NewRGBA(image.Rect(0, 0, 4, 2)))
	err := s.Update()
	if !errors.Is(err, errDiskFull) {
		t.Errorf("Update() = %v, want one wrapping the write's error", err)
	}
}

// errDiskFull is failingWriter's error.
var errDiskFull = errors.New("disk full")

// failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

// layoutWidth is the width of the screen the Shot shows.
func layoutWidth(s *frontend.Shot) int {
	w, _ := s.Layout(1, 1)
	return w
}
