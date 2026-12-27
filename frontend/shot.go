package frontend

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// Shot is an ebiten.Game that runs Game to the start of Frame, captures the
// screen there as a PNG, and closes the window. It counts Frames, not
// seconds, so the same Shot gives the same picture each run.
//
// The capture is what Draw put on the screen: the Console view as the Game's
// Display has it, with any error over it, or the Debugger view if Debugger is
// set, or with Slide the way from one to the other, but not the window's frame.
// The shimmer is held where it would be at Frame. It leaves out PAUSED, which would otherwise be in every capture, since
// a Shot pauses to take it, unless Paused asks for it. The Game still takes
// input while the Shot runs, so a key pressed in its window, or the mouse over
// the Debugger's panels, can change the picture; the control strip, the volume
// and the ROM browser take none.
//
// A Game with no ROM is captured at once, on the idle TV with Frame's snow.
//
// A breakpoint that stops emulation before Frame captures it stopped there
// instead, as the Debugger shows a breakpoint stop.
type Shot struct {
	Game        *Game
	Frame       uint64        // the Frame to capture at the start of; 1 or more
	Debugger    bool          // whether to open the Debugger's trays for the capture
	Slide       int           // how many ticks into the case opening to stop it, from 1 to MaxSlide; 0 lets it open, as Tabs and Browse need
	Halted      bool          // whether to halt the Console at power-on, in place of running it to Frame
	Grid        debugger.Grid // the grid over the picture; it shows only with Debugger
	Breakpoints []uint16      // the PCs to set breakpoints at before running
	InputTab    bool          // whether to open the bottom tray's Input tab; it shows only with Debugger
	AudioTab    bool          // the same for the Audio tab, in place of the Input tab
	Volume      *int          // the volume to set, and show on the TV as when it has just changed; nil does neither. It shows only without Debugger
	Paused      bool          // whether to show PAUSED on the TV; with Debugger it shows only early in Slide
	Strip       bool          // whether to show the control strip, which is left out otherwise; it shows only without Debugger
	Settings    bool          // whether to open the Display settings popup, with the strip it is over; it shows only without Debugger
	Tabs        int           // how many times to press Tab, once the trays are open, or in the strip or the popup, to show the focus outline
	// Size is the window the Game is laid out for, whatever size the real one
	// is, so the PNG doesn't depend on the screen. The zero Point is
	// 1568x994, which the real window opens at where there is room. A Size too
	// small for the view gives a PNG as large as the view needs, which a real
	// window would show shrunk.
	Size image.Point
	// Crop is the part of the screen, in window pixels, the PNG keeps; the
	// zero Rectangle keeps it all. Scale enlarges what is kept that many
	// times, each pixel a Scale x Scale block; 0 and 1 leave it as it is.
	Crop  image.Rectangle
	Scale int
	Out   io.Writer // where the PNG goes

	// Browse is the folder to open the ROM browser at once the Game has reached
	// Frame; empty leaves it shut. BrowseFilter is then typed into its filter,
	// and Down pressed BrowseDown times. It takes no other input, and nor does
	// the rest of the Game, so Tabs does nothing with it.
	Browse       string
	BrowseFilter string
	BrowseDown   int

	// Drop is what to drop on the window once the Game has reached Frame, to
	// show the plate that says why it wasn't loaded; nil for nothing. Update
	// returns an error if it is a ROM that runs. It can't go with Browse, since
	// a drop shuts the browser.
	Drop fs.FS

	started bool
	landed  bool // Drop has been dropped
	browse  shotBrowse
	screen  *image.RGBA // the screen Draw read once ready; nil before
}

// MaxSlide is the last tick of the case opening before it is open, with reduced
// motion or without.
func MaxSlide(reduceMotion bool) int { return caseTicks/stride(reduceMotion) - 1 }

// slid reports whether the case has got as far as Slide.
func (s *Shot) slid() bool {
	return s.Game.drawer.tick == s.Slide*stride(s.Game.Display.ReduceMotion)
}

// Shot is handed to ebiten.RunGame, so it must stay an ebiten.Game.
var _ ebiten.Game = (*Shot)(nil)

// Update runs the Game's tick. The first tick turns the grid to Grid, opens
// the trays if Debugger is set and Slide isn't, sets the Breakpoints, and sets
// run control running to Frame, where it pauses, or halts it at once if Halted
// is set. With Slide the case starts to open only then, so that it stops at the
// same place and Frame each time. It also asks the Game for Tabs presses of Tab, which it makes one a tick once
// the trays are open or the strip shows. Once Draw has read the screen, Update crops and scales it, writes it
// to Out as a PNG and returns ebiten.Termination, which closes the window; or
// the error of a Crop that runs off the screen, or of the write.
//
// Writing happens here rather than in Draw because Draw can't return an
// error.
func (s *Shot) Update() error {
	if s.screen != nil {
		img, err := cropScale(s.screen, s.Crop, s.Scale)
		if err != nil {
			return err
		}
		if err := png.Encode(s.Out, img); err != nil {
			return fmt.Errorf("write screenshot: %w", err)
		}
		return ebiten.Termination
	}
	if !s.started {
		s.started = true
		s.Game.debugger.Grid = s.Grid
		s.Game.tabs = s.Tabs
		s.Game.noPausedOSD = !s.Paused
		s.Game.stripMode = stripOff
		s.Game.volumeKeyDown = func(ebiten.Key) bool { return false }
		s.Game.browseKeys = func() browseKeys { return s.browse.keys } // never the real ones
		s.Game.dropped = func() fs.FS { return nil }                   // never the real one
		if s.Browse != "" {
			s.Game.input = func() widget.Input { return s.browse.typed }
		}
		if s.Strip || s.Settings {
			s.Game.stripMode = stripHeld
		}
		s.Game.displayPopup.open = s.Settings
		if s.InputTab {
			s.Game.debugger.OpenInput()
		}
		if s.AudioTab {
			s.Game.debugger.OpenAudio()
		}
		if s.Debugger && s.Slide == 0 {
			s.Game.ToggleDebugger()
		}
		run := &s.Game.debugger.Run
		for _, pc := range s.Breakpoints {
			run.AddBreakpoint(pc)
		}
		switch c := s.Game.Console; {
		case c == nil:
		case s.Halted:
			run.HaltAtPowerOn()
		default:
			run.RunToFrame(c, s.Frame)
		}
	}
	if s.Slide > 0 && !s.running() {
		switch {
		case s.slid():
			return nil // held there until Draw has read the screen
		case !s.Game.drawer.open:
			s.Game.ToggleDebugger()
		}
	}
	s.stepBrowse()
	if s.Drop != nil && !s.landed && s.gameReady() {
		s.landed = true
		s.Game.dropped = func() fs.FS {
			s.Game.dropped = func() fs.FS { return nil }
			return s.Drop
		}
	}
	if s.Volume != nil {
		s.Game.Volume, s.Game.volumeShown = *s.Volume, volumeShowTicks // held there
	}
	err := s.Game.Update()
	if s.dropped() && s.Game.refused == (refusal{}) {
		return errors.New("the file dropped is a ROM that runs, and the screenshot is of one that doesn't")
	}
	// The ticks it takes to get here can vary, so the shimmer and the snow don't
	// count them.
	s.Game.shimmerTick = s.Frame
	return err
}

// shotBrowse is how far a Shot has got with the ROM browser.
type shotBrowse struct {
	opened, filtered bool
	downs            int          // presses of Down so far
	typed            widget.Input // the tick's input
	keys             browseKeys
}

// stepBrowse opens the browser once the Game is ready, and then, with the sheet
// at rest, types BrowseFilter and presses Down, letting go between presses.
func (s *Shot) stepBrowse() {
	b := &s.browse
	pressed := b.keys.Down
	b.typed, b.keys = widget.Input{Cursor: image.Pt(-1, -1)}, browseKeys{}
	switch {
	case s.Browse == "" || !s.gameReady():
	case !b.opened:
		b.opened = true
		s.Game.ROMFolder = s.Browse
		s.Game.openBrowser()
	case !s.Game.browser.AtRest():
	case !b.filtered:
		b.filtered = true
		b.typed.Chars = []rune(s.BrowseFilter)
	case b.downs < s.BrowseDown && !pressed:
		b.downs++
		b.keys.Down = true
	}
}

// dropped reports whether Drop has been dropped, and read.
func (s *Shot) dropped() bool { return s.landed && s.Game.dropping == nil }

// ready reports whether the screen shows what the Shot captures: the Game is
// ready, and the Display settings and the ROM browser, if they are asked for, are
// as they were asked for.
func (s *Shot) ready() bool {
	b := s.browse
	browsed := b.filtered && b.downs == s.BrowseDown && s.Game.browser.AtRest()
	settings := !s.Settings || s.Game.displayPopup.fade == stripFadeTicks
	return s.gameReady() && settings && (s.Browse == "" || browsed) && (s.Drop == nil || s.dropped())
}

// gameReady reports whether the Game has got to what the Shot captures:
// emulation has stopped running, paused at Frame or unable to run, the trays
// are at rest or the case is as far open as Slide, and Tab has been pressed Tabs times.
func (s *Shot) gameReady() bool {
	trays := s.Game.traysAtRest()
	if s.Slide > 0 {
		trays = s.slid()
	}
	return s.started && !s.running() && trays && s.Game.tabs == 0
}

// running reports whether emulation still has some way to go to Frame.
func (s *Shot) running() bool {
	return s.Game.Console != nil && s.Game.debugger.Run.State() == debugger.Running
}

// Draw draws the Game, as the window shows it, and once the Shot is ready,
// reads the screen back for the next Update to write.
func (s *Shot) Draw(screen *ebiten.Image) {
	s.Game.Draw(screen)
	if s.screen == nil && s.ready() {
		img := image.NewRGBA(screen.Bounds())
		screen.ReadPixels(img.Pix)
		s.screen = img
	}
}

// cropScale returns the part of screen inside crop, or all of it if crop is
// empty, moved to the origin and enlarged scale times with nearest-neighbour
// scaling: each pixel becomes a scale x scale block. A scale below 2 leaves
// the size as it is. A crop that isn't wholly on the screen is an error.
func cropScale(screen *image.RGBA, crop image.Rectangle, scale int) (*image.RGBA, error) {
	if crop.Empty() {
		crop = screen.Bounds()
	}
	if !crop.In(screen.Bounds()) {
		size := screen.Bounds().Size()
		return nil, fmt.Errorf("crop %v runs off the %dx%d screen", crop, size.X, size.Y)
	}
	scale = max(scale, 1)
	out := image.NewRGBA(image.Rect(0, 0, crop.Dx()*scale, crop.Dy()*scale))
	for y := range out.Bounds().Dy() {
		for x := range out.Bounds().Dx() {
			out.SetRGBA(x, y, screen.RGBAAt(crop.Min.X+x/scale, crop.Min.Y+y/scale))
		}
	}
	return out, nil
}

// Layout is the Game's for a window of the Shot's Size. It ignores the real
// window's.
func (s *Shot) Layout(_, _ int) (int, int) {
	size := s.Size
	if size == (image.Point{}) {
		size = image.Pt(startWidth, startHeight)
	}
	return s.Game.Layout(size.X, size.Y)
}
