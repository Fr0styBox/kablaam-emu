package debugger

import "github.com/seanscott00/kablaam-emu/internal/widget"

// fieldFlash is the value flash for a tray's fields (docs/design/ui.md, 2,
// Motion): after a step, each field the step changed flashes in its
// channel's colour and fades. The zero fieldFlash is ready to use.
type fieldFlash struct {
	tick      int       // updates so far, the clock the flash fades by
	steps     uint64    // run control's step count when the flash last looked
	changedAt []int     // the tick each field last flashed from
	flashing  []bool    // whether changedAt is set
	strength  []float64 // each field's flash this tick, from 0 to 1
}

// strengthOf is field i's flash this tick, from 0 to 1: 0 before the first
// update.
func (f *fieldFlash) strengthOf(i int) float64 {
	if i >= len(f.strength) {
		return 0
	}
	return f.strength[i]
}

// update runs a tick of the flash for n fields. On the first tick after a
// step finishes, changed reports which fields the step changed, given the
// state it started from, and those flash from then on. Only a step that
// finished flashes: a run changes everything over whole Frames, whether it
// is still going or has stopped. Comparing with the state as the step found
// it, not with the last tick, keeps that true for steps taken while the
// trays were shut.
func (f *fieldFlash) update(n int, run *RunControl, changed func(before StepStart) []bool) {
	if f.strength == nil {
		f.changedAt, f.flashing, f.strength = make([]int, n), make([]bool, n), make([]float64, n)
	}
	f.tick++
	steps, before := run.LastStep()
	if steps != f.steps && run.State() == Paused && run.Reason() == PausedAfterStep {
		for i, c := range changed(before) {
			if c {
				f.changedAt[i], f.flashing[i] = f.tick, true
			}
		}
	}
	f.steps = steps
	for i := range f.strength {
		f.strength[i] = 0
		if f.flashing[i] {
			f.strength[i] = widget.FlashStrength(f.tick - f.changedAt[i])
		}
	}
}
