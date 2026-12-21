package audio

import (
	"encoding/binary"
	"math"
)

// bytesPerStereoFrame is one sample for each of two channels, as 4-byte floats.
const bytesPerStereoFrame = 2 * 4

// Stream is the io.Reader Ebitengine's Player reads: the Pipeline's mono
// samples as stereo 32-bit floats, little-endian, the same level in both
// channels. It never ends and never fails; with nothing to play it gives
// silence.
type Stream struct {
	p    *Pipeline
	mono []float32
}

// NewStream returns a Stream that reads from p.
func NewStream(p *Pipeline) *Stream { return &Stream{p: p} }

// Read fills buf with as many whole stereo frames as fit. The Player calls it
// on its own goroutine.
func (s *Stream) Read(buf []byte) (int, error) {
	frames := len(buf) / bytesPerStereoFrame
	if cap(s.mono) < frames {
		s.mono = make([]float32, frames)
	}
	s.mono = s.mono[:frames]
	s.p.Read(s.mono)
	for i, v := range s.mono {
		bits := math.Float32bits(v)
		binary.LittleEndian.PutUint32(buf[i*bytesPerStereoFrame:], bits)
		binary.LittleEndian.PutUint32(buf[i*bytesPerStereoFrame+4:], bits)
	}
	return frames * bytesPerStereoFrame, nil
}
