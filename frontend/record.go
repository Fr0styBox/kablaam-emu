package frontend

import (
	"errors"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes"
)

// CheckpointKey marks a checklist item while recording: it writes the next
// `checkpoint cpN` line (docs/agents/game-acceptance-checks.md).
const CheckpointKey = ebiten.KeyF6

// finalLabel names the checkpoint that ends every recording.
const finalLabel = "final"

// Recorder builds a Replay from the ticks of a run that started at
// deterministic power-on. It does no I/O: the Game feeds it each tick and
// the caller writes the result.
type Recorder struct {
	replay      replay.Replay
	held        nes.Buttons // port 1's buttons as of the last tick
	checkpoints int         // how many checkpoints the player has marked
}

// NewRecorder starts a recording of a ROM with the headerless SHA-256
// romHash, which the Replay's header pins.
func NewRecorder(romHash string) *Recorder {
	return &Recorder{replay: replay.Replay{ROMHash: romHash}}
}

// Tick records the start of Frame, counted from 0 at power-on: buttons are
// what port 1 holds for that Frame, and checkpoint says the player marked a
// checklist item, which hashes the picture of the Frame before. A change of
// buttons is written before a checkpoint of the same Frame. It returns the
// label of the checkpoint it wrote, or "" for none.
func (r *Recorder) Tick(frame uint64, buttons nes.Buttons, checkpoint bool) string {
	if buttons != r.held {
		r.held = buttons
		r.replay.Presses = append(r.replay.Presses, replay.Press{Frame: int(frame), Kind: replay.Buttons, Buttons: buttons})
	}
	if checkpoint {
		r.checkpoints++
		label := fmt.Sprintf("cp%d", r.checkpoints)
		r.replay.Presses = append(r.replay.Presses, replay.Press{Frame: int(frame), Kind: replay.Checkpoint, Label: label})
		return label
	}
	return ""
}

// Checkpoints returns the Frames the player has marked checkpoints at so
// far.
func (r *Recorder) Checkpoints() []int {
	var frames []int
	for _, p := range r.replay.Presses {
		if p.Kind == replay.Checkpoint {
			frames = append(frames, p.Frame)
		}
	}
	return frames
}

// Finish ends the recording at the start of Frame, with the checkpoint every
// recording ends on, and returns the Replay. Tick must not be called after.
func (r *Recorder) Finish(frame uint64) *replay.Replay {
	r.replay.Presses = append(r.replay.Presses, replay.Press{Frame: int(frame), Kind: replay.Checkpoint, Label: finalLabel})
	return &r.replay
}

// Record starts recording the Game's run as a Replay of a ROM with the
// headerless SHA-256 romHash. Call it before the first Update: it counts
// Frames from the Console's power-on. While recording, the Game refuses what
// a Replay can't reproduce: the pause and step keys are ignored and the
// Debugger's trays stay shut, so the Console runs one whole Frame per tick.
// (The Debugger's Reset is shut away with them; recording a power cycle or
// reset is a later change.) A recording needs no Save states or
// Battery save files, and none exist yet to refuse. It returns an error when
// the ROM didn't load.
func (g *Game) Record(romHash string) error {
	if g.Console == nil {
		return errors.New("record: no ROM is loaded")
	}
	g.recorder = NewRecorder(romHash)
	g.recordStart = g.Console.PPU.Frame
	return nil
}

// FinishRecording ends the recording at the Frame the Game has reached and
// returns the Replay, ready to Write. It returns an error if Record wasn't
// called.
func (g *Game) FinishRecording() (*replay.Replay, error) {
	if g.recorder == nil {
		return nil, errors.New("finish recording: Record wasn't called")
	}
	frame := g.recordFrame()
	r := g.recorder.Finish(frame)
	g.recorder = nil
	g.logCheckpoint(finalLabel, frame)
	return r, nil
}

// recordFrame is the Frame the Console is at, counted from power-on.
func (g *Game) recordFrame() uint64 { return g.Console.PPU.Frame - g.recordStart }

// record feeds the tick's input to the Recorder, if recording, with
// CheckpointKey marking a checkpoint.
func (g *Game) record(buttons nes.Buttons) {
	if g.recorder != nil {
		g.tickRecorder(buttons, inpututil.IsKeyJustPressed(CheckpointKey))
	}
}

// markCheckpoint marks a checkpoint at the Frame the recording has reached,
// with port 1's buttons as they were.
func (g *Game) markCheckpoint() { g.tickRecorder(g.recorder.held, true) }

// tickRecorder feeds the Recorder a tick at the Frame the recording has
// reached, and logs the checkpoint it marks, if any.
func (g *Game) tickRecorder(buttons nes.Buttons, checkpoint bool) {
	frame := g.recordFrame()
	if label := g.recorder.Tick(frame, buttons, checkpoint); label != "" {
		g.logCheckpoint(label, frame)
	}
}

// logCheckpoint prints that a checkpoint was written, so the player sees
// each F6 land, and the final one when the recording stops.
func (g *Game) logCheckpoint(label string, frame uint64) {
	fmt.Fprintf(g.log, "checkpoint %s at Frame %d\n", label, frame)
}

// SetTitle sets the window's title. While recording, the Game adds REC and
// the number of checkpoints marked so far to it, and in the Debugger view the
// volume for a moment after a change.
func (g *Game) SetTitle(title string) { g.title = title }

// windowTitle is the title the window should show: the one SetTitle set,
// with REC and the checkpoint count while recording, or the volume as it
// changes in the Debugger view, which has no TV to show it.
func (g *Game) windowTitle() string {
	if g.volumeShown > 0 && g.debuggerInView() {
		return fmt.Sprintf("%s · Volume %d", g.title, g.Volume)
	}
	if g.recorder == nil {
		return g.title
	}
	n := g.recorder.checkpoints
	unit := "checkpoints"
	if n == 1 {
		unit = "checkpoint"
	}
	return fmt.Sprintf("%s · REC · %d %s", g.title, n, unit)
}

// showTitle gives the window windowTitle, if that has changed.
func (g *Game) showTitle() {
	if t := g.windowTitle(); t != g.shownTitle {
		g.window.SetTitle(t)
		g.shownTitle = t
	}
}
