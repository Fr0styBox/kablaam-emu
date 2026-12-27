package audio

import "sync/atomic"

// MaxVolume is the loudest volume, which leaves the sound as it is. The
// quietest is 0, silence.
const MaxVolume = 100

// Volume scales the output, as the TV's volume control does. A change comes
// through over up to FadeSamples, since a jump in the level would click.
//
// Set is for the game's goroutine and Process for the device's.
type Volume struct {
	set  atomic.Int64 // the volume, from 0 to MaxVolume
	gain float32      // what the last sample was scaled by, on its way to set's gain
}

// NewVolume returns a Volume at MaxVolume.
func NewVolume() *Volume {
	v := &Volume{gain: 1}
	v.Set(MaxVolume)
	return v
}

// Set changes the volume, from 0 to MaxVolume.
func (v *Volume) Set(volume int) { v.set.Store(int64(volume)) }

// volumeGain is what a sample is multiplied by at volume. Loudness is heard
// roughly as a ratio, so the square makes the steps sound more even than the
// volume itself would.
func volumeGain(volume int64) float32 {
	share := float32(volume) / MaxVolume
	return share * share
}

// Process scales samples in place.
func (v *Volume) Process(samples []float32) {
	const step = 1.0 / FadeSamples
	target := volumeGain(v.set.Load())
	for i := range samples {
		v.gain = max(v.gain-step, min(v.gain+step, target))
		samples[i] *= v.gain
	}
}
