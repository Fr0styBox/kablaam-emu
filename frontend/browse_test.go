package frontend_test

import (
	"bytes"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The ROM browser in the Game (docs/design/ui.md, 4.3). What the sheet itself
// does is tested in its own package, rombrowser.

// sheetDropTicks is how long the sheet takes to drop away: 120 ms.
const sheetDropTicks = 7

// romFolder is a folder with a ROM that runs, a.nes, and one that doesn't, b.nes.
func romFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	const flag6, mapper1 = 6, 1 << 4 // the header byte with the mapper's low nibble on top
	mmc1 := nromFile(loopForever)
	mmc1[flag6] = mapper1
	for name, rom := range map[string][]byte{"a.nes": nromFile(loopForever), "b.nes": mmc1} {
		if err := os.WriteFile(filepath.Join(dir, name), rom, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// keys runs a tick with ks pressed.
func (p *stripPlayer) keys(ks frontend.BrowseKeys) {
	p.t.Helper()
	p.g.SetBrowseKeys(ks)
	p.still(1)
	p.g.SetBrowseKeys(frontend.BrowseKeys{})
}

// settleSheet runs ticks until the sheet is at rest.
func (p *stripPlayer) settleSheet() {
	p.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !p.g.BrowserAtRest(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			p.t.Fatal("the sheet never settled")
		}
		p.still(1)
	}
}

// openSheet opens the sheet at a romFolder with Ctrl+O.
func (p *stripPlayer) openSheet() {
	p.t.Helper()
	p.g.ROMFolder = romFolder(p.t)
	p.keys(frontend.BrowseKeys{Open: true})
	p.settleSheet()
}

// powerOnSelected chooses the selected ROM, and runs ticks until it is taken.
func (p *stripPlayer) powerOnSelected() {
	p.t.Helper()
	p.do(widget.Input{Enter: true})
	for deadline := time.Now().Add(10 * time.Second); p.g.BrowserOpen(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			p.t.Fatal("the ROM was never taken")
		}
		p.still(1)
	}
}

func TestWaysToOpenTheBrowser(t *testing.T) {
	idle := func(t *testing.T) (*frontend.Game, *fakeWindow) { return newIdleGame() }
	inDebugger := func(t *testing.T) (*frontend.Game, *fakeWindow) {
		g, w := newTrayGame(t)
		g.ToggleDebugger()
		tick(t, g, caseOpenTicks)
		return g, w
	}
	recording := func(t *testing.T) (*frontend.Game, *fakeWindow) {
		g, w := newTrayGame(t)
		g.SetLog(io.Discard)
		if err := g.StartRecording(filepath.Join(t.TempDir(), "out.replay")); err != nil {
			t.Fatalf("StartRecording: %v", err)
		}
		return g, w
	}
	key := func(ks frontend.BrowseKeys) func(p *stripPlayer) {
		return func(p *stripPlayer) { p.keys(ks) }
	}
	button := func(p *stripPlayer) { p.click("Choose a ROM") }
	prompt := func(p *stripPlayer) {
		p.move(middle(p.g.PromptButton()))
		p.do(widget.Input{Click: true, Held: true})
	}
	tests := []struct {
		name string
		game func(t *testing.T) (*frontend.Game, *fakeWindow)
		do   func(p *stripPlayer)
		want bool
	}{
		{"Ctrl+O on the idle TV", idle, key(frontend.BrowseKeys{Open: true}), true},
		{"Ctrl+O while a game runs", newTrayGame, key(frontend.BrowseKeys{Open: true}), true},
		{"Ctrl+O in the Debugger", inDebugger, key(frontend.BrowseKeys{Open: true}), true},
		{"Ctrl+O while recording, which can't change ROM", recording, key(frontend.BrowseKeys{Open: true}), false},
		{"a gamepad's A on the idle TV", idle, key(frontend.BrowseKeys{Input: rombrowser.Input{Choose: true}}), true},
		{"a gamepad's Start on the idle TV", idle, key(frontend.BrowseKeys{PadStart: true}), true},
		{"a gamepad's A while a game runs, which is the game's", newTrayGame, key(frontend.BrowseKeys{Input: rombrowser.Input{Choose: true}}), false},
		{"the strip's button", newTrayGame, button, true},
		{"the prompt's button", idle, prompt, true},
		{"a gamepad's A in the Debugger with no ROM", openCaseWithNoROM, key(frontend.BrowseKeys{Input: rombrowser.Input{Choose: true}}), true},
		{"a gamepad's A in the Debugger with a game", inDebugger, key(frontend.BrowseKeys{Input: rombrowser.Input{Choose: true}}), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w := tt.game(t)
			g.ROMFolder = romFolder(t)
			p := newStripPlayer(t, g, w)
			tt.do(p)
			if got := g.BrowserOpen(); got != tt.want {
				t.Errorf("BrowserOpen() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestChoosingInTheBrowserPowersOn(t *testing.T) {
	g, w := newIdleGame()
	p := newStripPlayer(t, g, w)
	p.openSheet()
	if g.PromptShows() {
		t.Error("the prompt shows behind the sheet, want it gone")
	}
	p.powerOnSelected()

	checkTV(t, g, frontend.SignalSnow, "3", false)
	// The sheet is gone as the snow cuts to black.
	p.still(sheetDropTicks - 1)
	if !g.BrowserShowing() {
		t.Error("the sheet went early")
	}
	p.still(1)
	if g.BrowserShowing() {
		t.Error("the sheet is still there at 120 ms")
	}
	checkTV(t, g, frontend.SignalBlack, "3", false)
	p.still(powerOnTick - cutTick)
	checkTV(t, g, frontend.SignalGame, "3", false)
	if w.title != "kablaam - a.nes" {
		t.Errorf("window title = %q, want kablaam - a.nes", w.title)
	}
}

func TestBrowserHoldsTheGame(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.openSheet()
	frame := g.Console.PPU.Frame
	p.still(30)
	if got := g.Console.PPU.Frame; got != frame {
		t.Errorf("PPU.Frame went from %d to %d behind the sheet, want it held", frame, got)
	}
	if got := g.OSD(); got != "" {
		t.Errorf("OSD() = %q, want no PAUSED: the player didn't pause it", got)
	}
	p.do(widget.Input{Escape: true})
	p.still(5)
	if got := g.Console.PPU.Frame; got <= frame {
		t.Errorf("PPU.Frame = %d after closing, want it past %d", got, frame)
	}
}

func TestBrowserLeavesAPausedGamePaused(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	g.RunControl().Pause()
	p.openSheet()
	p.do(widget.Input{Escape: true})
	p.still(5)
	if got := g.RunControl().State(); got != debugger.Paused {
		t.Errorf("State() = %v after closing, want still Paused", got)
	}
}

func TestBrowserKeepsKeysFromTheConsole(t *testing.T) {
	g, w := newTrayGame(t)
	held := nes.ButtonA
	g.SetButtons(func() nes.Buttons { return held })
	p := newStripPlayer(t, g, w)
	p.still(1)
	if got := g.Console.Controllers[0].Buttons; got != nes.ButtonA {
		t.Fatalf("Buttons = %v before the sheet, want A", got)
	}
	p.openSheet()
	p.do(widget.Input{Escape: true})

	// A is still down from the sheet, so the game doesn't get it.
	held |= nes.ButtonRight
	p.still(1)
	if got := g.Console.Controllers[0].Buttons; got&nes.ButtonA != 0 {
		t.Errorf("Buttons = %v as the sheet closes, want no A until it is let go", got)
	}
	held = 0
	p.still(1)
	held = nes.ButtonA
	p.still(1)
	if got := g.Console.Controllers[0].Buttons; got != nes.ButtonA {
		t.Errorf("Buttons = %v once A is pressed again, want A", got)
	}
}

func TestTheButtonThatClosesTheBrowserIsNotTheGames(t *testing.T) {
	g, w := newTrayGame(t)
	var held nes.Buttons
	g.SetButtons(func() nes.Buttons { return held })
	p := newStripPlayer(t, g, w)
	p.openSheet()

	held = nes.ButtonB // goes down on the tick it closes the sheet
	p.keys(frontend.BrowseKeys{Input: rombrowser.Input{Back: true}})
	if g.BrowserOpen() {
		t.Fatal("B left the sheet open")
	}
	for range 3 {
		if got := g.Console.Controllers[0].Buttons; got != 0 {
			t.Errorf("Buttons = %v with B still down, want none", got)
		}
		p.still(1)
	}
}

func TestShotIgnoresTheRealBrowseKeys(t *testing.T) {
	g, _ := newIdleGame()
	g.SetBrowseKeys(frontend.BrowseKeys{Open: true})
	s := &frontend.Shot{Game: g, Frame: 5, Out: io.Discard}
	tickUntilReady(t, s)
	if g.BrowserOpen() {
		t.Error("Ctrl+O opened the browser in a Shot that didn't ask for it")
	}
}

func TestBrowserTakesTheMouseFromTheStrip(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.openSheet()
	p.move(image.Pt(300, startHeight-3))
	p.checkAlpha("with the sheet up", 0)
	if w.pointerHidden {
		t.Error("the pointer is hidden, want it for the list")
	}
}

func TestChoosingInTheDebuggerChangesTheROM(t *testing.T) {
	g, w := newTrayGame(t)
	g.ToggleDebugger()
	tick(t, g, caseOpenTicks)
	old := g.Console
	p := newStripPlayer(t, g, w)
	p.openSheet()
	p.powerOnSelected()
	p.still(1)
	if g.Console == nil || g.Console == old {
		t.Error("want a new Console at once: there is no TV to cut to black")
	}
}

func TestBrowserOpensWhereItWasLeft(t *testing.T) {
	g, w := newIdleGame()
	p := newStripPlayer(t, g, w)
	p.openSheet()
	dir := g.ROMFolder
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	p.do(widget.Input{Escape: true})
	p.keys(frontend.BrowseKeys{Open: true})
	p.settleSheet()
	p.do(widget.Input{Chars: []rune("sub")})
	p.do(widget.Input{Enter: true})
	p.settleSheet()
	if g.ROMFolder != sub {
		t.Errorf("ROMFolder = %q, want the folder the player went to, %q", g.ROMFolder, sub)
	}
}

func TestBrowseKey(t *testing.T) {
	only := func(want ebiten.Key) func(ebiten.Key) bool {
		return func(k ebiten.Key) bool { return k == want }
	}
	tests := []struct {
		name          string
		pressed, held ebiten.Key
		want          bool
	}{
		{"Ctrl+O", ebiten.KeyO, ebiten.KeyControl, true},
		{"O alone", ebiten.KeyO, ebiten.KeyO, false},
		{"Ctrl with another key", ebiten.KeyP, ebiten.KeyControl, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.BrowseKey(only(tt.pressed), only(tt.held)); got != tt.want {
				t.Errorf("BrowseKey = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestPadEdges(t *testing.T) {
	// A button counts on the tick it goes down, and not while it is held.
	var e frontend.PadEdges
	if got := e.Next(nes.ButtonA); got != nes.ButtonA {
		t.Errorf("pressed = %v, want A", got)
	}
	if got := e.Next(nes.ButtonA | nes.ButtonB); got != nes.ButtonB {
		t.Errorf("pressed = %v with A held, want only B", got)
	}
}

func TestShotOfTheBrowser(t *testing.T) {
	g, _ := newIdleGame()
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 5, Browse: romFolder(t), BrowseDown: 1, Out: &out}
	for deadline := time.Now().Add(10 * time.Second); !s.Ready(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the Shot was never ready")
		}
		if err := s.Update(); err != nil {
			t.Fatalf("Update() = %v", err)
		}
	}
	if !g.BrowserOpen() || !g.BrowserAtRest() {
		t.Error("the sheet isn't open and at rest")
	}
	if got := g.BrowserSelected(); got != "b.nes" {
		t.Errorf("selected %q, want b.nes, one down from the first", got)
	}
}
