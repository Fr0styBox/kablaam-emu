package frontend

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
)

// Shot is an ebiten.Game that runs Game to the start of Frame, captures the
// screen there as a PNG, and closes the window. It counts Frames, not
// seconds, so the same Shot gives the same picture each run.
//
// The capture is what Draw put on the screen: the picture, any error over
// it, and the Debugger's trays if Debugger is set, but not the window's
// frame.
type Shot struct {
	Game     *Game
	Frame    uint64    // the Frame to capture at the start of; 1 or more
	Debugger bool      // whether to open the Debugger's trays for the capture
	Out      io.Writer // where the PNG goes

	started bool
	screen  *image.RGBA // the screen Draw read once Ready; nil before
}

// Shot is handed to ebiten.RunGame, so it must stay an ebiten.Game.
var _ ebiten.Game = (*Shot)(nil)

// Update runs the Game's tick. The first tick sets run control running to
// Frame, where it pauses, and opens the trays if Debugger is set. Once Draw
// has read the screen, Update writes it to Out as a PNG and returns
// ebiten.Termination, which closes the window; or the write's error.
//
// Writing happens here rather than in Draw because Draw can't return an
// error.
func (s *Shot) Update() error {
	if s.screen != nil {
		if err := png.Encode(s.Out, s.screen); err != nil {
			return fmt.Errorf("write screenshot: %w", err)
		}
		return ebiten.Termination
	}
	if !s.started {
		s.started = true
		if s.Debugger {
			s.Game.ToggleDebugger()
		}
		if c := s.Game.Console; c != nil {
			s.Game.debugger.Run.RunToFrame(c, s.Frame)
		}
	}
	return s.Game.Update()
}

// Ready reports whether the screen shows what the Shot captures: run
// control has paused at Frame, or emulation can't run, and the trays are at
// rest: shut, or open with the raster ruler all the way faded in.
func (s *Shot) Ready() bool {
	d := s.Game.drawer
	slid := d.open && d.tick == slideTicks && s.Game.rulerFade == rulerFadeTicks || !d.open && d.tick == 0
	running := s.Game.Console != nil && s.Game.debugger.Run.State() == debugger.Running
	return s.started && slid && !running
}

// Draw draws the Game on black, as the window shows it, and once the Shot
// is Ready, reads the screen back for the next Update to write. Without the
// black, what the Game leaves undrawn, such as the background to an error
// when the ROM didn't load, would be transparent in the PNG.
func (s *Shot) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	s.Game.Draw(screen)
	if s.screen == nil && s.Ready() {
		img := image.NewRGBA(screen.Bounds())
		screen.ReadPixels(img.Pix)
		s.screen = img
	}
}

// Layout is the Game's.
func (s *Shot) Layout(w, h int) (int, int) { return s.Game.Layout(w, h) }
