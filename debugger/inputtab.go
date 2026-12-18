package debugger

// This file is the bottom tray's Input tab (docs/design/ui.md, 4.8), on
// channel 4: each port's controller drawn with its buttons lit while held,
// the strobe and shift register, and the Replay's transport and position.
//
// The tab only reads the Console: the controllers' Buttons and Shift and
// the Console's ControllerStrobe (ADR 0003). The Replay row shows what the
// Frontend puts in Debugger.Replay. The transport's Record, Play and Stop
// act through Debugger.ReplayActions, which the Frontend fills in: the tab
// never starts or stops a run itself. A button that can't act now is dim
// and says why.

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// ReplayMode is what the Frontend is doing with a Replay.
type ReplayMode int

// The Replay modes. The zero value is idle.
const (
	ReplayIdle ReplayMode = iota
	ReplayRecording
	ReplayPlaying
)

// ReplayStatus is the Replay the Input tab's row shows. The Frontend fills
// it in.
type ReplayStatus struct {
	Mode ReplayMode
	Name string // the Replay's file name
	// Frame is where the run is, counted from power-on, and Total how many
	// Frames the Replay runs to; Total is 0 while recording, when the end
	// isn't known.
	Frame, Total int
	Checkpoints  []int // the Frames the Replay's checkpoints are at
	// Message is what the last Record, Play or Stop came to, such as the
	// file written or why it couldn't be; empty says nothing.
	Message string
}

// StopRecordingKey ends a recording: the trays are shut while one runs, so
// the Stop button can't be pressed.
const StopRecordingKey = ebiten.KeyF7

// ReplayActions is what the Input tab's transport asks of the Frontend. The
// zero value does nothing, and each button then says it can't.
type ReplayActions struct {
	// CheckRecord and CheckPlay say why file can't be recorded to or played
	// now, or return "" if it can. The tab asks every tick, so they should be
	// cheap.
	CheckRecord, CheckPlay func(file string) string
	// Record and Play restart the Console from power-on and start the run;
	// Stop ends the one that is running. The tab calls them only when the
	// matching check passed, and the Frontend reports how they went through
	// ReplayStatus.Message.
	Record, Play func(file string)
	Stop         func()
}

// replayFileChars is the most the Replay file field takes.
const replayFileChars = 32

// The Input tab's sizes, in window pixels.
const (
	padCell     = 16 // one square of the D-pad
	padSize     = 3 * padCell
	pillWidth   = 32 // Select and Start
	pillHeight  = 10
	roundRadius = 10 // B and A
	portHeight  = lineHeight + padSize
	portGap     = widget.Unit

	// Offsets of a controller's parts, from the left of its port's area.
	selectX = padSize + 2*widget.Unit
	startX  = selectX + pillWidth + widget.Unit
	roundB  = startX + pillWidth + 2*widget.Unit + roundRadius
	roundA  = roundB + 2*roundRadius + widget.Unit
	textX   = roundA + roundRadius + 2*widget.Unit // the strobe and shift text
)

// controllerButtons is a controller's buttons in the order they are laid
// out, with the names the explanations use.
var controllerButtons = [...]struct {
	name   string
	button nes.Buttons
}{
	{"Up", nes.ButtonUp},
	{"Left", nes.ButtonLeft},
	{"Right", nes.ButtonRight},
	{"Down", nes.ButtonDown},
	{"Select", nes.ButtonSelect},
	{"Start", nes.ButtonStart},
	{"B", nes.ButtonB},
	{"A", nes.ButtonA},
}

// inputButton is one of a controller's buttons: where it is drawn, and
// whether it is held.
type inputButton struct {
	rect  image.Rectangle
	round bool // drawn as a circle (B and A) rather than a rectangle
	held  bool
	// explain is shown when the mouse is over the button.
	explain widget.Explanation
}

// inputLayout is where everything in the Input tab goes this tick.
type inputLayout struct {
	text      []textAt
	captions  []textAt // the names under Select, Start, B and A
	buttons   []inputButton
	rule      image.Rectangle // the line above the Replay row
	transport []button
	fileLabel textAt
	file      textField // the Replay file's name
}

// layoutInput lays out the Input tab in the area the video views fill.
func (b *bottomTray) layoutInput(l *bottomLayout, console *nes.Console) {
	in := &l.input
	x := l.nametables.Min.X
	y := l.nametables.Min.Y
	if console == nil {
		in.text = append(in.text, textAt{image.Pt(x, y), "No ROM loaded."})
		return
	}
	for port := range console.Controllers {
		y = b.layoutPort(in, console, port, x, y)
	}
	y += portGap
	in.rule = image.Rect(x, y, l.patterns[1].Max.X, y+1)
	y += portGap
	b.layoutReplay(l, x, y)
}

// layoutPort lays out port's controller at (x, y) and returns where the
// next thing goes. An empty port is a line saying so.
func (b *bottomTray) layoutPort(in *inputLayout, console *nes.Console, port, x, y int) int {
	c := &console.Controllers[port]
	name := fmt.Sprintf("Port %d  ", port+1)
	if !c.Connected {
		in.text = append(in.text, textAt{image.Pt(x, y), name + "Empty (reads 0)"})
		return y + lineHeight
	}
	in.text = append(in.text, textAt{image.Pt(x, y), name + "Controller"})
	top := y + lineHeight
	pad := func(col, row int) image.Rectangle {
		return image.Rect(x+col*padCell, top+row*padCell, x+(col+1)*padCell, top+(row+1)*padCell)
	}
	mid := top + (padSize-pillHeight)/2
	round := func(cx int) image.Rectangle {
		cy := top + padSize/2
		return image.Rect(x+cx-roundRadius, cy-roundRadius, x+cx+roundRadius, cy+roundRadius)
	}
	rects := map[string]image.Rectangle{
		"Up": pad(1, 0), "Left": pad(0, 1), "Right": pad(2, 1), "Down": pad(1, 2),
		"Select": image.Rect(x+selectX, mid, x+selectX+pillWidth, mid+pillHeight),
		"Start":  image.Rect(x+startX, mid, x+startX+pillWidth, mid+pillHeight),
		"B":      round(roundB),
		"A":      round(roundA),
	}
	for _, cb := range controllerButtons {
		held := c.Buttons&cb.button != 0
		state := "not held"
		if held {
			state = "held"
		}
		if cb.button&(nes.ButtonSelect|nes.ButtonStart|nes.ButtonB|nes.ButtonA) != 0 {
			r := rects[cb.name]
			in.captions = append(in.captions, textAt{image.Pt(r.Min.X, r.Max.Y+2), cb.name})
		}
		in.buttons = append(in.buttons, inputButton{
			rect: rects[cb.name], round: cb.name == "A" || cb.name == "B", held: held,
			explain: widget.Explanation{
				First:  fmt.Sprintf("Port %d %s: %s.", port+1, cb.name, state),
				Second: fmt.Sprintf("Port %d's controller, read through $%04X.", port+1, 0x4016+port),
			},
		})
	}
	tx := x + textX
	if port == 0 {
		in.text = append(in.text, textAt{image.Pt(tx, top), fmt.Sprintf("$4016 strobe %d", b2i(console.ControllerStrobe))})
	}
	in.text = append(in.text, textAt{image.Pt(tx, top+lineHeight), fmt.Sprintf("shift %s  next read: %d", bits(c.Shift), c.Shift&1)})
	return y + portHeight + portGap
}

// b2i is 1 for true and 0 for false.
func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

// bits writes v as two groups of four binary digits, the high bit first.
func bits(v uint8) string {
	return fmt.Sprintf("%04b %04b", v>>4, v&0xF)
}

// transportButton is one of the transport's buttons: why it can't act now,
// or "" if it can, then what it explains and does.
type transportButton struct {
	label, why string
	explain    widget.Explanation
	act        func()
}

// layoutReplay lays out the Replay row at (x, y): the transport's buttons
// and the file field, then the Replay's name and position, then its
// checkpoints.
func (b *bottomTray) layoutReplay(l *bottomLayout, x, y int) {
	in := &l.input
	r := b.replay
	a := b.actions
	busy := ""
	switch r.Mode {
	case ReplayRecording:
		busy = "a Replay is recording"
	case ReplayPlaying:
		busy = "a Replay is playing"
	}

	// why a start button can't act: the run in the way, no file, then what
	// the Frontend's check finds wrong with the file.
	startWhy := func(check func(string) string) string {
		switch {
		case check == nil:
			return "the Frontend can't do it"
		case busy != "":
			return busy
		case b.file == "":
			return "type a file name first"
		}
		return check(b.file)
	}
	transport := []transportButton{
		{"Record", startWhy(a.CheckRecord),
			widget.Explanation{
				First:  "Record: play from power-on, recording the run to the file.",
				Second: "The trays shut; " + StopRecordingKey.String() + " stops it.",
			}, func() { a.Record(b.file) }},
		{"Play", startWhy(a.CheckPlay),
			widget.Explanation{
				First:  "Play: play the file's Replay back from power-on.",
				Second: "Pause and step work; Stop ends it.",
			}, func() { a.Play(b.file) }},
	}
	stopWhy := "nothing is recording or playing"
	stopExplain := widget.Explanation{}
	switch {
	case a.Stop == nil:
		stopWhy = "the Frontend can't do it"
	case r.Mode == ReplayRecording:
		stopWhy = ""
		stopExplain = widget.Explanation{First: "Stop, " + StopRecordingKey.String() + ": end the recording and write the file."}
	case r.Mode == ReplayPlaying:
		stopWhy = ""
		stopExplain = widget.Explanation{First: "Stop: end the Replay.", Second: "The game carries on from where it is."}
	}
	transport = append(transport, transportButton{"Stop", stopWhy, stopExplain, a.Stop})

	bx := x
	for _, t := range transport {
		w := widget.ButtonWidth(widget.NoIcon, t.label)
		btn := button{rect: image.Rect(bx, y, bx+w, y+lineHeight), label: t.label}
		if t.why == "" {
			btn.explain, btn.click = t.explain, t.act
		} else {
			btn.explain = unavailable(t.label, block{why: t.why})
		}
		in.transport = append(in.transport, btn)
		bx += w + controlGap
	}
	bx += groupGap - controlGap
	in.fileLabel = textAt{image.Pt(bx, y), "File"}
	bx += int(widget.Width("File", widget.Label)+0.5) + controlGap
	w := widget.FieldWidth(strings.Repeat("0", replayFileChars))
	in.file = textField{
		rect: image.Rect(bx, y, bx+w, y+lineHeight), text: b.file,
		explain: widget.Explanation{
			First:  "Replay file: the file Record writes to and Play reads from.",
			Second: "Type its name, from where kablaam was run. Record won't overwrite one.",
		},
		click: func() {}, // a click gives it focus, which is what it is for
	}
	y += lineHeight

	status := "No Replay"
	switch r.Mode {
	case ReplayRecording:
		status = "Recording  " + r.Name + "  Frame " + groupDigits(uint64(r.Frame))
	case ReplayPlaying:
		status = "Playing  " + r.Name + "  Frame " + groupDigits(uint64(r.Frame)) + "/" + groupDigits(uint64(r.Total))
	}
	if r.Message != "" {
		status += "  " + r.Message
	}
	in.text = append(in.text, textAt{image.Pt(x, y), status})
	if r.Mode == ReplayIdle {
		return
	}
	y += lineHeight
	checkpoints := "no checkpoints"
	if len(r.Checkpoints) > 0 {
		var frames []string
		for _, f := range r.Checkpoints {
			frames = append(frames, groupDigits(uint64(f)))
		}
		checkpoints = "checkpoints at " + strings.Join(frames, ", ")
	}
	in.text = append(in.text, textAt{image.Pt(x, y), checkpoints})
}

// editFile runs a tick of typing into the Replay file field, which has
// focus: printable characters add to it and Backspace takes one away.
func (b *bottomTray) editFile(in widget.Input) {
	for _, c := range in.Chars {
		if c >= ' ' && c != 0x7F && len([]rune(b.file)) < replayFileChars {
			b.file += string(c)
		}
	}
	if in.Backspace && b.file != "" {
		r := []rune(b.file)
		b.file = string(r[:len(r)-1])
	}
}

// drawInput paints the Input tab's layout.
func (b *bottomTray) drawInput(screen *ebiten.Image) {
	in := &b.layout.input
	for _, ib := range in.buttons {
		fill := widget.Well
		if ib.held {
			fill = widget.Ch4
		}
		if ib.round {
			c := ib.rect.Min.Add(ib.rect.Max).Div(2)
			widget.Dot(screen, float32(c.X), float32(c.Y), roundRadius, widget.Rule)
			widget.Dot(screen, float32(c.X), float32(c.Y), roundRadius-1, fill)
			continue
		}
		widget.Fill(screen, ib.rect, widget.Rule)
		widget.Fill(screen, ib.rect.Inset(1), fill)
	}
	for _, t := range in.text {
		widget.Text(screen, t.text, widget.Label, float64(t.at.X), float64(t.at.Y), widget.Silk)
	}
	for _, t := range in.captions {
		widget.Text(screen, t.text, widget.Caption, float64(t.at.X), float64(t.at.Y), widget.Dim)
	}
	if !in.rule.Empty() {
		widget.HRule(screen, in.rule.Min.X, in.rule.Max.X, in.rule.Min.Y)
	}
	for _, t := range in.transport {
		widget.Button(screen, t.rect, t.icon, t.label, t.state())
	}
	if !in.file.rect.Empty() {
		widget.Text(screen, in.fileLabel.text, widget.Label, float64(in.fileLabel.at.X), float64(in.fileLabel.at.Y), widget.Dim)
		widget.TextField(screen, in.file.rect, in.file.text, in.file.focused)
	}
}
