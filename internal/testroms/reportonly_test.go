package testroms_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// kil is an opcode the Core has no implementation of.
const kil = 0x02

func TestReportOnlyAppliesPressesAtTheirFrame(t *testing.T) {
	tests := []struct {
		name   string
		frames int
		input  []replay.Press
		want   nes.Buttons // port 1's buttons when the budget ends
	}{
		{"no script", 3, nil, 0},
		{"press at frame 0", 3, []replay.Press{{Frame: 0, Kind: replay.Buttons, Buttons: nes.ButtonStart}}, nes.ButtonStart},
		{"press inside the budget", 3, []replay.Press{{Frame: 2, Kind: replay.Buttons, Buttons: nes.ButtonA}}, nes.ButtonA},
		{"press at the budget's end never lands", 3, []replay.Press{{Frame: 3, Kind: replay.Buttons, Buttons: nes.ButtonA}}, 0},
		{"held until the next press", 4, []replay.Press{
			{Frame: 0, Kind: replay.Buttons, Buttons: nes.ButtonStart},
			{Frame: 2, Kind: replay.Buttons, Buttons: nes.ButtonB | nes.ButtonLeft},
		}, nes.ButtonB | nes.ButtonLeft},
		{"released", 4, []replay.Press{
			{Frame: 0, Kind: replay.Buttons, Buttons: nes.ButtonStart},
			{Frame: 1, Kind: replay.Buttons},
		}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := bootROM()

			if _, err := testroms.ReportOnly(c, tt.frames, tt.input, t.TempDir(), "suite/rom"); err != nil {
				t.Fatalf("ReportOnly error: %v", err)
			}
			if got := c.Controllers[0].Buttons; got != tt.want {
				t.Errorf("port 1 Buttons = %#04x, want %#04x", uint8(got), uint8(tt.want))
			}
		})
	}
}

func TestReportOnlyLeavesPort2Alone(t *testing.T) {
	c := bootROM()
	input := []replay.Press{{Frame: 0, Kind: replay.Buttons, Buttons: nes.ButtonStart}}

	if _, err := testroms.ReportOnly(c, 2, input, t.TempDir(), "suite/rom"); err != nil {
		t.Fatalf("ReportOnly error: %v", err)
	}
	if got := c.Controllers[1].Buttons; got != 0 {
		t.Errorf("port 2 Buttons = %#04x, want 0", uint8(got))
	}
}

func TestReportOnlyWritesThePNG(t *testing.T) {
	dir := t.TempDir()

	path, err := testroms.ReportOnly(bootROM(), 2, nil, dir, "suite/rom")
	if err != nil {
		t.Fatalf("ReportOnly error: %v", err)
	}
	if want := filepath.Join(dir, "suite", "rom.png"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("PNG not written: %v", err)
	}
}

func TestReportOnlyRunsWholeBudget(t *testing.T) {
	c := bootROM()

	if _, err := testroms.ReportOnly(c, 5, nil, t.TempDir(), "suite/rom"); err != nil {
		t.Fatalf("ReportOnly error: %v", err)
	}
	checkStoppedAtFrame(t, c, 5)
}

func TestReportOnlyRefusesEventsItCannotApply(t *testing.T) {
	tests := []struct {
		name string
		kind replay.Kind
	}{
		{"power cycle", replay.Power},
		{"reset", replay.Reset},
		{"checkpoint", replay.Checkpoint},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The press is past the budget, so it is refused up front, not
			// when the run reaches it.
			input := []replay.Press{{Frame: 9, Kind: tt.kind}}

			_, err := testroms.ReportOnly(bootROM(), 2, input, t.TempDir(), "suite/rom")

			if err == nil || !strings.Contains(err.Error(), "frame 9") {
				t.Errorf("error = %v, want one naming frame 9", err)
			}
		})
	}
}

func TestReportOnlyStopsOnUnknownOpcode(t *testing.T) {
	c := bootROM([]uint8{kil})

	_, err := testroms.ReportOnly(c, 2, nil, t.TempDir(), "suite/rom")

	if _, ok := errors.AsType[*cpu.UnknownOpcodeError](err); !ok {
		t.Fatalf("error = %v, want an *UnknownOpcodeError", err)
	}
}

// A ROM that stops early still leaves its picture, so a human can see how far
// it got.
func TestReportOnlyWritesThePNGWhenTheRunStops(t *testing.T) {
	dir := t.TempDir()

	path, err := testroms.ReportOnly(bootROM([]uint8{kil}), 2, nil, dir, "suite/rom")

	if err == nil {
		t.Fatal("ReportOnly error = nil, want the opcode error")
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Errorf("PNG not written at %q: %v", path, statErr)
	}
}
