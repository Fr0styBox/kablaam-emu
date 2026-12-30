package frontend

// This file is what the Debugger's Input tab asks of the Frontend: the
// transport's Record, Play and Stop (debugger.ReplayActions). Each restarts
// the Console from power-on, since a Replay counts Frames from there.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

// playCheck is the last file CheckPlay parsed and what it found, kept so the
// Input tab, which asks every tick, doesn't read the file every tick.
type playCheck struct {
	file string
	stat string // the file's size and modification time when it was read, so a change to it is noticed
	why  string
	ok   bool // the rest is the answer for file; false after anything that could change it
}

// statOf summarizes the state of file on disk: its size and modification
// time, or what is wrong with it.
func statOf(file string) string {
	info, err := os.Stat(file)
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("%d %s", info.Size(), info.ModTime())
}

// replayActions is what the Input tab's transport does.
func (g *Game) replayActions() debugger.ReplayActions {
	return debugger.ReplayActions{
		CheckRecord: g.checkRecord,
		CheckPlay:   g.checkPlay,
		Record:      func(file string) { g.report(g.StartRecording(file), "") },
		Play:        func(file string) { g.report(g.PlayFile(file), "") },
		Stop:        g.stop,
	}
}

// report puts how an action went in the Input tab's Replay row: err if there
// is one, otherwise ok.
func (g *Game) report(err error, ok string) {
	g.replayMessage = ok
	if err != nil {
		g.replayMessage = err.Error()
	}
}

// checkRecord says why file can't be recorded to: the file exists, and the
// Input tab won't overwrite one without being asked to.
func (g *Game) checkRecord(file string) string {
	if g.Console == nil {
		return "no ROM loaded"
	}
	if _, err := os.Stat(file); err == nil {
		return file + " exists already, and Record won't overwrite it"
	}
	return ""
}

// checkPlay says why file can't be played: it doesn't read as a Replay, or
// the ROM isn't the one it pins.
func (g *Game) checkPlay(file string) string {
	if g.Console == nil {
		return "no ROM loaded"
	}
	stat := statOf(file)
	if !g.playCheck.ok || g.playCheck.file != file || g.playCheck.stat != stat {
		_, err := g.loadReplay(file)
		g.playCheck = playCheck{file: file, stat: stat, ok: true}
		if err != nil {
			g.playCheck.why = err.Error()
		}
	}
	return g.playCheck.why
}

// loadReplay reads the Replay in file, and refuses one that doesn't parse or
// that pins another ROM.
func (g *Game) loadReplay(file string) (*replay.Replay, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := replay.Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if r.ROMHash != g.romHash {
		return nil, errors.New("it was recorded on another ROM")
	}
	return r, nil
}

// restart powers the Console on again with a fresh cartridge built from the
// ROM, so PRG-RAM and CHR-RAM start zeroed as on a first power-on, and with a
// run control that runs: a Replay counts Frames from power-on. Breakpoints
// stay.
func (g *Game) restart() {
	g.stopDrop()
	breakpoints := g.debugger.Run.Breakpoints()
	g.debugger.Run = debugger.RunControl{}
	for _, pc := range breakpoints {
		g.debugger.Run.AddBreakpoint(pc)
	}
	cart, err := loadROM(g.rom)
	if err != nil {
		panic(err) // plugIn only stores a ROM that loaded
	}
	g.cart = cart
	g.powerOn()
}

// StartRecording restarts the Console from power-on and records the run, to
// be written to file by StopRecording. It shuts the Debugger's trays, as
// Record's recording does. It doesn't look at file: the Input tab's Record
// button won't offer a file that exists, but -record replaces one.
func (g *Game) StartRecording(file string) error {
	switch {
	case g.Console == nil:
		return errors.New("record: no ROM is loaded")
	case g.recorder != nil || g.player != nil:
		return errors.New("record: a Replay is running already")
	}
	g.restart()
	if err := g.Record(g.romHash); err != nil {
		return err
	}
	g.recordFile = file
	g.drawer.open = false
	g.playCheck.ok = false
	return nil
}

// Recording reports whether the run is being recorded.
func (g *Game) Recording() bool { return g.recorder != nil }

// StopRecording ends the recording at the Frame the Game has reached and
// writes the Replay to the file StartRecording was given, making the folder
// it sits in if need be. Either way the recording is over.
func (g *Game) StopRecording() error {
	r, err := g.FinishRecording()
	if err != nil {
		return err
	}
	file := g.recordFile
	g.playCheck.ok = false
	if g.refused.recording {
		g.refused = refusal{} // no longer true
	}
	err = writeReplay(file, r)
	g.report(err, "Saved "+file)
	return err
}

// writeReplay writes r to file. The file is only made, or an old one
// replaced, when there is a whole Replay to put in it.
func writeReplay(file string, r *replay.Replay) error {
	var buf bytes.Buffer
	if err := r.Write(&buf); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, buf.Bytes(), 0o644)
}

// PlayFile restarts the Console from power-on and plays the Replay in file.
// It refuses, before restarting, a file that doesn't read as a Replay or
// that pins another ROM.
func (g *Game) PlayFile(file string) error {
	if g.Console == nil {
		return errors.New("play: no ROM is loaded")
	}
	r, err := g.loadReplay(file)
	if err != nil {
		return fmt.Errorf("play: %w", err)
	}
	if g.recorder != nil {
		return errors.New("play: a run can't record and play a Replay at once")
	}
	g.restart()
	return g.Play(filepath.Base(file), g.romHash, r)
}

// stop ends what the Input tab's Stop button ends: the Replay playing, or
// the recording.
func (g *Game) stop() {
	if g.recorder != nil {
		_ = g.StopRecording() // the message says how it went
		return
	}
	g.player = nil
}
