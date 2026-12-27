package rombrowser

import (
	"context"
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The sheet's times, in 60 Hz ticks.
const (
	riseTicks = 18 // 300 ms: it rises, as the Debugger's trays slide
	dropTicks = 7  // 120 ms: it drops away

	repeatDelay = 24 // 400 ms: how long Up or Down is held before it repeats
	repeatEvery = 4  // then a row each this many ticks

	doubleClickTicks = 30 // half a second: the longest between a double-click's clicks
	readingTicks     = 12 // 200 ms: how long a read goes on before the sheet says so
)

// outMax is the sheet's position when it is all the way up. It is a multiple of
// both times, so each tick moves it a whole number.
const outMax = riseTicks * dropTicks

// wheelRows is how many rows a notch of the mouse wheel scrolls.
const wheelRows = 3

// Input is a tick's input. Up and Down are true while they are held, on the
// keyboard or a gamepad. Wheel and Pad say what they are, and each other field is
// true on the tick its key or button went down.
type Input struct {
	widget.Input

	Up, Down         bool
	PageUp, PageDown bool
	Home, End        bool
	Wheel            float64 // notches of the mouse wheel, positive to scroll up

	Choose, Back bool // a gamepad's A and B
	Pad          bool // whether any of it is from a gamepad, for the hint
}

// ROM is a ROM the player chose.
type ROM struct {
	Name string // the file's name
	Data []byte
}

// row is a row of the list.
type row struct {
	Entry
	up bool // the way up to the folder above, in Name
}

// label is the row's name as the list shows it.
func (r row) label() string {
	switch {
	case !r.up:
		return r.Name
	case r.Name == DriveList:
		return "Up to the drives"
	default:
		return "Up to " + folderName(r.Name)
	}
}

// folderName is the last part of folder's path, or all of it for a root.
func folderName(folder string) string {
	if name := filepath.Base(folder); name != string(filepath.Separator) {
		return name
	}
	return folder
}

// Browser is the sheet. Make one with New.
type Browser struct {
	files Files
	open  bool // whether it is up or rising, rather than gone or dropping
	pos   int  // how far it has risen, up to outMax

	folder  string
	history []string // the folders B goes back through, the latest last
	entries []Entry  // what is in folder; nil until it is read
	listErr error    // why folder couldn't be read
	listing *job[[]Entry]
	waited  int    // ticks since the listing or the ROM last began to be read
	want    string // the label to select once folder is read; "" for the first ROM

	filter   string
	rows     []row // what the list shows of the entries
	selected int   // the selected row, or -1 for none
	top      int   // the first row in sight
	wheel    float64

	loading *job[ROM] // the chosen ROM being read
	failure string    // why the chosen ROM couldn't be powered on

	held       int // ticks Up or Down has been held, negative for Up
	sinceClick int // ticks since a row was clicked
	clicked    int // that row, or -1 for none
	byPad      bool

	layout layout
	canvas *ebiten.Image // the sheet drawn whole; made by the first Draw that shows it
}

// New is a Browser of files, shut.
func New(files Files) *Browser {
	return &Browser{files: files, selected: -1, clicked: -1}
}

// Open raises the sheet and reads folder. In the folder it showed last, it
// selects what was selected then.
func (b *Browser) Open(folder string) {
	if b.open {
		return
	}
	want := ""
	if folder == b.folder {
		want = b.Selected()
	}
	b.open = true
	b.history = nil
	b.enter(folder, want)
}

// Close drops the sheet away, and gives up on anything it was reading.
func (b *Browser) Close() {
	b.open = false
	b.listing.stop()
	b.loading.stop()
	b.listing, b.loading = nil, nil
}

// IsOpen reports whether the sheet is up or rising. It takes the player's input
// while it is.
func (b *Browser) IsOpen() bool { return b.open }

// Showing reports whether any of the sheet is on the screen.
func (b *Browser) Showing() bool { return b.open || b.pos > 0 }

// AtRest reports whether the sheet has finished moving and reading.
func (b *Browser) AtRest() bool {
	if !b.open {
		return b.pos == 0
	}
	return b.pos == outMax && b.listing == nil && b.loading == nil
}

// Folder is the folder the sheet lists, or DriveList.
func (b *Browser) Folder() string { return b.folder }

// Selected is the selected row's name as the list shows it, or "" for none.
func (b *Browser) Selected() string {
	r, ok := b.selectedRow()
	if !ok {
		return ""
	}
	return r.label()
}

// Listed reports whether Folder has been read, and could be.
func (b *Browser) Listed() bool { return b.open && b.listing == nil && b.listErr == nil }

// Failed reports whether Folder couldn't be read.
func (b *Browser) Failed() bool { return b.open && b.listing == nil && b.listErr != nil }

// Fail says why the ROM just chosen couldn't be powered on. The sheet stays open.
func (b *Browser) Fail(why string) { b.failure = why }

// out is how far the sheet has risen, from 0 to 1, by smoothstep, as the
// Debugger's trays slide.
func (b *Browser) out() float64 {
	t := float64(b.pos) / outMax
	return t * t * (3 - 2*t)
}

// Update runs a tick of the sheet on a screen of the given size. It returns the
// ROM the player chose, on the tick it has been read. The caller powers it on
// and closes the sheet, or calls Fail.
func (b *Browser) Update(in Input, screen image.Point, reduceMotion bool) (ROM, bool) {
	b.noteDevice(in)
	if l := layOut(screen); l != b.layout {
		b.layout = l
		b.reveal()
	}
	b.takeListing()
	rom, chosen := b.takeROM()
	if b.open && !chosen {
		b.handle(in)
	}
	b.scroll(0)
	b.slide(reduceMotion)
	return rom, chosen
}

// noteDevice keeps whether the player last used a gamepad, for the hint.
func (b *Browser) noteDevice(in Input) {
	switch {
	case in.Pad || in.Choose || in.Back:
		b.byPad = true
	case in.Up, in.Down, in.PageUp, in.PageDown, in.Home, in.End, in.Wheel != 0,
		in.Click, in.Enter, in.Escape, in.Backspace, len(in.Chars) > 0:
		b.byPad = false
	}
}

// slide moves the sheet a tick toward up or gone.
func (b *Browser) slide(reduceMotion bool) {
	rise, drop := outMax/riseTicks, outMax/dropTicks
	if reduceMotion {
		rise, drop = outMax, outMax
	}
	if b.open {
		b.pos = min(b.pos+rise, outMax)
	} else {
		b.pos = max(b.pos-drop, 0)
	}
}

// enter goes to folder, and starts reading it. want is the label to select
// there, or "" for the first ROM.
func (b *Browser) enter(folder, want string) {
	b.listing.stop()
	b.folder, b.want, b.filter = folder, want, ""
	b.entries, b.listErr = nil, nil
	b.waited, b.clicked = 0, -1
	b.listing = start(func(ctx context.Context) ([]Entry, error) { return b.files.List(ctx, folder) })
	b.fill()
	b.selectRow(-1)
	b.top = 0
}

// takeListing takes the folder's listing once it has been read. A row the player
// selected meanwhile stays selected.
func (b *Browser) takeListing() {
	b.waited++
	r, ok := b.listing.poll()
	if !ok {
		return
	}
	b.listing = nil
	if moved := b.Selected(); moved != "" {
		b.want = moved
	}
	b.entries, b.listErr = r.value, r.err
	b.fill()
	b.selectLabel(b.want)
}

// takeROM takes the chosen ROM once it has been read.
func (b *Browser) takeROM() (ROM, bool) {
	r, ok := b.loading.poll()
	if !ok {
		return ROM{}, false
	}
	b.loading = nil
	if r.err != nil {
		_, b.failure = Reason(r.err)
		return ROM{}, false
	}
	return r.value, true
}

// fill puts in rows the entries the filter lets through, after the way up,
// which it hides.
func (b *Browser) fill() {
	b.rows = b.rows[:0]
	if up, ok := b.files.Parent(b.folder); ok && b.filter == "" {
		b.rows = append(b.rows, row{Entry: Entry{Name: up, Folder: true}, up: true})
	}
	words := strings.Fields(strings.ToLower(b.filter))
	for _, e := range b.entries {
		if matches(e.Name, words) {
			b.rows = append(b.rows, row{Entry: e})
		}
	}
}

// matches reports whether name has every one of words in it, which are in
// lower case.
func matches(name string, words []string) bool {
	name = strings.ToLower(name)
	for _, w := range words {
		if !strings.Contains(name, w) {
			return false
		}
	}
	return true
}

// selectLabel selects the row labelled want. With none, it selects the first
// ROM, or the first row in a folder without one.
func (b *Browser) selectLabel(want string) {
	firstROM := -1
	for i, r := range b.rows {
		if want != "" && r.label() == want {
			b.selectRow(i)
			return
		}
		if firstROM < 0 && !r.Folder {
			firstROM = i
		}
	}
	if firstROM < 0 && len(b.rows) > 0 {
		firstROM = 0
	}
	b.selectRow(firstROM)
}

// selectRow selects row i, or none for -1, and scrolls it into sight.
func (b *Browser) selectRow(i int) {
	b.selected, b.failure = i, ""
	b.reveal()
}

// reveal scrolls the selected row into sight, if there is one.
func (b *Browser) reveal() {
	if b.selected >= 0 {
		b.top = min(b.top, b.selected)
		b.top = max(b.top, b.selected-b.layout.visible+1)
	}
}

// selectedRow is the selected row, if there is one.
func (b *Browser) selectedRow() (row, bool) {
	if b.selected < 0 || b.selected >= len(b.rows) {
		return row{}, false
	}
	return b.rows[b.selected], true
}

// scroll scrolls the list down by n rows, as far as it goes.
func (b *Browser) scroll(n int) {
	b.top = max(0, min(b.top+n, len(b.rows)-b.layout.visible))
}

// handle runs a tick's input. While a chosen ROM is being read, only closing
// the sheet does anything.
func (b *Browser) handle(in Input) {
	if b.loading != nil {
		if in.Escape || in.Back || b.closeClicked(in) {
			b.Close()
		}
		return
	}
	b.sinceClick++
	b.move(in)
	b.edit(in)
	switch {
	case b.closeClicked(in):
		b.Close()
	case in.Escape && b.filter != "":
		label := b.Selected()
		b.filter = ""
		b.fill()
		b.selectLabel(label)
	case in.Escape:
		b.Close()
	case in.Back:
		b.back()
	case in.Enter, in.Choose:
		b.activate()
	case in.Click:
		b.click(in.Cursor)
	}
}

// atMouse reports whether the sheet takes the mouse: once it has stopped
// moving, so nothing slides under a click.
func (b *Browser) atMouse() bool { return b.pos == outMax }

// closeClicked reports whether in clicks the Close button.
func (b *Browser) closeClicked(in Input) bool {
	return in.Click && b.atMouse() && in.Cursor.In(b.layout.onScreen(b.layout.close))
}

// move moves the selection on the arrows, the D-pad and the paging keys, and
// scrolls on the wheel.
func (b *Browser) move(in Input) {
	switch {
	case in.Up == in.Down:
		b.held = 0
	case in.Down:
		b.held = max(b.held, 0) + 1
	default:
		b.held = min(b.held, 0) - 1
	}
	held := max(b.held, -b.held)
	if held == 1 || held > repeatDelay && (held-repeatDelay-1)%repeatEvery == 0 {
		b.moveBy(b.held / held)
	}

	page := max(b.layout.visible-1, 1) // a row stays in sight, to keep one's place
	switch {
	case in.PageUp:
		b.moveBy(-page)
	case in.PageDown:
		b.moveBy(page)
	case in.Home:
		b.moveBy(-len(b.rows))
	case in.End:
		b.moveBy(len(b.rows))
	}

	// A trackpad's notches are fractions, which add up.
	b.wheel += in.Wheel * wheelRows
	rows := int(b.wheel)
	b.wheel -= float64(rows)
	b.scroll(-rows)
}

// moveBy moves the selection n rows down, as far as it goes. With none, it
// selects the first row.
func (b *Browser) moveBy(n int) {
	if len(b.rows) == 0 {
		return
	}
	if b.selected < 0 {
		b.selectRow(0)
		return
	}
	b.selectRow(max(0, min(b.selected+n, len(b.rows)-1)))
}

// edit types into the filter, which selects the first match. Emptying it keeps
// the selection.
func (b *Browser) edit(in Input) {
	filter := []rune(b.filter)
	if in.Backspace && len(filter) > 0 {
		filter = filter[:len(filter)-1]
	}
	for _, c := range in.Chars {
		// A name doesn't start with a space, so one alone isn't a filter.
		if unicode.IsPrint(c) && (c != ' ' || len(filter) > 0) {
			filter = append(filter, c)
		}
	}
	if string(filter) == b.filter {
		return
	}
	label := b.Selected()
	b.filter = string(filter)
	b.fill()
	switch {
	case b.filter == "":
		b.selectLabel(label)
	case len(b.rows) > 0:
		b.selectRow(0)
	default:
		b.selectRow(-1)
	}
}

// click selects the row under the mouse at cursor, and the second click of a
// double-click activates it.
func (b *Browser) click(cursor image.Point) {
	if !b.atMouse() {
		return
	}
	for i := range b.layout.visible {
		at := b.top + i
		if at >= len(b.rows) || !cursor.In(b.layout.onScreen(b.layout.row(i))) {
			continue
		}
		double := at == b.clicked && b.sinceClick <= doubleClickTicks
		b.selectRow(at)
		b.clicked, b.sinceClick = at, 0
		if double {
			b.clicked = -1
			b.activate()
		}
		return
	}
}

// activate opens the selected folder, or reads the selected ROM to power it on.
// It does nothing for one that can't run.
func (b *Browser) activate() {
	r, ok := b.selectedRow()
	switch {
	case !ok || r.Err != nil:
	case r.up:
		b.goTo(r.Name)
	case r.Folder:
		b.goTo(filepath.Join(b.folder, r.Name))
	default:
		path := filepath.Join(b.folder, r.Name)
		b.failure, b.waited = "", 0
		b.loading = start(func(context.Context) (ROM, error) {
			data, err := b.files.Read(path)
			return ROM{Name: r.Name, Data: data}, err
		})
	}
}

// goTo enters folder, for back to come back from.
func (b *Browser) goTo(folder string) {
	b.history = append(b.history, b.folder)
	b.enter(folder, b.labelIn(folder))
}

// back returns to the folder before this one, or closes the sheet in the one
// it opened at.
func (b *Browser) back() {
	last := len(b.history) - 1
	if last < 0 {
		b.Close()
		return
	}
	folder := b.history[last]
	b.history = b.history[:last]
	b.enter(folder, b.labelIn(folder))
}

// labelIn is what the current folder is called in the list of folder, if it is
// in it, so that going up selects where one came from.
func (b *Browser) labelIn(folder string) string {
	if up, ok := b.files.Parent(b.folder); !ok || up != folder {
		return ""
	}
	return folderName(b.folder)
}

// message is what the list says in place of ROMs, or "".
func (b *Browser) message() string {
	switch {
	case b.listing != nil:
		if b.waited < readingTicks {
			return "" // most folders are read before anyone could read this
		}
		return "Reading the folder..."
	case b.listErr != nil:
		return "This folder couldn't be read: " + cause(b.listErr) + "."
	case b.filter != "" && len(b.rows) == 0:
		return fmt.Sprintf("Nothing here matches %q.", b.filter)
	case b.filter == "" && b.folder != DriveList && !hasROM(b.entries):
		return "No NES ROMs in this folder."
	default:
		return ""
	}
}

// hasROM reports whether any of entries is a ROM.
func hasROM(entries []Entry) bool {
	for _, e := range entries {
		if !e.Folder {
			return true
		}
	}
	return false
}

// why is the footer's line about the selected row: why it can't be powered on,
// or how that is going.
func (b *Browser) why() string {
	r, ok := b.selectedRow()
	switch {
	case !ok:
		return ""
	case b.loading != nil && b.waited >= readingTicks:
		return "Reading " + r.Name + "..."
	case b.failure != "":
		return b.failure
	default:
		return r.Why()
	}
}

// hint is the footer's line about the controls, for whichever the player used
// last. It offers nothing that can't be done now.
func (b *Browser) hint() string {
	switch {
	case b.loading != nil && b.byPad:
		return "B closes."
	case b.loading != nil:
		return "Esc closes."
	}
	r, ok := b.selectedRow()
	act := ""
	if ok && r.Err == nil {
		act = "power on"
		if r.Folder {
			act = "open the folder"
		}
	}
	if b.byPad {
		if act != "" {
			act = "A to " + act + ".   "
		}
		return act + "D-pad to move.   B to go back."
	}
	if act != "" {
		act = "Enter or double-click to " + act + ".   "
	}
	esc := "Esc closes."
	if b.filter != "" {
		esc = "Esc clears the filter."
	}
	return act + "Up/Down to move.   Typing filters the list.   " + esc
}
