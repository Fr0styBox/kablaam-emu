package frontend

// This file is the Console's sound (ADR 0006): each Frame's batch of channel
// outputs, mixed to one level per CPU cycle and handed to the audio pipeline.

import (
	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// Speaker is what the Game is heard through: the audio.Pipeline, or a fake in
// tests.
type Speaker interface {
	// PushFrame takes a Frame's mixed levels, one per CPU cycle. It must not
	// keep levels, which the Game reuses for the next Frame.
	PushFrame(levels []float32)

	SetVolume(volume int) // from 0 to 100, for everything heard
	SetStatic(on bool)    // the TV's static
	Click()               // the TV's power switch, once
}

// Mutes says which channels are left out of the mix. The zero value mutes none.
// It changes only what is heard: the Console still emits every channel.
type Mutes struct {
	Pulse1, Pulse2, Triangle, Noise, DMC bool
}

// Apply returns o with the muted channels silent.
func (m Mutes) Apply(o apu.Outputs) apu.Outputs {
	if m.Pulse1 {
		o.Pulse1 = 0
	}
	if m.Pulse2 {
		o.Pulse2 = 0
	}
	if m.Triangle {
		o.Triangle = 0
	}
	if m.Noise {
		o.Noise = 0
	}
	if m.DMC {
		o.DMC = 0
	}
	return o
}

// channel is the mute of one of the APU's channels, as the Debugger numbers
// them.
func (m *Mutes) channel(ch debugger.AudioChannel) *bool {
	switch ch {
	case debugger.ChannelPulse1:
		return &m.Pulse1
	case debugger.ChannelPulse2:
		return &m.Pulse2
	case debugger.ChannelTriangle:
		return &m.Triangle
	case debugger.ChannelNoise:
		return &m.Noise
	default:
		return &m.DMC
	}
}

// toggleMute mutes ch, or lets it be heard again, for the Audio tab. It is
// heard from the next Frame on.
func (g *Game) toggleMute(ch debugger.AudioChannel) {
	muted := g.Muted.channel(ch)
	*muted = !*muted
	g.showMutes()
}

// showMutes tells the Audio tab which channels are muted.
func (g *Game) showMutes() {
	for ch := range debugger.AudioChannels {
		g.debugger.Muted[ch] = *g.Muted.channel(ch)
	}
}

// PlaySound sends the Console's sound to s from the next Frame on, or nowhere
// if s is nil. A Game starts silent, with no Speaker, as a Shot keeps it.
func (g *Game) PlaySound(s Speaker) {
	g.speaker = s
	if s != nil {
		s.SetVolume(g.Volume)
	}
}

// powerOn puts a new Console in the Game, with the cartridge plugged in, and
// attaches the batch to it: that is wiring, which a new Console starts without.
// Run control watches the batch for the Audio tab, afresh for each Console.
func (g *Game) powerOn() {
	g.Console = nes.New(g.cart)
	g.Console.CollectAudio(&g.batch)
	g.debugger.Run.WatchAudio(&g.batch)
}

// runFrame runs the tick's Frame through run control and plays its sound.
//
// It empties the batch first, so what was collected outside a Frame is never
// played: the Debugger's steps and resets, which are silent, and a Replay's
// reset.
func (g *Game) runFrame() {
	g.batch = g.batch[:0]
	g.debugger.Run.RunFrame(g.Console)
	g.playBatch()
}

// playBatch mixes the batch, without the Muted channels, and pushes it to the
// Speaker. Paused, the batch is empty and nothing is pushed, so the pipeline
// runs dry and fades out.
func (g *Game) playBatch() {
	if g.speaker == nil || len(g.batch) == 0 {
		return
	}
	g.levels = g.levels[:0]
	for _, o := range g.batch {
		g.levels = append(g.levels, apu.Mix(g.Muted.Apply(o)))
	}
	g.speaker.PushFrame(g.levels)
}
