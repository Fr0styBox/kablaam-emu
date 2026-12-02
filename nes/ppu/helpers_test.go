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

// writeTest is one table row for a register write: a starting PPU, one
// WriteRegister, and the expected result.
type writeTest struct {
	name  string
	start ppu.PPU
	reg   ppu.Register // register number, 0-7
	v     byte         // the byte written
	want  func(p *ppu.PPU)
}

// checkWrite runs tt.start.WriteRegister(tt.reg, tt.v) and expects the PPU to
// end as tt.start changed by tt.want, with every other field the same.
func checkWrite(t *testing.T, tt writeTest) {
	t.Helper()

	want := tt.start
	tt.want(&want)

	got := tt.start
	got.WriteRegister(tt.reg, tt.v)
	if got != want {
		t.Errorf("WriteRegister(%d, $%02X) mismatch:\n%s", tt.reg, tt.v, diff(got, want))
	}
}

// nmiTest is one table row for the NMI output: a starting PPU, the calls to
// make on it, and the expected NMI() afterwards.
type nmiTest struct {
	name  string
	start ppu.PPU
	run   func(p *ppu.PPU) // register calls and Advances; nil for none
	want  bool             // the expected NMI()
}

// checkNMI runs tt.run on a copy of tt.start and expects NMI() to be tt.want.
func checkNMI(t *testing.T, tt nmiTest) {
	t.Helper()

	p := tt.start
	if tt.run != nil {
		tt.run(&p)
	}
	if got := p.NMI(); got != tt.want {
		t.Errorf("NMI() = %t, want %t (PPU %+v)", got, tt.want, p)
	}
}

// readTest is one table row for a register read: a starting PPU, one
// ReadRegister, the expected returned byte and the expected result.
//
// Only the returned bits set in bits are checked, so a row pins the bits its
// Unit defines and leaves the rest (open bus, say) free. bits 0 checks none.
type readTest struct {
	name     string
	start    ppu.PPU
	reg      ppu.Register // register number, 0-7
	bits     byte         // which bits of the returned byte to check
	wantBits byte         // their expected values; bits outside bits must be 0
	want     func(p *ppu.PPU)
}

// checkRead runs tt.start.ReadRegister(tt.reg) and expects the checked bits of
// the result to equal tt.wantBits, and the PPU to end as tt.start changed by
// tt.want, with every other field the same.
func checkRead(t *testing.T, tt readTest) {
	t.Helper()

	want := tt.start
	tt.want(&want)

	got := tt.start
	v := got.ReadRegister(tt.reg)
	if v&tt.bits != tt.wantBits {
		t.Errorf("ReadRegister(%d) = $%02X; bits $%02X are $%02X, want $%02X",
			tt.reg, v, tt.bits, v&tt.bits, tt.wantBits)
	}
	if got != want {
		t.Errorf("ReadRegister(%d) mismatch:\n%s", tt.reg, diff(got, want))
	}
}
