package cpu_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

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

// checkStep places program at start.PC, connects a fake bus and runs one Step.
// It expects the CPU to end as start changed by want, after wantCycles cycles.
func checkStep(t *testing.T, start cpu.CPU, program []uint8, want func(*cpu.CPU), wantCycles int) {
	t.Helper()

	bus := &fakeBus{}
	copy(bus.mem[start.PC:], program)
	start.Connect(bus)

	wantCPU := start
	want(&wantCPU)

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
}

// diff lists the exported fields of two structs of the same type that differ.
func diff[T any](got, want T) string {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	var b strings.Builder
	for i := range g.NumField() {
		field := g.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		if !g.Field(i).Equal(w.Field(i)) {
			fmt.Fprintf(&b, "  %s: got %#x, want %#x\n", field.Name, g.Field(i), w.Field(i))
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
// It skips the test when the cache is missing.
func loadSingleStepCases(t *testing.T, opcode uint8) []singleStepCase {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "cache", "nes6502", fmt.Sprintf("%02x.json", opcode))
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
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
