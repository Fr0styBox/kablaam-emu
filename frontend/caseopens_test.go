package frontend_test

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The case opens over 400 ms, 24 ticks (docs/design/ui.md, 4.7): the TV lifts
// away in the first 150 ms, 9 ticks, and the trays and the picture move from
// 100 ms, tick 6, to the end. Reduced motion crossfades in 100 ms, 6 ticks.
const (
	caseOpenTicks      = 24
	caseLiftTicks      = 9
	caseTraysStartTick = 6
	caseCrossfadeTicks = 6
)

// newCaseGame returns a running Game, with reduced motion if asked.
func newCaseGame(t *testing.T, reduceMotion bool) *frontend.Game {
	t.Helper()
	g, _ := newTrayGame(t)
	g.Display.ReduceMotion = reduceMotion
	return g
}

func TestCaseOpensInStages(t *testing.T) {
	const still = 1.0 // the Debugger view isn't faded, with motion
	tests := []struct {
		name            string
		tick            int
		reduceMotion    bool
		lift, out, fade float64
	}{
		{"shut", 0, false, 0, 0, still},
		{"the TV a third lifted, 50 ms", 3, false, 0.259, 0, still}, // smoothstep(1/3) = 7/27
		{"the trays about to move, 100 ms", 6, false, 0.741, 0, still},
		{"the TV gone, 150 ms, the trays 3/18 along", 9, false, 1, 0.074, still}, // smoothstep(1/6) = 2/27
		{"the trays halfway, 250 ms", 15, false, 1, 0.5, still},
		{"open, 400 ms", 24, false, 1, 1, still},

		{"reduced, shut", 0, true, 0, 0, 0},
		{"reduced, a sixth in: everything in its place", 4, true, 0, 1, 0.167},
		{"reduced, halfway", 12, true, 0, 1, 0.5},
		{"reduced, open", 24, true, 0, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := frontend.CaseStage(tt.tick, tt.reduceMotion)
			for _, part := range []struct {
				name      string
				got, want float64
			}{{"Lift", got.Lift, tt.lift}, {"Out", got.Out, tt.out}, {"Fade", got.Fade, tt.fade}} {
				if math.Abs(part.got-part.want) > 0.001 {
					t.Errorf("%s = %.3f, want %.3f", part.name, part.got, part.want)
				}
			}
		})
	}
}

func TestCaseTakesItsTimeEachWay(t *testing.T) {
	tests := []struct {
		name         string
		reduceMotion bool
		ticks        int
	}{
		{"staged, 400 ms", false, caseOpenTicks},
		{"reduced motion, 100 ms", true, caseCrossfadeTicks},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newCaseGame(t, tt.reduceMotion)
			g.ToggleDebugger()
			tick(t, g, tt.ticks-1)
			if g.CaseTick() >= caseOpenTicks {
				t.Errorf("open after %d ticks, want it to take %d", tt.ticks-1, tt.ticks)
			}
			tick(t, g, 1)
			if g.CaseTick() != caseOpenTicks {
				t.Errorf("not open after %d ticks", tt.ticks)
			}
			g.ToggleDebugger()
			tick(t, g, tt.ticks-1)
			if g.ConsoleShows() {
				t.Errorf("shut after %d ticks, want it to take %d", tt.ticks-1, tt.ticks)
			}
			tick(t, g, 1)
			if !g.ConsoleShows() {
				t.Errorf("not shut after %d ticks", tt.ticks)
			}
		})
	}
}

func TestCaseShutsThroughTheSameStages(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		g := newCaseGame(t, reduceMotion)
		g.ToggleDebugger()
		var stages []any
		for g.CaseTick() < caseOpenTicks {
			stages = append(stages, g.Stage())
			tick(t, g, 1)
		}
		g.ToggleDebugger()
		for i := len(stages) - 1; i >= 0; i-- {
			tick(t, g, 1)
			if got := any(g.Stage()); got != stages[i] {
				t.Errorf("reduced motion %t: shutting, stage %d = %+v, want %+v as when opening", reduceMotion, i, got, stages[i])
			}
		}
	}
}

func TestCaseTurnsRoundFromWhereItIs(t *testing.T) {
	tests := []struct {
		name         string
		reduceMotion bool
		ticks        int // before F1 again
	}{
		{"while the TV lifts", false, 4},
		{"as the trays start", false, caseTraysStartTick},
		{"with both moving", false, 8},
		{"with the trays halfway", false, 15},
		{"in the crossfade", true, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newCaseGame(t, tt.reduceMotion)
			g.ToggleDebugger()
			tick(t, g, tt.ticks-1)
			before := g.Stage()
			tick(t, g, 1)
			at := g.Stage()

			g.ToggleDebugger()
			if got := g.Stage(); got != at {
				t.Errorf("on turning round: %+v, want it still at %+v", got, at)
			}
			tick(t, g, 1)
			if got := g.Stage(); got != before {
				t.Errorf("a tick later: %+v, want %+v, a tick back", got, before)
			}
		})
	}
}

func TestTheGameRunsOnAsTheCaseOpens(t *testing.T) {
	g := newCaseGame(t, false)
	tick(t, g, 1)
	g.ToggleDebugger()
	tick(t, g, caseOpenTicks)
	g.ToggleDebugger()
	tick(t, g, caseOpenTicks)
	if got, want := g.Console.PPU.Frame, uint64(1+2*caseOpenTicks); got != want {
		t.Errorf("PPU.Frame = %d, want %d, one a tick throughout", got, want)
	}
}

func TestThePictureLeavesTheTVWithTheTrays(t *testing.T) {
	g := newCaseGame(t, false)
	shut := g.View().Picture
	g.ToggleDebugger()
	tick(t, g, caseTraysStartTick)
	if got := g.View().Picture; got != shut {
		t.Errorf("after 100 ms Picture = %v, want it still in the TV, %v", got, shut)
	}
	tick(t, g, 1)
	if got := g.View().Picture; got == shut {
		t.Error("a tick later the picture hasn't moved, want it moving with the trays")
	}
	tick(t, g, caseOpenTicks-caseTraysStartTick-1)
	if got, want := g.View().Picture, image.Rect(400, 0, 1168, 720); got != want {
		t.Errorf("once open Picture = %v, want %v, at 3x", got, want)
	}
}

func TestReducedMotionJumpsThePictureAndFadesTheRulerWithIt(t *testing.T) {
	g := newCaseGame(t, true)
	g.ToggleDebugger()
	tick(t, g, 1)
	if got, want := g.View().Picture, image.Rect(400, 0, 1168, 720); got != want {
		t.Errorf("a tick in, Picture = %v, want %v, already in its place", got, want)
	}
	for _, when := range []string{"opening", "shutting"} {
		if got := g.RulerAlpha(); got != 1 {
			t.Errorf("%s: RulerAlpha() = %v, want 1: the whole view fades, the ruler with it", when, got)
		}
		tick(t, g, caseCrossfadeTicks)
		g.ToggleDebugger()
		tick(t, g, 1)
	}
}

func TestPausedOSDFadesWithTheTVInReducedMotion(t *testing.T) {
	g := newCaseGame(t, true)
	g.RunControl().Pause()
	g.ToggleDebugger()
	tick(t, g, caseCrossfadeTicks-1)
	if !g.PausedOSDShows() {
		t.Error("in the crossfade: PausedOSDShows() = false, want it on the TV until that has faded")
	}
	tick(t, g, 1)
	if g.PausedOSDShows() {
		t.Error("open: PausedOSDShows() = true, want false")
	}
}

func TestTheTVsPictureStaysOnTheDebuggers(t *testing.T) {
	// The TV draws the picture until it has gone, then the Debugger view does,
	// from the same place, so nothing jumps.
	for _, shape := range []tv.Shape{tv.FillGlass, tv.NESShape} {
		g := newCaseGame(t, false)
		g.Display.Shape = shape
		glass := tv.Place(image.Pt(startWidth, startHeight), g.Display).Glass
		if got := g.Lift().Glass; got != glass {
			t.Errorf("shape %d: shut, Glass = %v, want the TV's %v", shape, got, glass)
		}
		g.ToggleDebugger()
		for range caseLiftTicks {
			tick(t, g, 1)
			if got, want := g.Lift().Picture, g.View().Picture; got != want {
				t.Errorf("shape %d, tick %d: the TV's picture is at %v, want %v", shape, g.CaseTick(), got, want)
			}
		}
		if got := g.Lift().Amount; got != 1 {
			t.Errorf("shape %d: Amount after %d ticks = %v, want 1", shape, caseLiftTicks, got)
		}
	}
}

func TestOnlyAGamesPictureOutlastsTheTV(t *testing.T) {
	// The Debugger has the game's picture where the TV had it. It has no snow,
	// so that fades into its empty well.
	g := newCaseGame(t, false)
	tick(t, g, 1)
	if g.Lift().FadePicture {
		t.Error("with a game on, FadePicture = true, want its picture kept")
	}
	idle, _ := newIdleGame()
	tick(t, idle, 1)
	if !idle.Lift().FadePicture {
		t.Error("with no ROM, FadePicture = false, want the snow to fade")
	}
}

// openCaseWithNoROM returns a Game with the Debugger open and no ROM.
func openCaseWithNoROM(t *testing.T) (*frontend.Game, *fakeWindow) {
	t.Helper()
	g, w := newIdleGame()
	g.ToggleDebugger()
	tick(t, g, caseOpenTicks+rulerFadeTicks)
	return g, w
}

func TestThePromptSaysAROMWillHaltOnlyWhenItWill(t *testing.T) {
	g, _ := newIdleGame()
	check := func(when string, halts bool) {
		t.Helper()
		if !g.PromptShows() {
			t.Errorf("%s: the prompt doesn't show, want it throughout", when)
		}
		if got := g.PromptHalts(); got != halts {
			t.Errorf("%s: PromptHalts() = %t, want %t", when, got, halts)
		}
	}
	check("on the idle TV", false)
	g.ToggleDebugger()
	check("as the case starts to open", true)
	tick(t, g, caseOpenTicks)
	check("in the Debugger", true)
	g.ToggleDebugger()
	check("as it starts to shut", false)
	tick(t, g, caseOpenTicks)
	check("back at the idle TV", false)
}

func TestThePromptsButtonWorksInTheDebugger(t *testing.T) {
	g, w := openCaseWithNoROM(t)
	g.ROMFolder = romFolder(t)
	p := newStripPlayer(t, g, w)
	button := g.PromptButton()
	if !button.In(g.View().Picture) {
		t.Fatalf("the button is at %v, want it in the picture's well, %v", button, g.View().Picture)
	}
	p.move(middle(button))
	p.do(widget.Input{Click: true, Held: true})
	if !g.BrowserOpen() {
		t.Error("the ROM browser didn't open")
	}
}

func TestTheFirstROMChosenInTheDebuggerHaltsAtPowerOn(t *testing.T) {
	g, _ := openCaseWithNoROM(t)
	choose(t, g, "smb.nes", nromFile(loopForever))
	tick(t, g, 5)

	run := g.RunControl()
	if run.State() != debugger.Paused || run.Reason() != debugger.PausedAtPowerOn {
		t.Errorf("run control is %v, %v; want Paused, PausedAtPowerOn", run.State(), run.Reason())
	}
	if g.Console == nil || g.Console.CPU.PC != 0x8000 || g.Console.PPU.Frame != 0 {
		t.Fatalf("Console = %+v, want one that hasn't run an instruction", g.Console)
	}
	if g.PromptShows() {
		t.Error("the prompt still shows with a ROM in")
	}
	black := color.RGBA{A: 0xFF}
	for _, at := range []image.Point{{0, 0}, {128, 0}, {128, 120}, {255, 239}} {
		if got := g.Picture().RGBAAt(at.X, at.Y); got != black {
			t.Errorf("the picture at %v is %v, want black: nothing has been drawn", at, got)
		}
	}

	run.Resume()
	tick(t, g, 1)
	if got := g.Console.PPU.Frame; got != 1 {
		t.Errorf("a tick after Run, PPU.Frame = %d, want 1", got)
	}
}

func TestOnlyTheFirstROMInTheOpenDebuggerHalts(t *testing.T) {
	tests := []struct {
		name string
		game func(t *testing.T) *frontend.Game
	}{
		{"in place of a game", func(t *testing.T) *frontend.Game {
			g, _ := newTrayGame(t)
			g.ToggleDebugger()
			tick(t, g, caseOpenTicks)
			return g
		}},
		{"as the case shuts, with the TV coming back", func(t *testing.T) *frontend.Game {
			g, _ := openCaseWithNoROM(t)
			g.ToggleDebugger()
			tick(t, g, 1)
			return g
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.game(t)
			choose(t, g, "next.nes", nromFile(loopForever))
			tick(t, g, powerOnTick)
			if got := g.RunControl().State(); got != debugger.Running {
				t.Errorf("State() = %v, want Running", got)
			}
			if g.Console == nil || g.Console.PPU.Frame == 0 {
				t.Error("it hasn't run a Frame, want it playing")
			}
		})
	}
}

func TestAROMChosenAsTheCaseShutsPowersOnAsTheTVShowsIt(t *testing.T) {
	g, _ := openCaseWithNoROM(t)
	g.ToggleDebugger()
	tick(t, g, 1)
	choose(t, g, "smb.nes", nromFile(loopForever))
	tick(t, g, cutTick)
	if got := g.Signal(); got != frontend.SignalBlack {
		t.Errorf("Signal() at the cut = %v, want SignalBlack", got)
	}
}

func TestTheFirstFrameIsBlackBelowTheBeam(t *testing.T) {
	// The backdrop is grey at power-on, so rows drawn and not drawn differ.
	g, _ := openCaseWithNoROM(t)
	choose(t, g, "smb.nes", nromFile(loopForever))
	for range 3 {
		g.RunControl().StepScanline(g.Console)
	}
	tick(t, g, 1)

	grey, black := color.RGBA{0x66, 0x66, 0x66, 0xFF}, color.RGBA{A: 0xFF}
	for y, want := range map[int]color.RGBA{0: grey, 2: grey, 3: black, 239: black} {
		if got := g.Picture().RGBAAt(100, y); got != want {
			t.Errorf("with the beam on Scanline 3, row %d is %v, want %v", y, got, want)
		}
	}
}

func TestShotStopsTheCasePartOpen(t *testing.T) {
	tests := []struct {
		name         string
		slide        int
		reduceMotion bool
		size         image.Point
		tick         int // of the case's 24
	}{
		{"with the TV lifting", 5, false, image.Point{}, 5},
		{"as the trays start, in a small window", caseTraysStartTick, false, image.Pt(784, 720), 6},
		{"the last before it is open", 23, false, image.Point{}, 23},
		{"halfway through reduced motion's crossfade", 3, true, image.Point{}, 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newCaseGame(t, tt.reduceMotion)
			var out bytes.Buffer
			s := &frontend.Shot{Game: g, Frame: 3, Debugger: true, Slide: tt.slide, Size: tt.size, Out: &out}
			for range 2 * caseOpenTicks {
				s.Layout(0, 0)
				shotTick(t, s, 1)
			}
			if !s.Ready() || g.CaseTick() != tt.tick {
				t.Errorf("Ready() = %t at tick %d, want it held ready at %d", s.Ready(), g.CaseTick(), tt.tick)
			}
		})
	}
}

func TestMaxSlideIsTheLastTickBeforeItIsOpen(t *testing.T) {
	if got := frontend.MaxSlide(false); got != caseOpenTicks-1 {
		t.Errorf("MaxSlide(false) = %d, want %d", got, caseOpenTicks-1)
	}
	if got := frontend.MaxSlide(true); got != caseCrossfadeTicks-1 {
		t.Errorf("MaxSlide(true) = %d, want %d", got, caseCrossfadeTicks-1)
	}
}

func TestShotShowsTheHaltAtPowerOn(t *testing.T) {
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 60, Debugger: true, Halted: true, Out: &out}
	tickUntilReady(t, s)
	if got := g.RunControl().Reason(); got != debugger.PausedAtPowerOn {
		t.Errorf("Reason() = %v, want PausedAtPowerOn", got)
	}
	if got := g.Console.PPU.Frame; got != 0 {
		t.Errorf("PPU.Frame = %d, want 0", got)
	}
}

func TestTheFittingsAreUnderTheTVFromTheStart(t *testing.T) {
	// At 1920x1080 they are partly in the window with the trays in, so they are
	// uncovered as the TV fades, rather than appearing as the trays start out.
	m := frontend.MainframeAtScreen(image.Pt(1920, 1080), 0)
	if m.Left.Handle.Empty() || m.Right.Handle.Empty() {
		t.Errorf("handles at %v and %v, want both there", m.Left.Handle, m.Right.Handle)
	}
	// A small window has no room for the trays until its screen is enlarged, so
	// nothing can be laid out round them.
	for w := 256; w < 1568; w += 41 {
		m := frontend.MainframeAtScreen(image.Pt(w, 1080), 0)
		if m.Bezel != 0 || len(m.Left.Screws)+len(m.Right.Screws) != 0 {
			t.Fatalf("screen %d wide: %+v, want no bezel or fittings", w, m)
		}
	}
}
