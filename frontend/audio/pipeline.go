package audio

import "sync/atomic"

// Pipeline is the whole output path: the game's goroutine pushes each Frame's
// levels in with PushFrame, and the device's goroutine pulls samples out with
// Read. The two sides touch only the Ring, which locks, and what the TV is set
// to, which is atomic; every other field belongs to one side.
//
//	PushFrame: filters -> resampler (ratio set by rate control) -> Ring
//	Read:      Ring -> Underrun (fade) -> TVSounds (added) -> Volume -> device
type Pipeline struct {
	// The game's side.
	filters   []Filter
	resampler *Resampler
	scratch   []float32 // the Frame's levels, filtered in place
	resampled []float32
	dropped   atomic.Int64 // samples the full Ring discarded

	ring *Ring

	// The device's side.
	underrun *Underrun
	tv       *TVSounds
	volume   *Volume
}

// ringFrames is the Ring's size in Frames: room well above the target.
const ringFrames = 4 * TargetFrames

// NewPipeline returns a Pipeline from the CPU rate to the device rate.
func NewPipeline() *Pipeline {
	return &Pipeline{
		filters: []Filter{
			NewHighPass(HighPass1Hz, CPURate),
			NewHighPass(HighPass2Hz, CPURate),
			NewLowPass(LowPassHz, CPURate),
		},
		resampler: NewResampler(CPURate, SampleRate),
		ring:      NewRing(ringFrames * SampleRate / FrameRate),
		underrun:  NewUnderrun(TargetFill),
		tv:        NewTVSounds(),
		volume:    NewVolume(),
	}
}

// PushFrame takes one Frame's levels at the CPU rate (about 29,780 of them),
// as the game's goroutine finishes the Frame. It doesn't change levels.
func (p *Pipeline) PushFrame(levels []float32) {
	// Rate control looks at the fill before this Frame's samples go in.
	p.resampler.SetRatio(AdjustRatio(p.resampler.NominalRatio(), p.ring.Len(), TargetFill))

	p.scratch = append(p.scratch[:0], levels...)
	for _, f := range p.filters {
		f.Process(p.scratch)
	}
	p.resampled = p.resampler.Process(p.scratch, p.resampled[:0])
	if n := p.ring.Write(p.resampled); n > 0 {
		p.dropped.Add(int64(n))
	}
}

// Read fills dst with mono samples at the device rate, as the device's
// goroutine needs them. It always fills all of dst, with silence if there is
// nothing to play.
func (p *Pipeline) Read(dst []float32) {
	p.underrun.Pull(dst, p.ring)
	p.tv.Add(dst)
	p.volume.Process(dst)
}

// SetVolume changes how loud everything is, from 0 to MaxVolume, where it
// starts. It changes what is waiting in the buffer too, so it is heard at once.
func (p *Pipeline) SetVolume(volume int) { p.volume.Set(volume) }

// SetStatic turns the TV's static on or off. It needs no Frames pushed.
func (p *Pipeline) SetStatic(on bool) { p.tv.SetStatic(on) }

// Click plays the TV's power switch once.
func (p *Pipeline) Click() { p.tv.Click() }

// Fill is how many samples are waiting in the buffer.
func (p *Pipeline) Fill() int { return p.ring.Len() }

// Underruns is how many times the buffer ran dry while playing.
func (p *Pipeline) Underruns() int { return p.underrun.Underruns() }

// Dropped is how many samples a full buffer discarded.
func (p *Pipeline) Dropped() int { return int(p.dropped.Load()) }
