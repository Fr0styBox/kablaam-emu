package audio

import "sync/atomic"

// FadeSamples is how long, in device samples, the output takes to fade out
// when the buffer runs dry, and to fade back in on resume: 5 ms at 48 kHz.
const FadeSamples = SampleRate / 200

// A Source is where Underrun pulls samples from: the Ring.
type Source interface {
	// Len is how many samples are ready.
	Len() int
	// Read moves up to len(dst) samples into dst and returns how many.
	Read(dst []float32) int
}

// underrunState is what Underrun is doing.
type underrunState int

const (
	waiting underrunState = iota // silent, until the source holds the target fill
	playing                      // passing the source's samples through
	fading                       // the source ran dry; fading the last level to silence
)

// Underrun sits between the buffer and the device. While the buffer has
// samples it passes them through. When the buffer runs dry (the Debugger
// paused the game, the window lost focus, a slow load) it fades the last
// level to silence instead of cutting, which would click, and stays silent.
// It starts playing again only once the buffer is back to the target fill,
// fading in, so that it doesn't run dry again at once and stutter.
//
// Only the device's goroutine calls Pull, so Underrun needs no lock.
type Underrun struct {
	target  int
	state   underrunState
	gain    float32 // 0 to 1: the fade-in's progress
	last    float32 // the last level output while playing
	fadePos int     // how far through the fade-out

	underruns atomic.Int64 // how many times the source ran dry while playing
}

// Underruns is how many times the source ran dry while playing. It is safe to
// call from another goroutine.
func (u *Underrun) Underruns() int { return int(u.underruns.Load()) }

// NewUnderrun returns an Underrun that waits for target samples in the
// source before it first plays, and again after each underrun.
func NewUnderrun(target int) *Underrun {
	return &Underrun{target: target}
}

// Pull fills dst: the source's samples when it has them, else the fade or
// silence. It always fills all of dst.
func (u *Underrun) Pull(dst []float32, src Source) {
	for i := 0; i < len(dst); {
		switch u.state {
		case waiting:
			if src.Len() < u.target {
				clear(dst[i:])
				return
			}
			u.state = playing
			u.gain = 0
		case playing:
			n := src.Read(dst[i:])
			for j := i; j < i+n; j++ {
				u.gain = min(u.gain+1.0/FadeSamples, 1)
				dst[j] *= u.gain
			}
			if n > 0 {
				u.last = dst[i+n-1]
			}
			i += n
			if i < len(dst) { // ran dry
				u.state = fading
				u.fadePos = 0
				u.underruns.Add(1)
			}
		case fading:
			u.fadePos++
			dst[i] = u.last * (1 - float32(u.fadePos)/FadeSamples)
			i++
			if u.fadePos >= FadeSamples {
				u.state = waiting
			}
		}
	}
}
