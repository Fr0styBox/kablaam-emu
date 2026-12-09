package cpu_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// diff is testdiff.Fields under the short name this package's tests use.
func diff[T any](got, want T) string { return testdiff.Fields(got, want) }

// fakeBus is a flat 64 KiB address space standing in for the real CPU bus.
// It logs every access in order.
type fakeBus struct {
	mem [0x10000]uint8
	log []busAccess
}

// busAccess is one bus read or write, as logged by fakeBus.
type busAccess struct {
	Addr  uint16
	Value uint8
	Write bool
}

func (a busAccess) String() string {
	kind := "read"
	if a.Write {
		kind = "write"
	}
	return fmt.Sprintf("%s $%04X=$%02X", kind, a.Addr, a.Value)
}

func (b *fakeBus) Read(addr uint16) uint8 {
	v := b.mem[addr]
	b.log = append(b.log, busAccess{Addr: addr, Value: v})
	return v
}

func (b *fakeBus) Write(addr uint16, v uint8) {
	b.mem[addr] = v
	b.log = append(b.log, busAccess{Addr: addr, Value: v, Write: true})
}

// stepTest is one table row for an instruction test: a starting CPU and
// memory, one Step, and the expected result.
type stepTest struct {
	name    string
	start   cpu.CPU
	mem     map[uint16]uint8 // bytes to place in memory besides the program
	program []uint8          // placed at start.PC
	want    func(c *cpu.CPU) // changes Step should make to start
	cycles  int
	wantMem map[uint16]uint8 // bytes Step should write; every other byte must stay the same
	wantBus []busAccess      // expected bus log, in order; nil means not checked
}

// checkStep sets up tt's memory and program on a fake bus, runs one Step and
// expects the CPU to end as tt.start changed by tt.want, after tt.cycles cycles,
// and memory to end as it started changed by tt.wantMem.
func checkStep(t *testing.T, tt stepTest) {
	t.Helper()

	bus := &fakeBus{}
	for addr, v := range tt.mem {
		bus.mem[addr] = v
	}
	copy(bus.mem[tt.start.PC:], tt.program)
	start := tt.start
	start.Connect(bus)

	wantCPU := start
	tt.want(&wantCPU)
	wantCycles := tt.cycles
	wantMem := bus.mem // arrays are values: this is a full copy
	for addr, v := range tt.wantMem {
		wantMem[addr] = v
	}

	got := start
	cycles, err := got.Step()
	if err != nil {
		t.Fatalf("Step() error = %v", err)
	}
	if got != wantCPU {
		t.Errorf("CPU mismatch:\n%s", diff(got, wantCPU))
	}
	if cycles != wantCycles {
		t.Errorf("Step() cycles = %d, want %d", cycles, wantCycles)
	}
	if bus.mem != wantMem {
		t.Errorf("memory mismatch:\n%s", memDiff(bus.mem, wantMem))
	}
	if tt.wantBus != nil && !slices.Equal(bus.log, tt.wantBus) {
		t.Errorf("bus accesses:\n got %v\nwant %v", bus.log, tt.wantBus)
	}
}

// memDiff lists the addresses where two memory images differ.
func memDiff(got, want [0x10000]uint8) string {
	var b strings.Builder
	for addr := range got {
		if got[addr] != want[addr] {
			fmt.Fprintf(&b, "  $%04X: got $%02X, want $%02X\n", addr, got[addr], want[addr])
		}
	}
	return b.String()
}

// singleStepCase is one case from a SingleStepTests nes6502 file.
type singleStepCase struct {
	Name    string          `json:"name"`
	Initial singleStepState `json:"initial"`
	Final   singleStepState `json:"final"`
	Cycles  []busAccess     `json:"cycles"`
}

// singleStepState is a CPU snapshot plus the RAM bytes a case touches.
type singleStepState struct {
	PC  uint16      `json:"pc"`
	S   uint8       `json:"s"`
	A   uint8       `json:"a"`
	X   uint8       `json:"x"`
	Y   uint8       `json:"y"`
	P   uint8       `json:"p"`
	RAM [][2]uint16 `json:"ram"` // [address, value] pairs
}

func (s singleStepState) cpu() cpu.CPU {
	return cpu.CPU{A: s.A, X: s.X, Y: s.Y, SP: s.S, PC: s.PC, P: s.P}
}

// UnmarshalJSON decodes the [address, value, "read"|"write"] arrays that
// SingleStepTests uses for bus accesses.
func (a *busAccess) UnmarshalJSON(data []byte) error {
	var kind string
	fields := []any{&a.Addr, &a.Value, &kind}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	switch kind {
	case "read":
		a.Write = false
	case "write":
		a.Write = true
	default:
		return fmt.Errorf("bus access kind %q, want read or write", kind)
	}
	return nil
}

// loadSingleStepCases reads the cached SingleStepTests file for one opcode.
// It skips the test when the cache is missing, unless KABLAAM_TESTDATA is
// "require" (as scripts/check.sh sets it), so a Gate can't pass by skipping.
func loadSingleStepCases(t *testing.T, opcode uint8) []singleStepCase {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "cache", "nes6502", fmt.Sprintf("%02x.json", opcode))
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if os.Getenv("KABLAAM_TESTDATA") == "require" {
			t.Fatalf("%s missing and KABLAAM_TESTDATA=require; run go run ./cmd/fetchtestdata", path)
		}
		t.Skipf("%s missing; run go run ./cmd/fetchtestdata", path)
	}
	if err != nil {
		t.Fatal(err)
	}
	var cases []singleStepCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return cases
}

// checkSingleStepCase runs one Step from the case's initial state and checks
// the final registers, RAM, cycle count and bus access sequence.
func checkSingleStepCase(t *testing.T, tc singleStepCase) {
	t.Helper()

	bus := &fakeBus{}
	for _, m := range tc.Initial.RAM {
		bus.mem[m[0]] = uint8(m[1])
	}
	got := tc.Initial.cpu()
	got.Connect(bus)
	want := tc.Final.cpu()
	want.Connect(bus)

	cycles, err := got.Step()
	if err != nil {
		t.Fatalf("Step() error = %v", err)
	}
	// SingleStepTests runs single instructions with no interrupt lines, so it
	// has no view on IRQDelay, which CLI, SEI and PLP set; don't compare it.
	// This must follow Step, to copy the value Step left.
	want.IRQDelay = got.IRQDelay
	if got != want {
		t.Errorf("CPU mismatch:\n%s", diff(got, want))
	}
	for _, m := range tc.Final.RAM {
		if g, w := bus.mem[m[0]], uint8(m[1]); g != w {
			t.Errorf("RAM $%04X = $%02X, want $%02X", m[0], g, w)
		}
	}
	if cycles != len(tc.Cycles) {
		t.Errorf("Step() cycles = %d, want %d", cycles, len(tc.Cycles))
	}
	if !slices.Equal(bus.log, tc.Cycles) {
		t.Errorf("bus accesses:\n got %v\nwant %v", bus.log, tc.Cycles)
	}
}

// modeNames names each cpu.Mode, so Decode failures print ZeroPageY, not 5.
var modeNames = map[cpu.Mode]string{
	cpu.Implied:     "Implied",
	cpu.Accumulator: "Accumulator",
	cpu.Immediate:   "Immediate",
	cpu.ZeroPage:    "ZeroPage",
	cpu.ZeroPageX:   "ZeroPageX",
	cpu.ZeroPageY:   "ZeroPageY",
	cpu.Absolute:    "Absolute",
	cpu.AbsoluteX:   "AbsoluteX",
	cpu.AbsoluteY:   "AbsoluteY",
	cpu.Indirect:    "Indirect",
	cpu.IndirectX:   "IndirectX",
	cpu.IndirectY:   "IndirectY",
	cpu.Relative:    "Relative",
}

func instructionString(in cpu.Instruction) string {
	mode, ok := modeNames[in.Mode]
	if !ok {
		mode = fmt.Sprintf("Mode(%d)", in.Mode)
	}
	return fmt.Sprintf("{%q %s}", in.Mnemonic, mode)
}

// checkDecode fails t unless Decode(opcode) returns want, wantOK.
func checkDecode(t *testing.T, opcode uint8, want cpu.Instruction, wantOK bool) {
	t.Helper()
	got, ok := cpu.Decode(opcode)
	if got != want || ok != wantOK {
		t.Errorf("Decode($%02X) = %s, %t; want %s, %t", opcode, instructionString(got), ok, instructionString(want), wantOK)
	}
}
