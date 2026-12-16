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

// readTest is one table row for a register read: a starting APU, the byte the
// read should return, and the changes it should make.
type readTest struct {
	name     string
	start    apu.APU
	wantRead byte
	want     func(a *apu.APU) // changes the read should make to start
}

// checkRead reads reg from a copy of tt.start and expects tt.wantRead back,
// with the APU ending as tt.start changed by tt.want.
func checkRead(t *testing.T, reg apu.Register, tt readTest) {
	t.Helper()

	want := tt.start
	tt.want(&want)

	got := tt.start
	if v := got.ReadRegister(reg); v != tt.wantRead {
		t.Errorf("ReadRegister(%#x) = %#02x, want %#02x", reg, v, tt.wantRead)
	}
	if got != want {
		t.Errorf("state mismatch after the read:\n%s", diff(got, want))
	}
}
