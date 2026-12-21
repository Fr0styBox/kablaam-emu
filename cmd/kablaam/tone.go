package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

// toneHz and toneLevel are the test tone's pitch (concert A) and peak level.
const (
	toneHz    = 440
	toneLevel = 0.5
)

// toneGame is a window with no picture that pushes a Frame of the test tone
// into the audio pipeline on each 60 Hz tick, as the Frontend will push the
// Core's audio, so that the whole path can be heard.
type toneGame struct {
	pipeline *audio.Pipeline
	tone     *audio.Tone
	levels   []float32
}

func (g *toneGame) Update() error {
	g.tone.Fill(g.levels)
	g.pipeline.PushFrame(g.levels)
	frames := float64(g.pipeline.Fill()) * audio.FrameRate / audio.SampleRate
	ebiten.SetWindowTitle(fmt.Sprintf("kablaam - %d Hz tone - buffer %.1f Frames, %d underruns, %d dropped",
		toneHz, frames, g.pipeline.Underruns(), g.pipeline.Dropped()))
	return nil
}

func (g *toneGame) Draw(*ebiten.Image) {}

func (g *toneGame) Layout(int, int) (int, int) { return 320, 120 }

// playTone opens the window and plays the test tone until it closes.
func playTone() error {
	pipeline := audio.NewPipeline()
	out, err := audio.NewOutput(pipeline)
	if err != nil {
		return fmt.Errorf("tone: open the audio device: %w", err)
	}
	defer out.Close()
	ebiten.SetWindowSize(640, 240)
	return ebiten.RunGame(&toneGame{
		pipeline: pipeline,
		tone:     audio.NewTone(toneHz, toneLevel),
		levels:   make([]float32, audio.CyclesPerFrame),
	})
}
