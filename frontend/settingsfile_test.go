package frontend_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/settingsfile"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// What the Game keeps between runs (docs/design/ui.md, 4.6). The file itself is
// tested in its own package, settingsfile.

func TestSettingsStartAtTheDefaults(t *testing.T) {
	g, _ := newIdleGame()
	want := settingsfile.Settings{Display: tv.Default(), Volume: 80, TVSounds: true}
	if got := g.Settings(); got != want {
		t.Errorf("Settings() = %+v, want %+v", got, want)
	}
}

func TestUseSettings(t *testing.T) {
	g, w := newIdleGame()
	want := settingsfile.Settings{
		Display: tv.Settings{Effects: 40, Overscan: 10, Frame: tv.FrameNone, ReduceMotion: true},
		Volume:  30, Fullscreen: true, ROMFolder: t.TempDir(),
	}
	g.UseSettings(want)
	if g.Display != want.Display || g.Volume != want.Volume || g.TVSounds || g.ROMFolder != want.ROMFolder {
		t.Errorf("Display, Volume, TVSounds, ROMFolder = %+v, %d, %t, %q, want those of %+v",
			g.Display, g.Volume, g.TVSounds, g.ROMFolder, want)
	}
	if !w.fullscreen {
		t.Error("the window isn't fullscreen, want it so")
	}
	if got := g.Settings(); got != want {
		t.Errorf("Settings() before a tick = %+v, want %+v", got, want)
	}
	tick(t, g, 1)
	if got := g.Settings(); got != want {
		t.Errorf("Settings() after a tick = %+v, want %+v", got, want)
	}
}

func TestSettingsFollowThePlayer(t *testing.T) {
	p := newDisplayPopupPlayer(t, startSize)
	for _, label := range []string{"Heavy", "NES shape", "None", "Fullscreen", "Reduce motion", "TV sounds"} {
		p.press(label)
	}
	want := settingsfile.Settings{
		Display: tv.Settings{
			Effects: 100, Curve: 100, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90,
			RoomLight: 70, Overscan: 25, Shape: tv.NESShape, Frame: tv.FrameNone, ReduceMotion: true,
		},
		Volume: 80, Fullscreen: true,
	}
	if got := p.g.Settings(); got != want {
		t.Errorf("Settings() = %+v, want %+v", got, want)
	}
}

// Once the window has closed, Ebitengine says it isn't fullscreen.
func TestSettingsKeepFullscreenAfterTheWindowCloses(t *testing.T) {
	g, w := newIdleGame()
	w.fullscreen = true
	tick(t, g, 1)
	w.fullscreen = false
	if !g.Settings().Fullscreen {
		t.Error("Fullscreen = false, want true, as on the last tick")
	}
}

func TestSettingsHaveTheFoldersFullPath(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, folder, want string }{
		{"none chosen", "", ""},
		{"the one kablaam was run from", ".", dir},
		{"one under it", "tv", filepath.Join(dir, "tv")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := newIdleGame()
			g.ROMFolder = tt.folder
			if got := g.Settings().ROMFolder; got != tt.want {
				t.Errorf("ROMFolder = %q, want %q", got, tt.want)
			}
		})
	}
}

// settingsfileBrowse opens the ROM browser in a Game whose settings have folder.
func settingsfileBrowse(t *testing.T, folder string) (*stripPlayer, *frontend.Game) {
	t.Helper()
	g, w := newIdleGame()
	s := g.Settings()
	s.ROMFolder = folder
	g.UseSettings(s)
	p := newStripPlayer(t, g, w)
	p.keys(frontend.BrowseKeys{Open: true})
	p.settleSheet()
	return p, g
}

func TestBrowserOpensAtTheSavedFolder(t *testing.T) {
	dir := romFolder(t)
	_, g := settingsfileBrowse(t, dir)
	if g.ROMFolder != dir || g.BrowserSelected() != "a.nes" {
		t.Errorf("ROMFolder, the selected row = %q, %q, want %q, a.nes", g.ROMFolder, g.BrowserSelected(), dir)
	}
}

func TestBrowserWithTheSavedFolderGone(t *testing.T) {
	here := romFolder(t)
	t.Chdir(here)
	gone := filepath.Join(t.TempDir(), "gone")
	p, g := settingsfileBrowse(t, gone)
	if !g.BrowserOpen() || g.BrowserSelected() != "a.nes" {
		t.Fatalf("open, the selected row = %t, %q, want the folder kablaam was run from, at a.nes", g.BrowserOpen(), g.BrowserSelected())
	}
	p.do(widget.Input{Escape: true})
	if g.BrowserOpen() {
		t.Error("the browser is open after Esc, want it shut")
	}
}

// Until the browser is opened, a folder on a drive that is unplugged is kept.
func TestSettingsKeepAFolderThatIsGone(t *testing.T) {
	g, _ := newIdleGame()
	s := g.Settings()
	s.ROMFolder = filepath.Join(t.TempDir(), "gone")
	g.UseSettings(s)
	tick(t, g, 1)
	if got := g.Settings(); got != s {
		t.Errorf("Settings() = %+v, want %+v", got, s)
	}
}
