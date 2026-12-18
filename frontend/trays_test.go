package frontend_test

import (
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
)

// The Debugger's trays: 400 pixels on each side of the 768x720 picture and
// 274 below it, opened and shut by F1 over 18 ticks (0.3 s at 60 Hz).
const (
	closedWidth, closedHeight = 768, 720
	openWidth, openHeight     = 400 + 768 + 400, 720 + 274
	traySlideTicks            = 18
	rulerFadeTicks            = 6 // 100 ms, once the trays are at rest
)

// fakeWindow stands in for the OS window, so the tests can see where the
// Frontend moves it and how big it makes it.
type fakeWindow struct {
	x, y          int
	width, height int
	title         string
}

func (w *fakeWindow) Position() (int, int)      { return w.x, w.y }
func (w *fakeWindow) SetPosition(x, y int)      { w.x, w.y = x, y }
func (w *fakeWindow) SetSize(width, height int) { w.width, w.height = width, height }
func (w *fakeWindow) SetTitle(title string)     { w.title = title }

// newTrayGame returns a Game whose window is a fakeWindow at x, y, at the
// size the window opens at.
func newTrayGame(t *testing.T, x, y int) (*frontend.Game, *fakeWindow) {
	t.Helper()
	g := frontend.NewGame(nromFile(loopForever))
	w := &fakeWindow{x: x, y: y, width: closedWidth, height: closedHeight}
	g.SetWindow(w)
	return g, w
}

// tick runs n ticks of g.
func tick(t *testing.T, g *frontend.Game, n int) {
	t.Helper()
	for i := range n {
		if err := g.Update(); err != nil {
			t.Fatalf("tick %d: Update() = %v, want nil", i+1, err)
		}
	}
}

// layout returns g's canvas size. Its arguments are the window's outside
// size, which Layout ignores: the Frontend picks the canvas itself.
func layout(g *frontend.Game) (int, int) { return g.Layout(1, 1) }

func TestTraysStartShut(t *testing.T) {
	g, _ := newTrayGame(t, 500, 100)
	tick(t, g, 3)

	if w, h := layout(g); w != closedWidth || h != closedHeight {
		t.Errorf("Layout() = %d, %d, want %d, %d: the picture alone", w, h, closedWidth, closedHeight)
	}
}

func TestTraysSlideOpenOverEighteenTicks(t *testing.T) {
	g, _ := newTrayGame(t, 500, 100)
	g.ToggleDebugger()

	tick(t, g, traySlideTicks-1)
	if w, h := layout(g); w >= openWidth || h >= openHeight {
		t.Errorf("after %d ticks Layout() = %d, %d, want less than %d, %d: still opening",
			traySlideTicks-1, w, h, openWidth, openHeight)
	}

	tick(t, g, 1)
	if w, h := layout(g); w != openWidth || h != openHeight {
		t.Errorf("after %d ticks Layout() = %d, %d, want %d, %d", traySlideTicks, w, h, openWidth, openHeight)
	}

	tick(t, g, 5)
	if w, h := layout(g); w != openWidth || h != openHeight {
		t.Errorf("once open Layout() = %d, %d, want it to stay %d, %d", w, h, openWidth, openHeight)
	}
}

func TestTraysEaseInAndOut(t *testing.T) {
	g, _ := newTrayGame(t, 500, 100)
	g.ToggleDebugger()

	// A linear slide moves each side tray 400/18, about 22 pixels, a tick.
	// An S-curve starts slower than that...
	tick(t, g, 1)
	w, _ := layout(g)
	if side := (w - closedWidth) / 2; side <= 0 || side >= 22 {
		t.Errorf("after 1 tick each side tray is %d pixels out, want between 0 and 22: a slow start", side)
	}

	// ...is symmetric, so halfway through it is halfway out...
	tick(t, g, traySlideTicks/2-1)
	if w, h := layout(g); w != closedWidth+400 || h != closedHeight+137 {
		t.Errorf("halfway Layout() = %d, %d, want %d, %d: each tray half out",
			w, h, closedWidth+400, closedHeight+137)
	}

	// ...and finishes as slowly as it started.
	tick(t, g, traySlideTicks/2-1)
	w, _ = layout(g)
	if left := openWidth - w; left/2 <= 0 || left/2 >= 22 {
		t.Errorf("1 tick from open each side tray has %d pixels to go, want between 0 and 22: a slow finish", left/2)
	}
}

func TestTraysReverseMidSlide(t *testing.T) {
	// Shutting the trays partway open slides them back from where they are.
	g, _ := newTrayGame(t, 500, 100)
	g.ToggleDebugger()
	tick(t, g, 9)
	g.ToggleDebugger()
	tick(t, g, 3)

	want, _ := newTrayGame(t, 500, 100)
	want.ToggleDebugger()
	tick(t, want, 6)

	gotW, gotH := layout(g)
	wantW, wantH := layout(want)
	if gotW != wantW || gotH != wantH {
		t.Errorf("9 ticks open then 3 shut: Layout() = %d, %d, want %d, %d, as after 6 ticks open",
			gotW, gotH, wantW, wantH)
	}

	tick(t, g, 6)
	if w, h := layout(g); w != closedWidth || h != closedHeight {
		t.Errorf("once shut Layout() = %d, %d, want %d, %d", w, h, closedWidth, closedHeight)
	}
}

func TestWindowGrowsAroundThePicture(t *testing.T) {
	tests := []struct {
		name      string
		x         int // where the window starts, with the trays shut
		wantOpenX int
	}{
		// The window moves left by the left tray's width, so the picture
		// stays where it was on screen.
		{"room to the left", 500, 100},
		// It can't move past the screen's left edge, so the picture moves
		// right as far as it must.
		{"at the screen's left edge", 150, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w := newTrayGame(t, tt.x, 100)

			g.ToggleDebugger()
			tick(t, g, traySlideTicks)
			if *w != (fakeWindow{x: tt.wantOpenX, y: 100, width: openWidth, height: openHeight}) {
				t.Errorf("open: window %+v, want at %d, 100 sized %d x %d",
					*w, tt.wantOpenX, openWidth, openHeight)
			}

			// Shutting the trays puts the window back where it was.
			g.ToggleDebugger()
			tick(t, g, traySlideTicks)
			if *w != (fakeWindow{x: tt.x, y: 100, width: closedWidth, height: closedHeight}) {
				t.Errorf("shut again: window %+v, want at %d, 100 sized %d x %d",
					*w, tt.x, closedWidth, closedHeight)
			}
		})
	}
}

func TestWindowFollowsTheTraysEachTick(t *testing.T) {
	// Mid-slide the window is as big as the canvas, so nothing is scaled.
	g, w := newTrayGame(t, 500, 100)
	g.ToggleDebugger()
	tick(t, g, 7)

	cw, ch := layout(g)
	if w.width != cw || w.height != ch {
		t.Errorf("window %d x %d, want the canvas size %d x %d", w.width, w.height, cw, ch)
	}
	if side := (cw - closedWidth) / 2; w.x != 500-side {
		t.Errorf("window x = %d, want %d: moved left by the left tray's %d pixels", w.x, 500-side, side)
	}
}

func TestCanvasPoint(t *testing.T) {
	// The screen shows the canvas from the left tray's edge, as far as it
	// is out: with the trays open the two match, and shut, the screen's
	// left edge is the picture's, a side tray's width into the canvas.
	tests := []struct {
		name   string
		open   bool
		screen image.Point
		want   image.Point
	}{
		{"open, top-left", true, image.Pt(0, 0), image.Pt(0, 0)},
		{"open, in the left tray", true, image.Pt(120, 300), image.Pt(120, 300)},
		{"shut, top-left", false, image.Pt(0, 0), image.Pt(debugger.SideTrayWidth, 0)},
		{"shut, in the picture", false, image.Pt(100, 50), image.Pt(debugger.SideTrayWidth+100, 50)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTrayGame(t, 0, 0)
			if tc.open {
				g.ToggleDebugger()
				tick(t, g, traySlideTicks)
			}
			if got := g.CanvasPoint(tc.screen); got != tc.want {
				t.Errorf("CanvasPoint(%v) = %v, want %v", tc.screen, got, tc.want)
			}
		})
	}
}
