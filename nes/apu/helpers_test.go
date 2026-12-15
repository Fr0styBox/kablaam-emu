package apu_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// diff is testdiff.Fields under the short name this package's tests use.
func diff[T any](got, want T) string { return testdiff.Fields(got, want) }

// stateTest is one table row for a test that checks the APU's whole state: a
// starting APU, the calls to make on it, and the expected result.
type stateTest struct {
	name  string
	start apu.APU
	run   func(a *apu.APU) // the calls under test
	want  func(a *apu.APU) // changes run should make to start
}

// checkState runs tt.run on a copy of tt.start and expects the APU to end as
// tt.start changed by tt.want, with every other field the same.
func checkState(t *testing.T, tt stateTest) {
	t.Helper()

	want := tt.start
	tt.want(&want)

	got := tt.start
	tt.run(&got)
	if got != want {
		t.Errorf("mismatch:\n%s", diff(got, want))
	}
}
