package replay_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

const (
	romHash = "fcb6a0ef3a20c19b356005fbb21dc8009563b1cb5a9aaebc8e9386b4a8c5912e"
	frameH  = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

const header = "kablaam-replay 1\nrom " + romHash + "\n"

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []replay.Press
	}{
		{"no events", "", nil},
		{"buttons held", "0 ........\n", []replay.Press{{Frame: 0, Kind: replay.Buttons}}},
		{
			"every button",
			"10 RLDUTSBA\n",
			[]replay.Press{{
				Frame: 10, Kind: replay.Buttons,
				Buttons: nes.ButtonRight | nes.ButtonLeft | nes.ButtonDown | nes.ButtonUp |
					nes.ButtonStart | nes.ButtonSelect | nes.ButtonB | nes.ButtonA,
			}},
		},
		{
			"Start only",
			"5 ....T...\n",
			[]replay.Press{{Frame: 5, Kind: replay.Buttons, Buttons: nes.ButtonStart}},
		},
		{"CRLF line endings", "3 power\r\n", []replay.Press{{Frame: 3, Kind: replay.Power}}},
		{"power", "3 power\n", []replay.Press{{Frame: 3, Kind: replay.Power}}},
		{"reset", "3 reset\n", []replay.Press{{Frame: 3, Kind: replay.Reset}}},
		{
			"checkpoint without a hash",
			"60 checkpoint title\n",
			[]replay.Press{{Frame: 60, Kind: replay.Checkpoint, Label: "title"}},
		},
		{
			"checkpoint with a hash",
			"60 checkpoint title " + frameH + "\n",
			[]replay.Press{{Frame: 60, Kind: replay.Checkpoint, Label: "title", Hash: frameH}},
		},
		{
			"several events on one frame",
			"7 power\n7 ....T...\n7 checkpoint a\n",
			[]replay.Press{
				{Frame: 7, Kind: replay.Power},
				{Frame: 7, Kind: replay.Buttons, Buttons: nes.ButtonStart},
				{Frame: 7, Kind: replay.Checkpoint, Label: "a"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := replay.Parse(strings.NewReader(header + tt.body))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got.ROMHash != romHash {
				t.Errorf("ROMHash = %q, want %q", got.ROMHash, romHash)
			}
			if len(got.Presses) != len(tt.want) {
				t.Fatalf("got %d presses %+v, want %d", len(got.Presses), got.Presses, len(tt.want))
			}
			for i, w := range tt.want {
				if got.Presses[i] != w {
					t.Errorf("press %d = %+v, want %+v", i, got.Presses[i], w)
				}
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string // the error must contain this
	}{
		{"empty file", "", "line 1"},
		{"wrong magic", "replay 1\nrom " + romHash + "\n", "line 1"},
		{"wrong version", "kablaam-replay 2\nrom " + romHash + "\n", "line 1"},
		{"missing rom line", "kablaam-replay 1\n", "line 2"},
		{"rom line without a hash", "kablaam-replay 1\nrom\n", "line 2"},
		{"short rom hash", "kablaam-replay 1\nrom abcd\n", "line 2"},
		{"upper-case rom hash", "kablaam-replay 1\nrom " + strings.ToUpper(romHash) + "\n", "line 2"},
		{"frame not a number", header + "x power\n", "line 3"},
		{"negative frame", header + "-1 power\n", "line 3"},
		{"frame alone", header + "5\n", "line 3"},
		{"unknown event", header + "5 jump\n", "line 3"},
		{"short buttons", header + "5 RLD\n", "line 3"},
		{"buttons out of order", header + "5 LR......\n", "line 3"},
		{"buttons with a wrong letter", header + "5 X.......\n", "line 3"},
		{"buttons with an argument", header + "5 ........ x\n", "take no arguments"},
		{"power with an argument", header + "5 power now\n", "line 3"},
		{"checkpoint without a label", header + "5 checkpoint\n", "line 3"},
		{"checkpoint with a bad hash", header + "5 checkpoint a nothex\n", "line 3"},
		{"checkpoint with extra fields", header + "5 checkpoint a " + frameH + " x\n", "line 3"},
		{"frames out of order", header + "9 power\n4 reset\n", "line 4"},
		{"blank line", header + "\n", "line 3"},
		{"extra spaces", header + "5  power\n", "line 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := replay.Parse(strings.NewReader(tt.text))
			if err == nil {
				t.Fatal("Parse succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not name %q", err, tt.want)
			}
		})
	}
}

func TestWrite(t *testing.T) {
	r := &replay.Replay{
		ROMHash: romHash,
		Presses: []replay.Press{
			{Frame: 0, Kind: replay.Power},
			{Frame: 30, Kind: replay.Buttons, Buttons: nes.ButtonStart},
			{Frame: 31, Kind: replay.Buttons},
			{Frame: 90, Kind: replay.Buttons, Buttons: nes.ButtonRight | nes.ButtonA},
			{Frame: 120, Kind: replay.Reset},
			{Frame: 130, Kind: replay.Checkpoint, Label: "one"},
			{Frame: 140, Kind: replay.Checkpoint, Label: "two", Hash: frameH},
		},
	}
	want := header +
		"0 power\n" +
		"30 ....T...\n" +
		"31 ........\n" +
		"90 R......A\n" +
		"120 reset\n" +
		"130 checkpoint one\n" +
		"140 checkpoint two " + frameH + "\n"

	var buf bytes.Buffer
	if err := r.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := buf.String(); got != want {
		t.Errorf("Write =\n%s\nwant\n%s", got, want)
	}

	// Writing what Parse read gives the same bytes back.
	parsed, err := replay.Parse(strings.NewReader(want))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var again bytes.Buffer
	if err := parsed.Write(&again); err != nil {
		t.Fatalf("Write after Parse: %v", err)
	}
	if again.String() != want {
		t.Errorf("round trip changed the file:\n%s\nwant\n%s", again.String(), want)
	}
}

func TestWriteRefusesWhatParseWouldRefuse(t *testing.T) {
	tests := []struct {
		name string
		r    replay.Replay
	}{
		{"bad ROM hash", replay.Replay{ROMHash: "abc"}},
		{"negative frame", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Frame: -1, Kind: replay.Power}}}},
		{"frames out of order", replay.Replay{ROMHash: romHash, Presses: []replay.Press{
			{Frame: 5, Kind: replay.Power}, {Frame: 4, Kind: replay.Reset},
		}}},
		{"unknown kind", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Kind: replay.Kind(99)}}}},
		{"checkpoint without a label", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Kind: replay.Checkpoint}}}},
		{"label with a space", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Kind: replay.Checkpoint, Label: "a b"}}}},
		{"bad checkpoint hash", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Kind: replay.Checkpoint, Label: "a", Hash: "zz"}}}},
		{"label on buttons", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Kind: replay.Buttons, Label: "a"}}}},
		{"buttons on a power event", replay.Replay{ROMHash: romHash, Presses: []replay.Press{{Kind: replay.Power, Buttons: nes.ButtonA}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tt.r.Write(&buf); err == nil {
				t.Errorf("Write succeeded, wrote %q", buf.String())
			}
		})
	}
}
