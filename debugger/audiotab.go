package debugger

// This file is the bottom tray's Audio tab (docs/design/ui.md, 4.8), on
// channel 3: a row for each of the APU's channels, with its name, which mutes
// it, its registers and what they mean, and its trace (scope.go).
//
// The tab only reads the Console's APU (ADR 0003). The Frontend owns the
// mutes, since they change what is heard and not what the Core plays: it says
// which channels are muted in Debugger.Muted, and a click on a name asks for a
// change through Debugger.ToggleMute.

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// The Audio tab's sizes, in window pixels. A row is the height of its trace.
// The summary line sits 2 px lower than it would straight under the name, to
// keep clear of the name's focus outline.
const (
	audioRowsY   = captionLine + widget.Unit/2 // the first row, below the headings' top
	audioRowStep = traceHeight + widget.Unit/2
	summaryY     = lineHeight + 2

	audioLeftWidth = 26 * widget.Unit // the name, fields and summary, left of the trace
	nameWidth      = 13 * widget.Unit
	audioFieldGap  = 12 // between the Control and Period fields

	// A name button's parts, from its left edge.
	ledX     = widget.Unit
	speakerX = ledX + widget.LEDSize + 5
	nameX    = speakerX + widget.SpeakerWidth + 5
)

// channelInfo is what the Audio tab says of each channel.
var channelInfo = [AudioChannels]struct {
	name, registers, kind string
	control               widget.Explanation
	period                widget.Explanation // empty for the DMC, whose rate is in its control register
}{
	ChannelPulse1: {"Pulse 1", "$4000-$4003", "a square wave",
		widget.Explanation{First: "Pulse 1 control, $4000: duty, hold and volume.", Second: explainEnvelopeBits},
		widget.Explanation{First: "Pulse 1 period, $4002 and $4003.", Second: explainPeriod}},
	ChannelPulse2: {"Pulse 2", "$4004-$4007", "a square wave",
		widget.Explanation{First: "Pulse 2 control, $4004: duty, hold and volume.", Second: explainEnvelopeBits},
		widget.Explanation{First: "Pulse 2 period, $4006 and $4007.", Second: explainPeriod}},
	ChannelTriangle: {"Triangle", "$4008-$400B", "a triangle wave",
		widget.Explanation{First: "Triangle control, $4008: hold and linear counter.", Second: "Bit 7 holds the length; bits 6-0 load the linear counter."},
		widget.Explanation{First: "Triangle period, $400A and $400B.", Second: explainPeriod}},
	ChannelNoise: {"Noise", "$400C-$400F", "random noise",
		widget.Explanation{First: "Noise control, $400C: hold and volume.", Second: "Bit 5 holds the length, bits 4-0 set the volume."},
		widget.Explanation{First: "Noise period, $400E bits 3-0.", Second: "It picks one of 16 periods; a bigger one sounds lower."}},
	ChannelDMC: {"DMC", "$4010-$4013", "recorded samples",
		widget.Explanation{First: "DMC control, $4010: IRQ, loop and rate.", Second: "Bit 7 turns on its IRQ, bit 6 loops; bits 3-0 pick the rate."},
		widget.Explanation{}},
}

// What several channels' registers explain alike.
const (
	explainEnvelopeBits = "Bits 7-6 are the duty, 5 holds the length, 4-0 set the volume."
	explainPeriod       = "How long each step of the wave lasts; a bigger one sounds lower."
)

// explainAudio is the Audio tab's own explanation.
var explainAudio = widget.Explanation{
	First:  "Audio: the APU's five channels, on channel 3.",
	Second: "Click a channel's name to mute it.",
}

// channelRow is what a row says of its channel: its two register values,
// and the line that decodes them. period is empty for the DMC.
type channelRow struct {
	control, period, summary string
}

// channelRowOf is ch's row, from a's state. The APU keeps its registers
// decoded, so the control byte is put back together from the fields each of
// its bits set; bits the hardware ignores are 0.
func channelRowOf(a *apu.APU, ch AudioChannel) channelRow {
	switch ch {
	case ChannelPulse1:
		return pulseRow(a.Pulse1, a.Pulse1Envelope, a.Pulse1Length, pulseSilence(a.Pulse1, a.Pulse1Sweep, a.Pulse1Length, true))
	case ChannelPulse2:
		return pulseRow(a.Pulse2, a.Pulse2Envelope, a.Pulse2Length, pulseSilence(a.Pulse2, a.Pulse2Sweep, a.Pulse2Length, false))
	case ChannelTriangle:
		return triangleRow(a)
	case ChannelNoise:
		return noiseRow(a)
	default:
		return dmcRow(&a.DMC)
	}
}

// The control registers' bits, as the APU's own unexported constants have
// them.
const (
	controlDutyShift      = 6    // $4000 and $4004 bits 7-6
	controlHalt           = 0x20 // bit 5 of $4000, $4004 and $400C
	controlConstantVolume = 0x10 // bit 4 of the same
	controlTriangleHalt   = 0x80 // $4008 bit 7
	controlDMCIRQ         = 0x80 // $4010 bit 7
	controlDMCLoop        = 0x40 // $4010 bit 6
)

// setBit is bit when on, and 0 when not.
func setBit(on bool, bit byte) byte {
	if on {
		return bit
	}
	return 0
}

// envelopeBits is bits 5-0 of the pulses' and noise's control registers.
func envelopeBits(e apu.Envelope, l apu.LengthCounter) byte {
	return setBit(l.Halt, controlHalt) | setBit(e.ConstantVolume, controlConstantVolume) | e.Period
}

// duties is each duty's share of the waveform spent high.
var duties = [4]string{"1/8", "1/4", "1/2", "3/4"}

// pulseRow is a pulse channel's row. silence is why it can't be heard, or
// empty.
func pulseRow(p apu.Pulse, e apu.Envelope, l apu.LengthCounter, silence string) channelRow {
	r := channelRow{
		control: fmt.Sprintf("$%02X", p.Duty<<controlDutyShift|envelopeBits(e, l)),
		period:  fmt.Sprintf("$%03X", p.Period),
	}
	if silence != "" {
		r.summary = fmt.Sprintf("silent: %s  vol %d", silence, e.Volume())
	} else {
		r.summary = fmt.Sprintf("%s  duty %s  vol %d  %s", pitch(waveformCycles(p.Period, pulseSteps)), duties[p.Duty], e.Volume(), length(l))
	}
	return r
}

// triangleRow is the triangle channel's row.
func triangleRow(a *apu.APU) channelRow {
	t, linear, l := a.Triangle, a.TriangleLinear, a.TriangleLength
	r := channelRow{
		control: fmt.Sprintf("$%02X", setBit(l.Halt, controlTriangleHalt)|linear.ReloadValue),
		period:  fmt.Sprintf("$%03X", t.Period),
	}
	switch silence := lengthSilence(l); {
	case silence != "":
		r.summary = fmt.Sprintf("silent: %s  linear %d", silence, linear.Count)
	case linear.Count == 0:
		r.summary = "silent: linear 0  " + length(l)
	default:
		r.summary = fmt.Sprintf("%s  linear %d  %s", pitch(waveformCycles(t.Period, triangleSteps)), linear.Count, length(l))
	}
	return r
}

// noiseRow is the noise channel's row.
func noiseRow(a *apu.APU) channelRow {
	r := channelRow{
		control: fmt.Sprintf("$%02X", envelopeBits(a.NoiseEnvelope, a.NoiseLength)),
		period:  fmt.Sprintf("$%X", a.Noise.PeriodIndex),
	}
	settings := fmt.Sprintf("mode %d  vol %d", b2i(a.Noise.Mode), a.NoiseEnvelope.Volume())
	if silence := lengthSilence(a.NoiseLength); silence != "" {
		r.summary = "silent: " + silence + "  " + settings
	} else {
		r.summary = settings + "  " + length(a.NoiseLength)
	}
	return r
}

// dmcRow is the DMC's row. Its sample is over once the last byte fetched
// has played, not when none are left to fetch.
func dmcRow(d *apu.DMC) channelRow {
	r := channelRow{control: fmt.Sprintf("$%02X", setBit(d.IRQEnabled, controlDMCIRQ)|setBit(d.Loop, controlDMCLoop)|d.Rate)}
	level := fmt.Sprintf("level %d  ", d.Level)
	switch {
	case d.BytesRemaining == 0 && !d.BufferFull && !d.Sounding:
		r.summary = level + "no sample"
		return r
	case d.Loop:
		level += "looping  "
	}
	unit := "bytes"
	if d.BytesRemaining == 1 {
		unit = "byte"
	}
	r.summary = level + groupDigits(uint64(d.BytesRemaining)) + " " + unit + " left"
	return r
}

// length says how long the channel has left to sound, in half-frame clocks.
func length(l apu.LengthCounter) string {
	if l.Halt {
		return "length held"
	}
	return fmt.Sprintf("length %d", l.Count)
}

// lengthSilence is why l silences its channel, or empty if it doesn't.
func lengthSilence(l apu.LengthCounter) string {
	switch {
	case !l.Enabled:
		return "off in $4015"
	case l.Count == 0:
		return "length 0"
	}
	return ""
}

// The periods a pulse sounds at. They mirror the APU's own constants, which
// it doesn't export.
const (
	pulseMinPeriod = 8
	pulseMaxPeriod = 0x7FF
)

// pulseSilence is why a pulse channel is silent, or empty if it isn't: its
// length counter, or its sweep, which mutes it while its period is too short
// or the one it would move to too long. That holds even with the sweep off.
// It repeats the APU's rule, which the APU doesn't export; a test compares
// the two. onesComplement is true for pulse 1, whose sweep subtracts one more.
func pulseSilence(p apu.Pulse, sweep apu.Sweep, l apu.LengthCounter, onesComplement bool) string {
	if silence := lengthSilence(l); silence != "" {
		return silence
	}
	target := int(p.Period) + int(p.Period>>sweep.Shift)
	if sweep.Negate {
		target = int(p.Period) - int(p.Period>>sweep.Shift)
		if onesComplement {
			target--
		}
	}
	if p.Period < pulseMinPeriod || target > pulseMaxPeriod {
		return "swept out of range"
	}
	return ""
}

// cpuHz is how many CPU cycles an NTSC NES runs a second.
const cpuHz = 1789773

// waveformCycles is how many CPU cycles a waveform lasts: steps timer periods
// of period+1 cycles each.
func waveformCycles(period uint16, steps int) int { return steps * (int(period) + 1) }

// pitch is the pitch of a waveform cycles CPU cycles long, to the nearest Hz.
func pitch(cycles int) string {
	return groupDigits(uint64((cpuHz+cycles/2)/cycles)) + " Hz"
}

// A row's fields, as the flash numbers them: field f of channel ch is
// ch*audioFields + f.
const (
	audioControl = iota
	audioPeriod
	audioFields
)

// audioField is a register field: where it is, and what it says.
type audioField struct {
	rect image.Rectangle
	text string // empty for a field the channel doesn't have
}

// audioRow is one channel's row, laid out.
type audioRow struct {
	name    image.Rectangle
	muted   bool
	fields  [audioFields]audioField
	summary textAt
	trace   image.Rectangle
}

// audioLayout is where everything in the Audio tab goes this tick.
type audioLayout struct {
	headings []textAt
	rows     []audioRow // by channel; empty without a ROM
}

// flashAudio runs a tick of the fields' flash after a step. It runs whichever
// tab is open, so opening this one doesn't flash for a step long past.
func (b *bottomTray) flashAudio(console *nes.Console, run *RunControl) {
	if console == nil {
		return
	}
	b.audioFlash.update(int(AudioChannels)*audioFields, run, func(before StepStart) []bool {
		var changed []bool
		for ch := range AudioChannels {
			was, is := channelRowOf(&before.APU, ch), channelRowOf(&console.APU, ch)
			changed = append(changed, was.control != is.control, was.period != is.period)
		}
		return changed
	})
}

// layoutAudio lays out the Audio tab in the area the video views fill, and
// draws its traces from what run control recorded. While running, the pulses
// and the triangle are held steady; noise and the DMC have no one wave to
// hold. Otherwise every trace ends now.
func (b *bottomTray) layoutAudio(l *bottomLayout, console *nes.Console, run *RunControl) {
	if console == nil {
		return
	}
	a := &l.audio
	x, top := l.nametables.Min.X, l.nametables.Min.Y
	traceX := x + audioLeftWidth + widget.Unit
	controlX := x + nameWidth + widget.Unit
	periodX := controlX + widget.FieldWidth("$00") + audioFieldGap
	running := run.State() == Running
	span := "One Frame, 16.6 ms"
	if !running {
		span += ", ending now"
	}
	a.headings = []textAt{
		{image.Pt(controlX, top), "Control"},
		{image.Pt(periodX, top), "Period"},
		{image.Pt(traceX, top), span},
	}
	for ch := range AudioChannels {
		y := top + audioRowsY + int(ch)*audioRowStep
		says := channelRowOf(&console.APU, ch)
		field := func(x int, s string) audioField {
			return audioField{image.Rect(x, y, x+widget.FieldWidth(s), y+lineHeight), s}
		}
		row := audioRow{
			name:    image.Rect(x, y, x+nameWidth, y+lineHeight),
			muted:   b.muted[ch],
			summary: textAt{image.Pt(x, y+summaryY), says.summary},
			trace:   image.Rect(traceX, y, traceX+traceWidth, y+traceHeight),
		}
		row.fields[audioControl] = field(controlX, says.control)
		if says.period != "" {
			row.fields[audioPeriod] = field(periodX, says.period)
		}
		a.rows = append(a.rows, row)

		colour := traceColour
		if row.muted {
			colour = mutedTraceColour
		}
		drawTrace(b.traces[ch].canvas(traceWidth, traceHeight), traceOf(run, &console.APU, ch, running), ch.maxLevel(), colour)
	}
}

// traceOf is the trace ch's row shows.
func traceOf(run *RunControl, a *apu.APU, ch AudioChannel, running bool) [traceWidth]traceColumn {
	if running {
		switch ch {
		case ChannelPulse1:
			return run.scope.steady(ch, pulseLockLevel, waveformCycles(a.Pulse1.Period, pulseSteps))
		case ChannelPulse2:
			return run.scope.steady(ch, pulseLockLevel, waveformCycles(a.Pulse2.Period, pulseSteps))
		case ChannelTriangle:
			return run.scope.steady(ch, triangleLockLevel, waveformCycles(a.Triangle.Period, triangleSteps))
		}
	}
	return run.scope.latest(ch)
}

// audioRegions adds the Audio tab's regions with add and addControl, which
// put them in the CPU tray's explain line: the names first, so focus goes down
// them, then what can only be pointed at.
func (b *bottomTray) audioRegions(add, addControl func(image.Rectangle, widget.Explanation, func())) {
	rows := b.layout.audio.rows
	for i, row := range rows {
		ch, info := AudioChannel(i), channelInfo[i]
		if b.toggleMute == nil {
			addControl(row.name, unavailable(info.name, block{why: "the Frontend can't mute it"}), nil)
			continue
		}
		e := widget.Explanation{
			First:  fmt.Sprintf("%s, %s: %s.", info.name, info.registers, info.kind),
			Second: "Click to mute it. The NES still plays it; you don't hear it.",
		}
		if row.muted {
			e = widget.Explanation{
				First:  fmt.Sprintf("%s, %s: muted.", info.name, info.registers),
				Second: "Click to hear it. The NES plays it either way.",
			}
		}
		addControl(row.name, e, func() { b.toggleMute(ch) })
	}
	for i, row := range rows {
		ch, info := AudioChannel(i), channelInfo[i]
		add(row.fields[audioControl].rect, info.control, nil)
		if r := row.fields[audioPeriod].rect; !r.Empty() {
			add(r, info.period, nil)
		}
		e := widget.Explanation{
			First:  fmt.Sprintf("%s trace: its level, 0 to %d, over a Frame.", info.name, ch.maxLevel()),
			Second: "Running, it shows the latest Frame. Paused, its right edge is now.",
		}
		if ch < ChannelNoise {
			e.Second = "Running, a held note stands still. Paused, its right edge is now."
		}
		add(row.trace, e, nil)
	}
}

// drawAudio paints the Audio tab's layout.
func (b *bottomTray) drawAudio(screen *ebiten.Image) {
	l := &b.layout.audio
	for _, t := range l.headings {
		widget.Text(screen, t.text, widget.Caption, float64(t.at.X), float64(t.at.Y), widget.Dim)
	}
	for i, row := range l.rows {
		b.drawChannelName(screen, row, channelInfo[i].name)
		for f, field := range row.fields {
			if field.text != "" {
				widget.ValueField(screen, field.rect, field.text, widget.AlignLeft, widget.Ch3, b.audioFlash.strengthOf(i*audioFields+f))
			}
		}
		widget.Text(screen, row.summary.text, widget.Caption, float64(row.summary.at.X), float64(row.summary.at.Y), widget.Dim)
		widget.Recess(screen, row.trace)
		b.traces[i].draw(screen, row.trace.Min, 1)
	}
}

// drawChannelName paints a channel's button: its LED, lit while the channel
// is heard, the speaker and its name. A muted channel's button is pressed in
// and its speaker crossed, so the LED's colour never says it alone.
func (b *bottomTray) drawChannelName(screen *ebiten.Image, row audioRow, name string) {
	state := widget.ButtonNormal
	switch {
	case b.toggleMute == nil:
		state = widget.ButtonDisabled
	case row.muted:
		state = widget.ButtonPressed
	}
	r := row.name
	state = b.press.Look(r, state)
	fg := state.LabelColour()
	middle := (r.Min.Y + r.Max.Y) / 2
	widget.Button(screen, r, widget.NoIcon, "", state)
	widget.LED(screen, r.Min.X+ledX, middle-widget.LEDSize/2, !row.muted)
	widget.Speaker(screen, r.Min.X+speakerX, middle, fg, row.muted)
	widget.Text(screen, name, widget.Label, float64(r.Min.X+nameX), float64(r.Min.Y), fg)
}
