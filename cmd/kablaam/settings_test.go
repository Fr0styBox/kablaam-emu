package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/settingsfile"
)

// settingsfileRun is a run of kablaam with args and its settings in dir, that
// does play in place of opening the window. It returns the Game and what was
// logged.
func settingsfileRun(t *testing.T, dir string, args []string, play func(g *frontend.Game) error) (*frontend.Game, string, error) {
	t.Helper()
	o, err := parseArgs(args)
	if err != nil {
		t.Fatalf("parseArgs(%q): %v", args, err)
	}
	game := newGame(o, nil)
	var log bytes.Buffer
	err = withSettings(settingsPath(o, dir), game, &log, func() error { return play(game) })
	return game, log.String(), err
}

// settingsfileVolume is a play that turns the volume to v.
func settingsfileVolume(v int) func(g *frontend.Game) error {
	return func(g *frontend.Game) error {
		g.Volume = v
		return nil
	}
}

// settingsfileNothing is a play that changes nothing.
func settingsfileNothing(*frontend.Game) error { return nil }

func TestSettingsSurviveARelaunch(t *testing.T) {
	dir := t.TempDir()
	if _, log, err := settingsfileRun(t, dir, nil, settingsfileVolume(30)); err != nil || log != "" {
		t.Fatalf("the first run: error %v, log %q, want neither", err, log)
	}
	g, log, err := settingsfileRun(t, dir, nil, settingsfileNothing)
	if err != nil || log != "" {
		t.Errorf("the second run: error %v, log %q, want neither", err, log)
	}
	if g.Volume != 30 {
		t.Errorf("Volume = %d, want 30, as the first run left it", g.Volume)
	}
}

func TestLaunchedROMsFolderIsTheROMFolder(t *testing.T) {
	dir, saved, launched := t.TempDir(), t.TempDir(), t.TempDir()
	in := func(folder string) func(g *frontend.Game) error {
		return func(g *frontend.Game) error {
			g.ROMFolder = folder
			return nil
		}
	}
	if _, _, err := settingsfileRun(t, dir, nil, in(saved)); err != nil {
		t.Fatal(err)
	}
	g, _, _ := settingsfileRun(t, dir, []string{filepath.Join(launched, "a.nes")}, settingsfileNothing)
	if g.ROMFolder != launched {
		t.Errorf("ROMFolder = %q, want the launched ROM's, %q", g.ROMFolder, launched)
	}
	if g, _, _ = settingsfileRun(t, dir, nil, settingsfileNothing); g.ROMFolder != launched {
		t.Errorf("ROMFolder on the next run = %q, want it kept, %q", g.ROMFolder, launched)
	}
}

func TestShotRecordAndPlayLeaveTheSettingsAlone(t *testing.T) {
	const defaultVolume, savedVolume = 80, 30
	for _, tt := range []struct {
		name string
		args []string
	}{
		{"shot", []string{"-shot", "out.png"}},
		{"record", []string{"-record", "out.replay", "a.nes"}},
		{"play", []string{"-play", "in.replay", "a.nes"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if _, _, err := settingsfileRun(t, dir, nil, settingsfileVolume(savedVolume)); err != nil {
				t.Fatal(err)
			}
			settingsfileRun(t, dir, tt.args, func(g *frontend.Game) error {
				if g.Volume != defaultVolume {
					t.Errorf("Volume = %d, want the default, %d", g.Volume, defaultVolume)
				}
				g.Volume = 0
				return nil
			})
			if g, _, _ := settingsfileRun(t, dir, nil, settingsfileNothing); g.Volume != savedVolume {
				t.Errorf("Volume on the next run = %d, want %d still", g.Volume, savedVolume)
			}
		})
	}
}

func TestUnwritableSettingsOnlyLog(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	played := false
	_, log, err := settingsfileRun(t, file, nil, func(g *frontend.Game) error { // a file, where the folder should be
		played = true
		return settingsfileVolume(30)(g)
	})
	if !played || err != nil {
		t.Errorf("played, error = %t, %v, want true, nil", played, err)
	}
	if log == "" {
		t.Error("nothing was logged, want why the settings weren't saved")
	}
}

func TestSettingsAreSavedWhenTheRunFails(t *testing.T) {
	dir := t.TempDir()
	lost := errors.New("the audio device is gone")
	_, _, err := settingsfileRun(t, dir, nil, func(g *frontend.Game) error {
		g.Volume = 30
		return lost
	})
	if !errors.Is(err, lost) {
		t.Errorf("error = %v, want the run's, %v", err, lost)
	}
	if g, _, _ := settingsfileRun(t, dir, nil, settingsfileNothing); g.Volume != 30 {
		t.Errorf("Volume = %d, want 30", g.Volume)
	}
}

func TestFirstLaunchedROMsFolderIsKept(t *testing.T) {
	dir, launched := t.TempDir(), t.TempDir()
	if _, _, err := settingsfileRun(t, dir, []string{filepath.Join(launched, "a.nes")}, settingsfileNothing); err != nil {
		t.Fatal(err)
	}
	if g, _, _ := settingsfileRun(t, dir, nil, settingsfileNothing); g.ROMFolder != launched {
		t.Errorf("ROMFolder on the next run = %q, want it kept, %q", g.ROMFolder, launched)
	}
}

// A damaged file may be one the player edited: it is replaced only once there is
// a change to save.
func TestDamagedSettingsStayUntilAChange(t *testing.T) {
	dir := t.TempDir()
	path := settingsPath(options{}, dir)
	const damaged = `{"volume": 30,`
	if err := settingsfile.Save(path, settingsfile.Settings{}); err != nil { // makes its folder
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(damaged), 0o644); err != nil {
		t.Fatal(err)
	}
	g, log, err := settingsfileRun(t, dir, nil, settingsfileNothing)
	if g.Volume != 80 || log == "" || err != nil {
		t.Errorf("Volume, log, error = %d, %q, %v, want 80, why, nil", g.Volume, log, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != damaged {
		t.Errorf("the file = %q, %v, want it as it was", got, err)
	}
	if _, _, err := settingsfileRun(t, dir, nil, settingsfileVolume(20)); err != nil {
		t.Fatal(err)
	}
	if g, log, _ = settingsfileRun(t, dir, nil, settingsfileNothing); g.Volume != 20 || log != "" {
		t.Errorf("Volume, log after a change = %d, %q, want 20 and nothing", g.Volume, log)
	}
}

func TestSettingsPath(t *testing.T) {
	want := filepath.Join("config", "kablaam", "settings.json")
	if got := settingsPath(options{}, "config"); got != want {
		t.Errorf("settingsPath = %q, want %q", got, want)
	}
	if got := settingsPath(options{}, ""); got != "" {
		t.Errorf("settingsPath with no configuration folder = %q, want none", got)
	}
}
