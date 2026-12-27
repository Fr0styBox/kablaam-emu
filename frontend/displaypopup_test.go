package frontend_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// displayPopupFadeTicks is how long the popup takes to fade in or out: 120 ms, as
// the strip does.
const displayPopupFadeTicks = 7

// displayPopupPlayer plays a Game with the Display settings popup open.
type displayPopupPlayer struct{ *stripPlayer }

// newDisplayPopupPlayer is a player who has clicked the strip's Display button,
// in a window of the given size.
func newDisplayPopupPlayer(t *testing.T, window image.Point) displayPopupPlayer {
	t.Helper()
	g, w := newTrayGame(t)
	g.Layout(window.X, window.Y)
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	p.click("Display")
	p.still(displayPopupFadeTicks)
	p.checkOpen("after a click on Display", true)
	return p
}

// startSize is the size the window opens at.
var startSize = image.Pt(startWidth, startHeight)

// checkOpen fails the test unless the popup is all the way in, or gone.
func (p displayPopupPlayer) checkOpen(when string, want bool) {
	p.t.Helper()
	alpha := float32(0)
	if want {
		alpha = 1
	}
	if got := p.g.DisplayPopupAlpha(); got != alpha {
		p.t.Errorf("%s: DisplayPopupAlpha() = %v, want %v", when, got, alpha)
	}
}

// setting is the popup's control with this label.
func (p displayPopupPlayer) setting(label string) frontend.DisplayPopupControl {
	p.t.Helper()
	for _, c := range p.g.DisplayPopupControls() {
		if c.Label == label {
			return c
		}
	}
	p.t.Fatalf("no control labelled %q in the popup", label)
	return frontend.DisplayPopupControl{}
}

// onScreen is where the popup's point at is on the screen.
func (p displayPopupPlayer) onScreen(at image.Point) image.Point {
	_, size := p.g.DisplayPopupParts()
	r := p.g.DisplayPopupAt()
	// Rounded up, so that the point it maps back to isn't short of at.
	up := func(v, to, from int) int { return (v*to + from - 1) / from }
	return r.Min.Add(image.Pt(up(at.X, r.Dx(), size.X), up(at.Y, r.Dy(), size.Y)))
}

// press clicks the control with this label, and lets go.
func (p displayPopupPlayer) press(label string) {
	p.t.Helper()
	p.move(p.onScreen(middle(p.setting(label).Rect)))
	p.do(widget.Input{Click: true, Held: true})
	p.do(widget.Input{})
}

// drag drags a slider from its middle to one of its ends, 0 or 100.
func (p displayPopupPlayer) drag(label string, to int) {
	p.t.Helper()
	r := p.setting(label).Rect
	p.move(p.onScreen(middle(r)))
	p.do(widget.Input{Click: true, Held: true})
	x := r.Min.X
	if to == 100 {
		x = r.Max.X
	}
	p.cursor = p.onScreen(image.Pt(x, middle(r).Y))
	p.do(widget.Input{Held: true})
	p.do(widget.Input{})
}

func TestDisplayPopupFadesInAndOut(t *testing.T) {
	g, w := newTrayGame(t)
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	p.still(5)
	p.checkOpen("to begin with", false)
	p.click("Display")
	p.still(1)
	if got := g.DisplayPopupAlpha(); got <= 0 || got >= 1 {
		t.Errorf("a tick after the click: DisplayPopupAlpha() = %v, want it part way in", got)
	}
	p.still(displayPopupFadeTicks - 1)
	p.checkOpen("120 ms after the click", true)
	if !p.control("Display").Enabled {
		t.Error("the strip's Display is dim, want it live")
	}
	if got := g.StripLook("Display"); got != widget.ButtonSelected {
		t.Errorf("StripLook(Display) while open = %v, want %v", got, widget.ButtonSelected)
	}

	p.click("Display")
	p.still(1)
	if got := g.DisplayPopupAlpha(); got <= 0 || got >= 1 {
		t.Errorf("a tick after the second click: DisplayPopupAlpha() = %v, want it part way out", got)
	}
	p.still(displayPopupFadeTicks - 1)
	p.checkOpen("120 ms after the second click", false)
	if got := g.StripLook("Display"); got != widget.ButtonNormal {
		t.Errorf("StripLook(Display) once shut = %v, want %v", got, widget.ButtonNormal)
	}
}

func TestDisplayPopupComesAndGoesAtOnceWithReduceMotion(t *testing.T) {
	g, w := newTrayGame(t)
	g.Display.ReduceMotion = true
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	p.click("Display")
	p.still(1)
	p.checkOpen("a tick after the click", true)
	p.do(widget.Input{Escape: true})
	p.checkOpen("on Esc", false)
}

func TestDisplayPopupWaysToShut(t *testing.T) {
	tests := []struct {
		name string
		shut func(p displayPopupPlayer)
	}{
		{"Close", func(p displayPopupPlayer) { p.press("Close") }},
		{"Esc", func(p displayPopupPlayer) { p.do(widget.Input{Escape: true}) }},
		{"a click on the TV", func(p displayPopupPlayer) {
			p.cursor = overTV
			p.do(widget.Input{Click: true})
		}},
		{"the Debugger opening", func(p displayPopupPlayer) { p.g.ToggleDebugger() }},
		{"the ROM browser opening", func(p displayPopupPlayer) { p.click("Choose a ROM") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newDisplayPopupPlayer(t, startSize)
			tt.shut(p)
			p.still(displayPopupFadeTicks)
			p.checkOpen("afterwards", false)
		})
	}
}

func TestDisplayPopupHoldsTheStripAndThePointer(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	p.move(overTV)
	p.still(2 * stripStillTicks)
	p.checkAlpha("open for 5 s with the mouse still", 1)
	p.checkOpen("after 5 s", true)
	if p.w.pointerHidden {
		t.Error("the pointer is hidden, want it showing while the popup is open")
	}
	p.do(widget.Input{Escape: true})
	p.still(stripStillTicks + stripFadeTicks)
	p.checkAlpha("2.5 s after it shut", 0)
}

func TestDisplayPopupLeavesTheStripWorking(t *testing.T) {
	// So that the player can pause on a picture and tune it.
	p := newDisplayPopupPlayer(t, startSize)
	p.click("Pause")
	if got := p.g.RunControl().State(); got != debugger.Paused {
		t.Errorf("State() after clicking Pause = %v, want Paused", got)
	}
	p.checkOpen("after clicking Pause", true)
}

func TestDisplayPopupTakesClicksFromWhatIsUnderIt(t *testing.T) {
	// In a window this small the popup covers the prompt's button.
	g, w := newIdleGame()
	g.Layout(300, 280)
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	p.cursor = image.Pt(100, 100)
	p.still(1)
	p.click("Display")
	p.still(displayPopupFadeTicks)
	under := g.PromptButton().Intersect(g.DisplayPopupAt())
	if under.Empty() {
		t.Fatalf("the prompt's button, at %v, isn't under the popup, at %v", g.PromptButton(), g.DisplayPopupAt())
	}
	p.cursor = middle(under)
	p.do(widget.Input{Click: true})
	if g.BrowserOpen() {
		t.Error("the click went through the popup to Choose a ROM")
	}
	p.checkOpen("after a click on it", true)
}

func TestDisplayPopupFitsTheWindow(t *testing.T) {
	tests := []struct {
		name   string
		window image.Point
		full   bool // whether it is at its own size
	}{
		{"as the window opens", startSize, true},
		{"fullscreen at 1080p", image.Pt(1920, 1080), true},
		{"the shortest at its own size", image.Pt(1000, 584), true},
		{"a pixel shorter", image.Pt(1000, 583), false},
		{"short and wide", image.Pt(1600, 300), false},
		{"tall and narrow", image.Pt(300, 1000), false},
		{"the smallest", image.Pt(256, 240), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w := newTrayGame(t)
			g.Layout(tt.window.X, tt.window.Y)
			p := displayPopupPlayer{newStripPlayer(t, g, w)}
			p.cursor = image.Pt(100, 100)
			p.still(1)
			p.click("Display")
			p.still(displayPopupFadeTicks)

			at, button := g.DisplayPopupAt(), p.control("Display").Rect
			if !at.In(image.Rectangle{Max: tt.window}) {
				t.Errorf("the popup is at %v, off the window", at)
			}
			if at.Max.Y > button.Min.Y || at.Min.X > button.Min.X || at.Max.X < button.Max.X {
				t.Errorf("the popup is at %v, want it above the Display button, at %v", at, button)
			}
			_, size := g.DisplayPopupParts()
			if got := at.Size() == size; got != tt.full {
				t.Errorf("the popup is %v on the screen and %v of its own: at its own size %t, want %t", at.Size(), size, got, tt.full)
			}
			p.press("Heavy")
			if got, _ := g.Display.Preset(); got != tv.Heavy {
				t.Errorf("the preset after clicking Heavy = %v, want Heavy", got)
			}
		})
	}
}

func TestDisplayPopupPartsDoNotOverlap(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	texts, size := p.g.DisplayPopupParts()
	const padding = 2 * widget.Unit
	inside := image.Rectangle{Max: size}.Inset(padding)
	type part struct {
		name string
		rect image.Rectangle
	}
	var parts []part
	for text, r := range texts {
		parts = append(parts, part{"the text " + text, r})
	}
	for _, c := range p.g.DisplayPopupControls() {
		parts = append(parts, part{"the control " + c.Label, c.Rect})
	}
	for i, a := range parts {
		if !a.rect.In(inside) {
			t.Errorf("%s is at %v, outside %v", a.name, a.rect, inside)
		}
		for _, b := range parts[:i] {
			if a.rect.Overlaps(b.rect) {
				t.Errorf("%s, at %v, overlaps %s, at %v", a.name, a.rect, b.name, b.rect)
			}
		}
	}
}

func TestDisplayPopupControlsStartAtTheDefaults(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	type control = frontend.DisplayPopupControl
	want := []control{
		{Label: "Close", Enabled: true},
		{Label: "Light", Enabled: true},
		{Label: "Medium", On: true, Enabled: true},
		{Label: "Heavy", Enabled: true},
		{Label: "Effects", Slider: true, Value: 100, Enabled: true},
		{Label: "Curve", Slider: true, Value: 55, Enabled: true},
		{Label: "Scanlines", Slider: true, Value: 45, Enabled: true},
		{Label: "Glow", Slider: true, Value: 50, Enabled: true},
		{Label: "Shimmer", Slider: true, Value: 35, Enabled: true},
		{Label: "Phosphor", Slider: true, Value: 20, Enabled: true},
		{Label: "Glass", Slider: true, Value: 50, Enabled: true},
		{Label: "Room light", Slider: true, Value: 70, Enabled: true},
		{Label: "Overscan", Slider: true, Value: 25, Enabled: true},
		{Label: "Fill the glass", On: true, Enabled: true},
		{Label: "NES shape", Enabled: true},
		{Label: "TV", On: true, Enabled: true},
		{Label: "None", Enabled: true},
		{Label: "Fullscreen", Enabled: true},
		{Label: "Reduce motion", Enabled: true},
		{Label: "TV sounds", On: true, Enabled: true},
	}
	got := p.g.DisplayPopupControls()
	if len(got) != len(want) {
		t.Fatalf("%d controls, want %d", len(got), len(want))
	}
	for i := range want {
		got[i].Rect = image.Rectangle{}
		if got[i] != want[i] {
			t.Errorf("control %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDisplayPopupSlidersChangeTheirSettings(t *testing.T) {
	tests := []struct {
		slider string
		value  func(s *tv.Settings) *int
	}{
		{"Effects", func(s *tv.Settings) *int { return &s.Effects }},
		{"Curve", func(s *tv.Settings) *int { return &s.Curve }},
		{"Scanlines", func(s *tv.Settings) *int { return &s.Scanlines }},
		{"Glow", func(s *tv.Settings) *int { return &s.Glow }},
		{"Shimmer", func(s *tv.Settings) *int { return &s.Shimmer }},
		{"Phosphor", func(s *tv.Settings) *int { return &s.Phosphor }},
		{"Glass", func(s *tv.Settings) *int { return &s.Glass }},
		{"Room light", func(s *tv.Settings) *int { return &s.RoomLight }},
		{"Overscan", func(s *tv.Settings) *int { return &s.Overscan }},
	}
	for _, tt := range tests {
		t.Run(tt.slider, func(t *testing.T) {
			p := newDisplayPopupPlayer(t, startSize)
			for _, to := range []int{0, 100} {
				want := p.g.Display // the others stay as they are
				*tt.value(&want) = to
				p.drag(tt.slider, to)
				if p.g.Display != want {
					t.Errorf("Display after dragging to %d = %+v, want %+v", to, p.g.Display, want)
				}
			}
		})
	}
}

func TestDisplayPopupButtonsChangeTheirSettings(t *testing.T) {
	with := func(change func(s *tv.Settings)) tv.Settings {
		s := tv.Default()
		change(&s)
		return s
	}
	nesShape := with(func(s *tv.Settings) { s.Shape = tv.NESShape })
	noFrame := with(func(s *tv.Settings) { s.Frame = tv.FrameNone })
	still := with(func(s *tv.Settings) { s.ReduceMotion = true })
	tests := []struct {
		button       string
		before, want tv.Settings
	}{
		{"Light", tv.Default(), tv.Default().With(tv.Light)},
		{"Medium", nesShape.With(tv.Heavy), nesShape},
		{"Heavy", tv.Default(), tv.Default().With(tv.Heavy)},
		{"NES shape", tv.Default(), nesShape},
		{"Fill the glass", nesShape, tv.Default()},
		{"None", tv.Default(), noFrame},
		{"TV", noFrame, tv.Default()},
		{"Reduce motion", tv.Default(), still},
		{"Reduce motion", still, tv.Default()},
	}
	for _, tt := range tests {
		t.Run(tt.button, func(t *testing.T) {
			p := newDisplayPopupPlayer(t, startSize)
			p.g.Display = tt.before
			p.press(tt.button)
			if p.g.Display != tt.want {
				t.Errorf("Display = %+v, want %+v", p.g.Display, tt.want)
			}
			on := tt.button != "Reduce motion" || tt.want.ReduceMotion
			if got := p.setting(tt.button).On; got != on {
				t.Errorf("On = %t after the press, want %t", got, on)
			}
		})
	}
}

func TestDisplayPopupPresetShowsOnlyWhileItMatches(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	p.drag("Glow", 100)
	for _, preset := range []string{"Light", "Medium", "Heavy"} {
		if p.setting(preset).On {
			t.Errorf("%s shows as selected with Glow moved, want none", preset)
		}
	}
	p.press("Heavy")
	if !p.setting("Heavy").On {
		t.Error("Heavy isn't selected after a click on it")
	}
}

func TestDisplayPopupFullscreen(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	p.press("Fullscreen")
	if !p.w.fullscreen || !p.setting("Fullscreen").On {
		t.Errorf("after a click: fullscreen %t, ticked %t, want both", p.w.fullscreen, p.setting("Fullscreen").On)
	}
	p.g.Layout(1920, 1080)
	p.still(1)
	p.checkOpen("in the new size", true)
	p.press("Fullscreen")
	if p.w.fullscreen {
		t.Error("still fullscreen after a second click")
	}
	p.w.fullscreen = true // by Alt+Enter
	if !p.setting("Fullscreen").On {
		t.Error("not ticked after Alt+Enter")
	}
}

func TestDisplayPopupTVSounds(t *testing.T) {
	g, w := newIdleGame()
	s := &fakeSpeaker{}
	g.PlaySound(s)
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	p.click("Display")
	p.still(displayPopupFadeTicks)
	checkTVSounds(t, "as the popup opens", s, true, 0)

	p.press("TV sounds")
	p.still(1)
	checkTVSounds(t, "after a click on TV sounds", s, false, 0)
	if p.setting("TV sounds").On {
		t.Error("still ticked after a click")
	}
	p.press("TV sounds")
	p.still(1)
	checkTVSounds(t, "after a second click", s, true, 0)
	if !p.setting("TV sounds").On {
		t.Error("not ticked after a second click")
	}
}

func TestDisplayPopupSaysWhyAControlIsDim(t *testing.T) {
	noEffects := func(s *tv.Settings) { s.Effects = 0 }
	tests := []struct {
		name    string
		window  image.Point
		change  func(s *tv.Settings)
		control string
		want    string // the reason; "" for a control that can act
	}{
		{"Curve with no effects", startSize, noEffects, "Curve", "Curve: Effects is at 0."},
		{"Glass with no effects", startSize, noEffects, "Glass", "Glass: Effects is at 0."},
		{"Effects with no effects", startSize, noEffects, "Effects", ""},
		{"Overscan with no effects", startSize, noEffects, "Overscan", ""},
		{"Room light with no effects", startSize, noEffects, "Room light", ""},
		{"Shimmer with Reduce motion", startSize, func(s *tv.Settings) { s.ReduceMotion = true }, "Shimmer", "Shimmer: Reduce motion is on."},
		{"Room light with no TV", startSize, func(s *tv.Settings) { s.Frame = tv.FrameNone }, "Room light", "Room light: Frame is None."},
		{"Scanlines in a small window", image.Pt(600, 500), func(*tv.Settings) {}, "Scanlines", "Scanlines: the picture is too small for them."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newDisplayPopupPlayer(t, startSize)
			p.g.Layout(tt.window.X, tt.window.Y)
			tt.change(&p.g.Display)
			p.still(1)
			before := p.g.Display
			p.move(p.onScreen(middle(p.setting(tt.control).Rect)))
			if got := p.setting(tt.control).Enabled; got != (tt.want == "") {
				t.Errorf("Enabled = %t, want %t", got, tt.want == "")
			}
			note, room := p.g.DisplayPopupNote()
			if tt.want != "" && note != tt.want {
				t.Errorf("DisplayPopupNote() = %q, want %q", note, tt.want)
			}
			if got := int(widget.Width(note, widget.Label)); got > room {
				t.Errorf("%q is %d px wide, want %d at most", note, got, room)
			}
			if tt.want != "" {
				p.press(tt.control)
				if p.g.Display != before {
					t.Errorf("a click on it changed Display to %+v", p.g.Display)
				}
			}
		})
	}
}

func TestDisplayPopupTakesTheKeyboard(t *testing.T) {
	g, w := newTrayGame(t)
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	tab, back := widget.Input{Tab: true}, widget.Input{Tab: true, Shift: true}
	p.do(back) // Debugger, the last
	p.do(back)
	p.do(widget.Input{Enter: true})
	p.still(displayPopupFadeTicks)
	p.checkOpen("after Enter on Display", true)
	if got := g.DisplayPopupFocus(); got != "Close" {
		t.Errorf("DisplayPopupFocus() as it opens = %q, want its first control, Close", got)
	}
	for range 4 {
		p.do(tab)
	}
	if got := g.DisplayPopupFocus(); got != "Effects" {
		t.Fatalf("DisplayPopupFocus() 4 on = %q, want Effects", got)
	}
	p.do(widget.Input{Left: true})
	if g.Display.Effects != 95 {
		t.Errorf("Effects after Left = %d, want 95", g.Display.Effects)
	}
	p.do(widget.Input{Space: true})
	if g.Display.Effects != 95 || g.RunControl().State() != debugger.Running {
		t.Error("Space on a slider did something")
	}
	g.Display.Effects = 0
	p.do(tab)
	if note, _ := g.DisplayPopupNote(); note != "Curve: Effects is at 0." {
		t.Errorf("DisplayPopupNote() = %q, want why the focused control is dim", note)
	}
	for range 6 {
		p.do(back)
	}
	if got := g.DisplayPopupFocus(); got != "TV sounds" {
		t.Errorf("DisplayPopupFocus() back past the first = %q, want the last, TV sounds", got)
	}
	p.do(back)
	p.do(widget.Input{Space: true})
	if !g.Display.ReduceMotion {
		t.Error("Space on Reduce motion didn't turn it on")
	}

	p.do(widget.Input{Escape: true})
	if got := g.StripFocus(); got != "Display" {
		t.Errorf("StripFocus() after Esc = %q, want Display, which opened it", got)
	}
	p.do(widget.Input{Escape: true})
	if got := g.StripFocus(); got != "" {
		t.Errorf("StripFocus() after a second Esc = %q, want none", got)
	}
}

func TestDisplayPopupOpenedAgainByKeysHasFocus(t *testing.T) {
	// The mouse moved while it was open, which leaves the strip's focus alone.
	g, w := newTrayGame(t)
	p := displayPopupPlayer{newStripPlayer(t, g, w)}
	back, enter := widget.Input{Tab: true, Shift: true}, widget.Input{Enter: true}
	p.do(back)
	p.do(back)
	p.do(enter)
	p.still(displayPopupFadeTicks)
	p.move(overTV.Add(image.Pt(9, 9)))
	p.do(widget.Input{Escape: true})
	p.do(enter)
	p.still(displayPopupFadeTicks)
	if got := g.DisplayPopupFocus(); got != "Close" {
		t.Errorf("DisplayPopupFocus() = %q, want its first control, Close", got)
	}
}

func TestDisplayPopupOpenedByMouseShowsNoFocus(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	if got := p.g.DisplayPopupFocus(); got != "" {
		t.Errorf("DisplayPopupFocus() = %q, want none until Tab", got)
	}
}

func TestShotOfTheDisplayPopup(t *testing.T) {
	g, _ := newTrayGame(t)
	var out bytes.Buffer
	s := &frontend.Shot{Game: g, Frame: 2, Settings: true, Tabs: 3, Out: &out}
	// The real mouse clicks over the Shot's window meanwhile.
	g.SetInput(func() widget.Input {
		in := g.ReadInput()
		in.Cursor, in.Click, in.Escape = overTV, true, true
		return in
	})
	tickUntilReady(t, s)
	if got := g.DisplayPopupAlpha(); got != 1 {
		t.Errorf("DisplayPopupAlpha() = %v, want 1", got)
	}
	if got := g.StripAlpha(); got != 1 {
		t.Errorf("StripAlpha() = %v, want 1: the popup's button is on it", got)
	}
	if got := g.DisplayPopupFocus(); got != "Medium" {
		t.Errorf("DisplayPopupFocus() = %q, want the third control, Medium", got)
	}
}
