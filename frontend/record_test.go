package frontend_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

// recordHash is the ROM hash the recording tests stamp on their Replays.
const recordHash = "fcb6a0ef3a20c19b356005fbb21dc8009563b1cb5a9aaebc8e9386b4a8c5912e"

// tickInput is what the player did in one tick of a recording.
type tickInput struct {
	buttons    nes.Buttons
	checkpoint bool
}

func TestRecorder(t *testing.T) {
	tests := []struct {
		name   string
		ticks  []tickInput // tick i is the start of Frame i
		finish uint64      // the Frame the recording ends at
		want   []replay.Press
	}{
		{
			name:   "no input is only the final checkpoint",
			ticks:  []tickInput{{}, {}, {}},
			finish: 3,
			want:   []replay.Press{{Frame: 3, Kind: replay.Checkpoint, Label: "final"}},
		},
		{
			name:   "a change of buttons is a press at its Frame",
			ticks:  []tickInput{{}, {buttons: nes.ButtonRight}, {buttons: nes.ButtonRight}, {}},
			finish: 4,
			want: []replay.Press{
				{Frame: 1, Kind: replay.Buttons, Buttons: nes.ButtonRight},
				{Frame: 3, Kind: replay.Buttons, Buttons: 0},
				{Frame: 4, Kind: replay.Checkpoint, Label: "final"},
			},
		},
		{
			name:   "buttons held from the first Frame are a press at Frame 0",
			ticks:  []tickInput{{buttons: nes.ButtonStart}},
			finish: 1,
			want: []replay.Press{
				{Frame: 0, Kind: replay.Buttons, Buttons: nes.ButtonStart},
				{Frame: 1, Kind: replay.Checkpoint, Label: "final"},
			},
		},
		{
			name:   "checkpoints are numbered in order, after the buttons of their Frame",
			ticks:  []tickInput{{}, {buttons: nes.ButtonA, checkpoint: true}, {buttons: nes.ButtonA}, {buttons: nes.ButtonA, checkpoint: true}},
			finish: 4,
			want: []replay.Press{
				{Frame: 1, Kind: replay.Buttons, Buttons: nes.ButtonA},
				{Frame: 1, Kind: replay.Checkpoint, Label: "cp1"},
				{Frame: 3, Kind: replay.Checkpoint, Label: "cp2"},
				{Frame: 4, Kind: replay.Checkpoint, Label: "final"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := frontend.NewRecorder(recordHash)
			for frame, in := range tt.ticks {
				r.Tick(uint64(frame), in.buttons, in.checkpoint)
			}

			got := r.Finish(tt.finish)

			if got.ROMHash != recordHash {
				t.Errorf("ROMHash = %q, want %q", got.ROMHash, recordHash)
			}
			if !reflect.DeepEqual(got.Presses, tt.want) {
				t.Errorf("Presses = %+v, want %+v", got.Presses, tt.want)
			}
		})
	}
}

func TestRecordedReplayWritesAndReadsBack(t *testing.T) {
	r := frontend.NewRecorder(recordHash)
	r.Tick(0, 0, false)
	r.Tick(1, nes.ButtonRight|nes.ButtonA, true)

	var sb strings.Builder
	if err := r.Finish(2).Write(&sb); err != nil {
		t.Fatalf("Write: %v", err)
	}

	want := "kablaam-replay 1\nrom " + recordHash + "\n" +
		"1 R......A\n" +
		"1 checkpoint cp1\n" +
		"2 checkpoint final\n"
	if sb.String() != want {
		t.Errorf("file =\n%s\nwant\n%s", sb.String(), want)
	}
}

func TestGameRecordCountsFramesFromPowerOn(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))
	if err := g.Record(recordHash); err != nil {
		t.Fatalf("Record: %v", err)
	}
	for range 3 {
		if err := g.Update(); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}

	got, err := g.FinishRecording()

	if err != nil {
		t.Fatalf("FinishRecording: %v", err)
	}
	want := []replay.Press{{Frame: 3, Kind: replay.Checkpoint, Label: "final"}}
	if !reflect.DeepEqual(got.Presses, want) {
		t.Errorf("Presses = %+v, want %+v", got.Presses, want)
	}
}

func TestGameRecordRefusesAROMThatDidNotLoad(t *testing.T) {
	g := frontend.NewGame([]byte("not an iNES file, but longer than its header"))

	if err := g.Record(recordHash); err == nil {
		t.Error("Record = nil, want an error: there is no Console to record")
	}
}

func TestGameFinishRecordingWithoutRecord(t *testing.T) {
	g := frontend.NewGame(nromFile(loopForever))

	if _, err := g.FinishRecording(); err == nil {
		t.Error("FinishRecording = nil error, want one: nothing was recording")
	}
}

// Pausing and stepping live in the Debugger's keys and trays, and a Replay
// can't reproduce them, so a recording keeps the trays shut.
func TestGameRecordRefusesTheDebugger(t *testing.T) {
	g, _ := newTrayGame(t, 500, 100)
	if err := g.Record(recordHash); err != nil {
		t.Fatalf("Record: %v", err)
	}

	g.ToggleDebugger()
	tick(t, g, traySlideTicks+1)

	if w, h := layout(g); w != closedWidth || h != closedHeight {
		t.Errorf("Layout() = %d, %d, want %d, %d: the trays stay shut while recording", w, h, closedWidth, closedHeight)
	}
}
