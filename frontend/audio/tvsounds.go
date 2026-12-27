package audio

import (
	"math"
	"math/rand/v2"
	"sync/atomic"
)

// How the TV's sounds are made (docs/design/ui.md, 4.2 and 4.4). They are
// starting points, to be tuned by ear.
const (
	// staticLevel is the most the static reaches: far under a game's sound.
	staticLevel = 0.06
	// staticHz is where the static loses its highs, as from a TV's speaker.
	staticHz = 6_000

	// The click is a sharp knock over a dull thump, both dying away.
	clickSamples = SampleRate * 25 / 1000 // 25 ms
	clickAttack  = SampleRate / 1000      // 1 ms, from silence to its loudest
	clickDecay   = SampleRate * 5 / 1000  // 5 ms, to fall to about a third
	knockHz      = 1_100
	knockLevel   = 0.15
	thumpHz      = 180
	thumpLevel   = 0.15
)

// click is the sound of the power switch.
var click = func() []float32 {
	out := make([]float32, clickSamples)
	for i := range out {
		phase := 2 * math.Pi * float64(i) / SampleRate
		wave := knockLevel*math.Sin(knockHz*phase) + thumpLevel*math.Sin(thumpHz*phase)
		// The last factor brings the end all the way to silence.
		envelope := min(float64(i)/clickAttack, 1) * math.Exp(-float64(i)/clickDecay) * (1 - float64(i)/clickSamples)
		out[i] = float32(wave * envelope)
	}
	return out
}()

// TVSounds makes the sounds that are the TV's own: the static of a channel
// with no signal, and the click of the power switch. They are made here, at the
// device rate, so there is no sound file to license.
//
// SetStatic and Click are for the game's goroutine and Add for the device's.
type TVSounds struct {
	static  atomic.Bool // whether the static is on
	clicked atomic.Bool // whether a click is waiting to start

	noise   *rand.Rand
	low     *LowPass
	gain    float32   // how far the static has faded in, from 0 to 1
	playing []float32 // what is left of the click playing; empty for none
}

// NewTVSounds returns a TVSounds that is silent.
func NewTVSounds() *TVSounds {
	// The seed is fixed, so the static is the same each run, as the snow is.
	return &TVSounds{noise: rand.New(rand.NewPCG(3, 0)), low: NewLowPass(staticHz, SampleRate)}
}

// SetStatic turns the static on or off, over FadeSamples.
func (s *TVSounds) SetStatic(on bool) { s.static.Store(on) }

// Click plays the power switch's click once, after any already playing. Those
// asked for before that one starts are heard as one.
func (s *TVSounds) Click() { s.clicked.Store(true) }

// Add adds the next len(dst) samples of the TV's sounds to dst.
func (s *TVSounds) Add(dst []float32) {
	step := float32(-1.0 / FadeSamples)
	if s.static.Load() {
		step = -step
	}
	for i := range dst {
		if s.gain = max(0, min(s.gain+step, 1)); s.gain > 0 {
			dst[i] += s.gain * s.hiss()
		}
		if len(s.playing) == 0 && s.clicked.Swap(false) {
			s.playing = click
		}
		if len(s.playing) > 0 {
			dst[i] += s.playing[0]
			s.playing = s.playing[1:]
		}
	}
}

// hiss is the static's next sample.
func (s *TVSounds) hiss() float32 {
	x := [1]float32{staticLevel * (2*s.noise.Float32() - 1)}
	s.low.Process(x[:])
	return x[0]
}
