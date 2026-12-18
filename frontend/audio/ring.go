package audio

import "sync"

// Ring is a fixed-size queue of samples. It is the one place the game's
// goroutine and the audio device's meet (ADR 0006): the game Writes a Frame's
// samples as it makes them, and the device's goroutine Reads them as it needs
// them. A mutex guards it. Each call holds the lock only to copy samples, so
// neither side waits long, and neither blocks on the other's rate: Read
// returns what is there, and Write drops the oldest samples rather than wait
// for room.
type Ring struct {
	mu    sync.Mutex
	buf   []float32
	start int // index of the oldest sample
	n     int // how many samples are held
}

// NewRing returns an empty Ring that holds up to capacity samples.
func NewRing(capacity int) *Ring {
	return &Ring{buf: make([]float32, capacity)}
}

// Len is how many samples are held.
func (r *Ring) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// Write adds src to the end. If there isn't room, the oldest samples are
// dropped to make it, and Write returns how many.
func (r *Ring) Write(src []float32) (dropped int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(src) > len(r.buf) { // only the newest can fit
		dropped = len(src) - len(r.buf)
		src = src[dropped:]
	}
	if over := r.n + len(src) - len(r.buf); over > 0 {
		r.start = (r.start + over) % len(r.buf)
		r.n -= over
		dropped += over
	}
	end := (r.start + r.n) % len(r.buf)
	first := copy(r.buf[end:], src)
	copy(r.buf, src[first:])
	r.n += len(src)
	return dropped
}

// Read moves up to len(dst) of the oldest samples into dst, and returns how
// many it moved: fewer than len(dst) if the Ring ran dry.
func (r *Ring) Read(dst []float32) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := min(len(dst), r.n)
	first := copy(dst[:n], r.buf[r.start:])
	copy(dst[first:n], r.buf)
	r.start = (r.start + n) % len(r.buf)
	r.n -= n
	return n
}
