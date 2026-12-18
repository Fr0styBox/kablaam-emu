package audio_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

func TestRingWriteThenRead(t *testing.T) {
	r := audio.NewRing(8)
	if dropped := r.Write([]float32{1, 2, 3}); dropped != 0 {
		t.Errorf("Write dropped %d, want 0", dropped)
	}
	if got := r.Len(); got != 3 {
		t.Errorf("Len = %d, want 3", got)
	}
	dst := make([]float32, 2)
	if n := r.Read(dst); n != 2 || !slices.Equal(dst, []float32{1, 2}) {
		t.Errorf("Read = %d %v, want 2 [1 2]", n, dst)
	}
	if got := r.Len(); got != 1 {
		t.Errorf("Len after Read = %d, want 1", got)
	}
}

func TestRingReadMoreThanHeld(t *testing.T) {
	r := audio.NewRing(8)
	r.Write([]float32{5, 6})
	dst := []float32{9, 9, 9, 9}
	n := r.Read(dst)
	if n != 2 || !slices.Equal(dst[:n], []float32{5, 6}) {
		t.Errorf("Read = %d %v, want 2 [5 6]", n, dst[:n])
	}
	if n := r.Read(dst); n != 0 {
		t.Errorf("Read of an empty ring = %d, want 0", n)
	}
}

// The ring wraps round its storage and the samples stay in order.
func TestRingWrapsAround(t *testing.T) {
	r := audio.NewRing(5)
	var want, got []float32
	next := float32(0)
	for round := 0; round < 20; round++ {
		w := []float32{next, next + 1, next + 2}
		next += 3
		r.Write(w)
		want = append(want, w...)
		dst := make([]float32, 3)
		n := r.Read(dst)
		got = append(got, dst[:n]...)
	}
	if !slices.Equal(got, want) {
		t.Errorf("read %v, want %v", got, want)
	}
}

// A full ring drops the oldest samples, so what is heard is always recent.
func TestRingOverflowDropsOldest(t *testing.T) {
	r := audio.NewRing(4)
	r.Write([]float32{1, 2, 3})
	dropped := r.Write([]float32{4, 5, 6})
	if dropped != 2 {
		t.Errorf("Write dropped %d, want 2", dropped)
	}
	if got := r.Len(); got != 4 {
		t.Errorf("Len = %d, want the capacity 4", got)
	}
	dst := make([]float32, 4)
	r.Read(dst)
	if want := []float32{3, 4, 5, 6}; !slices.Equal(dst, want) {
		t.Errorf("read %v, want %v", dst, want)
	}
}

func TestRingWriteLargerThanCapacityKeepsTheNewest(t *testing.T) {
	r := audio.NewRing(3)
	dropped := r.Write([]float32{1, 2, 3, 4, 5})
	if dropped != 2 {
		t.Errorf("Write dropped %d, want 2", dropped)
	}
	dst := make([]float32, 3)
	r.Read(dst)
	if want := []float32{3, 4, 5}; !slices.Equal(dst, want) {
		t.Errorf("read %v, want %v", dst, want)
	}
}

// One goroutine writes the samples 0, 1, 2, ... in pieces while another
// reads, as the game's goroutine and the device's do. Nothing may be lost,
// repeated or reordered, so the reader must see exactly 0, 1, 2, ...
// Run with -race where it is available, which checks the locking too.
func TestRingConcurrentWriterAndReader(t *testing.T) {
	const total = 200_000
	r := audio.NewRing(total) // big enough that the writer never drops

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		next := 0
		piece := make([]float32, 0, 801)
		for next < total {
			piece = piece[:0]
			for i := 0; i < 801 && next < total; i++ {
				piece = append(piece, float32(next))
				next++
			}
			r.Write(piece)
		}
	}()

	got := 0
	dst := make([]float32, 480)
	for got < total {
		n := r.Read(dst)
		for _, v := range dst[:n] {
			if v != float32(got) {
				t.Fatalf("sample %d read as %v", got, v)
			}
			got++
		}
	}
	wg.Wait()
	if r.Len() != 0 {
		t.Errorf("Len = %d at the end, want 0", r.Len())
	}
}
