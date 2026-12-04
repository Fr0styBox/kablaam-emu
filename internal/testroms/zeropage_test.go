package testroms_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// resultAddr is where these tests' fake ROMs leave their result, as
// blargg_ppu_tests_2005 does.
const resultAddr = 0xF0

func TestZeroPageJudgesAfterFrameBudget(t *testing.T) {
	// The ROMs write a result early, work for about 11 frames (delay), then
	// write their final one. Only what the byte holds once the budget has
	// run counts, as blargg's ROMs set it to each test's code before
	// running that test.
	tests := []struct {
		name    string
		parts   [][]uint8
		frames  int
		wantErr *testroms.ZeroPageError // nil means a pass
	}{
		{"pass", [][]uint8{store(resultAddr, 2), delay(), store(resultAddr, 1)}, 12, nil},
		{"still running", [][]uint8{store(resultAddr, 2), delay(), store(resultAddr, 1)}, 5, &testroms.ZeroPageError{Addr: resultAddr, Value: 2}},
		{"fails after an early 1", [][]uint8{store(resultAddr, 1), delay(), store(resultAddr, 3)}, 12, &testroms.ZeroPageError{Addr: resultAddr, Value: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := testroms.ZeroPage(bootROM(tt.parts...), resultAddr, tt.frames)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("ZeroPage error: %v", err)
				}
				return
			}
			got, ok := errors.AsType[*testroms.ZeroPageError](err)
			if !ok {
				t.Fatalf("ZeroPage error = %v, want a *ZeroPageError", err)
			}
			if *got != *tt.wantErr {
				t.Errorf("ZeroPageError = %+v, want %+v", *got, *tt.wantErr)
			}
		})
	}
}

func TestZeroPageReadsTheAddressGiven(t *testing.T) {
	// sprite_hit_tests_2005 leaves its result at $F8, not $F0.
	c := bootROM(store(0xF0, 2), store(0xF8, 1))

	if err := testroms.ZeroPage(c, 0xF8, 1); err != nil {
		t.Fatalf("ZeroPage error: %v", err)
	}
}

func TestZeroPageRunsWholeBudget(t *testing.T) {
	c := bootROM(store(resultAddr, 1))

	if err := testroms.ZeroPage(c, resultAddr, 3); err != nil {
		t.Fatalf("ZeroPage error: %v", err)
	}
	checkStoppedAtFrame(t, c, 3)
}

func TestZeroPageCountsFramesFromNow(t *testing.T) {
	// A Console that has already run 2 Frames runs 3 more, to Frame 5.
	c := bootROM(store(resultAddr, 1))
	for c.PPU.Frame < 2 {
		if _, err := c.Step(); err != nil {
			t.Fatal(err)
		}
	}

	if err := testroms.ZeroPage(c, resultAddr, 3); err != nil {
		t.Fatalf("ZeroPage error: %v", err)
	}
	checkStoppedAtFrame(t, c, 5)
}

func TestZeroPageStopsOnUnknownOpcode(t *testing.T) {
	// The delay ends at $C00A after 328,707 cycles, 11.04 frames, on $02:
	// an unofficial opcode (JAM) the CPU doesn't implement.
	err := testroms.ZeroPage(bootROM(delay(), []uint8{0x02}), resultAddr, 30)

	unknown, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
	if !ok {
		t.Fatalf("ZeroPage error = %v, want a *cpu.UnknownOpcodeError", err)
	}
	if want := (cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0xC00A}); *unknown != want {
		t.Errorf("UnknownOpcodeError = %+v, want %+v", *unknown, want)
	}
	if !strings.Contains(err.Error(), "frame 11") {
		t.Errorf("ZeroPage error = %q, want it to name frame 11", err)
	}
}

func TestZeroPageErrorShowsAddressAndValue(t *testing.T) {
	err := &testroms.ZeroPageError{Addr: 0xF0, Value: 0x03}

	want := "result $F0 = $03, want $01"
	if got := err.Error(); got != want {
		t.Errorf("Error() = %s, want %s", got, want)
	}
}
