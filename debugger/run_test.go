package debugger_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// position is where run control left the Console: the next instruction's PC,
// and the PPU's next Dot.
type position struct {
	PC       uint16
	Scanline int
	Dot      int
	Frame    uint64
}

func positionOf(c *nes.Console) position {
	return position{c.CPU.PC, c.PPU.Scanline, c.PPU.Dot, c.PPU.Frame}
}

// The Frame is 262 Scanlines of 341 Dots: 89,342 Dots. The loop program
// passes $8000 every 21 Dots from Dot 21, so the positions below can be
// checked by hand. Frame 1 starts at Dot 89,342: the last pass before it
// reaches $8000 at Dot 89,334 (21 x 4,254), and the two NOPs then end at
// 89,340 and 89,346, 4 Dots into Frame 1.
var (
	powerOn = position{PC: 0x8000, Scanline: 0, Dot: 21, Frame: 0}
	// One Frame from power-on, as RunFrame and StepFrame stop.
	frame1 = position{PC: 0x8002, Scanline: 0, Dot: 4, Frame: 1}
	// Frame 3 starts at Dot 268,026; $8000 comes up at 268,023 and the
	// first NOP ends at 268,029.
	frame3 = position{PC: 0x8001, Scanline: 0, Dot: 3, Frame: 3}
)

func TestRunControl(t *testing.T) {
	tests := []struct {
		name    string
		program []byte                                       // loop when nil
		actions func(r *debugger.RunControl, c *nes.Console) // what the user does, from power-on
		want    position
		state   debugger.State
		reason  debugger.Reason         // checked only when state is Paused
		wantErr *cpu.UnknownOpcodeError // checked only when state is Stopped
	}{
		{
			name:    "nothing done yet",
			actions: func(r *debugger.RunControl, c *nes.Console) {},
			want:    powerOn,
			state:   debugger.Running,
		},

		// Running and pausing.
		{
			name:    "a running Frame",
			actions: func(r *debugger.RunControl, c *nes.Console) { r.RunFrame(c) },
			want:    frame1,
			state:   debugger.Running,
		},
		{
			name: "paused runs no Frame",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.Pause()
				r.RunFrame(c)
			},
			want:   powerOn,
			state:  debugger.Paused,
			reason: debugger.PausedByUser,
		},
		{
			name: "resume runs Frames again",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.Pause()
				r.Resume()
				r.RunFrame(c)
			},
			want:  frame1,
			state: debugger.Running,
		},
		{
			name:    "toggle pause pauses",
			actions: func(r *debugger.RunControl, c *nes.Console) { r.TogglePause(); r.RunFrame(c) },
			want:    powerOn,
			state:   debugger.Paused,
			reason:  debugger.PausedByUser,
		},
		{
			name: "toggle pause twice resumes",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.TogglePause()
				r.TogglePause()
				r.RunFrame(c)
			},
			want:  frame1,
			state: debugger.Running,
		},

		// Stepping. A step pauses, whether run control was running or not.
		{
			name:    "step instruction",
			actions: func(r *debugger.RunControl, c *nes.Console) { r.StepInstruction(c) },
			want:    position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:   debugger.Paused,
			reason:  debugger.PausedAfterStep,
		},
		{
			name: "step instruction twice",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepInstruction(c)
				r.StepInstruction(c)
			},
			want:   position{PC: 0x8002, Scanline: 0, Dot: 33, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAfterStep,
		},
		{
			name: "step instruction while paused",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.Pause()
				r.StepInstruction(c)
			},
			want:   position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAfterStep,
		},
		{
			// $8000 comes up at Dot 336, and the NOP there ends at 342,
			// Dot 1 of Scanline 1.
			name:    "step Scanline stops just into the next Scanline",
			actions: func(r *debugger.RunControl, c *nes.Console) { r.StepScanline(c) },
			want:    position{PC: 0x8001, Scanline: 1, Dot: 1, Frame: 0},
			state:   debugger.Paused,
			reason:  debugger.PausedAfterStep,
		},
		{
			name:    "step Frame stops just into the next Frame",
			actions: func(r *debugger.RunControl, c *nes.Console) { r.StepFrame(c) },
			want:    frame1,
			state:   debugger.Paused,
			reason:  debugger.PausedAfterStep,
		},
		{
			name: "a step leaves run control paused",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepInstruction(c)
				r.RunFrame(c)
			},
			want:   position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAfterStep,
		},

		// Run to Frame N.
		{
			name: "run to Frame 3 pauses as Frame 3 starts",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.RunToFrame(c, 3)
				for range 5 {
					r.RunFrame(c)
				}
			},
			want:   frame3,
			state:  debugger.Paused,
			reason: debugger.PausedAtFrame,
		},
		{
			name: "run to Frame resumes from a pause",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.Pause()
				r.RunToFrame(c, 1)
				r.RunFrame(c)
			},
			want:   frame1,
			state:  debugger.Paused,
			reason: debugger.PausedAtFrame,
		},
		{
			name: "run to a Frame already reached does nothing",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.StepFrame(c)
				r.RunToFrame(c, 1)
				r.RunFrame(c)
			},
			want:   frame1,
			state:  debugger.Paused,
			reason: debugger.PausedAfterStep,
		},
		{
			name: "pausing forgets the Frame to run to",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.RunToFrame(c, 1)
				r.Pause()
				r.Resume()
				for range 3 {
					r.RunFrame(c)
				}
			},
			want:  frame3,
			state: debugger.Running,
		},

		// PC breakpoints stop before the instruction at their PC runs.
		{
			name: "a breakpoint stops a running Frame",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RunFrame(c)
			},
			want:   position{PC: 0x8002, Scanline: 0, Dot: 33, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAtBreakpoint,
		},
		{
			// Resuming runs the instruction at the breakpoint, rather than
			// stopping on it again at once.
			name: "resuming from a breakpoint stops there next time round",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RunFrame(c)
				r.Resume()
				r.RunFrame(c)
			},
			want:   position{PC: 0x8002, Scanline: 0, Dot: 54, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAtBreakpoint,
		},
		{
			name: "a breakpoint stops a step Frame",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8001)
				r.StepFrame(c)
			},
			want:   position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAtBreakpoint,
		},
		{
			name: "a breakpoint stops a step Scanline",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.StepScanline(c)
			},
			want:   position{PC: 0x8002, Scanline: 0, Dot: 33, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAtBreakpoint,
		},
		{
			name: "a breakpoint stops a run to Frame",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RunToFrame(c, 3)
				r.RunFrame(c)
			},
			want:   position{PC: 0x8002, Scanline: 0, Dot: 33, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAtBreakpoint,
		},
		{
			name: "a step onto a breakpoint says so",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8001)
				r.StepInstruction(c)
			},
			want:   position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:  debugger.Paused,
			reason: debugger.PausedAtBreakpoint,
		},
		{
			name: "a removed breakpoint doesn't stop",
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.AddBreakpoint(0x8002)
				r.RemoveBreakpoint(0x8002)
				r.RunFrame(c)
			},
			want:  frame1,
			state: debugger.Running,
		},

		// The CPU's error stops emulation for good.
		{
			name:    "an unknown opcode stops a running Frame",
			program: unknownOpcode,
			actions: func(r *debugger.RunControl, c *nes.Console) { r.RunFrame(c) },
			want:    position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:   debugger.Stopped,
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8001},
		},
		{
			name:    "an unknown opcode stops a step Frame",
			program: unknownOpcode,
			actions: func(r *debugger.RunControl, c *nes.Console) { r.StepFrame(c) },
			want:    position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:   debugger.Stopped,
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8001},
		},
		{
			name:    "nothing runs once stopped",
			program: unknownOpcode,
			actions: func(r *debugger.RunControl, c *nes.Console) {
				r.RunFrame(c)
				r.StepInstruction(c)
				r.StepScanline(c)
				r.StepFrame(c)
				r.RunToFrame(c, 3)
				r.Pause()
				r.Resume()
				r.TogglePause()
				r.RunFrame(c)
			},
			want:    position{PC: 0x8001, Scanline: 0, Dot: 27, Frame: 0},
			state:   debugger.Stopped,
			wantErr: &cpu.UnknownOpcodeError{Opcode: 0x02, PC: 0x8001},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := tt.program
			if program == nil {
				program = loop
			}
			c := newConsole(t, program)
			var r debugger.RunControl

			tt.actions(&r, c)

			if got := positionOf(c); got != tt.want {
				t.Errorf("stopped at %+v, want %+v", got, tt.want)
			}
			if got := r.State(); got != tt.state {
				t.Fatalf("State() = %v, want %v", got, tt.state)
			}
			if tt.state == debugger.Paused {
				if got := r.Reason(); got != tt.reason {
					t.Errorf("Reason() = %v, want %v", got, tt.reason)
				}
			}
			checkRunErr(t, r.Err(), tt.wantErr)
		})
	}
}

// checkRunErr checks RunControl.Err: nil when want is, else a
// *cpu.UnknownOpcodeError equal to want.
func checkRunErr(t *testing.T, err error, want *cpu.UnknownOpcodeError) {
	t.Helper()

	if want == nil {
		if err != nil {
			t.Errorf("Err() = %v, want nil", err)
		}
		return
	}
	got, ok := errors.AsType[*cpu.UnknownOpcodeError](err)
	if !ok {
		t.Fatalf("Err() = %v, want a *cpu.UnknownOpcodeError", err)
	}
	if *got != *want {
		t.Errorf("Err() = %+v, want %+v", *got, *want)
	}
}

func TestRunControlStatus(t *testing.T) {
	tests := []struct {
		name    string
		program []byte // loop when nil
		actions func(r *debugger.RunControl, c *nes.Console)
		want    string
	}{
		{"running", nil, func(r *debugger.RunControl, c *nes.Console) {}, "Running"},
		{"running to a Frame", nil, func(r *debugger.RunControl, c *nes.Console) { r.RunToFrame(c, 3) }, "Running to Frame 3"},
		{"paused", nil, func(r *debugger.RunControl, c *nes.Console) { r.Pause() }, "Paused at PC $8000"},
		{"after a step", nil, func(r *debugger.RunControl, c *nes.Console) { r.StepInstruction(c) }, "Paused at PC $8001 (step)"},
		{
			"at a breakpoint", nil,
			func(r *debugger.RunControl, c *nes.Console) { r.AddBreakpoint(0x8002); r.RunFrame(c) },
			"Paused at PC $8002 (breakpoint)",
		},
		{
			"at the Frame run to", nil,
			func(r *debugger.RunControl, c *nes.Console) { r.RunToFrame(c, 1); r.RunFrame(c) },
			"Paused at PC $8002 (reached Frame 1)",
		},
		{
			"stopped", unknownOpcode,
			func(r *debugger.RunControl, c *nes.Console) { r.RunFrame(c) },
			"Stopped: unknown op $02 at pc $8001",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := tt.program
			if program == nil {
				program = loop
			}
			c := newConsole(t, program)
			var r debugger.RunControl

			tt.actions(&r, c)

			if got := r.Status(c); got != tt.want {
				t.Errorf("Status() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBreakpoints(t *testing.T) {
	tests := []struct {
		name    string
		actions func(r *debugger.RunControl)
		want    []uint16 // in order of PC
	}{
		{"none at first", func(r *debugger.RunControl) {}, nil},
		{
			"added, in order of PC",
			func(r *debugger.RunControl) { r.AddBreakpoint(0xC000); r.AddBreakpoint(0x8002) },
			[]uint16{0x8002, 0xC000},
		},
		{
			"added twice, kept once",
			func(r *debugger.RunControl) { r.AddBreakpoint(0x8002); r.AddBreakpoint(0x8002) },
			[]uint16{0x8002},
		},
		{
			"removed",
			func(r *debugger.RunControl) {
				r.AddBreakpoint(0x8002)
				r.AddBreakpoint(0xC000)
				r.RemoveBreakpoint(0x8002)
			},
			[]uint16{0xC000},
		},
		{
			"removing one that isn't set does nothing",
			func(r *debugger.RunControl) { r.AddBreakpoint(0x8002); r.RemoveBreakpoint(0x1234) },
			[]uint16{0x8002},
		},
		{
			"toggled on",
			func(r *debugger.RunControl) { r.ToggleBreakpoint(0x9000) },
			[]uint16{0x9000},
		},
		{
			"toggled off",
			func(r *debugger.RunControl) { r.AddBreakpoint(0x9000); r.ToggleBreakpoint(0x9000) },
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r debugger.RunControl

			tt.actions(&r)

			// slices.Equal treats nil and an empty slice as equal.
			got := r.Breakpoints()
			if !slices.Equal(got, tt.want) {
				t.Errorf("Breakpoints() = %04X, want %04X", got, tt.want)
			}
			for _, pc := range tt.want {
				if !r.HasBreakpoint(pc) {
					t.Errorf("HasBreakpoint($%04X) = false, want true", pc)
				}
			}
		})
	}
}

func TestToggleBreakpointReportsTheNewState(t *testing.T) {
	var r debugger.RunControl

	if on := r.ToggleBreakpoint(0x8002); !on {
		t.Errorf("first ToggleBreakpoint($8002) = false, want true: it set one")
	}
	if on := r.ToggleBreakpoint(0x8002); on {
		t.Errorf("second ToggleBreakpoint($8002) = true, want false: it cleared it")
	}
	if r.HasBreakpoint(0x8002) {
		t.Errorf("HasBreakpoint($8002) = true after toggling twice, want false")
	}
}
