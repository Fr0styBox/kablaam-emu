package frontend_test

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// The Debugger's trays are opened and shut by F1 over 18 ticks (0.3 s at
// 60 Hz), the last 18 of the case opening's 24 (caseopens_test.go).
// view_test.go checks where they go.
const (
	startWidth, startHeight = 1568, 994 // the window's size as it opens
	traySlideTicks          = 18
	rulerFadeTicks          = 6 // 100 ms, once the trays are at rest
)

// fakeWindow stands in for the OS window, so the tests can see what the
// Frontend does to it.
type fakeWindow struct {
	title         string
	fullscreen    bool
	pointerHidden bool
}

func (w *fakeWindow) SetTitle(title string)         { w.title = title }
func (w *fakeWindow) IsFullscreen() bool            { return w.fullscreen }
func (w *fakeWindow) SetFullscreen(fullscreen bool) { w.fullscreen = fullscreen }
func (w *fakeWindow) SetPointerHidden(hide bool)    { w.pointerHidden = hide }

// newTrayGame returns a Game whose window is a fakeWindow.
func newTrayGame(t *testing.T) (*frontend.Game, *fakeWindow) {
	t.Helper()
	g := frontend.NewGame(nromFile(loopForever))
	w := &fakeWindow{}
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

// tickAt runs n ticks of g in a window of the given size, asking for the
// Layout before each, as Ebitengine does.
func tickAt(t *testing.T, g *frontend.Game, window image.Point, n int) {
	t.Helper()
	for range n {
		g.Layout(window.X, window.Y)
		tick(t, g, 1)
	}
}

// sideTrayOut returns how many pixels of the right tray are on the screen.
func sideTrayOut(g *frontend.Game) int {
	v := g.View()
	return v.Screen.X - v.Trays.Right.Min.X
}

func TestTraysStartShut(t *testing.T) {
	g, _ := newTrayGame(t)
	tick(t, g, 3)

	if got := sideTrayOut(g); got != 0 {
		t.Errorf("the right tray is %d pixels out, want 0", got)
	}
}

func TestTraysSlideOpenOverEighteenTicks(t *testing.T) {
	g, _ := newTrayGame(t)
	g.ToggleDebugger()

	tick(t, g, caseTraysStartTick)
	if got := sideTrayOut(g); got != 0 {
		t.Errorf("after %d ticks the right tray is %d pixels out, want 0: the TV lifts first", caseTraysStartTick, got)
	}
	tick(t, g, traySlideTicks-1)
	if got := sideTrayOut(g); got >= 400 {
		t.Errorf("%d ticks on the right tray is %d pixels out, want less than 400: still opening", traySlideTicks-1, got)
	}
	tick(t, g, 1)
	if got := sideTrayOut(g); got != 400 {
		t.Errorf("%d ticks on the right tray is %d pixels out, want 400", traySlideTicks, got)
	}
	tick(t, g, 5)
	if got := sideTrayOut(g); got != 400 {
		t.Errorf("once open the right tray is %d pixels out, want it to stay 400", got)
	}
}

func TestTraysEaseInAndOut(t *testing.T) {
	g, _ := newTrayGame(t)
	g.ToggleDebugger()
	tick(t, g, caseTraysStartTick)

	// A linear slide moves each side tray 400/18, about 22 pixels, a tick.
	// An S-curve starts slower than that...
	tick(t, g, 1)
	if got := sideTrayOut(g); got <= 0 || got >= 22 {
		t.Errorf("after 1 tick the right tray is %d pixels out, want between 0 and 22: a slow start", got)
	}
	// ...is symmetric, so halfway through it is halfway out...
	tick(t, g, traySlideTicks/2-1)
	if got := sideTrayOut(g); got != 200 {
		t.Errorf("halfway the right tray is %d pixels out, want 200", got)
	}
	// ...and finishes as slowly as it started.
	tick(t, g, traySlideTicks/2-1)
	if left := 400 - sideTrayOut(g); left <= 0 || left >= 22 {
		t.Errorf("1 tick from open the right tray has %d pixels to go, want between 0 and 22: a slow finish", left)
	}
}

func TestTraysReverseMidSlide(t *testing.T) {
	// Shutting the trays partway open slides them back from where they are.
	g, _ := newTrayGame(t)
	g.ToggleDebugger()
	tick(t, g, 15)
	g.ToggleDebugger()
	tick(t, g, 3)

	want, _ := newTrayGame(t)
	want.ToggleDebugger()
	tick(t, want, 12)
	if g.View() != want.View() {
		t.Errorf("15 ticks open then 3 shut: View() = %+v, want %+v, as after 12 ticks open", g.View(), want.View())
	}

	tick(t, g, 12)
	if got := sideTrayOut(g); got != 0 {
		t.Errorf("once shut the right tray is %d pixels out, want 0", got)
	}
}

func TestTheScreenIsTheWindowsSizeThroughout(t *testing.T) {
	// The window divides itself: the screen stays the size the player made
	// the window, whatever the trays do, so nothing is scaled.
	g, _ := newTrayGame(t)
	window := image.Pt(1920, 1009)
	check := func(when string) {
		t.Helper()
		if w, h := g.Layout(window.X, window.Y); image.Pt(w, h) != window {
			t.Fatalf("%s: Layout(%v) = %d, %d, want the window's own size", when, window, w, h)
		}
	}
	check("shut")
	for range 2 { // open, then shut
		g.ToggleDebugger()
		for range caseOpenTicks {
			check("sliding")
			tick(t, g, 1)
		}
	}
	check("shut again")
}

func TestResizingRefitsAtOnce(t *testing.T) {
	g, _ := newTrayGame(t)
	g.ToggleDebugger()
	tickAt(t, g, image.Pt(startWidth, startHeight), caseOpenTicks)
	if got := g.View().Trays.Scale; got != 3 {
		t.Fatalf("Trays.Scale = %d, want 3 in the window it starts at", got)
	}

	tickAt(t, g, image.Pt(startWidth, 800), 1)
	v := g.View()
	if want := image.Rect(400, 23, 912, 503); v.Picture != want || v.Trays.Scale != 2 {
		t.Errorf("a tick after shrinking: Picture = %v at %dx, want %v at 2x", v.Picture, v.Trays.Scale, want)
	}
}

func TestASmallWindowEnlargesItsScreenBeforeTheTraysMove(t *testing.T) {
	// The trays need 1568 pixels across. The screen grows to that when the
	// trays start out, and holds until they are in, so the picture never
	// jumps partway. While the TV lifts there are none, and the screen is the
	// window's size: drawn on a larger one and shrunk, its scanlines would be
	// too fine.
	g, _ := newTrayGame(t)
	window := image.Pt(784, 720)
	tickAt(t, g, window, 1)
	if got := g.View().Screen; got != window {
		t.Fatalf("shut: Screen = %v, want the window's %v", got, window)
	}

	g.ToggleDebugger()
	check := func(when string, want image.Point) {
		t.Helper()
		tickAt(t, g, window, 1)
		if got := g.View().Screen; got != want {
			t.Fatalf("%s: Screen = %v, want %v", when, got, want)
		}
	}
	large := image.Pt(1568, 1440)
	for range caseTraysStartTick {
		check("the TV lifting", window)
	}
	for range traySlideTicks {
		check("the trays coming out", large)
	}
	g.ToggleDebugger()
	for range traySlideTicks {
		check("the trays going in", large)
	}
	// The screen is still the large one, but the picture is where it was.
	if got, want := g.View().Picture, image.Rect(229, 276, 1237, 1038); got != want {
		t.Errorf("the trays just in: Picture = %v, want %v", got, want)
	}
	for range caseTraysStartTick {
		check("the TV settling back", window)
	}
	if !g.ConsoleShows() {
		t.Error("shut again: ConsoleShows() = false, want true")
	}
}

func TestTheSlideWaitsForASmallWindowsScreen(t *testing.T) {
	// Catching up, Ebitengine runs several ticks after one Layout. The trays
	// can't start out until a Layout has made the screen large enough.
	g, _ := newTrayGame(t)
	window := image.Pt(784, 720)
	tickAt(t, g, window, 1)
	shut := g.View()

	g.ToggleDebugger()
	tick(t, g, caseTraysStartTick+4)
	if got := g.View(); got != shut {
		t.Errorf("4 ticks past their start with no Layout: View() = %+v, want it as shut, %+v", got, shut)
	}
	tickAt(t, g, window, traySlideTicks)
	if got := sideTrayOut(g); got != 400 {
		t.Errorf("%d ticks after a Layout the right tray is %d pixels out, want 400", traySlideTicks, got)
	}
}

func TestAltEnterTogglesFullscreen(t *testing.T) {
	tests := []struct {
		name          string
		pressed, held []ebiten.Key
		want          bool
	}{
		{"Alt+Enter", []ebiten.Key{ebiten.KeyEnter}, []ebiten.Key{ebiten.KeyAlt, ebiten.KeyEnter}, true},
		{"Alt and the keypad's Enter", []ebiten.Key{ebiten.KeyNumpadEnter}, []ebiten.Key{ebiten.KeyAlt, ebiten.KeyNumpadEnter}, true},
		{"Enter alone", []ebiten.Key{ebiten.KeyEnter}, []ebiten.Key{ebiten.KeyEnter}, false},
		{"both still held, a tick later", nil, []ebiten.Key{ebiten.KeyAlt, ebiten.KeyEnter}, false},
		{"F11, which steps a Scanline", []ebiten.Key{ebiten.KeyF11}, []ebiten.Key{ebiten.KeyF11}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w := newTrayGame(t)
			g.FullscreenKeys(heldKeys(tt.pressed...), heldKeys(tt.held...))
			if w.fullscreen != tt.want {
				t.Fatalf("fullscreen = %t, want %t", w.fullscreen, tt.want)
			}
			g.FullscreenKeys(heldKeys(tt.pressed...), heldKeys(tt.held...))
			if w.fullscreen {
				t.Error("fullscreen after the same again = true, want false")
			}
		})
	}
}

func TestAltEnterIsNotTheDebuggersEnter(t *testing.T) {
	// Enter runs a paused Console, or presses the focused control.
	enter := heldKeys(ebiten.KeyEnter)
	if !frontend.EnterKey(enter, heldKeys(ebiten.KeyEnter)) {
		t.Error("Enter alone: EnterKey() = false, want true")
	}
	if frontend.EnterKey(enter, heldKeys(ebiten.KeyAlt, ebiten.KeyEnter)) {
		t.Error("Alt+Enter: EnterKey() = true, want false")
	}
}
