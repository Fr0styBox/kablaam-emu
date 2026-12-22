package apu_test

import (
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/aputest"
	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// diff is testdiff.Fields under the short name this package's tests use.
func diff[T any](got, want T) string { return testdiff.Fields(got, want) }

// fakeMemory stands in for the memory the DMC reads its samples from: 64 KiB
// of bytes, and a log of the addresses read.
type fakeMemory struct {
	bytes [0x10000]byte // what Read returns, by address
	reads []uint16      // the addresses read, in order
}

func (m *fakeMemory) Read(addr uint16) byte {
	m.reads = append(m.reads, addr)
	return m.bytes[addr]
}

// stateTest is one table row for a test that checks the APU's whole state: a
// starting APU and the memory connected to it, the calls to make on it, and
// the expected result.
type stateTest struct {
	name      string
	start     apu.APU
	memory    map[uint16]byte  // bytes the fake memory holds; the rest are 0
	run       func(a *apu.APU) // the calls under test
	cycles    int              // CPU cycles run advances the APU by, in total; 0 for none
	want      func(a *apu.APU) // changes run should make to start, besides what idle channels do
	wantReads []uint16         // the addresses the DMC should read, in order; nil for none
}

// checkState connects a copy of tt.start to a fake memory holding tt.memory,
// runs tt.run on it, and expects the APU to end as tt.start changed by
// tt.want, with every other field the same, having read exactly tt.wantReads.
// Channels the row leaves at zero are expected to idle through tt.cycles.
func checkState(t *testing.T, tt stateTest) {
	t.Helper()

	mem := &fakeMemory{}
	for addr, v := range tt.memory {
		mem.bytes[addr] = v
	}
	got := tt.start
	got.Connect(mem)
	want := got
	tt.want(&want)
	aputest.IdleChannels(&want, tt.cycles)
	// Reconnect after the want func, so a want that rebuilds the whole struct
	// still expects the reader kept, and the struct compare catches a run that
	// disconnects it.
	want.Connect(mem)

	tt.run(&got)
	if got != want {
		d := diff(got, want)
		if d == "" {
			d = "exported fields equal; the memory reader is no longer the one connected"
		}
		t.Errorf("mismatch:\n%s", d)
	}
	if !slices.Equal(mem.reads, tt.wantReads) {
		t.Errorf("reads = %#04x, want %#04x", mem.reads, tt.wantReads)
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
