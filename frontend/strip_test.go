package frontend_test

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The control strip's times (docs/design/ui.md, 2, Motion), in 60 Hz ticks.
const (
	stripFadeTicks  = 7   // 120 ms
	stripStillTicks = 150 // 2.5 s after the mouse stops
)

// overTV is a point well above the strip, in a window the size it opens at.
var overTV = image.Pt(700, 300)

// stripPlayer plays a Game with a mouse and keys of its own.
type stripPlayer struct {
	t      *testing.T
	g      *frontend.Game
	w      *fakeWindow
	cursor image.Point
}

// newStripPlayer is a player at g, whose mouse rests over the TV.
func newStripPlayer(t *testing.T, g *frontend.Game, w *fakeWindow) *stripPlayer {
	t.Helper()
	p := &stripPlayer{t: t, g: g, w: w, cursor: overTV}
	p.still(1)
	return p
}

// do runs a tick with in, at the mouse's position.
func (p *stripPlayer) do(in widget.Input) {
	p.t.Helper()
	in.Cursor = p.cursor
	p.g.SetInput(func() widget.Input { return in })
	tick(p.t, p.g, 1)
}

// still runs n ticks with the mouse still and nothing pressed.
func (p *stripPlayer) still(n int) {
	p.t.Helper()
	for range n {
		p.do(widget.Input{})
	}
}

// move moves the mouse to at, in a tick.
func (p *stripPlayer) move(at image.Point) {
	p.t.Helper()
	p.cursor = at
	p.do(widget.Input{})
}

// checkAlpha fails the test unless the strip has faded in as far as want.
func (p *stripPlayer) checkAlpha(when string, want float32) {
	p.t.Helper()
	if got := p.g.StripAlpha(); got != want {
		p.t.Errorf("%s: StripAlpha() = %v, want %v", when, got, want)
	}
}

func TestStripShowsWhenTheMouseMoves(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.still(10)
	p.checkAlpha("before the mouse moves", 0)
	if !p.w.pointerHidden {
		t.Error("the pointer shows over the TV, want it hidden with the strip")
	}

	p.move(overTV.Add(image.Pt(1, 0)))
	if got := p.g.StripAlpha(); got <= 0 || got >= 1 {
		t.Errorf("a tick after moving: StripAlpha() = %v, want it part way in", got)
	}
	if p.w.pointerHidden {
		t.Error("the pointer is hidden after the mouse moved, want it back")
	}
	p.still(stripFadeTicks - 1)
	p.checkAlpha("120 ms after moving", 1)

	p.still(stripStillTicks - stripFadeTicks)
	p.checkAlpha("a tick short of 2.5 s", 1)
	p.still(1)
	if got := p.g.StripAlpha(); got <= 0 || got >= 1 {
		t.Errorf("2.5 s after the mouse stopped: StripAlpha() = %v, want it part way out", got)
	}
	if p.w.pointerHidden {
		t.Error("the pointer hid before the strip was gone")
	}
	p.still(stripFadeTicks - 1)
	p.checkAlpha("once faded out", 0)
	if !p.w.pointerHidden {
		t.Error("the pointer still shows, want it gone with the strip")
	}
}

func TestStripFadesAtOnceWithReduceMotion(t *testing.T) {
	g, w := newTrayGame(t)
	g.Display.ReduceMotion = true
	p := newStripPlayer(t, g, w)

	p.move(overTV.Add(image.Pt(1, 0)))
	p.checkAlpha("a tick after moving", 1)
	p.still(stripStillTicks)
	p.checkAlpha("2.5 s after the mouse stopped", 0)
}

func TestStripStaysWhileTheMouseRestsOnIt(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.move(image.Pt(300, startHeight-3))
	p.still(2 * stripStillTicks)
	p.checkAlpha("resting on the strip", 1)

	p.move(overTV)
	p.still(stripStillTicks + stripFadeTicks)
	p.checkAlpha("once off it and still", 0)
}

func TestStripDoesNotTakeAResizeForTheMouseMoving(t *testing.T) {
	// The mouse is still, but where it is in the window changes.
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.still(1)
	g.Layout(1920, 1080)
	p.move(overTV.Add(image.Pt(176, 43)))
	p.checkAlpha("as the window grows", 0)
	p.move(overTV)
	if g.StripAlpha() == 0 {
		t.Error("StripAlpha() = 0 after the mouse moved in the new size, want it showing")
	}
}

func TestStripIgnoresTheMouseOutsideTheWindow(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.move(image.Pt(startWidth+50, 300))
	p.move(image.Pt(startWidth+90, 300))
	p.checkAlpha("moving outside the window", 0)
}

func TestStripIsOnlyInTheConsoleView(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.move(overTV.Add(image.Pt(1, 0)))
	g.ToggleDebugger()
	p.still(1)
	p.checkAlpha("in the Debugger view", 0)
	if p.w.pointerHidden {
		t.Error("the pointer is hidden in the Debugger view, want it showing")
	}
	p.move(overTV)
	p.checkAlpha("moving in the Debugger view", 0)

	p.still(traySlideTicks)
	g.ToggleDebugger()
	p.still(traySlideTicks + 5)
	p.checkAlpha("back at the TV, the mouse still", 0)
}

// control is the strip's control whose label starts with name, laid out.
func (p *stripPlayer) control(name string) frontend.StripControl {
	p.t.Helper()
	for _, c := range p.g.StripControls() {
		if strings.HasPrefix(c.Label, name) {
			return c
		}
	}
	p.t.Fatalf("no control named %q in the strip", name)
	return frontend.StripControl{}
}

// middle is the centre of r.
func middle(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }

// hover moves the mouse to the control called name.
func (p *stripPlayer) hover(name string) {
	p.t.Helper()
	p.move(p.cursor.Add(image.Pt(1, 0))) // shows the strip, so it is laid out
	p.move(middle(p.control(name).Rect))
}

// click moves the mouse to the control called name, and clicks.
func (p *stripPlayer) click(name string) {
	p.t.Helper()
	p.hover(name)
	p.do(widget.Input{Click: true, Held: true})
}

func TestStripControlsInOrder(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.move(overTV.Add(image.Pt(1, 0)))

	want := []string{"Choose a ROM", "Pause F5", "Reset", "Power off", "-", "Volume 80", "+", "Display", "Debugger F1"}
	var got []string
	right := 0
	const barHeight = 40
	bar := image.Rect(0, startHeight-barHeight, startWidth, startHeight)
	for _, c := range g.StripControls() {
		got = append(got, c.Label)
		if c.Rect.Min.X <= right || !c.Rect.In(bar) {
			t.Errorf("%s is at %v, want it right of %d and in the bar, %v", c.Label, c.Rect, right, bar)
		}
		right = c.Rect.Max.X
	}
	if !slices.Equal(got, want) {
		t.Errorf("the controls are %q, want %q", got, want)
	}
}

func TestStripSaysWhyAControlIsDim(t *testing.T) {
	idle := func(t *testing.T) (*frontend.Game, *fakeWindow) { return newIdleGame() }
	poweringOn := func(t *testing.T) (*frontend.Game, *fakeWindow) {
		g, w := newIdleGame()
		g.Launch("smb.nes", nromFile(loopForever))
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
	stopped := func(t *testing.T) (*frontend.Game, *fakeWindow) {
		g := frontend.NewGame(nromFile(unknownOpcode))
		w := &fakeWindow{}
		g.SetWindow(w)
		return g, w
	}
	playing := func(t *testing.T) (*frontend.Game, *fakeWindow) {
		g := newReplayEndGame(t, replay.Press{Frame: 1000, Kind: replay.Checkpoint, Label: "final"})
		w := &fakeWindow{}
		g.SetWindow(w)
		return g, w
	}
	tests := []struct {
		name    string
		game    func(t *testing.T) (*frontend.Game, *fakeWindow)
		control string
		want    string // part of the reason; "" for a control that can act
	}{
		{"Pause with no ROM", idle, "Pause", "Pause: no ROM loaded."},
		{"Reset with no ROM", idle, "Reset", "Reset: no ROM loaded."},
		{"Power off with no ROM", idle, "Power off", "Power off: no ROM loaded."},
		{"Debugger with no ROM", idle, "Debugger", ""},
		{"Pause as the power comes on", poweringOn, "Pause", "Pause: the power is still coming on."},
		{"Reset as the power comes on", poweringOn, "Reset", "Reset: the power is still coming on."},
		{"Power off as the power comes on", poweringOn, "Power off", ""},
		{"Pause while a game runs", newTrayGame, "Pause", ""},
		{"Reset while a game runs", newTrayGame, "Reset", ""},
		{"Power off while a game runs", newTrayGame, "Power off", ""},
		{"Pause while recording", recording, "Pause", "Pause: a Replay is recording, and can't reproduce it."},
		{"Reset while recording", recording, "Reset", "Reset: a Replay is recording, and can't reproduce it."},
		{"Power off while recording", recording, "Power off", ""},
		{"Debugger while recording", recording, "Debugger", "Debugger: a Replay is recording, and can't reproduce it."},
		{"Pause while a Replay plays", playing, "Pause", ""},
		{"Reset while a Replay plays", playing, "Reset", "Reset: a Replay is playing, and a reset would desync it."},
		{"Pause after an error", stopped, "Pause", "Pause: emulation stopped."},
		{"Reset after an error", stopped, "Reset", ""},
		{"Choose a ROM with no ROM", idle, "Choose a ROM", ""},
		{"Choose a ROM while a game runs", newTrayGame, "Choose a ROM", ""},
		{"Choose a ROM while a Replay plays", playing, "Choose a ROM", ""},
		{"Choose a ROM while recording", recording, "Choose a ROM", "Choose a ROM: a Replay is recording, and can't reproduce it."},
		{"Display while a game runs", newTrayGame, "Display", ""},
		{"Display with no ROM", idle, "Display", ""},
		{"Display while recording", recording, "Display", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w := tt.game(t)
			p := newStripPlayer(t, g, w)
			p.hover(tt.control)

			if got := p.control(tt.control).Enabled; got != (tt.want == "") {
				t.Errorf("Enabled = %t, want %t", got, tt.want == "")
			}
			if got := g.StripReason(); got != tt.want {
				t.Errorf("StripReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStripPausesAndResumes(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	rect := func() image.Rectangle { return g.StripControls()[1].Rect }

	p.click("Pause")
	if got := g.RunControl().State(); got != debugger.Paused {
		t.Fatalf("State() after Pause = %v, want Paused", got)
	}
	if got := p.control("Resume").Label; got != "Resume F5" {
		t.Errorf("the button says %q while paused, want Resume F5", got)
	}
	at := rect()
	p.click("Resume")
	if got := g.RunControl().State(); got != debugger.Running {
		t.Errorf("State() after Resume = %v, want Running", got)
	}
	if rect() != at {
		t.Errorf("the button moved from %v to %v, want it the same size either way", at, rect())
	}
}

func TestStripResetRunsOn(t *testing.T) {
	// It leaves the reset vector's $8000 for good, until a reset.
	loopAt8002 := []byte{0xE6, 0x00, 0x4C, 0x02, 0x80} // INC $00, JMP $8002
	tests := []struct {
		name    string
		program []byte
		before  func(g *frontend.Game)
	}{
		{"while running", loopAt8002, func(g *frontend.Game) {}},
		{"while paused", loopAt8002, func(g *frontend.Game) { g.RunControl().Pause() }},
		{"after an error", unknownOpcode, func(g *frontend.Game) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := frontend.NewGame(nromFile(tt.program))
			w := &fakeWindow{}
			g.SetWindow(w)
			p := newStripPlayer(t, g, w)
			tt.before(g)
			p.click("Reset")

			if got := g.RunControl().State(); got != debugger.Running {
				t.Errorf("State() = %v, want Running", got)
			}
			if got := g.Console.CPU.PC; got != 0x8000 {
				t.Errorf("CPU.PC = $%04X, want $8000, where the reset vector points", got)
			}
			if err := g.Err(); err != nil {
				t.Errorf("Err() = %v, want nil after a reset", err)
			}
		})
	}
}

func TestStripPowersOff(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.click("Power off")

	checkTV(t, g, frontend.SignalSnow, "3", true)
	if got := g.StripReason(); got != "Power off: no ROM loaded." {
		t.Errorf("StripReason() with the mouse still there = %q, want why it is dim now", got)
	}
}

func TestStripSaysWhyThePowerStayedOn(t *testing.T) {
	g, w := newTrayGame(t)
	g.SetLog(io.Discard)
	if err := g.StartRecording(t.TempDir()); err != nil { // a folder, which can't be written as a file
		t.Fatalf("StartRecording: %v", err)
	}
	p := newStripPlayer(t, g, w)
	p.click("Power off")

	if g.Console == nil {
		t.Error("the power went off, want it left on")
	}
	if got := g.StripReason(); !strings.Contains(got, "save the recording") {
		t.Errorf("StripReason() = %q, want the error from saving the recording", got)
	}
	g.Volume = 0
	p.hover("-")
	if got := g.StripReason(); got != "Volume: already at 0, silent." {
		t.Errorf("StripReason() pointing at the volume's minus = %q, want its own reason, not the error", got)
	}
	p.click("Power off")
	checkTV(t, g, frontend.SignalSnow, "3", true)
	if got := g.StripReason(); strings.Contains(got, "save the recording") {
		t.Errorf("StripReason() after the next press = %q, want the old error gone", got)
	}
}

func TestStripOpensTheDebugger(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.click("Debugger")
	p.still(traySlideTicks)

	if got := sideTrayOut(g); got != 400 {
		t.Errorf("the right tray is %d pixels out, want 400", got)
	}
}

func TestStripTakesNoClickWhileHidden(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.hover("Pause")
	at := p.cursor
	p.move(overTV)
	p.still(stripStillTicks + stripFadeTicks)

	p.cursor = at
	p.do(widget.Input{Click: true}) // the mouse jumps there and clicks at once, as a touchscreen's does

	if got := g.RunControl().State(); got != debugger.Running {
		t.Errorf("State() = %v, want Running: the button couldn't be seen", got)
	}
	if g.StripAlpha() == 0 {
		t.Error("StripAlpha() = 0, want the click to show the strip")
	}
}

func TestStripShrinksToFitANarrowWindow(t *testing.T) {
	g, w := newTrayGame(t)
	window := image.Pt(300, 260)
	g.Layout(window.X, window.Y)
	p := newStripPlayer(t, g, w)
	p.cursor = image.Pt(100, 100)
	p.still(1)
	p.move(image.Pt(101, 100))

	for _, c := range g.StripControls() {
		if !c.Rect.In(image.Rectangle{Max: window}) {
			t.Errorf("%s is at %v, off the %v window", c.Label, c.Rect, window)
		}
	}
	p.click("Pause")
	if got := g.RunControl().State(); got != debugger.Paused {
		t.Errorf("State() after clicking the shrunk Pause = %v, want Paused", got)
	}
}

func TestStripTakesKeyboardFocus(t *testing.T) {
	tab := widget.Input{Tab: true}
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)

	p.do(tab)
	if got := g.StripFocus(); got != "Choose a ROM" {
		t.Fatalf("StripFocus() after Tab = %q, want Choose a ROM", got)
	}
	p.still(2 * stripStillTicks)
	p.checkAlpha("focused for 5 s", 1)

	p.do(tab)
	p.do(widget.Input{Space: true})
	if got := g.RunControl().State(); got != debugger.Paused {
		t.Errorf("State() after Space on Pause = %v, want Paused", got)
	}
	p.do(widget.Input{Enter: true})
	if got := g.RunControl().State(); got != debugger.Running {
		t.Errorf("State() after Enter on Resume = %v, want Running", got)
	}
	if got := g.StripFocus(); got != "Pause F5" {
		t.Errorf("StripFocus() = %q, want it still on Pause F5", got)
	}

	p.do(widget.Input{Escape: true})
	if got := g.StripFocus(); got != "" {
		t.Errorf("StripFocus() after Esc = %q, want none", got)
	}
	p.still(stripStillTicks + stripFadeTicks)
	p.checkAlpha("2.5 s after Esc", 0)
}

func TestStripClickDoesNotHoldItOpen(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.click("Pause")
	p.move(overTV)
	p.still(stripStillTicks + stripFadeTicks)
	p.checkAlpha("2.5 s after leaving a clicked button", 0)

	// Nothing is left for a key to press unseen.
	p.do(widget.Input{Space: true})
	if got := g.RunControl().State(); got != debugger.Paused {
		t.Errorf("State() after Space with the strip gone = %v, want still Paused", got)
	}
}

func TestStripFocusEndsWhenTheWindowIsResized(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.do(widget.Input{Tab: true, Shift: true})
	if got := g.StripFocus(); got != "Debugger F1" {
		t.Fatalf("StripFocus() after Shift+Tab = %q, want the last, Debugger F1", got)
	}
	g.Layout(1200, 800)
	p.still(1)
	if got := g.StripFocus(); got != "" {
		t.Errorf("StripFocus() after a resize = %q, want none", got)
	}
}

func TestStripReasonFollowsTheLastPointedAt(t *testing.T) {
	g, w := newIdleGame()
	p := newStripPlayer(t, g, w)
	p.hover("Reset")
	p.do(widget.Input{Tab: true})
	p.do(widget.Input{Tab: true})
	if got := g.StripReason(); got != "Pause: no ROM loaded." {
		t.Errorf("StripReason() after Tab = %q, want the focused button's", got)
	}
	p.hover("Reset")
	if got := g.StripReason(); got != "Reset: no ROM loaded." {
		t.Errorf("StripReason() after moving the mouse = %q, want the button's under it", got)
	}
	p.move(overTV)
	if got := g.StripReason(); got != "Pause: no ROM loaded." {
		t.Errorf("StripReason() with the mouse on no button = %q, want the focused button's", got)
	}
}

func TestStripIsInAShotOnlyWhenAsked(t *testing.T) {
	for _, asked := range []bool{false, true} {
		t.Run(fmt.Sprintf("Strip %t", asked), func(t *testing.T) {
			g, _ := newTrayGame(t)
			var out bytes.Buffer
			s := &frontend.Shot{Game: g, Frame: 5, Strip: asked, Out: &out}
			if asked {
				g.Volume = 0 // so that the focused button is dim
				s.Tabs = 5
			}
			// The real mouse moves and clicks over the Shot's window meanwhile.
			x := 0
			g.SetInput(func() widget.Input {
				in := g.ReadInput()
				x++
				in.Cursor, in.Click, in.Escape = image.Pt(x, 300), true, true
				return in
			})
			tickUntilReady(t, s)

			want, focus, reason := float32(0), "", ""
			if asked {
				want, focus, reason = 1, "-", "Volume: already at 0, silent."
				// Not Resume: the Shot leaves PAUSED out too.
				if got := g.StripControls()[1].Label; got != "Pause F5" {
					t.Errorf("the second button says %q, want Pause F5", got)
				}
			}
			if got := g.StripReason(); got != reason {
				t.Errorf("StripReason() = %q, want %q", got, reason)
			}
			if got := g.StripAlpha(); got != want {
				t.Errorf("StripAlpha() = %v, want %v", got, want)
			}
			if got := g.StripFocus(); got != focus {
				t.Errorf("StripFocus() = %q, want %q", got, focus)
			}
		})
	}
}

func TestStripKeyIsDownWhileTheMouseHoldsIt(t *testing.T) {
	g, w := newTrayGame(t)
	p := newStripPlayer(t, g, w)
	p.hover("Pause F5")
	if got := g.StripLook("Pause F5"); got != widget.ButtonNormal {
		t.Errorf("before the press Pause looks %v, want %v", got, widget.ButtonNormal)
	}
	p.do(widget.Input{Click: true, Held: true})
	if got := g.StripLook("Resume F5"); got != widget.ButtonPressed {
		t.Errorf("on the press it looks %v, want %v", got, widget.ButtonPressed)
	}
	p.do(widget.Input{})
	if got := g.StripLook("Resume F5"); got != widget.ButtonNormal {
		t.Errorf("once let go it looks %v, want %v", got, widget.ButtonNormal)
	}
}
