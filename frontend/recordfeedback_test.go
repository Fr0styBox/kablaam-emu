package frontend_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// While recording, the window's title and the terminal say what F6 did, so
// a missed or doubled checkpoint shows at once rather than in the file.

// feedbackTitle is the title the feedback tests give the window.
const feedbackTitle = "kablaam - smb.nes"

// newFeedbackGame returns a Game titled feedbackTitle, with a fakeWindow
// and a log the test can read, recording to a file in a temp folder.
func newFeedbackGame(t *testing.T) (*frontend.Game, *fakeWindow, *strings.Builder) {
	t.Helper()
	g, w := newTrayGame(t, 500, 100)
	var log strings.Builder
	g.SetLog(&log)
	g.SetTitle(feedbackTitle)
	if err := g.StartRecording(filepath.Join(t.TempDir(), "out.replay")); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	return g, w, &log
}

func TestRecorderTickReturnsTheCheckpointItMarked(t *testing.T) {
	r := frontend.NewRecorder(recordHash)

	if got := r.Tick(0, 0, false); got != "" {
		t.Errorf("Tick with no checkpoint = %q, want \"\"", got)
	}
	if got := r.Tick(1, 0, true); got != "cp1" {
		t.Errorf("first checkpoint's Tick = %q, want \"cp1\"", got)
	}
	if got := r.Tick(2, 0, true); got != "cp2" {
		t.Errorf("second checkpoint's Tick = %q, want \"cp2\"", got)
	}
}

func TestWindowTitleCountsCheckpointsWhileRecording(t *testing.T) {
	tests := []struct {
		name  string
		marks int // checkpoints marked with F6
		want  string
	}{
		{"none marked yet", 0, "kablaam - smb.nes · REC · 0 checkpoints"},
		{"one is singular", 1, "kablaam - smb.nes · REC · 1 checkpoint"},
		{"more are plural", 2, "kablaam - smb.nes · REC · 2 checkpoints"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, w, _ := newFeedbackGame(t)
			for range tt.marks {
				g.MarkCheckpoint()
			}

			updateOnce(t, g)

			if w.title != tt.want {
				t.Errorf("window title = %q, want %q", w.title, tt.want)
			}
		})
	}
}

func TestWindowTitleDropsRECWhenTheRecordingStops(t *testing.T) {
	g, w, _ := newFeedbackGame(t)
	updateOnce(t, g)

	if err := g.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}
	updateOnce(t, g)

	if w.title != feedbackTitle {
		t.Errorf("window title = %q, want %q", w.title, feedbackTitle)
	}
}

func TestWindowTitleWithoutARecordingIsTheTitleSet(t *testing.T) {
	g, w := newTrayGame(t, 500, 100)
	g.SetTitle(feedbackTitle)

	updateOnce(t, g)

	if w.title != feedbackTitle {
		t.Errorf("window title = %q, want %q", w.title, feedbackTitle)
	}
}

func TestEachCheckpointIsLoggedWithItsFrame(t *testing.T) {
	g, _, log := newFeedbackGame(t)
	runFrames(t, g, 2)
	g.MarkCheckpoint() // at the start of Frame 2
	runFrames(t, g, 1)

	if err := g.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}

	want := "checkpoint cp1 at Frame 2\n" +
		"checkpoint final at Frame 3\n"
	if log.String() != want {
		t.Errorf("log =\n%s\nwant\n%s", log.String(), want)
	}
}
