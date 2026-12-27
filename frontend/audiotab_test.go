package frontend_test

import (
	"image"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// Where the Audio tab's names are, from the bottom tray's top-left corner: a
// row every 44 pixels (docs/design/ui.md, 4.8).
const (
	audioTabNameX    = 60
	audioTabFirstRow = 64
	audioTabRowStep  = 44
)

// audioTabClick opens the Audio tab and clicks ch's name.
func audioTabClick(g *frontend.Game, ch debugger.AudioChannel) {
	d := g.AudioTabDebugger()
	d.OpenAudio()
	trays := frontend.Divide(image.Pt(startWidth, startHeight), true, 1).Trays
	d.Update(g.Console, trays, widget.Input{})
	at := trays.Bottom.Min.Add(image.Pt(audioTabNameX, audioTabFirstRow+int(ch)*audioTabRowStep))
	d.Update(g.Console, trays, widget.Input{Cursor: at, Click: true})
}

func TestAudioTabClickSilencesTheChannelNotTheConsole(t *testing.T) {
	g, s := newSoundGame(dmcAt64)
	unmuted, _ := newSoundGame(dmcAt64)

	audioTabClick(g, debugger.ChannelTriangle)
	updateOnce(t, g)
	updateOnce(t, unmuted)

	checkLastLevel(t, s, levelDMCOnly)
	if got, want := g.Console.APU, unmuted.Console.APU; !reflect.DeepEqual(got, want) {
		t.Errorf("the APU with the triangle muted = %+v, want it as without: %+v", got, want)
	}

	audioTabClick(g, debugger.ChannelTriangle)
	updateOnce(t, g)
	checkLastLevel(t, s, levelTriangleAndDMC)
}

func TestAudioTabClickMutesOnlyItsChannel(t *testing.T) {
	tests := []struct {
		name string
		ch   debugger.AudioChannel
		want frontend.Mutes
	}{
		{"pulse 1", debugger.ChannelPulse1, frontend.Mutes{Pulse1: true}},
		{"pulse 2", debugger.ChannelPulse2, frontend.Mutes{Pulse2: true}},
		{"triangle", debugger.ChannelTriangle, frontend.Mutes{Triangle: true}},
		{"noise", debugger.ChannelNoise, frontend.Mutes{Noise: true}},
		{"DMC", debugger.ChannelDMC, frontend.Mutes{DMC: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newSoundGame(loopForever)

			audioTabClick(g, tc.ch)

			if g.Muted != tc.want {
				t.Errorf("Muted = %+v, want %+v", g.Muted, tc.want)
			}
			// The tab shows it at once, not from the next tick.
			var shown [debugger.AudioChannels]bool
			shown[tc.ch] = true
			if got := g.AudioTabDebugger().Muted; got != shown {
				t.Errorf("the tab shows %v muted, want %v", got, shown)
			}
		})
	}
}

func TestAudioTabShowsTheFrontendsMutes(t *testing.T) {
	g, _ := newSoundGame(loopForever)
	g.Muted.Noise = true
	updateOnce(t, g)
	if got, want := g.AudioTabDebugger().Muted, [debugger.AudioChannels]bool{debugger.ChannelNoise: true}; got != want {
		t.Errorf("the tab shows %v muted, want %v", got, want)
	}
}

func TestAudioTabRecordsEveryRun(t *testing.T) {
	// Each of these leaves its cycles in the traces, though the Frontend
	// empties the batch each tick before the tab is laid out.
	tests := []struct {
		name string
		run  func(g *frontend.Game)
	}{
		{"a Frame", func(g *frontend.Game) { g.HoldStepTick(heldKeys(), heldKeys()) }},
		{"a step by key", func(g *frontend.Game) { holdStepPress(g, ebiten.KeyF11) }},
		{"a held step", func(g *frontend.Game) {
			holdStepPress(g, ebiten.KeyF11)
			holdStepKeep(g, holdStepLong, ebiten.KeyF11)
		}},
		{"a step by button", func(g *frontend.Game) {
			g.RunControl().StepScanline(g.Console)
			g.HoldStepTick(heldKeys(), heldKeys())
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newSoundGame(loopForever)
			before := g.Console.Cycles

			tc.run(g)

			if got, want := g.RunControl().AudioCycles(), int(g.Console.Cycles-before); got != want || got == 0 {
				t.Errorf("the traces were given %d cycles, want the %d that ran", got, want)
			}
		})
	}

	t.Run("a new Console starts afresh", func(t *testing.T) {
		g, _ := newSoundGame(loopForever)
		g.HoldStepTick(heldKeys(), heldKeys())
		if err := g.StartRecording(t.TempDir() + "/out.replay"); err != nil {
			t.Fatalf("StartRecording() = %v, want nil", err)
		}
		if got := g.RunControl().AudioCycles(); got != 0 {
			t.Errorf("%d cycles kept from the old Console, want 0", got)
		}
	})
}
