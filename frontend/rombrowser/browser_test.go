package rombrowser_test

import (
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The sheet's times (docs/design/ui.md, 2, Motion, and 4.4), in 60 Hz ticks.
const (
	riseTicks = 18 // 300 ms
	dropTicks = 7  // 120 ms
)

// screen is the window at the size it opens at.
var screen = image.Pt(1568, 994)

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

// gamesFolder is games/nes, with ROMs that run and ones that don't, and a
// folder in it.
func gamesFolder(t *testing.T) string {
	t.Helper()
	nes := filepath.Join(t.TempDir(), "games", "nes")
	if err := os.MkdirAll(filepath.Join(nes, "homebrew"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, rom := range map[string][]byte{
		"Super Mario Bros.nes": ines(0, 2, 1), "Super Mario Bros 3.nes": ines(4, 16, 16),
		"Metroid.nes": ines(1, 8, 0), "homebrew/mine.nes": ines(0, 1, 1),
	} {
		if err := os.WriteFile(filepath.Join(nes, name), rom, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return nes
}

func TestSheetListsAFolder(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	want := []string{"Up to games", "homebrew", "Metroid.nes", "Super Mario Bros 3.nes", "Super Mario Bros.nes"}
	if got := p.b.Rows(); !slices.Equal(got, want) {
		t.Errorf("Rows() = %q, want %q", got, want)
	}
	p.checkSelected("on opening", "Metroid.nes") // the first ROM
}

func TestSheetRisesAndDrops(t *testing.T) {
	p := newPlayer(t)
	if p.b.IsOpen() || p.b.Showing() {
		t.Error("it shows before Open")
	}
	p.b.Open(t.TempDir())
	last := 0.0
	for n := 1; n <= riseTicks; n++ {
		p.still(1)
		if out := p.b.Out(); out <= last {
			t.Fatalf("tick %d of the rise: Out() = %v, want more than %v", n, out, last)
		}
		last = p.b.Out()
	}
	if last != 1 {
		t.Errorf("Out() = %v after 300 ms, want 1", last)
	}
	p.settle()

	p.do(escape)
	if p.b.IsOpen() || !p.b.Showing() {
		t.Error("after Esc, want it shut but still dropping away")
	}
	p.still(dropTicks - 2)
	if !p.b.Showing() {
		t.Error("it was gone a tick early")
	}
	p.still(1)
	if p.b.Showing() {
		t.Errorf("Out() = %v 120 ms after Esc, want it gone", p.b.Out())
	}
}

func TestSheetMovesAtOnceWithReduceMotion(t *testing.T) {
	p := newPlayer(t)
	p.b.Open(t.TempDir())
	p.b.Update(rombrowser.Input{}, screen, true)
	if got := p.b.Out(); got != 1 {
		t.Errorf("Out() = %v a tick after opening, want 1", got)
	}
	p.b.Update(escape, screen, true)
	if p.b.Showing() {
		t.Error("it still shows after Esc, want it gone at once")
	}
}

func TestReadingAFolderDoesNotStallTheWindow(t *testing.T) {
	dir := gamesFolder(t)
	p := newPlayer(t)
	p.files.gate = make(chan struct{})
	p.b.Open(dir)
	p.still(60) // each tick returns, though the folder doesn't

	if got := p.b.Message(); got != "Reading the folder..." {
		t.Errorf("Message() = %q, want Reading the folder...", got)
	}
	if got := p.b.Rows(); !slices.Equal(got, []string{"Up to games"}) {
		t.Errorf("Rows() = %q, want only the way out", got)
	}
	p.checkSelected("while reading", "")
	p.do(enter)
	if p.b.Folder() != dir {
		t.Error("Enter left the folder, want it to do nothing until there is a selection")
	}

	close(p.files.gate)
	p.settle()
	if got := p.b.Message(); got != "" {
		t.Errorf("Message() = %q once read, want none", got)
	}
	p.checkSelected("once read", "Metroid.nes")
}

func TestLeavingAFolderStillBeingRead(t *testing.T) {
	dir := gamesFolder(t)
	p := newPlayer(t)
	slow := make(chan struct{})
	p.files.gate = slow
	p.b.Open(filepath.Join(dir, "homebrew"))
	p.still(60)
	p.do(down) // to Up to nes
	p.do(enter)
	if got := p.b.Folder(); got != dir {
		t.Fatalf("Folder() = %q, want %q", got, dir)
	}
	close(slow) // both answer now; only the second counts
	p.settle()
	p.checkSelected("back in nes", "homebrew")
	if got := len(p.b.Rows()); got != 5 {
		t.Errorf("%d rows, want nes's 5", got)
	}
}

func TestSheetSaysWhenAFolderHasNoROMs(t *testing.T) {
	empty := openAt(t, t.TempDir())
	if got := empty.b.Message(); got != "No NES ROMs in this folder." {
		t.Errorf("Message() = %q in an empty folder", got)
	}
	gone := openAt(t, filepath.Join(t.TempDir(), "gone"))
	if got := gone.b.Message(); got != "This folder couldn't be read: it isn't there any more." {
		t.Errorf("Message() = %q in a folder that is gone", got)
	}
	if got := gone.b.Selected(); !strings.HasPrefix(got, "Up to ") {
		t.Errorf("selected %q in a folder that is gone, want the way out", got)
	}
}

func TestArrowsMoveTheSelection(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	p.do(down)
	p.checkSelected("after Down", "Super Mario Bros 3.nes")
	p.still(1)
	p.do(up)
	p.still(1)
	p.do(up)
	p.checkSelected("after Up twice", "homebrew")
	p.do(rombrowser.Input{End: true})
	p.checkSelected("after End", "Super Mario Bros.nes")
	p.do(down)
	p.checkSelected("after Down at the end", "Super Mario Bros.nes")
	p.do(rombrowser.Input{Home: true})
	p.checkSelected("after Home", "Up to games")
	p.do(up)
	p.checkSelected("after Up at the top", "Up to games")
}

// longFolder is a folder of n ROMs, 000.nes and on.
func longFolder(t *testing.T, n int) string {
	t.Helper()
	files := map[string][]byte{}
	for i := range n {
		files[fmt.Sprintf("%03d.nes", i)] = ines(4, 0, 0)
	}
	return romFolder(t, files)
}

func TestHoldingDownRepeats(t *testing.T) {
	p := openAt(t, longFolder(t, 100))
	hold := func(ticks int) {
		for range ticks {
			p.do(down)
		}
	}
	hold(24)
	p.checkSelected("held for 400 ms", "001.nes")
	hold(1)
	p.checkSelected("a tick later", "002.nes")
	hold(8)
	p.checkSelected("8 ticks on, one row each 4", "004.nes")
	p.still(1)
	hold(1)
	p.checkSelected("let go and pressed again", "005.nes")
}

func TestListScrollsToTheSelection(t *testing.T) {
	p := openAt(t, longFolder(t, 100))
	inSight := func(name string) bool { _, ok := p.b.RowRect(name); return ok }
	if !inSight("000.nes") || inSight("099.nes") {
		t.Fatal("want the first ROM in sight and the last not")
	}
	p.do(rombrowser.Input{End: true})
	if !inSight("099.nes") || inSight("000.nes") {
		t.Error("after End, want the last ROM in sight and the first not")
	}
	p.do(rombrowser.Input{PageUp: true})
	page := p.b.VisibleRows() - 1
	p.checkSelected("a page up", fmt.Sprintf("%03d.nes", 99-page))
	p.do(rombrowser.Input{PageDown: true})
	p.checkSelected("a page down", "099.nes")

	// The wheel scrolls without moving the selection.
	p.do(rombrowser.Input{Wheel: 1000})
	if !inSight("Up to " + filepath.Base(filepath.Dir(p.b.Folder()))) {
		t.Error("after the wheel up, want the top row in sight")
	}
	p.checkSelected("after the wheel", "099.nes")
	p.still(1)
	if inSight("099.nes") {
		t.Error("the list went back to the selection by itself")
	}
}

func TestChoosingAROM(t *testing.T) {
	dir := gamesFolder(t)
	doubleClick := func(p *player) {
		r, ok := p.b.RowRect("Super Mario Bros.nes")
		if !ok {
			t.Fatal("the ROM's row isn't in sight")
		}
		p.press(clickAt(middle(r)), clickAt(middle(r)))
	}
	tests := []struct {
		name string
		do   func(p *player)
	}{
		{"with Enter", func(p *player) { p.press(rombrowser.Input{End: true}, enter) }},
		{"with a gamepad's A", func(p *player) { p.press(rombrowser.Input{End: true}, padA) }},
		{"with a double-click", doubleClick},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := openAt(t, dir)
			tt.do(p)
			if len(p.chosen) != 1 {
				t.Fatalf("%d ROMs chosen, want 1", len(p.chosen))
			}
			rom := p.chosen[0]
			if rom.Name != "Super Mario Bros.nes" || !slices.Equal(rom.Data, ines(0, 2, 1)) {
				t.Errorf("chose %q, %d bytes, want Super Mario Bros.nes and its file", rom.Name, len(rom.Data))
			}
		})
	}
}

// middle is the centre of r.
func middle(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }

func TestTwoSlowClicksOnlySelect(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	r, _ := p.b.RowRect("Super Mario Bros.nes")
	p.do(clickAt(middle(r)))
	p.checkSelected("after a click", "Super Mario Bros.nes")
	p.still(31) // more than half a second
	p.press(clickAt(middle(r)))
	if len(p.chosen) != 0 {
		t.Error("two slow clicks chose the ROM, want them only to select it")
	}
}

func TestClicksOnTwoRowsAreNotADoubleClick(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	a, _ := p.b.RowRect("homebrew")
	b, _ := p.b.RowRect("Super Mario Bros.nes")
	p.press(clickAt(middle(a)), clickAt(middle(b)))
	if len(p.chosen) != 0 {
		t.Error("clicks on two rows chose the second, want them only to select it")
	}
}

func TestAROMThatCannotRunSaysWhy(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	p.checkSelected("on opening", "Metroid.nes")
	if got, want := p.b.Why(), "Mapper 1 (MMC1) isn't supported yet, so this ROM can't be powered on."; got != want {
		t.Errorf("Why() = %q, want %q", got, want)
	}
	r, _ := p.b.RowRect("Metroid.nes")
	p.press(enter, padA, clickAt(middle(r)), clickAt(middle(r)))
	if len(p.chosen) != 0 || !p.b.IsOpen() {
		t.Error("it was chosen, want nothing to happen")
	}
	p.do(rombrowser.Input{End: true})
	if got := p.b.Why(); got != "" {
		t.Errorf("Why() = %q on a ROM that runs, want none", got)
	}
}

func TestAChosenROMThatCannotBeReadSaysWhy(t *testing.T) {
	dir := gamesFolder(t)
	p := openAt(t, dir)
	if err := os.Remove(filepath.Join(dir, "Super Mario Bros.nes")); err != nil {
		t.Fatal(err)
	}
	p.press(rombrowser.Input{End: true}, enter)
	if len(p.chosen) != 0 {
		t.Error("it was chosen, want it refused")
	}
	if got, want := p.b.Why(), "This file couldn't be read: it isn't there any more."; got != want {
		t.Errorf("Why() = %q, want %q", got, want)
	}
	p.do(up)
	if got := p.b.Why(); strings.Contains(got, "couldn't be read") {
		t.Errorf("Why() = %q on another row, want its own", got)
	}
}

func TestReadingAChosenROMDoesNotStallTheWindow(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	p.files.gate = make(chan struct{})
	p.do(rombrowser.Input{End: true})
	p.do(enter)
	p.still(60)
	if got := p.b.Why(); got != "Reading Super Mario Bros.nes..." {
		t.Errorf("Why() = %q, want it to say it is reading", got)
	}
	p.do(escape) // changing one's mind
	close(p.files.gate)
	p.still(60)
	if p.b.Showing() || len(p.chosen) != 0 {
		t.Error("the ROM was chosen after Esc, want it forgotten")
	}
}

func TestChangingFolder(t *testing.T) {
	dir := gamesFolder(t)
	p := openAt(t, dir)
	p.press(up, enter)
	if got, want := p.b.Folder(), filepath.Join(dir, "homebrew"); got != want {
		t.Fatalf("Folder() = %q, want %q", got, want)
	}
	p.checkSelected("in homebrew", "mine.nes")
	p.press(rombrowser.Input{Home: true}, enter)
	if got := p.b.Folder(); got != dir {
		t.Fatalf("Folder() = %q after going up, want %q", got, dir)
	}
	p.checkSelected("back in nes", "homebrew")

	r, _ := p.b.RowRect("homebrew")
	p.press(clickAt(middle(r)), clickAt(middle(r)))
	if got, want := p.b.Folder(), filepath.Join(dir, "homebrew"); got != want {
		t.Errorf("Folder() = %q after a double-click, want %q", got, want)
	}
}

func TestDrivesAreInTheSameList(t *testing.T) {
	root := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)
	p := openAt(t, root)
	p.press(rombrowser.Input{Home: true})
	p.checkSelected("at the top of the root", "Up to the drives")
	p.press(enter)
	if got := p.b.Rows(); !slices.Equal(got, []string{`C:\`, `D:\`}) {
		t.Errorf("Rows() = %q, want the drives and nothing above them", got)
	}
}

func TestGamepadBGoesBackThenCloses(t *testing.T) {
	dir := gamesFolder(t)
	p := openAt(t, dir)
	p.press(up, padA)
	p.press(padB)
	if got := p.b.Folder(); got != dir || !p.b.IsOpen() {
		t.Fatalf("after B: Folder() = %q, IsOpen() = %t, want back in %q", got, p.b.IsOpen(), dir)
	}
	p.checkSelected("after B", "homebrew")
	p.press(padB)
	if p.b.IsOpen() {
		t.Error("a second B left it open, want it closed: there is nowhere to go back to")
	}

	p.b.Open(dir)
	p.settle()
	p.press(padB)
	if p.b.IsOpen() {
		t.Error("B left a sheet just opened open, want the last visit's folders forgotten")
	}
}

func TestTypingFiltersTheList(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	p.press(typed("MARIO"))
	if got := p.b.Rows(); !slices.Equal(got, []string{"Super Mario Bros 3.nes", "Super Mario Bros.nes"}) {
		t.Errorf("Rows() = %q, want the two Marios, whatever the case", got)
	}
	p.checkSelected("after typing", "Super Mario Bros 3.nes")

	p.press(typed(" 3")) // each word anywhere in the name
	if got := p.b.Rows(); !slices.Equal(got, []string{"Super Mario Bros 3.nes"}) {
		t.Errorf("Rows() = %q for %q", got, p.b.Filter())
	}
	p.press(typed("x"))
	if got := p.b.Message(); got != `Nothing here matches "MARIO 3x".` {
		t.Errorf("Message() = %q", got)
	}
	p.press(enter) // nothing is selected
	p.press(backspace, backspace, backspace)
	if got := p.b.Filter(); got != "MARIO" {
		t.Errorf("Filter() = %q after three Backspaces, want MARIO", got)
	}

	p.press(escape)
	if got := p.b.Filter(); got != "" || !p.b.IsOpen() {
		t.Errorf("after Esc: Filter() = %q, IsOpen() = %t, want it cleared and still open", got, p.b.IsOpen())
	}
	if got := len(p.b.Rows()); got != 5 {
		t.Errorf("%d rows with the filter cleared, want 5", got)
	}
	p.press(escape)
	if p.b.IsOpen() {
		t.Error("a second Esc left it open")
	}
}

func TestFilterStartsAgainInAnotherFolder(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	p.press(typed(" ")) // no name starts with one
	if got := p.b.Filter(); got != "" {
		t.Errorf("Filter() = %q after a space alone, want none", got)
	}
	p.press(typed("home"), enter)
	if got := p.b.Filter(); got != "" || len(p.b.Rows()) != 2 {
		t.Errorf("in homebrew: Filter() = %q, Rows() = %q, want no filter and 2 rows", got, p.b.Rows())
	}
}

func TestCloseButtonCloses(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	p.do(clickAt(middle(p.b.CloseRect())))
	if p.b.IsOpen() {
		t.Error("it is still open")
	}
}

func TestHintNamesTheControlsInUse(t *testing.T) {
	p := openAt(t, gamesFolder(t))
	if got := p.b.Hint(); !strings.Contains(got, "Up/Down") || strings.Contains(got, "Enter") {
		t.Errorf("Hint() = %q on a ROM that can't run, want the keyboard's, without powering on", got)
	}
	p.do(rombrowser.Input{End: true})
	if got := p.b.Hint(); !strings.Contains(got, "Enter or double-click to power on") {
		t.Errorf("Hint() = %q on a ROM that runs, want it to offer powering on", got)
	}
	p.do(rombrowser.Input{Home: true})
	if got := p.b.Hint(); !strings.Contains(got, "open the folder") {
		t.Errorf("Hint() = %q on a folder, want it to offer opening it", got)
	}
	p.do(rombrowser.Input{Down: true, Pad: true})
	if got := p.b.Hint(); !strings.Contains(got, "D-pad") || strings.Contains(got, "Enter") {
		t.Errorf("Hint() = %q after the gamepad, want its controls", got)
	}
	p.do(typed("m"))
	if got := p.b.Hint(); !strings.Contains(got, "Up/Down") || !strings.Contains(got, "Esc clears the filter") {
		t.Errorf("Hint() = %q after typing, want the keyboard's, and what Esc does now", got)
	}
}

func TestReopeningKeepsThePlace(t *testing.T) {
	dir := gamesFolder(t)
	p := openAt(t, dir)
	p.press(rombrowser.Input{End: true}, escape)
	if err := os.WriteFile(filepath.Join(dir, "Zelda.nes"), ines(0, 1, 1), 0o644); err != nil {
		t.Fatal(err)
	}
	p.b.Open(dir)
	p.settle()
	p.checkSelected("open again", "Super Mario Bros.nes")
	if !slices.Contains(p.b.Rows(), "Zelda.nes") {
		t.Error("a ROM added since isn't listed, want the folder read again")
	}
}

func TestSheetFitsTheWindow(t *testing.T) {
	tests := []struct {
		name    string
		window  image.Point
		minRows int
	}{
		{"the window as it opens", image.Pt(1568, 994), 16},
		{"fullscreen at 1080p", image.Pt(1920, 1080), 16},
		{"the smallest", image.Pt(256, 240), 4},
		{"wide and low", image.Pt(1920, 240), 4},
		{"narrow and tall", image.Pt(256, 1000), 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := openAt(t, longFolder(t, 40))
			p.b.Update(rombrowser.Input{}, tt.window, false)
			sheet := p.b.SheetRect()
			if !sheet.In(image.Rectangle{Max: tt.window}) || sheet.Max.Y != tt.window.Y || sheet.Dx() != tt.window.X {
				t.Errorf("the sheet is at %v, want it across the foot of %v", sheet, tt.window)
			}
			if got := p.b.VisibleRows(); got < tt.minRows {
				t.Errorf("VisibleRows() = %d, want at least %d", got, tt.minRows)
			}
			for name, r := range map[string]image.Rectangle{"Close": p.b.CloseRect(), "the first ROM": rowRect(t, p, "000.nes")} {
				if !r.In(sheet) {
					t.Errorf("%s is at %v, off the sheet, %v", name, r, sheet)
				}
			}
		})
	}
}

func rowRect(t *testing.T, p *player, name string) image.Rectangle {
	t.Helper()
	r, ok := p.b.RowRect(name)
	if !ok {
		t.Fatalf("%s isn't in sight", name)
	}
	return r
}

func TestLongNamesAreShortened(t *testing.T) {
	const s = "Super Mario Bros. 3 (USA) (Rev 1).nes"
	full := widget.Width(s, widget.Label)
	if got := rombrowser.Fit(s, widget.Label, full); got != s {
		t.Errorf("Fit = %q in room enough, want it whole", got)
	}
	if got := rombrowser.Fit(s, widget.Label, full/2); !strings.HasPrefix(got, "Super Mario") || !strings.HasSuffix(got, "...") || widget.Width(got, widget.Label) > full/2 {
		t.Errorf("Fit = %q in half the room, want its start, an ellipsis, and to fit", got)
	}
	if got := rombrowser.FitEnd(s, widget.Label, full/2); !strings.HasPrefix(got, "...") || !strings.HasSuffix(got, "(Rev 1).nes") || widget.Width(got, widget.Label) > full/2 {
		t.Errorf("FitEnd = %q in half the room, want an ellipsis, its end, and to fit", got)
	}
}
