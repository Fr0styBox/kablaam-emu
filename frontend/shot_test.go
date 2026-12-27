package frontend_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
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

// ticksPerSecond is how many ticks Ebitengine runs a second.
const ticksPerSecond = 60

// tickUntilReady runs the Shot's ticks until it is Ready, failing the test
// if a second's worth of ticks doesn't get there.
func tickUntilReady(t *testing.T, s *frontend.Shot) {
	t.Helper()
	for i := 0; !s.Ready(); i++ {
		if i == ticksPerSecond {
			t.Fatalf("Ready() still false after %d more ticks, a second", ticksPerSecond)
		}
		shotTick(t, s, 1)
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
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 2, Debugger: true, Out: &out}

	shotTick(t, s, traySlideTicks-1)
	if s.Ready() {
		t.Errorf("Ready() a tick before the trays open = true, want false while they slide")
	}
	tickUntilReady(t, s)
	if got := g.RulerAlpha(); got != 1 {
		t.Errorf("RulerAlpha() once Ready = %v, want 1, the raster ruler all the way faded in", got)
	}
	if got := sideTrayOut(g); got != 400 {
		t.Errorf("the right tray is %d pixels out, want 400, all the way open", got)
	}
	if got := g.Console.PPU.Frame; got != 2 {
		t.Errorf("PPU.Frame = %d, want it held at 2", got)
	}
}

func TestShotHasASizeOfItsOwn(t *testing.T) {
	// A Shot's picture doesn't depend on the screen it is taken on, so its
	// size never comes from the window's.
	tests := []struct {
		name     string
		size     image.Point // the Shot's Size
		debugger bool
		want     image.Point
	}{
		{"the Console view, as the window opens", image.Point{}, false, image.Pt(1568, 994)},
		{"the Debugger view, the same", image.Point{}, true, image.Pt(1568, 994)},
		{"a size asked for", image.Pt(1920, 1080), true, image.Pt(1920, 1080)},
		{"too small for the trays, as large as they need", image.Pt(784, 720), true, image.Pt(1568, 1440)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := newTrayGame(t)
			var out bytes.Buffer
			s := &frontend.Shot{Game: g, Frame: 1, Debugger: tt.debugger, Size: tt.size, Out: &out}
			for !s.Ready() {
				s.Layout(1234, 567) // the real window's size
				shotTick(t, s, 1)
			}
			if w, h := s.Layout(1234, 567); image.Pt(w, h) != tt.want {
				t.Errorf("Layout() = %d, %d, want %v", w, h, tt.want)
			}
			if got := g.View().Screen; got != tt.want {
				t.Errorf("the Game is laid out on %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShotHoldsTheShimmerAtItsFrame(t *testing.T) {
	// The shimmer moves by the tick, and ticks go by after the Frame is
	// reached, so a Shot's PNG would otherwise depend on when it was drawn.
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 3, Out: &out}
	tickUntilReady(t, s)

	for range 2 {
		if got := g.ShimmerTick(); got != 3 {
			t.Errorf("ShimmerTick() = %d, want 3, the Frame", got)
		}
		shotTick(t, s, 5)
	}
}

func TestShotTurnsOnItsGrid(t *testing.T) {
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 2, Debugger: true, Grid: debugger.GridTiles, Out: &out}

	tickUntilReady(t, s)
	if got := g.GridAlpha(); got != 1 {
		t.Errorf("GridAlpha() once Ready = %v, want 1, the grid on and faded in", got)
	}
}

func TestShotOpensTheInputTab(t *testing.T) {
	tests := []struct {
		name     string
		inputTab bool
	}{
		{"asked for", true},
		{"not asked for", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTrayGame(t)
			var out bytes.Buffer
			s := &frontend.Shot{Game: g, Frame: 2, Debugger: true, InputTab: tc.inputTab, Out: &out}

			tickUntilReady(t, s)

			if got := g.InputTabOpen(); got != tc.inputTab {
				t.Errorf("InputTabOpen() = %t, want %t", got, tc.inputTab)
			}
		})
	}
}

func TestShotOpensTheAudioTab(t *testing.T) {
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 2, Debugger: true, AudioTab: true, Out: &out}

	tickUntilReady(t, s)

	if !g.AudioTabOpen() {
		t.Error("AudioTabOpen() = false, want true")
	}
}

func TestShotPressesTabBeforeItsCapture(t *testing.T) {
	// Tab moves keyboard focus a control at a time, so the capture can
	// show the focus outline. Tab is pressed one tick at a time once the
	// trays are open, and the capture waits for the last press.
	const tabs = 2 * traySlideTicks
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 2, Debugger: true, Tabs: tabs, Out: &out}

	// The trays are open, and only the first few presses made.
	shotTick(t, s, traySlideTicks+1)
	if s.Ready() {
		t.Errorf("Ready() with Tab presses still to come = true, want false")
	}
	tickUntilReady(t, s)
	if got := g.TabsPending(); got != 0 {
		t.Errorf("TabsPending() once Ready = %d, want 0", got)
	}
}

func TestShotStopsAtABreakpointBeforeItsFrame(t *testing.T) {
	// The loop's JMP sits at $8000, so the breakpoint stops the first Frame
	// before it has run an instruction, long before Frame 60.
	const loopStart = 0x8000
	var out bytes.Buffer
	s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 60, Breakpoints: []uint16{loopStart}, Out: &out}

	shotTick(t, s, 1)
	if !s.Ready() {
		t.Fatalf("Ready() after a tick = false, want true once the breakpoint stops it")
	}
	run := s.Game.RunControl()
	if got := run.Reason(); got != debugger.PausedAtBreakpoint {
		t.Errorf("Reason() = %v, want %v", got, debugger.PausedAtBreakpoint)
	}
	if got := s.Game.Console.CPU.PC; got != loopStart {
		t.Errorf("CPU.PC = $%04X, want $%04X, the breakpoint", got, loopStart)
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

func TestShotCropsAndScales(t *testing.T) {
	// The screen is 4x2, black but for one marked pixel at (3, 1).
	marked := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xFF}
	black := color.RGBA{A: 0xFF}
	tests := []struct {
		name   string
		crop   image.Rectangle
		scale  int
		size   image.Point // the PNG's width and height
		marked []image.Point
		black  []image.Point
	}{
		{"neither, the whole screen", image.Rectangle{}, 0, image.Pt(4, 2),
			[]image.Point{{3, 1}}, []image.Point{{0, 0}, {2, 1}}},
		{"scale 1, the whole screen", image.Rectangle{}, 1, image.Pt(4, 2),
			[]image.Point{{3, 1}}, []image.Point{{0, 0}}},
		{"crop only, moved to the PNG's origin", image.Rect(2, 1, 4, 2), 0, image.Pt(2, 1),
			[]image.Point{{1, 0}}, []image.Point{{0, 0}}},
		{"scale only, each pixel a 3x3 block", image.Rectangle{}, 3, image.Pt(12, 6),
			[]image.Point{{9, 3}, {11, 5}}, []image.Point{{8, 3}, {9, 2}}},
		{"crop then scale", image.Rect(2, 0, 4, 2), 2, image.Pt(4, 4),
			[]image.Point{{2, 2}, {3, 3}}, []image.Point{{1, 1}, {2, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 1,
				Crop: tt.crop, Scale: tt.scale, Out: &out}
			shotTick(t, s, 1)
			screen := image.NewRGBA(image.Rect(0, 0, 4, 2))
			draw.Draw(screen, screen.Bounds(), image.NewUniform(black), image.Point{}, draw.Src)
			screen.SetRGBA(3, 1, marked)
			s.SetScreen(screen)
			if err := s.Update(); !errors.Is(err, ebiten.Termination) {
				t.Fatalf("Update() after the capture = %v, want ebiten.Termination", err)
			}

			got, err := png.Decode(&out)
			if err != nil {
				t.Fatalf("decoding Out: %v", err)
			}
			if want := (image.Rectangle{Max: tt.size}); got.Bounds() != want {
				t.Errorf("PNG bounds = %v, want %v", got.Bounds(), want)
			}
			for _, p := range tt.marked {
				if px := color.RGBAModel.Convert(got.At(p.X, p.Y)); px != marked {
					t.Errorf("PNG at %v = %v, want the marked %v", p, px, marked)
				}
			}
			for _, p := range tt.black {
				if px := color.RGBAModel.Convert(got.At(p.X, p.Y)); px != black {
					t.Errorf("PNG at %v = %v, want black", p, px)
				}
			}
		})
	}
}

func TestShotReportsACropOffTheScreen(t *testing.T) {
	tests := []struct {
		name string
		crop image.Rectangle
	}{
		{"past the right edge", image.Rect(2, 0, 5, 2)},
		{"past the bottom", image.Rect(0, 1, 4, 3)},
		{"wholly outside", image.Rect(10, 10, 12, 12)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			s := &frontend.Shot{Game: frontend.NewGame(nromFile(loopForever)), Frame: 1, Crop: tt.crop, Out: &out}
			shotTick(t, s, 1)
			s.SetScreen(image.NewRGBA(image.Rect(0, 0, 4, 2)))

			err := s.Update()
			if err == nil || errors.Is(err, ebiten.Termination) {
				t.Errorf("Update() = %v, want an error naming the crop", err)
			}
			if out.Len() != 0 {
				t.Errorf("Out has %d bytes, want none written", out.Len())
			}
		})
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
