package frontend_test

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The volume control (docs/design/ui.md, 4.5): two buttons in the strip, four
// keys, and the TV's on-screen display.

// volumeOSDTicks is how long the TV shows the volume after a change: 1 s.
const volumeOSDTicks = 60

// fakeTVSound is the part of a fakeSpeaker that is the TV: what it was last set
// to, and how many times it has clicked.
type fakeTVSound struct {
	volume int
	static bool
	clicks int
}

func (s *fakeTVSound) SetVolume(volume int) { s.volume = volume }
func (s *fakeTVSound) SetStatic(on bool)    { s.static = on }
func (s *fakeTVSound) Click()               { s.clicks++ }

// newVolumeGame returns a player at a Game that runs, and what it is heard by.
func newVolumeGame(t *testing.T) (*stripPlayer, *fakeSpeaker) {
	t.Helper()
	g, w := newTrayGame(t)
	g.PressVolumeKeys()
	s := &fakeSpeaker{}
	g.PlaySound(s)
	return newStripPlayer(t, g, w), s
}

// volumeKey runs a tick with key going down.
func (p *stripPlayer) volumeKey(key ebiten.Key) {
	p.t.Helper()
	p.g.PressVolumeKeys(key)
	p.still(1)
	p.g.PressVolumeKeys()
}

// checkVolume fails the test unless the volume is want, in the Game and as heard.
func checkVolume(t *testing.T, g *frontend.Game, s *fakeSpeaker, want int) {
	t.Helper()
	if g.Volume != want {
		t.Errorf("Volume = %d, want %d", g.Volume, want)
	}
	if s.volume != want {
		t.Errorf("the speaker's volume = %d, want %d", s.volume, want)
	}
}

func TestVolumeStartsAt80(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))
	s := &fakeSpeaker{}
	g.PlaySound(s) // before any tick, so that nothing is heard at another volume
	checkVolume(t, g, s, 80)
}

func TestVolumeKeysChangeItByTen(t *testing.T) {
	tests := []struct {
		name string
		key  ebiten.Key
		from int
		want int
	}{
		{"minus", ebiten.KeyMinus, 80, 70},
		{"equals", ebiten.KeyEqual, 80, 90},
		{"the numpad's minus", ebiten.KeyNumpadSubtract, 80, 70},
		{"the numpad's plus", ebiten.KeyNumpadAdd, 80, 90},
		{"minus at 0", ebiten.KeyMinus, 0, 0},
		{"equals at 100", ebiten.KeyEqual, 100, 100},
		{"another key", ebiten.KeyM, 80, 80},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, s := newVolumeGame(t)
			p.g.Volume = tt.from
			p.volumeKey(tt.key)
			checkVolume(t, p.g, s, tt.want)
			p.still(5)
			checkVolume(t, p.g, s, tt.want)
		})
	}
}

func TestStripChangesTheVolume(t *testing.T) {
	p, s := newVolumeGame(t)
	p.click("-")
	checkVolume(t, p.g, s, 70)
	p.control("Volume 70") // fails the test if the strip doesn't say so
	p.click("+")
	p.click("+")
	checkVolume(t, p.g, s, 90)
	p.control("Volume 90")
}

func TestStripLevelIsNotAButton(t *testing.T) {
	p, s := newVolumeGame(t)
	p.click("Volume")
	checkVolume(t, p.g, s, 80)
	if got := p.g.StripReason(); got != "" {
		t.Errorf("StripReason() on the level = %q, want none: it isn't a dim button", got)
	}

	// Tab goes from one button to the other, past it.
	for p.g.StripFocus() != "-" {
		p.do(widget.Input{Tab: true})
	}
	p.do(widget.Input{Tab: true})
	if got := p.g.StripFocus(); got != "+" {
		t.Errorf("StripFocus() after Tab from - = %q, want +", got)
	}
}

func TestStripVolumeButtonsDimAtTheEnds(t *testing.T) {
	tests := []struct {
		volume  int
		control string
		want    string // the reason it is dim; "" for a button that can act
	}{
		{0, "-", "Volume: already at 0, silent."},
		{0, "+", ""},
		{100, "-", ""},
		{100, "+", "Volume: already at 100, the loudest."},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s at %d", tt.control, tt.volume), func(t *testing.T) {
			p, _ := newVolumeGame(t)
			p.g.Volume = tt.volume
			p.hover(tt.control)
			if got := p.control(tt.control).Enabled; got != (tt.want == "") {
				t.Errorf("Enabled = %t, want %t", got, tt.want == "")
			}
			if got := p.g.StripReason(); got != tt.want {
				t.Errorf("StripReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStripVolumeButtonsStayPutAsTheLevelChanges(t *testing.T) {
	p, _ := newVolumeGame(t)
	p.g.Volume = 100
	p.hover("-")
	minus, plus := p.control("-").Rect, p.control("+").Rect
	for range 10 {
		p.do(widget.Input{Click: true, Held: true})
		if got := p.control("-").Rect; got != minus {
			t.Fatalf("at %d the minus is at %v, want it still at %v, under the mouse", p.g.Volume, got, minus)
		}
		if got := p.control("+").Rect; got != plus {
			t.Fatalf("at %d the plus is at %v, want it still at %v", p.g.Volume, got, plus)
		}
	}
	if p.g.Volume != 0 {
		t.Errorf("Volume after 10 presses from 100 = %d, want 0", p.g.Volume)
	}
}

func TestTVShowsTheVolumeAsItChanges(t *testing.T) {
	press := func(p *stripPlayer) { p.volumeKey(ebiten.KeyMinus) }
	tests := []struct {
		name   string
		before func(p *stripPlayer)
		change func(p *stripPlayer)
		want   string
		after  string // what it says once the volume has gone
	}{
		{"a key", func(p *stripPlayer) {}, press, "VOLUME 70", ""},
		{"the strip", func(p *stripPlayer) {}, func(p *stripPlayer) { p.click("+") }, "VOLUME 90", ""},
		{"a key at the end of the range", func(p *stripPlayer) { p.g.Volume = 0 }, press, "VOLUME 0", ""},
		{"over PAUSED", func(p *stripPlayer) { p.g.RunControl().Pause(); p.still(1) }, press, "VOLUME 70", "PAUSED"},
		{"over the channel number", func(p *stripPlayer) {
			if err := p.g.PowerOff(); err != nil {
				p.t.Fatalf("PowerOff() = %v, want nil", err)
			}
		}, press, "VOLUME 70", "3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := newVolumeGame(t)
			tt.before(p)
			tt.change(p)
			for i := range volumeOSDTicks {
				if got := p.g.OSD(); got != tt.want {
					t.Fatalf("tick %d: OSD() = %q, want %q for 1 s", i+1, got, tt.want)
				}
				p.still(1)
			}
			if got := p.g.OSD(); got != tt.after {
				t.Errorf("OSD() after 1 s = %q, want %q", got, tt.after)
			}
		})
	}
}

func TestEachChangeShowsTheVolumeForItsOwnSecond(t *testing.T) {
	p, _ := newVolumeGame(t)
	p.volumeKey(ebiten.KeyMinus)
	p.still(volumeOSDTicks - 1)
	p.volumeKey(ebiten.KeyMinus)
	p.still(volumeOSDTicks - 1)
	if got := p.g.OSD(); got != "VOLUME 60" {
		t.Errorf("OSD() a second after the second change = %q, want VOLUME 60", got)
	}
}

func TestVolumeKeysTypeInTheROMBrowser(t *testing.T) {
	p, s := newVolumeGame(t)
	p.openSheet()
	p.volumeKey(ebiten.KeyMinus)
	p.volumeKey(ebiten.KeyNumpadAdd)
	p.volumeKey(ebiten.KeyNumpadAdd)
	checkVolume(t, p.g, s, 80)
	if got := p.g.OSD(); got != "" {
		t.Errorf("OSD() = %q, want none: the keys were typing", got)
	}
}

func TestVolumeKeysWorkInTheDebugger(t *testing.T) {
	// There is no TV there to say so, so the window's title does.
	p, s := newVolumeGame(t)
	p.g.SetTitle("kablaam - smb.nes")
	p.volumeKey(ebiten.KeyMinus)
	if p.w.title != "kablaam - smb.nes" {
		t.Errorf("the title at the TV = %q, want it as it was", p.w.title)
	}
	p.g.ToggleDebugger()
	p.still(traySlideTicks + volumeOSDTicks)

	p.volumeKey(ebiten.KeyMinus)
	checkVolume(t, p.g, s, 60)
	p.still(volumeOSDTicks - 1)
	if want := "kablaam - smb.nes · Volume 60"; p.w.title != want {
		t.Errorf("the title in the Debugger = %q, want %q", p.w.title, want)
	}
	p.still(1)
	if want := "kablaam - smb.nes"; p.w.title != want {
		t.Errorf("the title after 1 s = %q, want %q", p.w.title, want)
	}
}

func TestVolumeChangesNothingARecordingKeeps(t *testing.T) {
	p, s := newVolumeGame(t)
	p.g.SetLog(io.Discard)
	if err := p.g.StartRecording(filepath.Join(t.TempDir(), "out.replay")); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	p.still(2)
	p.volumeKey(ebiten.KeyMinus)
	p.click("-")
	checkVolume(t, p.g, s, 60)

	r, err := p.g.FinishRecording()
	if err != nil {
		t.Fatalf("FinishRecording: %v", err)
	}
	if len(r.Presses) != 1 || r.Presses[0].Kind != replay.Checkpoint {
		t.Errorf("the Replay's presses = %+v, want only the final checkpoint", r.Presses)
	}
}

func TestVolumeIsInAShotOnlyWhenAsked(t *testing.T) {
	loud := 100
	tests := []struct {
		name   string
		volume *int
		osd    string
		level  string
	}{
		{"not asked for", nil, "", "Volume 80"},
		{"asked for", &loud, "VOLUME 100", "Volume 100"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := newTrayGame(t)
			var out bytes.Buffer
			s := &frontend.Shot{Game: g, Frame: 2 * volumeOSDTicks, Strip: true, Volume: tt.volume, Out: &out}
			// The real keys are pressed over the Shot's window meanwhile.
			g.PressVolumeKeys(ebiten.KeyMinus)
			for range 2*volumeOSDTicks + stripFadeTicks {
				shotTick(t, s, 1)
			}
			if !s.Ready() {
				t.Fatal("Ready() = false, want true at the Shot's Frame")
			}
			if got := g.OSD(); got != tt.osd {
				t.Errorf("OSD() = %q, want %q", got, tt.osd)
			}
			p := &stripPlayer{t: t, g: g, cursor: image.Pt(-1, -1)}
			p.control(tt.level)
		})
	}
}
