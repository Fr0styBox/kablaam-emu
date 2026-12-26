package debugger_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// The Audio tab's text and buttons are checked by eye with -shot. These tests
// drive it through Update, and read what it laid out. Its traces are tested in
// audiotab_trace_test.go.

const tabAudio = "Audio"

// audioTabNames is the channels' names, top to bottom.
var audioTabNames = []string{"Pulse 1", "Pulse 2", "Triangle", "Noise", "DMC"}

// openAudioTab selects the Audio tab, which takes a click on it.
func openAudioTab(t *testing.T, d *debugger.Debugger, c *nes.Console) {
	t.Helper()
	clickBottom(t, d, c, tabAudio)
	updateDebugger(d, c, widget.Input{}) // lay out the tab just opened
}

// audioTabMutes makes d's names mute, keeping the mutes as the Frontend does,
// and returns the channels clicked, in order.
func audioTabMutes(d *debugger.Debugger) *[]debugger.AudioChannel {
	var clicked []debugger.AudioChannel
	d.ToggleMute = func(ch debugger.AudioChannel) {
		clicked = append(clicked, ch)
		d.Muted[ch] = !d.Muted[ch]
	}
	return &clicked
}

func TestAudioTabRowsReadTheAPU(t *testing.T) {
	on := apu.LengthCounter{Enabled: true, Count: 12}
	held := apu.LengthCounter{Enabled: true, Count: 12, Halt: true}
	off := apu.LengthCounter{}
	ranOut := apu.LengthCounter{Enabled: true}
	steady := apu.Envelope{ConstantVolume: true, Period: 15}
	fading := apu.Envelope{Period: 2, Decay: 9}
	tests := []struct {
		name                     string
		channel                  debugger.AudioChannel
		apu                      apu.APU
		control, period, summary string
	}{
		{"pulse 1 with a held note", debugger.ChannelPulse1,
			apu.APU{Pulse1: apu.Pulse{Duty: 2, Period: 0x0FD}, Pulse1Envelope: steady, Pulse1Length: held},
			"$BF", "$0FD", "440 Hz  duty 1/2  vol 15  length held"},
		{"pulse 2 with a fading note", debugger.ChannelPulse2,
			apu.APU{Pulse2: apu.Pulse{Duty: 1, Period: 0x1AB}, Pulse2Envelope: fading, Pulse2Length: on},
			"$42", "$1AB", "261 Hz  duty 1/4  vol 9  length 12"},
		{"a pulse turned off", debugger.ChannelPulse1,
			apu.APU{Pulse1: apu.Pulse{Period: 0x0FD}, Pulse1Envelope: steady, Pulse1Length: off},
			"$1F", "$0FD", "silent: off in $4015  vol 15"},
		{"a pulse whose note has ended", debugger.ChannelPulse2,
			apu.APU{Pulse2: apu.Pulse{Period: 0x0FD}, Pulse2Envelope: steady, Pulse2Length: ranOut},
			"$1F", "$0FD", "silent: length 0  vol 15"},
		{"a pulse its sweep mutes", debugger.ChannelPulse1,
			apu.APU{Pulse1: apu.Pulse{Period: 0x600}, Pulse1Sweep: apu.Sweep{Shift: 1}, Pulse1Envelope: steady, Pulse1Length: on},
			"$1F", "$600", "silent: swept out of range  vol 15"},
		{"the triangle", debugger.ChannelTriangle,
			apu.APU{Triangle: apu.Triangle{Period: 0x0FD}, TriangleLinear: apu.LinearCounter{ReloadValue: 0x7F, Count: 100}, TriangleLength: held},
			"$FF", "$0FD", "220 Hz  linear 100  length held"},
		{"the triangle with its linear counter run out", debugger.ChannelTriangle,
			apu.APU{TriangleLinear: apu.LinearCounter{ReloadValue: 0x10}, TriangleLength: on},
			"$10", "$000", "silent: linear 0  length 12"},
		{"the triangle turned off", debugger.ChannelTriangle, apu.APU{},
			"$00", "$000", "silent: off in $4015  linear 0"},
		{"noise", debugger.ChannelNoise,
			apu.APU{Noise: apu.Noise{Mode: true, PeriodIndex: 0xC}, NoiseEnvelope: fading, NoiseLength: held},
			"$22", "$C", "mode 1  vol 9  length held"},
		{"noise whose note has ended", debugger.ChannelNoise,
			apu.APU{NoiseEnvelope: steady, NoiseLength: ranOut},
			"$1F", "$0", "silent: length 0  mode 0  vol 15"},
		{"the DMC looping a sample", debugger.ChannelDMC,
			apu.APU{DMC: apu.DMC{IRQEnabled: true, Loop: true, Rate: 0xF, Level: 96, BytesRemaining: 1250}},
			"$CF", "", "level 96  looping  1 250 bytes left"},
		{"the DMC with a byte to fetch", debugger.ChannelDMC, apu.APU{DMC: apu.DMC{BytesRemaining: 1}},
			"$00", "", "level 0  1 byte left"},
		{"the DMC playing the last byte it fetched", debugger.ChannelDMC, apu.APU{DMC: apu.DMC{Sounding: true, Level: 3}},
			"$00", "", "level 3  0 bytes left"},
		{"the DMC with no sample", debugger.ChannelDMC, apu.APU{DMC: apu.DMC{Level: 64}},
			"$00", "", "level 64  no sample"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			console := newConsole(t, loop)
			var d debugger.Debugger
			openAudioTab(t, &d, console)
			console.APU = tc.apu

			updateDebugger(&d, console, widget.Input{})

			row := debugger.AudioTabRows(&d)[tc.channel]
			if row.Control != tc.control || row.Period != tc.period || row.Summary != tc.summary {
				t.Errorf("the row reads %q, %q, %q, want %q, %q, %q",
					row.Control, row.Period, row.Summary, tc.control, tc.period, tc.summary)
			}
		})
	}
}

func TestAudioTabSaysAPulseIsSweptOutWhenTheAPUMutesIt(t *testing.T) {
	// The tab repeats the APU's rule for a sweep muting its pulse, so it is
	// compared with the APU for every period and shift, added and negated.
	// The waveform is at a step that is high, so the output is 0 only if the
	// sweep mutes it.
	const highStep = 1
	console := newConsole(t, loop)
	var d debugger.Debugger
	openAudioTab(t, &d, console)
	pulse := apu.Pulse{Duty: 2, Step: highStep}
	volume := apu.Envelope{ConstantVolume: true, Period: 15}
	on := apu.LengthCounter{Enabled: true, Count: 1}

	for _, negate := range []bool{false, true} {
		for shift := range byte(8) {
			sweep := apu.Sweep{Negate: negate, Shift: shift}
			for period := range uint16(0x800) {
				pulse.Period = period
				a := apu.APU{
					Pulse1: pulse, Pulse1Envelope: volume, Pulse1Length: on, Pulse1Sweep: sweep,
					Pulse2: pulse, Pulse2Envelope: volume, Pulse2Length: on, Pulse2Sweep: sweep,
				}
				for ch, output := range []byte{a.Pulse1Output(), a.Pulse2Output()} {
					says := strings.Contains(debugger.AudioTabSummary(&a, debugger.AudioChannel(ch)), "swept out of range")
					if says != (output == 0) {
						t.Fatalf("%s, period $%03X, shift %d, negate %t: swept out = %t, but the APU outputs %d",
							audioTabNames[ch], period, shift, negate, says, output)
					}
				}
			}
		}
	}
}

func TestAudioTabNamesMuteTheirChannels(t *testing.T) {
	for i, name := range audioTabNames {
		t.Run(name, func(t *testing.T) {
			ch := debugger.AudioChannel(i)
			console := newConsole(t, loop)
			var d debugger.Debugger
			clicked := audioTabMutes(&d)
			openAudioTab(t, &d, console)
			if e := bottomRegion(t, &d, name).Explain; !strings.HasPrefix(e.Second, "Click to mute it.") {
				t.Errorf("heard, it explains %q, want it to say a click mutes it", e.Second)
			}
			heard := debugger.AudioTabPicture(&d, ch).RGBAAt(0, 0)

			clickBottom(t, &d, console, name)
			updateDebugger(&d, console, widget.Input{})
			if e := bottomRegion(t, &d, name).Explain; !strings.HasSuffix(e.First, ": muted.") || !strings.HasPrefix(e.Second, "Click to hear it.") {
				t.Errorf("muted, it explains %+v, want it to say so, and that a click undoes it", e)
			}
			if got := debugger.AudioTabPicture(&d, ch).RGBAAt(0, 0); got != heard {
				t.Errorf("muting changed the trace's background from %v to %v", heard, got)
			}

			clickBottom(t, &d, console, name)
			if want := []debugger.AudioChannel{ch, ch}; !slices.Equal(*clicked, want) {
				t.Errorf("the clicks toggled %v, want %v", *clicked, want)
			}
		})
	}
}

func TestAudioTabNamesAreDimWithoutTheFrontend(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	openAudioTab(t, &d, console)

	for _, name := range audioTabNames {
		r := bottomRegion(t, &d, name)
		if !r.Disabled || r.Explain.First != name+": the Frontend can't mute it." {
			t.Errorf("%s: disabled %t, explains %q; want it disabled and saying why", name, r.Disabled, r.Explain.First)
		}
	}
}

func TestAudioTabNamesFollowTheTabsInTheFocusOrder(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	audioTabMutes(&d)
	openAudioTab(t, &d, console)

	order := debugger.FocusOrder(&d)
	first := slices.IndexFunc(order, func(r widget.Region) bool { return bottomRegionNamed(r, tabVideoMemory) })
	want := append([]string{tabVideoMemory, tabAudio, tabInput}, audioTabNames...)
	for i, name := range append(want, controlGrid) {
		if got := order[first+i]; !bottomRegionNamed(got, name) {
			t.Errorf("control %d from the tabs is %q, want %s", i, got.Explain.First, name)
		}
	}
}

func TestAudioTabKeysMuteTheFocusedName(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	clicked := audioTabMutes(&d)
	openAudioTab(t, &d, console) // which leaves focus on the tab

	for range 3 { // past Input and Pulse 1, to Pulse 2
		updateDebugger(&d, console, widget.Input{Tab: true})
	}
	updateDebugger(&d, console, widget.Input{Enter: true})
	updateDebugger(&d, console, widget.Input{Space: true})

	if want := []debugger.AudioChannel{debugger.ChannelPulse2, debugger.ChannelPulse2}; !slices.Equal(*clicked, want) {
		t.Errorf("Enter and Space toggled %v, want %v", *clicked, want)
	}
}

func TestAudioTabFlashesTheRegistersAStepWrote(t *testing.T) {
	// LDA #$84, STA $4000, STA $4002, STA $400E, JMP to itself.
	program := []byte{0xA9, 0x84, 0x8D, 0x00, 0x40, 0x8D, 0x02, 0x40, 0x8D, 0x0E, 0x40, 0x4C, 0x0B, 0x80}
	console := newConsole(t, program)
	var d debugger.Debugger
	openAudioTab(t, &d, console)

	for i, want := range []string{"", "Pulse 1 control", "Pulse 1 period", "Noise period", ""} {
		d.Run.StepInstruction(console)
		updateDebugger(&d, console, widget.Input{})

		// A field just changed flashes at full strength; an older flash has
		// begun to fade.
		var flashing []string
		for ch, row := range debugger.AudioTabRows(&d) {
			if row.ControlFlash == 1 {
				flashing = append(flashing, audioTabNames[ch]+" control")
			}
			if row.PeriodFlash == 1 {
				flashing = append(flashing, audioTabNames[ch]+" period")
			}
		}
		if got := strings.Join(flashing, ", "); got != want {
			t.Errorf("step %d flashes %q, want %q", i+1, got, want)
		}
	}
}

func TestAudioTabFitsItsPlace(t *testing.T) {
	// The longest things each part can say must stay in it. The explain line
	// is as wide as the CPU tray, less its inset and a pin.
	const (
		leftWidth    = 208
		explainWidth = 344
	)
	console := newConsole(t, loop)
	var d debugger.Debugger
	audioTabMutes(&d)
	openAudioTab(t, &d, console)
	on := apu.LengthCounter{Enabled: true, Count: 254}
	loud := apu.Envelope{ConstantVolume: true, Period: 15}
	swept := apu.APU{
		Pulse1: apu.Pulse{Period: 7}, Pulse1Envelope: loud, Pulse1Length: on,
		Pulse2: apu.Pulse{Period: 7}, Pulse2Envelope: loud, Pulse2Length: on,
		TriangleLength: on,
		NoiseEnvelope:  loud,
	}
	highest := apu.APU{
		Pulse1: apu.Pulse{Period: 8}, Pulse1Envelope: loud, Pulse1Length: on,
		Pulse2: apu.Pulse{Period: 8}, Pulse2Envelope: loud, Pulse2Length: on,
		TriangleLinear: apu.LinearCounter{Count: 127}, TriangleLength: on,
		NoiseEnvelope: loud, NoiseLength: on,
		DMC: apu.DMC{Loop: true, Level: 127, BytesRemaining: 4081},
	}
	for name, a := range map[string]apu.APU{"swept out": swept, "highest notes": highest, "all off": {}} {
		console.APU = a
		updateDebugger(&d, console, widget.Input{})
		for ch, row := range debugger.AudioTabRows(&d) {
			if w := widget.Width(row.Summary, widget.Caption); w > leftWidth {
				t.Errorf("%s: %s's summary %q is %.0f px wide, want at most %d", name, audioTabNames[ch], row.Summary, w, leftWidth)
			}
			if got := row.Trace.Min.X - row.Name.Min.X; got != leftWidth+widget.Unit {
				t.Errorf("%s: %s's trace starts %d px in, want %d", name, audioTabNames[ch], got, leftWidth+widget.Unit)
			}
			for _, f := range row.Fields {
				if f.Overlaps(row.Name) || f.Max.X > row.Name.Min.X+leftWidth {
					t.Errorf("%s: %s's field %v leaves the room between its name %v and its trace", name, audioTabNames[ch], f, row.Name)
				}
			}
			if bottom := row.SummaryAt.Y + int(widget.Caption.LineHeight()); !row.Trace.In(trays.Bottom) || bottom > trays.Bottom.Max.Y {
				t.Errorf("%s: %s's row runs out of the tray", name, audioTabNames[ch])
			}
		}
	}

	check := func() {
		t.Helper()
		for _, r := range debugger.BottomTrayRegions(&d) {
			if !slices.ContainsFunc(audioTabNames, func(n string) bool { return strings.HasPrefix(r.Explain.First, n) }) && !bottomRegionNamed(r, tabAudio) {
				continue
			}
			if w := widget.Width(r.Explain.First, widget.Label); w > explainWidth {
				t.Errorf("%q is %.0f px wide, want at most %d", r.Explain.First, w, explainWidth)
			}
			if w := widget.Width(r.Explain.Second, widget.Caption); w > explainWidth {
				t.Errorf("%q is %.0f px wide, want at most %d", r.Explain.Second, w, explainWidth)
			}
		}
	}
	check()
	d.Muted = [debugger.AudioChannels]bool{true, true, true, true, true}
	updateDebugger(&d, console, widget.Input{})
	check()
}

func TestAudioTabExplainsInTheCPUTray(t *testing.T) {
	console := newConsole(t, loop)
	var d debugger.Debugger
	audioTabMutes(&d)
	openAudioTab(t, &d, console)
	for _, name := range []string{"Pulse 1", "Triangle control", "DMC trace", "Noise period"} {
		r := bottomRegion(t, &d, name)
		updateDebugger(&d, console, widget.Input{Cursor: regionCentre(r.Rect)})
		if got, _ := debugger.CPUTrayExplains(&d); got != r.Explain {
			t.Errorf("over %s the CPU tray explains %+v, want %+v", name, got, r.Explain)
		}
	}
}

func TestAudioTabWithoutAROM(t *testing.T) {
	var d debugger.Debugger
	audioTabMutes(&d)
	openAudioTab(t, &d, nil)

	if rows := debugger.AudioTabRows(&d); len(rows) != 0 {
		t.Errorf("%d rows with no ROM, want none", len(rows))
	}
	if got := debugger.BottomTrayMessage(&d); !slices.Equal(got, []string{"No ROM loaded."}) {
		t.Errorf("the message is %q, want it to say no ROM is loaded", got)
	}
}

func TestAudioTabKeepsTheMessageAndCaptionInPlace(t *testing.T) {
	// The error's Reset and the grid button don't move from tab to tab.
	console := newConsole(t, unknownOpcode)
	var d debugger.Debugger
	d.Run.RunFrame(console)
	updateDebugger(&d, console, widget.Input{})
	reset, grid := bottomRegion(t, &d, controlReset).Rect, bottomRegion(t, &d, controlGrid).Rect

	openAudioTab(t, &d, console)

	if got := bottomRegion(t, &d, controlReset).Rect; got != reset {
		t.Errorf("Reset is at %v, want %v as in the Video tab", got, reset)
	}
	if got := bottomRegion(t, &d, controlGrid).Rect; got != grid {
		t.Errorf("the grid button is at %v, want %v as in the Video tab", got, grid)
	}
	if reset.Overlaps(bottomRegion(t, &d, "Picture caption").Rect) {
		t.Error("Reset lands on the picture caption")
	}
}
