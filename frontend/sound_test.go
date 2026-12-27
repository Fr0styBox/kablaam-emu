package frontend_test

import (
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/audio"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// fakeSpeaker stands in for the audio pipeline, and keeps each Frame's levels.
type fakeSpeaker struct {
	fakeTVSound // volume_test.go
	frames      [][]float32
}

func (s *fakeSpeaker) PushFrame(levels []float32) {
	s.frames = append(s.frames, append([]float32(nil), levels...)) // the Game reuses levels
}

// dmcAt64 holds the DMC at level 64 with a direct load, then loops. The
// triangle holds 15 from power-on, the first step of its waveform, and the
// pulses and noise are silent.
var dmcAt64 = []byte{
	0xA9, 0x40, // LDA #$40
	0x8D, 0x11, 0x40, // STA $4011
	0x4C, 0x05, 0x80, // JMP $8005
}

// The mixer's levels for what dmcAt64 plays, worked out by hand from the
// nesdev wiki's formula: 159.79 / (1/(triangle/8227 + DMC/22638) + 100).
const (
	levelTriangleAndDMC = 0.50721
	levelDMCOnly        = 0.35218
)

// newSoundGame returns a Game running program, heard by the fakeSpeaker.
func newSoundGame(program []byte) (*frontend.Game, *fakeSpeaker) {
	g := frontend.NewGame(nromFile(program))
	s := &fakeSpeaker{}
	g.PlaySound(s)
	return g, s
}

// checkLastLevel fails the test unless the last level pushed is want.
func checkLastLevel(t *testing.T, s *fakeSpeaker, want float64) {
	t.Helper()
	if len(s.frames) == 0 || len(s.frames[len(s.frames)-1]) == 0 {
		t.Fatal("no levels were pushed")
	}
	last := s.frames[len(s.frames)-1]
	if got := float64(last[len(last)-1]); math.Abs(got-want) > 0.0001 {
		t.Errorf("the last level pushed = %.5f, want %.5f", got, want)
	}
}

func TestUpdatePushesEachFramesMixedLevels(t *testing.T) {
	g, s := newSoundGame(dmcAt64)

	for tick := 1; tick <= 3; tick++ {
		before := g.Console.Cycles
		updateOnce(t, g)
		if len(s.frames) != tick {
			t.Fatalf("tick %d: %d Frames pushed, want one a tick", tick, len(s.frames))
		}
		if got, want := len(s.frames[tick-1]), int(g.Console.Cycles-before); got != want {
			t.Errorf("tick %d: %d levels pushed, want %d, one per CPU cycle of the Frame", tick, got, want)
		}
	}
	checkLastLevel(t, s, levelTriangleAndDMC)
}

func TestSoundPlaysOnAfterTheConsoleIsReplaced(t *testing.T) {
	tests := []struct {
		name    string
		replace func(t *testing.T, g *frontend.Game)
	}{
		{"a Replay's power cycle", func(t *testing.T, g *frontend.Game) {
			r := &replay.Replay{ROMHash: recordHash, Presses: []replay.Press{{Frame: 0, Kind: replay.Power}, {Frame: 9, Kind: replay.Checkpoint, Label: "final"}}}
			if err := g.Play(replayName, recordHash, r); err != nil {
				t.Fatalf("Play: %v", err)
			}
		}},
		{"Record restarting from power-on", func(t *testing.T, g *frontend.Game) {
			if err := g.StartRecording(filepath.Join(t.TempDir(), "out.replay")); err != nil {
				t.Fatalf("StartRecording: %v", err)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, s := newSoundGame(dmcAt64)
			updateOnce(t, g)
			old := g.Console

			tc.replace(t, g)
			updateOnce(t, g)

			if g.Console == old {
				t.Fatal("the Console wasn't replaced")
			}
			if len(s.frames) != 2 {
				t.Errorf("%d Frames pushed, want 2: one from each Console", len(s.frames))
			}
			checkLastLevel(t, s, levelTriangleAndDMC)
		})
	}
}

func TestOnlyWhatRunsAsAFrameIsHeard(t *testing.T) {
	// loopAddr is dmcAt64's JMP, which it runs over and over.
	const loopAddr = 0x8005
	tests := []struct {
		name string
		// silent runs or resets the Console in a way that must not be heard,
		// and leaves run control running.
		silent func(g *frontend.Game)
	}{
		{"an instruction step", func(g *frontend.Game) { g.RunControl().StepInstruction(g.Console) }},
		{"a Scanline step", func(g *frontend.Game) { g.RunControl().StepScanline(g.Console) }},
		{"a Frame step", func(g *frontend.Game) { g.RunControl().StepFrame(g.Console) }},
		{"a reset", func(g *frontend.Game) { g.RunControl().Reset(g.Console) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, s := newSoundGame(dmcAt64)
			updateOnce(t, g)

			tc.silent(g)
			updateOnce(t, g) // paused
			if len(s.frames) != 1 {
				t.Fatalf("%d Frames pushed after a paused tick, want only the 1 before it", len(s.frames))
			}

			g.RunControl().Resume()
			before := g.Console.Cycles
			updateOnce(t, g)
			if len(s.frames) != 2 {
				t.Fatalf("%d Frames pushed after resuming, want 2", len(s.frames))
			}
			if got, want := len(s.frames[1]), int(g.Console.Cycles-before); got != want {
				t.Errorf("%d levels pushed after resuming, want the %d cycles that ran since", got, want)
			}
		})
	}

	t.Run("a Replay's reset, inside the tick, is not heard", func(t *testing.T) {
		const resetCycles = 7
		g, s := newSoundGame(dmcAt64)
		r := &replay.Replay{ROMHash: recordHash, Presses: []replay.Press{{Frame: 0, Kind: replay.Reset}, {Frame: 9, Kind: replay.Checkpoint, Label: "final"}}}
		if err := g.Play(replayName, recordHash, r); err != nil {
			t.Fatalf("Play: %v", err)
		}
		before := g.Console.Cycles
		updateOnce(t, g)
		if len(s.frames) != 1 {
			t.Fatalf("%d Frames pushed, want 1", len(s.frames))
		}
		if got, want := len(s.frames[0]), int(g.Console.Cycles-before)-resetCycles; got != want {
			t.Errorf("%d levels pushed, want %d: the tick's cycles without the reset's %d", got, want, resetCycles)
		}
	})

	t.Run("a Frame a breakpoint cuts short is heard as far as it ran", func(t *testing.T) {
		g, s := newSoundGame(dmcAt64)
		g.RunControl().AddBreakpoint(loopAddr)
		before := g.Console.Cycles
		updateOnce(t, g)
		if len(s.frames) != 1 {
			t.Fatalf("%d Frames pushed, want 1", len(s.frames))
		}
		if got, want := len(s.frames[0]), int(g.Console.Cycles-before); got != want {
			t.Errorf("%d levels pushed, want the %d cycles before the breakpoint", got, want)
		}
	})
}

func TestMutesSilenceOnlyTheirChannels(t *testing.T) {
	all := apu.Outputs{Pulse1: 1, Pulse2: 2, Triangle: 3, Noise: 4, DMC: 5}
	tests := []struct {
		name  string
		mutes frontend.Mutes
		want  apu.Outputs
	}{
		{"none", frontend.Mutes{}, all},
		{"pulse 1", frontend.Mutes{Pulse1: true}, apu.Outputs{Pulse2: 2, Triangle: 3, Noise: 4, DMC: 5}},
		{"pulse 2", frontend.Mutes{Pulse2: true}, apu.Outputs{Pulse1: 1, Triangle: 3, Noise: 4, DMC: 5}},
		{"triangle", frontend.Mutes{Triangle: true}, apu.Outputs{Pulse1: 1, Pulse2: 2, Noise: 4, DMC: 5}},
		{"noise", frontend.Mutes{Noise: true}, apu.Outputs{Pulse1: 1, Pulse2: 2, Triangle: 3, DMC: 5}},
		{"DMC", frontend.Mutes{DMC: true}, apu.Outputs{Pulse1: 1, Pulse2: 2, Triangle: 3, Noise: 4}},
		{"every channel", frontend.Mutes{Pulse1: true, Pulse2: true, Triangle: true, Noise: true, DMC: true}, apu.Outputs{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.mutes.Apply(all); got != tc.want {
				t.Errorf("Apply(%+v) = %+v, want %+v", all, got, tc.want)
			}
		})
	}
}

func TestMutingChangesTheMixNotTheConsole(t *testing.T) {
	g, s := newSoundGame(dmcAt64)
	g.Muted.Triangle = true
	unmuted, _ := newSoundGame(dmcAt64)

	updateOnce(t, g)
	updateOnce(t, unmuted)

	checkLastLevel(t, s, levelDMCOnly)
	if got, want := g.Console.APU, unmuted.Console.APU; !reflect.DeepEqual(got, want) {
		t.Errorf("the APU with the triangle muted = %+v, want it as without: %+v", got, want)
	}

	g.Muted.Triangle = false
	updateOnce(t, g)
	checkLastLevel(t, s, levelTriangleAndDMC)
}

func TestSoundReachesThePipeline(t *testing.T) {
	const ticks = 5
	g := frontend.NewGame(nromFile(dmcAt64))
	p := audio.NewPipeline()
	g.PlaySound(p)

	runFrames(t, g, ticks)

	// 48,000 device samples a second, over 60 Frames.
	// Rate control moves that by at most 0.5%, and the resampler holds back a
	// few samples.
	const samplesPerFrame = 800
	const want, slack = ticks * samplesPerFrame, 100
	if got := p.Fill(); got < want-slack || got > want+slack {
		t.Errorf("the pipeline holds %d samples after %d Frames, want about %d", got, ticks, want)
	}
}
