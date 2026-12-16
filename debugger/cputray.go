package debugger

// This file is the CPU tray (docs/design/ui.md, 4.8), drawn with the widget
// kit: the registers with P's flags decoded and the cycle count, the
// disassembly around PC with a breakpoint gutter, the breakpoint list, and
// the explain line.
//
// Update lays the tray out into a cpuLayout, which says where everything
// goes and what it says, and records a widget.Region for everything the
// mouse can point at. Draw only paints the layout, so the tests can check
// the tray through Update without a window.

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// cpuField is a field of the Registers panel that can flash.
type cpuField int

const (
	fieldPC cpuField = iota
	fieldSP
	fieldA
	fieldX
	fieldY
	fieldP
	fieldCycles
	cpuFields
)

// fieldNames are the fields' names as the panel labels them.
var fieldNames = [cpuFields]string{"PC", "SP", "A", "X", "Y", "P", "Cycles"}

// fieldExplanations are the fields' explain lines.
var fieldExplanations = [cpuFields]widget.Explanation{
	explainPC, explainSP, explainA, explainX, explainY, explainP, explainCycles,
}

// flashes reports whether a field flashes when its value changes. PC and
// Cycles change on every step, so flashing them would say nothing; ▶ already
// marks PC.
func (f cpuField) flashes() bool { return f != fieldPC && f != fieldCycles }

// cpuTray is the CPU tray's state from tick to tick.
type cpuTray struct {
	explain   widget.ExplainLine
	layout    cpuLayout
	regions   widget.Regions     // what the mouse can point at in layout
	tick      int                // Updates so far, the clock the flash fades by
	values    [cpuFields]uint64  // each field's value at the last Update
	seen      bool               // values holds an Update's values
	changedAt [cpuFields]int     // the tick each field last flashed from
	flashing  [cpuFields]bool    // whether changedAt is set
	strength  [cpuFields]float64 // each field's flash this tick, from 0 to 1
}

// The tray's insets and sizes, in window pixels.
const (
	trayInset       = 3 * widget.Unit / 2 // between the spine and the content: 12
	trayRightInset  = 2 * widget.Unit     // between the content and the tray's right edge
	lineHeight      = 24                  // a Label or Value line
	rowGap          = 4                   // between rows of fields
	labelColumn     = 4 * widget.Unit     // a register's name, before its field
	fieldGap        = 2 * widget.Unit     // between fields on a row
	cyclesWidth     = 20 * widget.Unit    // Cycles' field, right-aligned, room for 13 digits grouped
	gutterWidth     = 3 * widget.Unit     // the disassembly's ▶ and ● columns
	wellInset       = 4                   // inside the disassembly's well, above and below its lines
	breakpointWidth = 10 * widget.Unit    // one entry in the breakpoint list
	breakpointCols  = 4                   // entries to a row
	breakpointRows  = 3                   // rows shown; more are counted, not shown
)

// cpuLayout is where everything in the CPU tray goes this tick.
type cpuLayout struct {
	tray            image.Rectangle
	left, right     int // the content's left and right edges
	noROM           bool
	registersY      int
	fields          [cpuFields]fieldLayout
	flags           image.Point // where P's decoded flags go
	flagText        string
	disassemblyY    int             // the panel name's top
	well            image.Rectangle // the disassembly's well
	lines           []lineLayout
	breakpointsRule int // the rule above the Breakpoints panel
	breakpointsY    int
	breakpoints     []breakpointLayout
	moreBreakpoints int // breakpoints set but not shown
}

// fieldLayout is one register's name and value field.
type fieldLayout struct {
	label image.Point
	field image.Rectangle
	text  string
	align widget.Align
}

// lineLayout is one line of the disassembly.
type lineLayout struct {
	rect, gutter image.Rectangle
	line         DisasmLine
}

// breakpointLayout is one entry in the breakpoint list.
type breakpointLayout struct {
	rect image.Rectangle
	addr uint16
}

// update runs a tick of the CPU tray: the mouse against the regions laid out
// last tick, the flash, then this tick's layout from console's state. A
// field flashes when a step changed it since the last tick.
func (t *cpuTray) update(console *nes.Console, run *RunControl, tray image.Rectangle, in widget.Input) {
	t.explain.Hint = explainHint
	t.explain.Handle(t.regions, in)
	t.tick++
	// Only a step flashes: a run changes everything over whole Frames,
	// whether it is still going or has stopped.
	t.flash(console, run.State() == Paused && run.Reason() == PausedAfterStep)
	t.layout = layoutCPUTray(console, run, tray)
	t.regions = t.layout.regions(run)
}

// flash notes which fields changed since the last Update, flashing those
// that do when flash is set, and works out each field's flash this tick.
func (t *cpuTray) flash(console *nes.Console, flash bool) {
	if console == nil {
		t.seen = false
		return
	}
	values := cpuValues(console)
	for f := range cpuFields {
		if t.seen && flash && f.flashes() && values[f] != t.values[f] {
			t.changedAt[f], t.flashing[f] = t.tick, true
		}
		t.strength[f] = 0
		if t.flashing[f] {
			t.strength[f] = widget.FlashStrength(t.tick - t.changedAt[f])
		}
	}
	t.values, t.seen = values, true
}

// layoutCPUTray lays the tray out in tray from console's state, which may be
// nil (no ROM loaded).
func layoutCPUTray(console *nes.Console, run *RunControl, tray image.Rectangle) cpuLayout {
	l := cpuLayout{
		tray:  tray,
		left:  tray.Min.X + widget.SpineWidth + trayInset,
		right: tray.Max.X - trayRightInset,
	}
	y := tray.Min.Y + headerHeight
	if console == nil {
		l.noROM = true
		return l
	}

	// Registers: PC SP / A X Y / P and its flags / Cycles.
	c := &console.CPU
	l.registersY = y
	y += lineHeight
	values := cpuValues(console)
	row := func(fields ...cpuField) {
		x := l.left
		for _, f := range fields {
			text := fmt.Sprintf("$%02X", values[f])
			if f == fieldPC {
				text = fmt.Sprintf("$%04X", c.PC)
			}
			w := widget.FieldWidth(text)
			l.fields[f] = fieldLayout{
				label: image.Pt(x, y),
				field: image.Rect(x+labelColumn, y, x+labelColumn+w, y+lineHeight),
				text:  text,
			}
			x += labelColumn + w + fieldGap
		}
		y += lineHeight + rowGap
	}
	row(fieldPC, fieldSP)
	row(fieldA, fieldX, fieldY)
	row(fieldP)
	l.flags = image.Pt(l.fields[fieldP].field.Max.X+widget.Unit, l.fields[fieldP].field.Min.Y)
	l.flagText = flags(c.P)
	l.fields[fieldCycles] = fieldLayout{
		label: image.Pt(l.left, y),
		field: image.Rect(l.right-cyclesWidth, y, l.right, y+lineHeight),
		text:  groupDigits(console.Cycles),
		align: widget.AlignRight,
	}
	y += lineHeight

	// The foot of the tray, from the bottom up: the explain line, then the
	// Breakpoints panel. The disassembly takes what is left between.
	bps := run.Breakpoints()
	rows := min(max(1, (len(bps)+breakpointCols-1)/breakpointCols), breakpointRows)
	explainTop := tray.Max.Y - widget.ExplainHeight
	l.breakpointsY = explainTop - widget.Unit - rows*lineHeight - lineHeight
	l.breakpointsRule = l.breakpointsY - widget.Unit
	shown := min(len(bps), breakpointRows*breakpointCols)
	if len(bps) > shown {
		shown-- // the last cell counts the rest
	}
	for i, addr := range bps[:shown] {
		x := l.left + i%breakpointCols*breakpointWidth
		by := l.breakpointsY + lineHeight + i/breakpointCols*lineHeight
		l.breakpoints = append(l.breakpoints, breakpointLayout{image.Rect(x, by, x+breakpointWidth, by+lineHeight), addr})
	}
	l.moreBreakpoints = len(bps) - shown

	// Disassembly, between the registers and the breakpoints.
	y += widget.PanelGap / 2
	l.disassemblyY = y
	y += lineHeight
	bottom := l.breakpointsRule - widget.PanelGap/2
	n := max(1, (bottom-y-2*wellInset)/lineHeight)
	before := n / 3
	lines := Disassemble(console.Peek, c.PC, run.HasBreakpoint, before, n-1-before)
	// The well runs to the panel's foot, whatever is left under the last
	// whole line.
	l.well = image.Rect(l.left, y, l.right, bottom)
	y += wellInset
	for _, line := range lines {
		rect := image.Rect(l.left, y, l.right, y+lineHeight)
		gutter := image.Rect(l.left, y, l.left+gutterWidth, y+lineHeight)
		l.lines = append(l.lines, lineLayout{rect, gutter, line})
		y += lineHeight
	}
	return l
}

// cpuValues is each field's value in console.
func cpuValues(console *nes.Console) [cpuFields]uint64 {
	c := &console.CPU
	return [cpuFields]uint64{uint64(c.PC), uint64(c.SP), uint64(c.A), uint64(c.X), uint64(c.Y), uint64(c.P), console.Cycles}
}

// headerHeight is the tray's title, with padding above and below and the
// rule under it.
const headerHeight = widget.Unit + lineHeight + widget.Unit + widget.Unit

// explainCPU is the explain line for the tray's title.
var explainCPU = widget.Explanation{
	First:  "CPU: the 2A03's 6502 core, on channel 1.",
	Second: "Yellow marks anything that comes from the CPU.",
}

// regions is what the mouse can point at in the layout. The disassembly's
// lines come after their well's other parts, so their gutters, added last,
// sit on top.
func (l *cpuLayout) regions(run *RunControl) widget.Regions {
	var rs widget.Regions
	rs.Add(image.Rect(l.left, l.tray.Min.Y, l.right, l.tray.Min.Y+headerHeight), explainCPU, nil)
	if l.noROM {
		return rs
	}
	for f := range cpuFields {
		fl := l.fields[f]
		r := image.Rectangle{fl.label, fl.field.Max}
		if f == fieldP {
			r.Max.X = l.flags.X + int(widget.Width(l.flagText, widget.Value))
		}
		rs.Add(r, fieldExplanations[f], nil)
	}
	for _, ln := range l.lines {
		rs.Add(ln.rect, InstructionExplanation(ln.line), nil)
		addr := ln.line.Addr
		rs.Add(ln.gutter, gutterExplanation(addr, ln.line.Breakpoint), func() { run.ToggleBreakpoint(addr) })
	}
	for _, bp := range l.breakpoints {
		addr := bp.addr
		rs.Add(bp.rect, breakpointExplanation(addr), func() { run.RemoveBreakpoint(addr) })
	}
	return rs
}

// groupDigits writes n in decimal with its digits in groups of three, split
// by spaces, as the design writes counters: 6 838 112.
func groupDigits(n uint64) string {
	s := strconv.FormatUint(n, 10)
	var out []byte
	for i := range len(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ' ')
		}
		out = append(out, s[i])
	}
	return string(out)
}

// draw paints the layout and the explain line onto screen.
func (t *cpuTray) draw(screen *ebiten.Image) {
	l := &t.layout
	if l.tray.Empty() {
		return
	}
	widget.Fill(screen, l.tray, widget.Bezel)
	body := widget.Spine(screen, l.tray, widget.Ch1)
	left, right := float64(l.left), float64(l.right)

	// The title.
	y := float64(l.tray.Min.Y + widget.Unit)
	widget.Text(screen, "CPU", widget.Heading, left, y, widget.Silk)
	widget.Text(screen, "2A03", widget.Label, left+widget.Width("CPU", widget.Heading)+widget.Unit, y, widget.Dim)
	widget.TextRight(screen, "ch1", widget.Caption, right, y+4, widget.Dim)
	widget.HRule(screen, body.Min.X, body.Max.X, l.tray.Min.Y+headerHeight-widget.Unit)

	if l.noROM {
		widget.Text(screen, "No ROM loaded.", widget.Label, left, float64(l.tray.Min.Y+headerHeight), widget.Dim)
		widget.DrawExplain(screen, body, l.left, &t.explain)
		return
	}

	widget.PanelName(screen, l.left, l.registersY, "Registers", widget.Ch1)
	for f := range cpuFields {
		fl := l.fields[f]
		widget.Text(screen, fieldNames[f], widget.Label, float64(fl.label.X), float64(fl.label.Y), widget.Dim)
		widget.ValueField(screen, fl.field, fl.text, fl.align, widget.Ch1, t.strength[f])
	}
	widget.Text(screen, l.flagText, widget.Value, float64(l.flags.X), float64(l.flags.Y), widget.Silk)

	widget.HRule(screen, body.Min.X, body.Max.X, l.disassemblyY-widget.PanelGap/2)
	widget.PanelName(screen, l.left, l.disassemblyY, "Disassembly", widget.Ch1)
	widget.Fill(screen, l.well, widget.Well)
	digit := widget.Width("0", widget.Value)
	for _, ln := range l.lines {
		t.drawLine(screen, ln, digit)
	}

	widget.HRule(screen, body.Min.X, body.Max.X, l.breakpointsRule)
	widget.PanelName(screen, l.left, l.breakpointsY, "Breakpoints", widget.Ch1)
	if len(l.breakpoints) == 0 {
		widget.Text(screen, "None. Click a line's gutter to add one.", widget.Label, left, float64(l.breakpointsY+lineHeight), widget.Dim)
	}
	for _, bp := range l.breakpoints {
		r := bp.rect
		widget.Dot(screen, float32(r.Min.X)+6, float32(r.Min.Y)+lineHeight/2, 4, widget.Silk)
		widget.Text(screen, fmt.Sprintf("$%04X", bp.addr), widget.Value, float64(r.Min.X+2*widget.Unit), float64(r.Min.Y), widget.Silk)
	}
	if l.moreBreakpoints > 0 {
		last := len(l.breakpoints)
		x := l.left + last%breakpointCols*breakpointWidth
		by := l.breakpointsY + lineHeight + last/breakpointCols*lineHeight
		widget.Text(screen, fmt.Sprintf("+%d more", l.moreBreakpoints), widget.Label, float64(x), float64(by), widget.Dim)
	}

	widget.DrawExplain(screen, body, l.left, &t.explain)
}

// drawLine paints one disassembly line: ▶ at PC on a lighter row, ● at a
// breakpoint, then the address and bytes, dim, and the instruction. digit is
// the width of one Value character, which the columns are counted in.
func (t *cpuTray) drawLine(screen *ebiten.Image, ln lineLayout, digit float64) {
	r, g := ln.rect, ln.gutter
	mid := float32(r.Min.Y) + lineHeight/2
	// ▶ and ● each have a column, so a breakpoint at PC shows both.
	if ln.line.PC {
		widget.Fill(screen, r, widget.Mix(widget.Well, widget.Rule, 0.5))
		widget.Arrow(screen, image.Rect(g.Min.X+3, int(mid)-5, g.Min.X+11, int(mid)+5), widget.Silk)
	}
	if ln.line.Breakpoint {
		widget.Dot(screen, float32(g.Min.X)+17, mid, 4, widget.Silk)
	}
	// Columns in Value characters: the address, two spaces, up to three
	// bytes ("AD 02 20"), two spaces, the instruction.
	x, y := float64(g.Max.X)+4, float64(r.Min.Y)
	widget.Text(screen, fmt.Sprintf("%04X", ln.line.Addr), widget.Value, x, y, widget.Dim)
	widget.Text(screen, fmt.Sprintf("% X", ln.line.Bytes), widget.Value, x+6*digit, y, widget.Dim)
	widget.Text(screen, ln.line.Instruction(), widget.Value, x+16*digit, y, widget.Silk)
}
