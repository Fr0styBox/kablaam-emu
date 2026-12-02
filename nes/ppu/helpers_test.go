package ppu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// diff is testdiff.Fields under the short name this package's tests use.
func diff[T any](got, want T) string { return testdiff.Fields(got, want) }

// advanceTest is one table row for a timekeeping test: a starting PPU, one
// Advance, and the expected result.
type advanceTest struct {
	name  string
	start ppu.PPU
	dots  int
	want  func(p *ppu.PPU) // changes Advance should make to start
}

// checkAdvance runs tt.start.Advance(tt.dots) and expects the PPU to end as
// tt.start changed by tt.want, with every other field the same.
func checkAdvance(t *testing.T, tt advanceTest) {
	t.Helper()

	want := tt.start
	tt.want(&want)

	got := tt.start
	got.Advance(tt.dots)
	if got != want {
		t.Errorf("Advance(%d) mismatch:\n%s", tt.dots, diff(got, want))
	}
}
