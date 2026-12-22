// Package aputest holds the expected APU state that the apu and nes packages'
// tests share.
package aputest

import "github.com/seanscott00/kablaam-emu/nes/apu"

// IdleChannels sets each channel of want that is still zero to the state a
// zero channel reaches after cycles CPU cycles. The channels' timers run even
// while silent, so without it every row that advances the APU would have to
// spell this out for channels it isn't about. A channel the row sets up is
// non-zero and is left alone: that row states its own want.
func IdleChannels(want *apu.APU, cycles int) {
	// A zero pulse has Period 0, which clocks its sequencer every 2 cycles
	// from the first: Timer goes 1, 0, 1, 0 and Step moves on each 1.
	idle := apu.Pulse{
		Timer: cycles % 2,
		Step:  byte((cycles + 1) / 2 % 8),
	}
	for _, p := range []*apu.Pulse{&want.Pulse1, &want.Pulse2} {
		if *p == (apu.Pulse{}) {
			*p = idle
		}
	}
}
