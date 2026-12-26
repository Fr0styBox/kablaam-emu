package debugger_test

import (
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// A trace is 320 columns of 93 CPU cycles, about a Frame, and one held steady
// has its wave rise at column 32.
const (
	audioTabColumns = 320
	audioTabCycles  = 93
	audioTabLock    = 32
)

// audioTabNote is a program that holds a note on both pulses and the
// triangle: period $0FD, 440 Hz on pulse 1 and 220 Hz on the triangle, and
// $1AB, 261 Hz, on pulse 2.
var audioTabNote = []byte{
	0xA9, 0x0F, 0x8D, 0x15, 0x40, // $4015 = $0F: the channels on
	0xA9, 0xBF, 0x8D, 0x00, 0x40, // $4000 = $BF: duty 1/2, held, volume 15
	0x8D, 0x04, 0x40, // $4004, the same
	0xA9, 0xFF, 0x8D, 0x08, 0x40, // $4008 = $FF: held
	0xA9, 0xFD, 0x8D, 0x02, 0x40, // $4002 = $FD
	0x8D, 0x0A, 0x40, // $400A, the same
	0xA9, 0xAB, 0x8D, 0x06, 0x40, // $4006 = $AB
	0xA9, 0x08, 0x8D, 0x01, 0x40, // $4001 = $08: a negated sweep, so it mutes nothing
	0x8D, 0x05, 0x40, // $4005, the same
	0x8D, 0x03, 0x40, // $4003 = $08
	0x8D, 0x0B, 0x40, // $400B, the same
	0xA9, 0x09, 0x8D, 0x07, 0x40, // $4007 = $09
	0x4C, 0x36, 0x80, // JMP to itself
}

// newAudioTabConsole returns a Console running program, and a Debugger
// watching its sound, with the batch it does so through.
func newAudioTabConsole(t *testing.T, program []byte) (*nes.Console, *debugger.Debugger, *[]apu.Outputs) {
	t.Helper()
	console := newConsole(t, program)
	var batch []apu.Outputs
	console.CollectAudio(&batch)
	var d debugger.Debugger
	d.Run.WatchAudio(&batch)
	return console, &d, &batch
}

// audioTabLevels is n cycles of o.
func audioTabLevels(n int, o apu.Outputs) []apu.Outputs { return slices.Repeat([]apu.Outputs{o}, n) }

func TestAudioTabTraceReducesCyclesToColumns(t *testing.T) {
	type columns = map[int]debugger.AudioTabColumn // the columns that aren't flat at 0
	const last = audioTabColumns - 1
	quiet, loud := apu.Outputs{}, apu.Outputs{Pulse1: 15}
	const full = audioTabColumns * audioTabCycles
	tests := []struct {
		name   string
		levels []apu.Outputs
		want   columns
	}{
		{"silence is a flat line", audioTabLevels(full, quiet), columns{}},
		{"a pulse one cycle wide shows", slices.Concat(audioTabLevels(10*audioTabCycles+40, quiet), audioTabLevels(1, loud), audioTabLevels(full-10*audioTabCycles-41, quiet)),
			columns{10: {Low: 0, High: 15, Drawn: true}}},
		{"a change between two columns joins them", slices.Concat(audioTabLevels(full-audioTabCycles, quiet), audioTabLevels(audioTabCycles, loud)),
			columns{last: {Low: 0, High: 15, Drawn: true}}},
		{"a level held is a line at it", slices.Concat(audioTabLevels(full-2*audioTabCycles, quiet), audioTabLevels(2*audioTabCycles, loud)),
			columns{last - 1: {Low: 0, High: 15, Drawn: true}, last: {Low: 15, High: 15, Drawn: true}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			d.Run.Pause()
			debugger.AudioTabRecord(&d.Run, tc.levels)

			for x, got := range debugger.AudioTabTrace(&d, console, debugger.ChannelPulse1) {
				want, ok := tc.want[x]
				if !ok {
					want = debugger.AudioTabColumn{Drawn: true}
				}
				if got != want {
					t.Errorf("column %d = %+v, want %+v", x, got, want)
				}
			}
		})
	}
}

func TestAudioTabTraceReadsItsOwnChannel(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()
	debugger.AudioTabRecord(&d.Run, audioTabLevels(audioTabCycles, apu.Outputs{Pulse1: 1, Pulse2: 2, Triangle: 3, Noise: 4, DMC: 100}))

	for ch, level := range []int{1, 2, 3, 4, 100} {
		trace := debugger.AudioTabTrace(&d, console, debugger.AudioChannel(ch))
		if got, want := trace[audioTabColumns-1], (debugger.AudioTabColumn{Low: level, High: level, Drawn: true}); got != want {
			t.Errorf("%s's last column = %+v, want %+v", audioTabNames[ch], got, want)
		}
		if trace[audioTabColumns-2].Drawn {
			t.Errorf("%s's trace shows more than the one column recorded", audioTabNames[ch])
		}
	}
}

func TestAudioTabTraceHoldsANoteStillWhileRunning(t *testing.T) {
	console, d, batch := newAudioTabConsole(t, audioTabNote)
	channels := []struct {
		ch   debugger.AudioChannel
		rise debugger.AudioTabColumn // where it locks: the wave rising to it
	}{
		{debugger.ChannelPulse1, debugger.AudioTabColumn{Low: 0, High: 15, Drawn: true}},
		{debugger.ChannelPulse2, debugger.AudioTabColumn{Low: 0, High: 15, Drawn: true}},
		{debugger.ChannelTriangle, debugger.AudioTabColumn{Low: 7, High: 8, Drawn: true}},
	}
	run := func(frames int) {
		for range frames {
			*batch = (*batch)[:0] // as the Frontend does before each Frame
			d.Run.RunFrame(console)
		}
	}
	run(6)
	first := make([][]debugger.AudioTabColumn, len(channels))
	for i, c := range channels {
		first[i] = debugger.AudioTabTrace(d, console, c.ch)
		if got := first[i][audioTabLock]; got != c.rise {
			t.Errorf("%s's column %d = %+v, want the wave rising, %+v", audioTabNames[c.ch], audioTabLock, got, c.rise)
		}
	}
	for frame := range 5 {
		run(1)
		for i, c := range channels {
			if got := debugger.AudioTabTrace(d, console, c.ch); !slices.Equal(got, first[i]) {
				t.Errorf("%d Frames on, %s's trace has moved", frame+1, audioTabNames[c.ch])
			}
		}
	}
}

func TestAudioTabTraceHoldsTheLowestNoteStill(t *testing.T) {
	// The triangle's longest period, $7FF, is over two Frames a wave.
	const wave = 32 * 0x800
	console := newConsole(t, loop)
	console.APU.Triangle.Period = 0x7FF
	var d debugger.Debugger
	level := func(cycle int) apu.Outputs {
		if step := cycle / 0x800 % 32; step < 16 {
			return apu.Outputs{Triangle: byte(step)}
		} else {
			return apu.Outputs{Triangle: byte(31 - step)}
		}
	}
	cycle := 0
	record := func(n int) {
		var levels []apu.Outputs
		for range n {
			levels = append(levels, level(cycle))
			cycle++
		}
		debugger.AudioTabRecord(&d.Run, levels)
	}
	record(2 * wave)
	first := debugger.AudioTabTrace(&d, console, debugger.ChannelTriangle)
	for range 10 {
		record(29781)
		if got := debugger.AudioTabTrace(&d, console, debugger.ChannelTriangle); !slices.Equal(got, first) {
			t.Fatalf("the trace has moved %d cycles on", cycle-2*wave)
		}
	}
}

func TestAudioTabTraceOfAChannelJustSilencedIsSilent(t *testing.T) {
	// The note ends, and a trace and one wave later nothing of it is left to
	// lock on, though run control still holds it.
	const wave = 16 * 0x100
	console := newConsole(t, loop)
	console.APU.Pulse1.Period = 0xFF
	var d debugger.Debugger
	note := slices.Concat(audioTabLevels(wave/2, apu.Outputs{}), audioTabLevels(wave/2, apu.Outputs{Pulse1: 15}))
	debugger.AudioTabRecord(&d.Run, slices.Repeat(note, 10))
	debugger.AudioTabRecord(&d.Run, audioTabLevels(audioTabColumns*audioTabCycles+wave, apu.Outputs{}))

	for x, c := range debugger.AudioTabTrace(&d, console, debugger.ChannelPulse1) {
		if c.High != 0 {
			t.Fatalf("column %d reaches %d, want silence", x, c.High)
		}
	}
}

func TestAudioTabTraceEndsNowWhenNotRunning(t *testing.T) {
	// $4011 writes move the DMC's level at once: LDA #$40, STA $4011, NOP and
	// then, only for the error, an opcode the CPU doesn't implement.
	setLevel := []byte{0xA9, 0x40, 0x8D, 0x11, 0x40, 0xEA, 0x4C, 0x05, 0x80}
	thenError := []byte{0xA9, 0x40, 0x8D, 0x11, 0x40, 0xEA, 0x02}
	tests := []struct {
		name    string
		program []byte
		run     func(d *debugger.Debugger, c *nes.Console)
	}{
		{"an instruction step", setLevel, func(d *debugger.Debugger, c *nes.Console) {
			d.Run.StepInstruction(c)
			d.Run.StepInstruction(c)
		}},
		{"a Scanline step", setLevel, func(d *debugger.Debugger, c *nes.Console) { d.Run.StepScanline(c) }},
		{"a Frame step", setLevel, func(d *debugger.Debugger, c *nes.Console) { d.Run.StepFrame(c) }},
		{"a breakpoint", setLevel, func(d *debugger.Debugger, c *nes.Console) {
			d.Run.AddBreakpoint(0x8005)
			d.Run.RunFrame(c)
		}},
		{"an error", thenError, func(d *debugger.Debugger, c *nes.Console) { d.Run.RunFrame(c) }},
		{"a pause", setLevel, func(d *debugger.Debugger, c *nes.Console) {
			d.Run.RunFrame(c)
			d.Run.Pause()
		}},
		{"a reset, which keeps the trace", setLevel, func(d *debugger.Debugger, c *nes.Console) {
			d.Run.RunFrame(c)
			d.Run.Reset(c)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console, d, batch := newAudioTabConsole(t, tc.program)
			tc.run(d, console)
			*batch = (*batch)[:0] // the Frontend empties it before the tab is laid out

			trace := debugger.AudioTabTrace(d, console, debugger.ChannelDMC)
			if got := trace[audioTabColumns-1]; got.High != 0x40 {
				t.Errorf("the last column = %+v, want it to reach $40, the level now", got)
			}
			openAudioTab(t, d, console)
			if got, want := debugger.AudioTabHeadings(d)[2], "One Frame, 16.6 ms, ending now"; got != want {
				t.Errorf("the traces' heading = %q, want %q", got, want)
			}
		})
	}
}

func TestAudioTabTraceSlidesByWholeColumns(t *testing.T) {
	// A step on adds columns at the right, and leaves the ones already full
	// as they were.
	console, d, _ := newAudioTabConsole(t, audioTabNote)
	for range 3 {
		d.Run.RunFrame(console)
	}
	d.Run.StepInstruction(console)
	before := debugger.AudioTabTrace(d, console, debugger.ChannelPulse1)
	recorded := func() int { return len(debugger.AudioTabRecorded(&d.Run)) } // still all of it, this early
	columns := func() int { return (recorded() + audioTabCycles - 1) / audioTabCycles }
	start := columns()

	for range 5 {
		d.Run.StepScanline(console)
	}

	// The last column was only part full, so it may differ.
	slid := columns() - start
	if slid < 5 {
		t.Fatalf("five Scanlines slid the trace %d columns, want at least 5", slid)
	}
	after := debugger.AudioTabTrace(d, console, debugger.ChannelPulse1)
	if !slices.Equal(after[:audioTabColumns-slid-1], before[slid:audioTabColumns-1]) {
		t.Errorf("the trace isn't the one before slid %d columns", slid)
	}
}

func TestAudioTabTraceStartsAfreshWithANewConsole(t *testing.T) {
	console, d, batch := newAudioTabConsole(t, audioTabNote)
	d.Run.RunFrame(console)
	d.Run.WatchAudio(batch)
	if got := len(debugger.AudioTabRecorded(&d.Run)); got != 0 {
		t.Errorf("%d cycles kept from the old Console, want none", got)
	}
}

func TestAudioTabKeepsOnlyWhatATraceNeeds(t *testing.T) {
	// A trace, and before it one wave of the triangle's lowest note and the
	// cycle before that.
	const want = audioTabColumns*audioTabCycles + 32*0x800 + 1
	var run debugger.RunControl
	for i := range 6 {
		debugger.AudioTabRecord(&run, audioTabLevels(29781, apu.Outputs{DMC: byte(i)}))
	}
	got := debugger.AudioTabRecorded(&run)
	if len(got) != want {
		t.Errorf("%d cycles kept, want %d", len(got), want)
	}
	if newest := got[len(got)-1].DMC; newest != 5 {
		t.Errorf("the newest cycle kept is from run %d, want 5, the last", newest)
	}
	debugger.AudioTabRecord(&run, audioTabLevels(2*want, apu.Outputs{DMC: 6}))
	if got := debugger.AudioTabRecorded(&run); len(got) != want || got[0].DMC != 6 {
		t.Errorf("after a longer run, %d cycles from run %d on, want %d from run 6", len(got), got[0].DMC, want)
	}
}

func TestAHeldStepMovesTheAudioTabsTraces(t *testing.T) {
	console, d, _ := newAudioTabConsole(t, audioTabNote)
	openAudioTab(t, d, console)
	at := holdStepPress(t, d, console, controlStepScanline)
	pressed := slices.Clone(debugger.AudioTabPicture(d, debugger.ChannelPulse1).Pix)

	holdStepKeep(d, console, at, holdStepLong)

	if slices.Equal(debugger.AudioTabPicture(d, debugger.ChannelPulse1).Pix, pressed) {
		t.Error("the trace hasn't changed since the press")
	}
}

func TestAudioTabDrawsItsTraces(t *testing.T) {
	// Level 0 is row 35 and the highest level row 5, whatever the channel; a
	// muted channel's trace is dimmed, not hidden.
	graticule := widget.Mix(widget.Well, widget.Rule, 0.55)
	dimmed := widget.Mix(widget.Well, widget.Ch3, 0.55)
	console := newConsole(t, loop)
	var d debugger.Debugger
	d.Run.Pause()
	debugger.AudioTabRecord(&d.Run, slices.Concat(
		audioTabLevels(100*audioTabCycles, apu.Outputs{}),
		audioTabLevels(100*audioTabCycles, apu.Outputs{Noise: 15, DMC: 127, Pulse1: 5}),
	))
	audioTabMutes(&d)
	d.Muted[debugger.ChannelDMC] = true
	openAudioTab(t, &d, console)

	const blank, quiet, rise, loud = 10, 150, 220, 300 // columns where nothing is recorded, at level 0, going up, and at the level
	tests := []struct {
		name string
		ch   debugger.AudioChannel
		x, y int
		want any
	}{
		{"noise's silence, on the baseline", debugger.ChannelNoise, quiet, 35, widget.Ch3},
		{"noise's highest level", debugger.ChannelNoise, loud, 5, widget.Ch3},
		{"nothing below it", debugger.ChannelNoise, loud, 20, widget.Well},
		{"the rise between them", debugger.ChannelNoise, rise, 20, widget.Ch3},
		{"a third of the scale", debugger.ChannelPulse1, loud, 25, widget.Ch3},
		{"the DMC's highest level, muted", debugger.ChannelDMC, loud, 5, dimmed},
		{"the baseline where nothing is recorded", debugger.ChannelNoise, blank, 35, graticule},
		{"a division of the graticule", debugger.ChannelNoise, 32, 10, graticule},
		{"the glass", debugger.ChannelNoise, blank, 10, widget.Well},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := debugger.AudioTabPicture(&d, tc.ch).RGBAAt(tc.x, tc.y); got != tc.want {
				t.Errorf("pixel (%d, %d) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}
}
