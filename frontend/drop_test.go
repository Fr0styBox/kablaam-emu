package frontend_test

import (
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// A ROM dropped on the window (docs/design/ui.md, 4.3). errorplate_test.go
// checks the plate that says why one wasn't loaded. Ebitengine's own part, from
// the drop to the file system it gives, needs a live window.

const (
	badROMText    = "That file isn't an NES ROM: it has no iNES header. Nothing was loaded."
	recordingText = "A Replay is recording, and can't reproduce a change of ROM. Nothing was loaded."
)

// dropFiles drops files on p's window, and runs ticks until they are read.
func dropFiles(p *stripPlayer, files fs.FS) {
	p.t.Helper()
	p.g.SetDropped(func() fs.FS { return files })
	p.still(1)
	p.g.SetDropped(func() fs.FS { return nil })
	for deadline := time.Now().Add(10 * time.Second); p.g.DropPending(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			p.t.Fatal("the dropped file was never read")
		}
		p.still(1)
	}
}

// dropFile drops one file on p's window.
func dropFile(p *stripPlayer, name string, data []byte) {
	p.t.Helper()
	dropFiles(p, fstest.MapFS{name: {Data: data}})
}

// newDropPlayer is a player at an idle TV, or with a game running.
func newDropPlayer(t *testing.T, running bool) *stripPlayer {
	t.Helper()
	if running {
		g, w := newTrayGame(t)
		return newStripPlayer(t, g, w)
	}
	g, w := newIdleGame()
	return newStripPlayer(t, g, w)
}

// openDropTrays opens the Debugger and waits for its trays.
func openDropTrays(p *stripPlayer) {
	p.t.Helper()
	p.g.ToggleDebugger()
	p.still(traySlideTicks + rulerFadeTicks)
}

func TestDroppingAROMPowersItOn(t *testing.T) {
	for _, running := range []bool{false, true} {
		name := "on the idle TV"
		if running {
			name = "over a running game"
		}
		t.Run(name, func(t *testing.T) {
			p := newDropPlayer(t, running)
			old := p.g.Console
			dropFile(p, "dropped.nes", nromFile(loopForever))

			checkTV(t, p.g, frontend.SignalSnow, "3", false)
			p.still(powerOnTick)
			checkTV(t, p.g, frontend.SignalGame, "3", false)
			if p.g.Console == nil || p.g.Console == old {
				t.Error("want a new Console, with the dropped ROM")
			}
			if p.w.title != "kablaam - dropped.nes" {
				t.Errorf("window title = %q, want kablaam - dropped.nes", p.w.title)
			}
		})
	}
}

func TestDroppingAROMOnTheDebuggerPowersOnAtOnce(t *testing.T) {
	p := newDropPlayer(t, true)
	openDropTrays(p)
	old := p.g.Console
	dropFile(p, "dropped.nes", nromFile(loopForever))

	if p.g.Console == nil || p.g.Console == old {
		t.Error("want a new Console at once: there is no TV to cut to black")
	}
}

func TestDroppingAFileThatCannotRunChangesNothing(t *testing.T) {
	for _, debugger := range []bool{false, true} {
		name := "in the Console view"
		if debugger {
			name = "in the Debugger view"
		}
		t.Run(name, func(t *testing.T) {
			p := newDropPlayer(t, true)
			if debugger {
				openDropTrays(p)
			}
			console, title := p.g.Console, p.w.title
			dropFile(p, "bad.nes", badROM)

			if got := p.g.PlateText(); got != badROMText {
				t.Errorf("the plate says %q, want %q", got, badROMText)
			}
			frame := p.g.Console.PPU.Frame
			p.still(3)
			if p.g.Console != console || p.g.Console.PPU.Frame != frame+3 {
				t.Error("the game didn't play on, want it left as it was")
			}
			if p.w.title != title {
				t.Errorf("window title = %q, want %q still", p.w.title, title)
			}
			if err := p.g.Err(); err != nil {
				t.Errorf("Err() = %v, want nil: the game that is in runs", err)
			}
		})
	}
}

func TestDroppingWhileRecordingIsRefused(t *testing.T) {
	// Whatever it is: the recording comes first.
	t.Run("a ROM", func(t *testing.T) {
		checkRecordingRefuses(t, fstest.MapFS{"dropped.nes": {Data: nromFile(loopForever)}})
	})
	t.Run("a folder", func(t *testing.T) { checkRecordingRefuses(t, fstest.MapFS{"games/dropped.nes": {}}) })
}

// checkRecordingRefuses drops files while recording, and checks that they are
// refused until the recording stops.
func checkRecordingRefuses(t *testing.T, files fs.FS) {
	t.Helper()
	p := newDropPlayer(t, true)
	p.g.SetLog(io.Discard)
	if err := p.g.StartRecording(filepath.Join(t.TempDir(), "out.replay")); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	console := p.g.Console
	dropFiles(p, files)

	if !p.g.Recording() || p.g.Console != console {
		t.Error("the recording didn't go on, want it untouched")
	}
	if got := p.g.PlateText(); got != recordingText {
		t.Errorf("the plate says %q, want %q", got, recordingText)
	}
	if got := p.g.PlateNote(); got != "F7 stops the recording." {
		t.Errorf("the plate's note = %q, want how to stop the recording", got)
	}
	if got := plateLabels(p.g); got != "Close" {
		t.Errorf("the plate's buttons = %s, want only Close: no ROM can be chosen", got)
	}

	if err := p.g.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}
	if got := p.g.PlateText(); got != "" {
		t.Errorf("after the recording stops, the plate says %q, want it gone", got)
	}
}

func TestDroppingWithTheBrowserOpenShutsIt(t *testing.T) {
	tests := []struct {
		name  string
		rom   []byte
		plate string
	}{
		{"a ROM that runs", nromFile(loopForever), ""},
		{"a file that isn't a ROM", badROM, badROMText},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newDropPlayer(t, false)
			p.openSheet()
			dropFile(p, "dropped.nes", tt.rom)
			if p.g.BrowserOpen() {
				t.Error("the ROM browser is still open, want it shut: it hides the TV")
			}
			if got := p.g.PlateText(); got != tt.plate {
				t.Errorf("the plate says %q, want %q", got, tt.plate)
			}
		})
	}
}

// slowFS is a drive that doesn't answer until gate is closed.
type slowFS struct {
	fstest.MapFS
	gate chan struct{}
}

func (s slowFS) Open(name string) (fs.File, error) {
	<-s.gate
	return s.MapFS.Open(name)
}

func TestALaterChoiceBeatsASlowDrop(t *testing.T) {
	p := newDropPlayer(t, false)
	slow := slowFS{fstest.MapFS{"slow.nes": {Data: nromFile(loopForever)}}, make(chan struct{})}
	p.g.SetDropped(func() fs.FS { return slow })
	p.still(1) // and the window goes on while the drive is slow
	p.g.SetDropped(func() fs.FS { return nil })
	choose(t, p.g, "chosen.nes", nromFile(loopForever))
	close(slow.gate)
	time.Sleep(10 * time.Millisecond)
	p.still(powerOnTick)

	if p.w.title != "kablaam - chosen.nes" {
		t.Errorf("window title = %q, want kablaam - chosen.nes, chosen after the drop", p.w.title)
	}
}

func TestOpeningTheBrowserGivesUpOnASlowDrop(t *testing.T) {
	p := newDropPlayer(t, false)
	slow := slowFS{fstest.MapFS{"slow.nes": {Data: badROM}}, make(chan struct{})}
	defer close(slow.gate)
	p.g.SetDropped(func() fs.FS { return slow })
	p.still(1)
	p.g.SetDropped(func() fs.FS { return nil })
	p.openSheet()

	if p.g.DropPending() || !p.g.BrowserOpen() {
		t.Error("the drop would still land and shut the browser, want it given up on")
	}
}

func TestTheReasonGoes(t *testing.T) {
	tests := []struct {
		name string
		do   func(p *stripPlayer)
	}{
		{"with Close", func(p *stripPlayer) { clickPlate(p, "Close") }},
		{"with Esc", func(p *stripPlayer) { p.do(widget.Input{Escape: true}) }},
		{"when the ROM browser opens", func(p *stripPlayer) { p.keys(frontend.BrowseKeys{Open: true}) }},
		{"when a ROM is dropped", func(p *stripPlayer) { dropFile(p, "good.nes", nromFile(loopForever)) }},
		{"with the power", func(p *stripPlayer) {
			if err := p.g.PowerOff(); err != nil {
				p.t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newDropPlayer(t, true)
			p.g.ROMFolder = romFolder(t)
			dropFile(p, "bad.nes", badROM)
			if p.g.PlateText() == "" {
				t.Fatal("no plate after dropping a bad file")
			}
			tt.do(p)
			if got := p.g.PlateText(); got != "" {
				t.Errorf("the plate still says %q, want it gone", got)
			}
		})
	}
}

func TestThePlateTakesThePromptsPlace(t *testing.T) {
	p := newDropPlayer(t, false)
	p.g.ROMFolder = romFolder(t)
	dropFile(p, "bad.nes", badROM)
	checkTV(t, p.g, frontend.SignalSnow, "3", false)

	// A gamepad can still open the browser, as with the prompt there.
	p.keys(frontend.BrowseKeys{Input: rombrowser.Input{Choose: true}})
	if !p.g.BrowserOpen() {
		t.Error("a gamepad's A didn't open the ROM browser")
	}
	p.do(widget.Input{Escape: true})
	checkTV(t, p.g, frontend.SignalSnow, "3", true)
}

// plateLabels is the plate's buttons' labels, with commas between.
func plateLabels(g *frontend.Game) string {
	var labels []string
	for _, c := range g.PlateControls() {
		labels = append(labels, c.Label)
	}
	return strings.Join(labels, ", ")
}
