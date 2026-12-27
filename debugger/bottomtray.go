package debugger

// This file is the bottom tray (docs/design/ui.md, 4.8, 4.9 and 4.11),
// drawn with the widget kit. The control row runs along its top: Run,
// Pause, the three steps, and Run to Frame with its field, then the Video
// memory, Audio and Input tabs. Under it, in the Video memory tab, are the
// nametables with the scroll outline and the pattern tables in a palette
// picked under them; audiotab.go and inputtab.go have the others. Beside
// every tab is a column with the state message and the picture caption.
//
// Like the side trays, update lays the tray out into a bottomLayout and
// records a widget.Region for everything the mouse can point at; draw only
// paints the layout. The tray has no explain line of its own: its run
// controls explain in the CPU tray's line, and video memory in the PPU
// tray's.

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// The bottom tray's sizes, in window pixels. The control row is the
// design's 32 px (docs/design/ui.md, 2, Layout), but the padding under the
// views is 2 px, not 8, so the tray keeps the height it had before its
// rebuild and the window still fits a 1080p screen.
const (
	controlRowHeight = 32 // the control row, the rule under it, and a gap
	controlTop       = 3  // the control row's buttons, from the tray's top
	controlRule      = 30 // the rule under the control row, from the tray's top
	bottomPadding    = 2  // under the views

	nametablesScale = 2 // the nametables are drawn at 1/nametablesScale size
	controlGap      = widget.Unit
	groupGap        = widget.PanelGap // between groups of controls
	tabGap          = controlGap / 2  // between the tabs, which are one group
	tabSpineX       = 5               // a tab's channel spine, from its left edge
	tabSpineEnds    = 5               // how far the spine stops short of its top and bottom
	tabNameX        = 15              // a tab's name, from its left edge
	fieldDigits     = 6               // the most the Run to Frame field takes: over 4 hours of Frames

	pickerRowY     = PatternTableSize + captionLine + widget.Unit // the palette picker's first row, below the pattern tables' top
	pickerRow      = 2 * widget.Unit                              // a picker row's height
	pickerLabel    = 4 * widget.Unit                              // the picker row's name, before its palettes
	pickerSwatch   = 12                                           // from one swatch to the next in a group
	pickerGroupGap = widget.Unit                                  // between groups
	pickerInset    = 2                                            // between a group's outline and its swatches
	messageGap     = widget.Unit                                  // between the message and the Reset button
)

// chooseLabel is the label of the button after an error's Reset.
const chooseLabel = "Choose a ROM"

// patternPalettes names the palettes the pattern tables can be drawn in,
// after the Palette panel's rows: BG for the background's, SPR for the
// sprites'.
var patternPalettes = [2 * colorsPerPalette]string{"BG 0", "BG 1", "BG 2", "BG 3", "SPR 0", "SPR 1", "SPR 2", "SPR 3"}

// The scroll window's outline: a light line with a dark one inside it, so
// it shows over any picture.
var (
	outlineLight = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	outlineDark  = color.RGBA{0x00, 0x00, 0x00, 0xFF}
)

// bottomTray is the bottom tray's state from tick to tick.
type bottomTray struct {
	layout bottomLayout
	// runRegions explain in the CPU tray's line, videoRegions in the PPU
	// tray's, and order is them all in reading order, for keyboard focus.
	runRegions, videoRegions, order widget.Regions

	frame      string // the Run to Frame field's digits
	tab        bottomTab
	replay     ReplayStatus // what the Input tab's Replay row shows, from the Debugger
	actions    ReplayActions
	file       string              // the Replay file field's text
	muted      [AudioChannels]bool // the channels the Audio tab shows as muted, from the Debugger
	toggleMute func(AudioChannel)
	chooseROM  func()     // opens the ROM browser, from the Debugger
	audioFlash fieldFlash // the Audio tab's fields
	traces     [AudioChannels]view
	pal        int // the pattern tables' palette, an index into patternPalettes
	nametables view
	patterns   [2]view
	scroll     image.Rectangle // ScrollWindow, from the last update

	held widget.Press // the key the mouse is holding down; the Debugger sets it each tick
}

// noROMText is what the trays say in place of their panels with no ROM in. The
// prompt over the picture's empty well says what to do about it.
const noROMText = "No ROM yet."

// bottomTab is which of the bottom tray's views is open.
type bottomTab int

// The bottom tray's tabs, in the order they sit left to right.
const (
	tabVideoMemory bottomTab = iota
	tabAudio
	tabInput
	tabCount
)

// tabInfo is what each tab is called and its channel's colour.
var tabInfo = [tabCount]struct {
	name    string
	channel color.RGBA
}{
	tabVideoMemory: {"Video", widget.Ch2},
	tabAudio:       {"Audio", widget.Ch3},
	tabInput:       {"Input", widget.Ch4},
}

// button is a thing to press in the bottom tray. Its click is nil when it
// can't work now, and then it is drawn dim and its explanation says why.
type button struct {
	rect    image.Rectangle
	icon    widget.Icon
	label   string
	explain widget.Explanation
	click   func()
}

// state is how b is drawn.
func (b button) state() widget.ButtonState {
	if b.click == nil {
		return widget.ButtonDisabled
	}
	return widget.ButtonNormal
}

// look is how btn is drawn this tick: as its state says, or down while the
// mouse holds it.
func (b *bottomTray) look(btn button) widget.ButtonState { return b.held.Look(btn.rect, btn.state()) }

// textField is the Run to Frame field: where it is, what is typed in it,
// whether it has keyboard focus, which shows its caret, and its
// explanation and click, which is nil when it can't be typed in now.
type textField struct {
	rect    image.Rectangle
	text    string
	focused bool
	explain widget.Explanation
	click   func()
}

// textAt is a line of text and where it goes.
type textAt struct {
	at   image.Point
	text string
}

// bottomLayout is where everything in the bottom tray goes this tick.
type bottomLayout struct {
	tray  image.Rectangle
	noROM bool

	controls []button     // the control row's buttons before the field, in order
	steps    []stepButton // the step buttons among them, for holding one down
	labels   []textAt     // the control row's names for its groups
	field    textField
	goButton button // after the field
	tabs     [tabCount]image.Rectangle
	input    inputLayout
	audio    audioLayout

	nametables    image.Rectangle
	patterns      [2]image.Rectangle
	patternNames  [2]textAt
	pickerNames   [2]textAt
	groups        [len(patternPalettes)]image.Rectangle
	groupColors   [len(patternPalettes)][colorsPerPalette]color.RGBA
	picked        int
	message       []textAt
	stopped       bool            // the message is an error, with the fault mark
	mark          image.Rectangle // the fault mark beside it
	reset         *button         // under an error's message; nil without one
	choose        *button         // Choose a ROM, after reset; nil without one
	caption       [2]textAt
	hint          []textAt // above the caption, how to get the picture larger; empty from 2x up
	captionRegion image.Rectangle
	grid          button
}

// update lays the tray out in tray from console's state, which may be nil
// (no ROM loaded), and draws its views. grid is the grid overlay the
// caption's [#] cycles, and scale the picture's, which the caption names.
// The field's focus is left for the Debugger to set, once it knows.
func (b *bottomTray) update(console *nes.Console, run *RunControl, grid *Grid, tray image.Rectangle, scale int) {
	l := bottomLayout{tray: tray, noROM: console == nil, picked: b.pal}
	b.layoutControls(&l, console, run)
	b.flashAudio(console, run)
	b.layoutViews(&l, console, run)
	b.layoutColumn(&l, console, run, grid, scale)
	b.layout = l
	b.regions()
}

// edit runs a tick of typing into the Run to Frame field, which has focus:
// digits add to it, Backspace takes one away, and Enter is Go. It reports
// whether Enter went.
func (b *bottomTray) edit(console *nes.Console, run *RunControl, in widget.Input) bool {
	for _, c := range in.Chars {
		if c >= '0' && c <= '9' && len(b.frame) < fieldDigits {
			b.frame += string(c)
		}
	}
	if in.Backspace && b.frame != "" {
		b.frame = b.frame[:len(b.frame)-1]
	}
	if !in.Enter {
		return false
	}
	_, goFrame := goControl(console, run, b.frame)
	if goFrame == nil {
		return false
	}
	goFrame()
	return true
}

// block is why a control can't work now, and what would let it, if
// anything does.
type block struct {
	why, fix string
}

// blocked reports what stops every run control working now, if anything
// does: there is no ROM, or emulation stopped.
func blocked(console *nes.Console, run *RunControl) (block, bool) {
	switch {
	case console == nil:
		return block{why: "no ROM loaded"}, true
	case run.State() == Stopped:
		return block{why: "emulation stopped", fix: "Reset to run again."}, true
	}
	return block{}, false
}

// unavailable is the explanation for a control named name that can't work
// now, because of b.
func unavailable(name string, b block) widget.Explanation {
	return widget.Explanation{First: name + ": " + b.why + ".", Second: b.fix}
}

// runControl is a run control's explanation and action: e and action when
// it can work, which it can if nothing blocks the run controls and ok;
// otherwise why it can't, which is notOK if nothing else.
func runControl(console *nes.Console, run *RunControl, name string, e widget.Explanation, ok bool, notOK string, action func()) (widget.Explanation, func()) {
	if b, stopped := blocked(console, run); stopped {
		return unavailable(name, b), nil
	}
	if !ok {
		return unavailable(name, block{why: notOK}), nil
	}
	return e, action
}

// goControl is Go's explanation and action for the field's text: it runs
// to the Frame typed, if that Frame is still ahead.
func goControl(console *nes.Console, run *RunControl, text string) (widget.Explanation, func()) {
	if b, stopped := blocked(console, run); stopped {
		return unavailable("Go", b), nil
	}
	if text == "" {
		return unavailable("Go", block{why: "type a Frame number first"}), nil
	}
	n, err := strconv.ParseUint(text, 10, 64)
	if err != nil || n <= console.PPU.Frame {
		return unavailable("Go", block{why: fmt.Sprintf("Frame %s has started already", text)}), nil
	}
	e := widget.Explanation{First: fmt.Sprintf("Go: run until Frame %d starts, then pause.", n), Second: "Enter in the field does the same."}
	return e, func() { run.RunToFrame(console, n) }
}

// layoutControls lays out the control row along the tray's top.
func (b *bottomTray) layoutControls(l *bottomLayout, console *nes.Console, run *RunControl) {
	x, y := l.tray.Min.X+widget.Unit, l.tray.Min.Y+controlTop
	add := func(icon widget.Icon, label string, e widget.Explanation, click func()) {
		w := widget.ButtonWidth(icon, label)
		l.controls = append(l.controls, button{image.Rect(x, y, x+w, y+lineHeight), icon, label, e, click})
		x += w + controlGap
	}
	name := func(s string) {
		l.labels = append(l.labels, textAt{image.Pt(x, y), s})
		x += int(widget.Width(s, widget.Label)+0.5) + controlGap
	}
	state := run.State()

	e, click := runControl(console, run, "Run", explainRun, state == Paused, "running already", run.Resume)
	add(widget.IconRun, "Run", e, click)
	e, click = runControl(console, run, "Pause", explainPause, state == Running, "paused already", run.Pause)
	add(widget.IconPause, "Pause", e, click)
	x += groupGap - controlGap

	name("Step")
	steps := []struct {
		label, name string
		explain     widget.Explanation
		step        func(*nes.Console)
	}{
		{"Instr", "Step one instruction", explainStepInstruction, run.StepInstruction},
		{"Line", "Step one Scanline", explainStepScanline, run.StepScanline},
		{"Frame", "Step one Frame", explainStepFrame, run.StepFrame},
	}
	for _, s := range steps {
		e, click := runControl(console, run, s.name, s.explain, true, "", func() { s.step(console) })
		add(widget.NoIcon, s.label, e, click)
		if click != nil {
			l.steps = append(l.steps, stepButton{l.controls[len(l.controls)-1].rect, s.step})
		}
	}
	x += groupGap - controlGap

	name("To Frame")
	w := widget.FieldWidth(strings.Repeat("0", fieldDigits))
	l.field = textField{rect: image.Rect(x, y, x+w, y+lineHeight), text: b.frame}
	// The field's click does nothing itself: a click gives it focus, which
	// is what it is for.
	l.field.explain, l.field.click = runControl(console, run, "Run to Frame", explainFrameField, true, "", func() {})
	x += w + controlGap
	e, click = goControl(console, run, b.frame)
	w = widget.ButtonWidth(widget.NoIcon, "Go")
	l.goButton = button{image.Rect(x, y, x+w, y+lineHeight), widget.NoIcon, "Go", e, click}

	// The tabs sit at the row's right end, the last one against the edge.
	right := l.tray.Max.X - widget.Unit
	for tab := tabCount - 1; tab >= 0; tab-- {
		w := widget.ButtonWidth(widget.NoIcon, tabInfo[tab].name) + widget.SpineWidth
		l.tabs[tab] = image.Rect(right-w, y, right, y+lineHeight)
		right -= w + tabGap
	}
}

// layoutViews lays out the nametables and pattern tables under the control
// row, with the palette picker under the pattern tables, and draws them
// from console's PPU. In another tab it lays out that instead.
func (b *bottomTray) layoutViews(l *bottomLayout, console *nes.Console, run *RunControl) {
	top := l.tray.Min.Y + controlRowHeight
	x := l.tray.Min.X + widget.Unit
	l.nametables = image.Rect(x, top, x+NametablesWidth/nametablesScale, top+NametablesHeight/nametablesScale)
	x = l.nametables.Max.X + widget.PanelGap
	for table := range l.patterns {
		l.patterns[table] = image.Rect(x, top, x+PatternTableSize, top+PatternTableSize)
		l.patternNames[table] = textAt{image.Pt(x, top+PatternTableSize), fmt.Sprintf("$%04X", table*patternTableBytes)}
		x += PatternTableSize + widget.Unit
	}
	px := l.patterns[0].Min.X
	for row, name := range []string{"BG", "SPR"} {
		y := top + pickerRowY + row*pickerRow
		l.pickerNames[row] = textAt{image.Pt(px, y+(pickerRow-captionLine)/2), name}
		for i := range colorsPerPalette {
			gx := px + pickerLabel + i*(colorsPerPalette*pickerSwatch+2*pickerInset+pickerGroupGap)
			l.groups[row*colorsPerPalette+i] = image.Rect(gx, y, gx+colorsPerPalette*pickerSwatch+2*pickerInset, y+pickerRow)
		}
	}
	switch b.tab {
	case tabInput:
		b.layoutInput(l, console)
		return
	case tabAudio:
		b.layoutAudio(l, console, run)
		return
	}
	if console == nil {
		return
	}
	p := &console.PPU
	DrawNametables(b.nametables.canvas(NametablesWidth, NametablesHeight), p)
	for table := range b.patterns {
		DrawPatternTable(b.patterns[table].canvas(PatternTableSize, PatternTableSize), p, table, b.pal)
	}
	b.scroll = ScrollWindow(p)
	for pal := range l.groupColors {
		l.groupColors[pal] = paletteColors(p, pal)
	}
}

// layoutColumn lays out the column right of the pattern tables: the state
// message, with Reset under an error, and at its foot the picture caption
// and its grid button, with a hint above them while the picture is at 1x.
func (b *bottomTray) layoutColumn(l *bottomLayout, console *nes.Console, run *RunControl, grid *Grid, scale int) {
	top := l.tray.Min.Y + controlRowHeight
	left, right := l.patterns[1].Max.X+widget.PanelGap, l.tray.Max.X-widget.Unit
	// The column ends far enough above the tray's foot for [#]'s focus
	// outline to fit under it.
	bottom := top + NametablesHeight/nametablesScale - widget.FocusOffset - widget.FocusWidth

	status := noROMText
	if console != nil {
		status = run.Status(console)
		l.stopped = run.State() == Stopped
	}
	x := left
	if l.stopped {
		x += widget.SpineWidth + widget.Unit
	}
	y := top
	for _, line := range widget.Wrap(status, widget.Label, float64(right-x)) {
		l.message = append(l.message, textAt{image.Pt(x, y), line})
		y += lineHeight
	}
	if l.stopped {
		l.mark = image.Rect(left, top, left+widget.SpineWidth, y)
		w := widget.ButtonWidth(widget.NoIcon, "Reset")
		y += messageGap
		l.reset = &button{image.Rect(x, y, x+w, y+lineHeight), widget.NoIcon, "Reset", explainReset, func() { run.Reset(console) }}
		if b.replay.Mode == ReplayPlaying {
			// A Replay can't reproduce a reset, so it would desync.
			l.reset.explain, l.reset.click = unavailable("Reset", block{why: "a Replay is playing, and a reset would desync it"}), nil
		}
		if b.chooseROM != nil {
			x += w + controlGap
			w = widget.ButtonWidth(widget.NoIcon, chooseLabel)
			l.choose = &button{image.Rect(x, y, x+w, y+lineHeight), widget.NoIcon, chooseLabel, explainChooseROM, b.chooseROM}
		}
	}

	caption := PictureCaption(scale, *grid)
	l.caption[0] = textAt{image.Pt(left, bottom-2*lineHeight), caption[0]}
	l.caption[1] = textAt{image.Pt(left, bottom-lineHeight), caption[1]}
	l.captionRegion = image.Rect(left, bottom-2*lineHeight, right, bottom-lineHeight)
	if scale == 1 {
		lines := widget.Wrap("Make the window larger for 2x.", widget.Caption, float64(right-left))
		l.captionRegion.Min.Y -= len(lines) * captionLine
		for i, line := range lines {
			l.hint = append(l.hint, textAt{image.Pt(left, l.captionRegion.Min.Y+i*captionLine), line})
		}
	}
	w := widget.ButtonWidth(widget.NoIcon, "#")
	l.grid = button{
		rect:  image.Rect(right-w, bottom-lineHeight, right, bottom),
		label: "#",
		explain: widget.Explanation{
			First:  "Grid: " + grid.String() + ".",
			Second: "Click to cycle it: off, tiles, pixels, tiles and pixels.",
		},
		click: func() { *grid = grid.Next() },
	}
	if console == nil {
		l.grid.explain, l.grid.click = unavailable("Grid", block{why: "no ROM loaded"}), nil
	}
}

// regions records what the mouse can point at in the layout: the run
// controls, which explain in the CPU tray's line, and video memory, which
// explains in the PPU tray's. Each goes in order too, in reading order:
// the control row, the views and their palette picker, then the column.
func (b *bottomTray) regions() {
	l := &b.layout
	var run, video, order widget.Regions
	add := func(rs *widget.Regions, r image.Rectangle, e widget.Explanation, click func()) {
		rs.Add(r, e, click)
		order.Add(r, e, click)
	}
	// A control that can't work now still takes keyboard focus.
	addControl := func(rs *widget.Regions, r image.Rectangle, e widget.Explanation, click func()) {
		if click != nil {
			add(rs, r, e, click)
			return
		}
		rs.AddDisabled(r, e)
		order.AddDisabled(r, e)
	}
	for _, c := range l.controls {
		addControl(&run, c.rect, c.explain, c.click)
	}
	addControl(&run, l.field.rect, l.field.explain, l.field.click)
	addControl(&run, l.goButton.rect, l.goButton.explain, l.goButton.click)

	add(&video, l.tabs[tabVideoMemory], explainVideoMemory, func() { b.tab = tabVideoMemory })
	add(&run, l.tabs[tabAudio], explainAudio, func() { b.tab = tabAudio })
	add(&run, l.tabs[tabInput], explainInput, func() { b.tab = tabInput })
	if b.tab == tabAudio {
		b.audioRegions(
			func(r image.Rectangle, e widget.Explanation, click func()) { add(&run, r, e, click) },
			func(r image.Rectangle, e widget.Explanation, click func()) { addControl(&run, r, e, click) },
		)
	}
	if b.tab == tabInput {
		for _, ib := range l.input.buttons {
			add(&run, ib.rect, ib.explain, nil)
		}
		for _, t := range l.input.transport {
			addControl(&run, t.rect, t.explain, t.click)
		}
		if f := l.input.file; !f.rect.Empty() {
			addControl(&run, f.rect, f.explain, f.click)
		}
	}
	if b.tab == tabVideoMemory && !l.noROM {
		add(&video, l.nametables, explainNametables, nil)
		for table, r := range l.patterns {
			add(&video, r, widget.Explanation{
				First:  fmt.Sprintf("Pattern table $%04X: 256 tiles of CHR, 8x8 each.", table*patternTableBytes),
				Second: "Drawn in palette " + patternPalettes[l.picked] + ".",
			}, nil)
		}
		for pal, r := range l.groups {
			e := widget.Explanation{First: "Palette " + patternPalettes[pal] + ", for the pattern tables.", Second: "Click to draw the pattern tables in it."}
			if pal == l.picked {
				e.Second = "The pattern tables are drawn in it."
			}
			add(&video, r, e, func() { b.pal = pal })
		}
	}

	if r := l.reset; r != nil {
		addControl(&run, r.rect, r.explain, r.click)
	}
	if c := l.choose; c != nil {
		addControl(&run, c.rect, c.explain, c.click)
	}
	add(&video, l.captionRegion, explainCaption, nil)
	addControl(&video, l.grid.rect, l.grid.explain, l.grid.click)
	b.runRegions, b.videoRegions, b.order = run, video, order
}

// The bottom tray's explanations.
var (
	explainRun = widget.Explanation{
		First:  "Run, F5: run a Frame every 60th of a second.",
		Second: "While paused, Enter runs too.",
	}
	explainPause = widget.Explanation{
		First:  "Pause, F5: stop before the next Frame.",
		Second: "The steps still work while paused.",
	}
	explainStepInstruction = widget.Explanation{
		First:  "Step one instruction, F10: run the next instruction, then pause.",
		Second: "Hold to repeat. A pending reset or interrupt runs instead.",
	}
	explainStepScanline = widget.Explanation{
		First:  "Step one Scanline, F11: run until the PPU reaches the next Scanline.",
		Second: "Hold to repeat. It pauses a Dot or a few into it.",
	}
	explainStepFrame = widget.Explanation{
		First:  "Step one Frame, F12: run until the next Frame starts.",
		Second: "Hold to repeat. It pauses a Dot or a few into it.",
	}
	explainFrameField = widget.Explanation{
		First:  "Run to Frame: the Frame to run to.",
		Second: "Type its number, then Go, or Enter.",
	}
	explainReset = widget.Explanation{
		First:  "Reset: reset the Console, as its reset button does.",
		Second: "It pauses before the first instruction.",
	}
	explainChooseROM = widget.Explanation{
		First:  "Choose a ROM, Ctrl+O: open the ROM browser.",
		Second: "The one chosen powers on in place of this one.",
	}
	explainVideoMemory = widget.Explanation{
		First:  "Video memory: the PPU's nametables and pattern tables, on channel 2.",
		Second: "The pattern tables are drawn in the palette picked under them.",
	}
	explainInput = widget.Explanation{
		First:  "Input: the controller ports and the Replay, on channel 4.",
		Second: "Each button lights while it is held.",
	}
	explainNametables = widget.Explanation{
		First:  "Nametables, $2000-$2FFF, at half size: the background's four screens.",
		Second: "The outline is the part the scroll shows, wrapping at the edges.",
	}
	explainCaption = widget.Explanation{
		First:  "Picture caption: the NES picture's size, and the scale it is drawn at.",
		Second: "The grid's button is below.",
	}
)

// bottomBody is the bottom tray's body, for the tray at tray. Its lower edge
// runs off the foot of the window: the views leave no room for one.
func bottomBody(tray image.Rectangle) image.Rectangle {
	tray.Max.Y += widget.TrayEdge
	return tray
}

// draw paints the layout onto screen.
func (b *bottomTray) draw(screen *ebiten.Image) {
	l := &b.layout
	if l.tray.Empty() {
		return
	}
	// Clipped to the tray: the top row's keys stand so near its edge that their
	// shadows would reach the picture.
	screen = screen.SubImage(l.tray).(*ebiten.Image)
	widget.TrayBody(screen, bottomBody(l.tray))
	widget.HRule(screen, l.tray.Min.X, l.tray.Max.X, l.tray.Min.Y+controlRule)

	for _, c := range l.controls {
		widget.Button(screen, c.rect, c.icon, c.label, b.look(c))
	}
	for _, t := range l.labels {
		widget.Text(screen, t.text, widget.Label, float64(t.at.X), float64(t.at.Y), widget.Dim)
	}
	widget.Button(screen, l.goButton.rect, l.goButton.icon, l.goButton.label, b.look(l.goButton))
	widget.TextField(screen, l.field.rect, l.field.text, l.field.focused)
	for tab, r := range l.tabs {
		state := widget.ButtonNormal
		if bottomTab(tab) == b.tab {
			state = widget.ButtonSelected
		}
		state = b.held.Look(r, state)
		widget.Button(screen, r, widget.NoIcon, "", state)
		spine := image.Rect(r.Min.X+tabSpineX, r.Min.Y+tabSpineEnds, r.Min.X+tabSpineX+widget.SpineWidth, r.Max.Y-tabSpineEnds)
		widget.Fill(screen, spine, tabInfo[tab].channel)
		widget.Text(screen, tabInfo[tab].name, widget.Label, float64(r.Min.X+tabNameX), float64(r.Min.Y), state.LabelColour())
	}

	switch {
	case b.tab == tabInput:
		b.drawInput(screen)
	case b.tab == tabAudio && !l.noROM:
		b.drawAudio(screen)
	case b.tab == tabAudio:
		widget.Text(screen, noROMText, widget.Label, float64(l.nametables.Min.X), float64(l.nametables.Min.Y), widget.Dim)
	case l.noROM:
		for _, well := range [...]image.Rectangle{l.nametables, l.patterns[0], l.patterns[1]} {
			widget.Recess(screen, well)
			widget.Fill(screen, well, widget.Well)
		}
	default:
		b.drawViews(screen)
	}

	if l.stopped {
		widget.Fill(screen, l.mark, widget.Fault)
	}
	for _, t := range l.message {
		widget.Text(screen, t.text, widget.Label, float64(t.at.X), float64(t.at.Y), widget.Silk)
	}
	if r := l.reset; r != nil {
		widget.Button(screen, r.rect, r.icon, r.label, b.look(*r))
	}
	if c := l.choose; c != nil {
		widget.Button(screen, c.rect, c.icon, c.label, b.look(*c))
	}
	for _, t := range l.hint {
		widget.Text(screen, t.text, widget.Caption, float64(t.at.X), float64(t.at.Y), widget.Dim)
	}
	widget.Text(screen, l.caption[0].text, widget.Label, float64(l.caption[0].at.X), float64(l.caption[0].at.Y), widget.Silk)
	widget.Text(screen, l.caption[1].text, widget.Label, float64(l.caption[1].at.X), float64(l.caption[1].at.Y), widget.Dim)
	widget.Button(screen, l.grid.rect, l.grid.icon, l.grid.label, b.look(l.grid))
}

// drawViews paints the nametables with the scroll outline, the pattern
// tables and their names, and the palette picker.
func (b *bottomTray) drawViews(screen *ebiten.Image) {
	l := &b.layout
	widget.Recess(screen, l.nametables)
	b.nametables.draw(screen, l.nametables.Min, 1.0/nametablesScale)
	b.outlineScroll(screen, l.nametables)
	for table, r := range l.patterns {
		widget.Recess(screen, r)
		b.patterns[table].draw(screen, r.Min, 1)
		n := l.patternNames[table]
		widget.Text(screen, n.text, widget.Caption, float64(n.at.X), float64(n.at.Y), widget.Dim)
	}
	for _, n := range l.pickerNames {
		widget.Text(screen, n.text, widget.Caption, float64(n.at.X), float64(n.at.Y), widget.Dim)
	}
	for pal, g := range l.groups {
		widget.WellPanel(screen, g.Inset(1))
		for i, c := range l.groupColors[pal] {
			x := g.Min.X + pickerInset + i*pickerSwatch
			widget.Fill(screen, image.Rect(x, g.Min.Y+pickerInset, x+pickerSwatch-1, g.Max.Y-pickerInset), c)
		}
		// The picked palette is the control's state, so it is marked in
		// silk, as a selected control is: channel colours never show state.
		if pal == l.picked {
			widget.Outline(screen, g, widget.Silk)
		}
	}
}

// outlineScroll outlines the scroll window, and its copies where it wraps,
// on the nametables drawn at bounds; bounds clips away what lies outside.
func (b *bottomTray) outlineScroll(screen *ebiten.Image, bounds image.Rectangle) {
	for _, w := range Wraps(b.scroll) {
		w = image.Rect(w.Min.X/nametablesScale, w.Min.Y/nametablesScale,
			w.Max.X/nametablesScale, w.Max.Y/nametablesScale).Add(bounds.Min)
		strokeRect(screen, w, bounds, outlineLight)
		strokeRect(screen, w.Inset(1), bounds, outlineDark)
	}
}

// strokeRect draws r's edges, one pixel wide, in c, clipped to clip.
func strokeRect(screen *ebiten.Image, r, clip image.Rectangle, c color.RGBA) {
	edges := [...]image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), // top
		image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), // bottom
		image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), // left
		image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), // right
	}
	for _, edge := range edges {
		if edge = edge.Intersect(clip); !edge.Empty() {
			screen.SubImage(edge).(*ebiten.Image).Fill(c)
		}
	}
}
