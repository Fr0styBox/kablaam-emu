package rombrowser

import "context"

// This file keeps the disk from stalling the window: a slow or sleeping drive
// can take seconds to answer, and Update must return within its tick. Work runs
// in a goroutine, and each tick asks whether it has finished.

// job is work under way in a goroutine of its own. A nil job is none.
type job[T any] struct {
	cancel context.CancelFunc
	done   chan result[T]
}

type result[T any] struct {
	value T
	err   error
}

// start runs work in a goroutine.
func start[T any](work func(context.Context) (T, error)) *job[T] {
	ctx, cancel := context.WithCancel(context.Background())
	// Room for the result, so that the goroutine ends even if no one is left
	// to take it.
	j := &job[T]{cancel: cancel, done: make(chan result[T], 1)}
	go func() {
		value, err := work(ctx)
		j.done <- result[T]{value, err}
	}()
	return j
}

// poll returns the work's result if it has finished, without waiting for it.
// It gives a result once.
func (j *job[T]) poll() (result[T], bool) {
	if j == nil {
		return result[T]{}, false
	}
	select {
	case r := <-j.done:
		j.cancel()
		return r, true
	default:
		return result[T]{}, false
	}
}

// stop tells the work to give up. Its result is never taken.
func (j *job[T]) stop() {
	if j != nil {
		j.cancel()
	}
}
