package rombrowser_test

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The iNES file's parts, in bytes.
const (
	prgBank = 0x4000
	chrBank = 0x2000
)

// ines returns an iNES file for a mapper number, with its PRG-ROM in 16 KiB
// banks and its CHR-ROM in 8 KiB banks.
func ines(mapper byte, prgBanks, chrBanks int) []byte {
	header := []byte{'N', 'E', 'S', 0x1A, byte(prgBanks), byte(chrBanks), mapper << 4, mapper & 0xF0, 0, 0, 0, 0, 0, 0, 0, 0}
	return append(header, make([]byte, prgBanks*prgBank+chrBanks*chrBank)...)
}

// romFolder makes a folder holding files, by name, and the folders named.
func romFolder(t *testing.T, files map[string][]byte, folders ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range folders {
		if err := os.Mkdir(filepath.Join(dir, f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// gatedFiles is a Disk whose reads wait while gate is set, until it is closed.
type gatedFiles struct {
	rombrowser.Disk
	gate chan struct{}
}

func (f *gatedFiles) wait() {
	if f.gate != nil {
		<-f.gate
	}
}

func (f *gatedFiles) List(ctx context.Context, folder string) ([]rombrowser.Entry, error) {
	f.wait()
	return f.Disk.List(ctx, folder)
}

func (f *gatedFiles) Read(path string) ([]byte, error) {
	f.wait()
	return f.Disk.Read(path)
}

// player plays with a Browser, a tick at a time.
type player struct {
	t      *testing.T
	b      *rombrowser.Browser
	files  *gatedFiles
	chosen []rombrowser.ROM // each ROM the Browser said was chosen
}

func newPlayer(t *testing.T) *player {
	t.Helper()
	files := &gatedFiles{Disk: rombrowser.Disk{Drives: func() []string { return []string{`C:\`, `D:\`} }}}
	return &player{t: t, b: rombrowser.New(files), files: files}
}

// openAt opens the sheet at folder, and waits for it to rise and list it.
func openAt(t *testing.T, folder string) *player {
	t.Helper()
	p := newPlayer(t)
	p.b.Open(folder)
	p.settle()
	return p
}

// do runs a tick with in.
func (p *player) do(in rombrowser.Input) {
	if rom, ok := p.b.Update(in, screen, false); ok {
		p.chosen = append(p.chosen, rom)
	}
}

// still runs n ticks with nothing pressed.
func (p *player) still(n int) {
	for range n {
		p.do(rombrowser.Input{})
	}
}

// settle runs ticks until the sheet is at rest with nothing left to read.
func (p *player) settle() {
	p.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !p.b.AtRest(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			p.t.Fatal("the sheet never settled")
		}
		p.still(1)
	}
}

// press runs a tick with each of ins, settling after each.
func (p *player) press(ins ...rombrowser.Input) {
	p.t.Helper()
	for _, in := range ins {
		p.do(in)
		p.settle()
	}
}

// Presses.
var (
	enter     = rombrowser.Input{Input: widget.Input{Enter: true}}
	escape    = rombrowser.Input{Input: widget.Input{Escape: true}}
	backspace = rombrowser.Input{Input: widget.Input{Backspace: true}}
	down      = rombrowser.Input{Down: true}
	up        = rombrowser.Input{Up: true}
	padA      = rombrowser.Input{Choose: true}
	padB      = rombrowser.Input{Back: true}
)

// typed is s typed in a tick.
func typed(s string) rombrowser.Input {
	return rombrowser.Input{Input: widget.Input{Chars: []rune(s)}}
}

// clickAt is a click at a point.
func clickAt(at image.Point) rombrowser.Input {
	return rombrowser.Input{Input: widget.Input{Cursor: at, Click: true, Held: true}}
}

func (p *player) checkSelected(when, want string) {
	p.t.Helper()
	if got := p.b.Selected(); got != want {
		p.t.Errorf("%s: selected %q, want %q", when, got, want)
	}
}

// middle is the centre of r.
func middle(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }
