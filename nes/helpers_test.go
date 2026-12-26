package nes_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/aputest"
	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// fakeCart is a cartridge with a flat 64 KiB PRG space, indexed by full CPU
// address, so a byte placed at $8000 is the byte the Console must read at
// $8000, and a write that reaches the cartridge shows up in prg at the address
// the CPU used. Its PPU side is 8 KiB of CHR, indexed by PPU address the same
// way, a Mirroring the test chooses, and a record of the A12 reports it gets.
type fakeCart struct {
	prg       [0x10000]uint8
	chr       [0x2000]uint8
	mirroring cartridge.Mirroring
	a12       []a12Report
}

// a12Report is one call of the cartridge's A12 method.
type a12Report struct {
	high bool
	dots uint64
}

func (c *fakeCart) ReadPRG(addr uint16) uint8     { return c.prg[addr] }
func (c *fakeCart) WritePRG(addr uint16, v uint8) { c.prg[addr] = v }

func (c *fakeCart) ReadCHR(addr uint16) uint8      { return c.chr[addr] }
func (c *fakeCart) WriteCHR(addr uint16, v uint8)  { c.chr[addr] = v }
func (c *fakeCart) Mirroring() cartridge.Mirroring { return c.mirroring }
func (c *fakeCart) A12(high bool, dots uint64)     { c.a12 = append(c.a12, a12Report{high, dots}) }

// ppuWrite is one RegisterWritten call a writeObserver received.
type ppuWrite struct {
	reg      ppu.Register
	v        uint8
	scanline int
	dot      int
}

// writeObserver records the PPU register writes it is told of, in order. The
// Console tests check only where writes are reported; the ppu package's own
// tests cover the drawn Scanlines, so it ignores those.
type writeObserver struct {
	writes []ppuWrite
}

func (o *writeObserver) RegisterWritten(reg ppu.Register, v uint8, scanline, dot int) {
	o.writes = append(o.writes, ppuWrite{reg, v, scanline, dot})
}

func (o *writeObserver) ScanlineDrawn(scanline int, v uint16, x uint8) {}

// consoleStepTest is one table row for a Console test: a starting Console and
// cartridge, one Step, and the expected result.
type consoleStepTest struct {
	name     string
	start    nes.Console
	cart     map[uint16]uint8 // bytes to place in the cartridge besides the program
	program  []uint8          // placed in the cartridge at start.CPU.PC
	want     func(c *nes.Console)
	cycles   int
	wantErr  *cpu.UnknownOpcodeError // the error Step should return; nil means none
	wantCart map[uint16]uint8        // bytes Step should write to the cartridge; every other byte must stay the same

	chr       map[uint16]uint8    // CHR bytes to place in the cartridge
	mirroring cartridge.Mirroring // the cartridge's Mirroring
	wantCHR   map[uint16]uint8    // CHR bytes Step should write; every other byte must stay the same
	wantA12   []a12Report         // the A12 reports Step should make, in order

	// The PPU register writes Step should report, in order. Only a row that
	// sets it attaches an observer, so the other rows run with none.
	wantWrites []ppuWrite
}

// checkConsoleStep sets up tt's cartridge, connects tt.start to it, runs one
// Step and expects the Console to end as tt.start changed by tt.want, after
// tt.cycles cycles, and the cartridge to end as it started changed by
// tt.wantCart and tt.wantCHR, having had the A12 reports in tt.wantA12. A row
// with tt.wantWrites gets an observer on the PPU, which must be told of
// exactly those writes.
func checkConsoleStep(t *testing.T, tt consoleStepTest) {
	t.Helper()

	cart := &fakeCart{mirroring: tt.mirroring}
	for addr, v := range tt.cart {
		cart.prg[addr] = v
	}
	copy(cart.prg[tt.start.CPU.PC:], tt.program)
	wantPRG := cart.prg
	for addr, v := range tt.wantCart {
		wantPRG[addr] = v
	}
	for addr, v := range tt.chr {
		cart.chr[addr] = v
	}
	wantCHR := cart.chr
	for addr, v := range tt.wantCHR {
		wantCHR[addr] = v
	}

	got := tt.start
	got.Connect(cart)
	var obs writeObserver
	if tt.wantWrites != nil {
		got.PPU.Observe(&obs)
	}
	// Copied after Connect and Observe, so the wiring they set up matches.
	want := got
	if tt.want != nil {
		tt.want(&want)
	}
	aputest.IdleChannels(&want.APU, int(want.Cycles-tt.start.Cycles))

	cycles, err := got.Step()
	checkErr(t, "Step", err, tt.wantErr)
	if !slices.Equal(obs.writes, tt.wantWrites) {
		t.Errorf("PPU register writes reported = %+v, want %+v", obs.writes, tt.wantWrites)
	}
	if cycles != tt.cycles {
		t.Errorf("Step returned %d cycles, want %d", cycles, tt.cycles)
	}
	if got != want {
		t.Errorf("Console mismatch:\n%s", consoleDiff(got, want))
	}
	if cart.prg != wantPRG {
		t.Errorf("cartridge PRG mismatch:\n%s", memDiff(cart.prg[:], wantPRG[:]))
	}
	if cart.chr != wantCHR {
		t.Errorf("cartridge CHR mismatch:\n%s", memDiff(cart.chr[:], wantCHR[:]))
	}
	if !slices.Equal(cart.a12, tt.wantA12) {
		t.Errorf("A12 reports = %+v, want %+v", cart.a12, tt.wantA12)
	}
}

// runFrameTest is one table row for TestRunFrame: a starting Console, a
// program, one RunFrame, and the expected result.
type runFrameTest struct {
	name    string
	start   nes.Console
	program []uint8 // placed in the cartridge at start.CPU.PC
	want    func(c *nes.Console)
	wantErr *cpu.UnknownOpcodeError // the error RunFrame should return; nil means none

	// The audio entries RunFrame should append. Only a row that sets it
	// attaches a batch, so the other rows run with none.
	wantBatch []apu.Outputs
}

// checkRunFrame connects tt.start to a fake cartridge holding tt.program, runs
// one RunFrame and expects the Console to end as tt.start changed by tt.want,
// with the cartridge unchanged.
func checkRunFrame(t *testing.T, tt runFrameTest) {
	t.Helper()

	cart := &fakeCart{}
	copy(cart.prg[tt.start.CPU.PC:], tt.program)
	wantPRG := cart.prg

	got := tt.start
	got.Connect(cart)
	var batch []apu.Outputs
	if tt.wantBatch != nil {
		got.CollectAudio(&batch)
	}
	// Copied after Connect and CollectAudio, so the wiring they set up matches.
	want := got
	if tt.want != nil {
		tt.want(&want)
	}
	aputest.IdleChannels(&want.APU, int(want.Cycles-tt.start.Cycles))

	err := got.RunFrame()
	checkErr(t, "RunFrame", err, tt.wantErr)
	checkBatch(t, batch, tt.wantBatch)
	if got != want {
		t.Errorf("Console mismatch:\n%s", consoleDiff(got, want))
	}
	if cart.prg != wantPRG {
		t.Errorf("cartridge PRG mismatch:\n%s", memDiff(cart.prg[:], wantPRG[:]))
	}
}

// collectAudioTest is one table row for TestCollectAudio: a starting Console, a
// program, a run with an audio batch attached, and the entries the batch should
// end with.
type collectAudioTest struct {
	name    string
	start   nes.Console
	program []uint8                                          // placed in the cartridge at start.CPU.PC
	run     func(c *nes.Console, batch *[]apu.Outputs) error // nil means one Step
	want    []apu.Outputs
	wantErr *cpu.UnknownOpcodeError // the error run should return; nil means none

	notInBatch uint64 // cycles run whose entries the row empties out, or runs with no batch attached
}

// stepTimes runs n Steps, stopping at the first error.
func stepTimes(c *nes.Console, n int) error {
	for range n {
		if _, err := c.Step(); err != nil {
			return err
		}
	}
	return nil
}

// triangleEntries returns the first n entries of a triangle that starts on step
// 0 and moves a step every cycle, with every other channel silent: 14 down to
// 0, 0 up to 15, then 15 down again.
func triangleEntries(n int) []apu.Outputs {
	entries := make([]apu.Outputs, n)
	for i := range entries {
		step := (i + 1) % 32
		if step < 16 {
			entries[i].Triangle = byte(15 - step)
		} else {
			entries[i].Triangle = byte(step - 16)
		}
	}
	return entries
}

// checkCollectAudio runs tt.start with an empty batch attached and expects the
// batch to end as tt.want, one entry for each cycle added to Cycles, less
// tt.notInBatch. A second Console does the same run with no batch, and both
// must end in the same state: collecting never changes the emulation.
func checkCollectAudio(t *testing.T, tt collectAudioTest) {
	t.Helper()

	connected := func() *nes.Console {
		cart := &fakeCart{}
		copy(cart.prg[tt.start.CPU.PC:], tt.program)
		c := tt.start
		c.Connect(cart)
		return &c
	}
	run := tt.run
	if run == nil {
		run = func(c *nes.Console, _ *[]apu.Outputs) error { return stepTimes(c, 1) }
	}

	var batch []apu.Outputs
	got := connected()
	got.CollectAudio(&batch)
	checkErr(t, "run", run(got, &batch), tt.wantErr)

	var unattached []apu.Outputs
	silent := connected()
	checkErr(t, "run with no batch", run(silent, &unattached), tt.wantErr)

	checkBatch(t, batch, tt.want)
	if cycles := got.Cycles - tt.start.Cycles - tt.notInBatch; uint64(len(batch)) != cycles {
		t.Errorf("batch has %d entries for %d cycles", len(batch), cycles)
	}
	if d := stateDiff(*got, *silent); d != "" {
		t.Errorf("collecting changed the Console (want is without a batch):\n%s", d)
	}
}

// checkBatch checks an audio batch's length, and reports only the first entry
// that differs, since a batch can hold a whole Frame.
func checkBatch(t *testing.T, got, want []apu.Outputs) {
	t.Helper()

	if len(got) != len(want) {
		t.Errorf("batch has %d entries, want %d", len(got), len(want))
	}
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			t.Errorf("batch entry %d = %+v, want %+v", i, got[i], want[i])
			return
		}
	}
}

// checkErr checks the error that call returned: none when want is nil, else
// a *cpu.UnknownOpcodeError equal to want.
func checkErr(t *testing.T, call string, err error, want *cpu.UnknownOpcodeError) {
	t.Helper()

	if want == nil {
		if err != nil {
			t.Fatalf("%s error = %v, want none", call, err)
		}
		return
	}
	gotErr, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
	if !ok {
		t.Fatalf("%s error = %v, want *cpu.UnknownOpcodeError", call, err)
	}
	if *gotErr != *want {
		t.Errorf("%s error = %+v, want %+v", call, *gotErr, *want)
	}
}

// consoleDiff lists the differences between two Consoles: the CPU's
// registers, the RAM bytes, the cycle total, the PPU, the APU and the
// controllers. If it lists nothing, the Consoles differ only in unexported wiring.
func consoleDiff(got, want nes.Console) string {
	d := stateDiff(got, want)
	if d == "" {
		return " (only unexported fields differ)\n"
	}
	return d
}

// stateDiff lists the differences between two Consoles' exported state, and
// returns "" when it matches. It ignores the unexported wiring, so it can
// compare a Console built by nes.New with a struct literal.
func stateDiff(got, want nes.Console) string {
	var b strings.Builder
	if d := testdiff.Fields(got.CPU, want.CPU); d != "" {
		fmt.Fprintf(&b, " CPU:\n%s", d)
	}
	if d := memDiff(got.RAM[:], want.RAM[:]); d != "" {
		fmt.Fprintf(&b, " RAM:\n%s", d)
	}
	if d := testdiff.Fields(got.PPU, want.PPU); d != "" {
		fmt.Fprintf(&b, " PPU:\n%s", d)
	}
	if d := testdiff.Fields(got.APU, want.APU); d != "" {
		fmt.Fprintf(&b, " APU:\n%s", d)
	}
	for i := range got.Controllers {
		if d := testdiff.Fields(got.Controllers[i], want.Controllers[i]); d != "" {
			fmt.Fprintf(&b, " Controllers[%d]:\n%s", i, d)
		}
	}
	if got.ControllerStrobe != want.ControllerStrobe {
		fmt.Fprintf(&b, " ControllerStrobe: got %t, want %t\n", got.ControllerStrobe, want.ControllerStrobe)
	}
	if got.Cycles != want.Cycles {
		fmt.Fprintf(&b, " Cycles: got %d, want %d\n", got.Cycles, want.Cycles)
	}
	return b.String()
}

// memDiff lists the offsets where two memory images of the same length differ.
func memDiff(got, want []uint8) string {
	var b strings.Builder
	for addr := range got {
		if got[addr] != want[addr] {
			fmt.Fprintf(&b, "  $%04X: got $%02X, want $%02X\n", addr, got[addr], want[addr])
		}
	}
	return b.String()
}
