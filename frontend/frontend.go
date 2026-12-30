// Package frontend is the window the Core plays in (ADR 0007). It runs one
// Frame per 60 Hz tick (ADR 0006) and draws the PPU's frame buffer through the
// shared palette. Port 1's controller reads the keyboard and gamepads (controller.go).
// The Console's sound goes to the audio pipeline a Frame at a time (sound.go).
//
// The catch-up ADR 0006 asks for, extra Frames when emulation falls behind,
// is Ebitengine's: its clock counts the real time since the last frame and
// calls Update once for each 60 Hz tick due before it draws (internal/clock's
// Clock.UpdateFrame, run by internal/ui's context.updateFrameImpl). Each
// Update runs one Frame, so each extra tick is an extra Frame. One frame
// catches up at most 5 ticks, about 83 ms (maxCatchUpTicks), and Ebitengine
// drops any lag beyond that: after a longer stall the game loses the rest
// of the time rather than racing to make it up.
package frontend

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"io/fs"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// Game is the Frontend's ebiten.Game: Ebitengine calls Update once per 60 Hz
// tick, and Draw and Layout whenever it redraws the window.
type Game struct {
	// Console is the running NES, for Tooling such as the Debugger to read.
	// It is nil while the power is off, and when the ROM didn't load.
	Console *nes.Console

	// Muted is the channels left out of the sound; none to begin with.
	Muted Mutes

	// Display is how the Console view looks. It can be changed at any time, and
	// changes nothing in the Debugger view.
	Display tv.Settings

	// Volume is how loud everything is, from 0 to 100. TVSounds is whether the
	// TV's own sounds are heard: the static and the power's click, not the game.
	Volume   int
	TVSounds bool

	// Version is the release this is, for the window's title with no ROM.
	Version string

	// ROMFolder is the folder the ROM browser opens at, and follows the player
	// from folder to folder. Empty is the folder kablaam was run from. UseSettings
	// sets it, and the settings above, from the last run's.
	ROMFolder string

	savedFolder string // ROMFolder as UseSettings set it (settings.go)
	fullscreen  bool   // whether the window was fullscreen on the last tick, since a closed one never is

	tv          tv.TV  // draws the Console view
	shimmerTick uint64 // the ticks run, which move the Console view's shimmer and snow

	loadErr   error              // why the ROM didn't load; nil if it did
	rom       []byte             // the iNES file of the cartridge in; nil with the power off
	chars     []rune             // the characters typed this tick, reused from tick to tick
	padIDs    []ebiten.GamepadID // the connected gamepads, reused from tick to tick
	tabs      int                // Tab presses a Shot has asked for, one a tick once the trays are open or the strip shows
	picture   *image.RGBA        // the last Frame in colour; nil before the first, and with the power off
	texture   *ebiten.Image      // the picture on the GPU, made by the first Draw that has one
	prompt    *ebiten.Image      // the idle TV's prompt, made by the first Draw that shows it (prompt.go)
	debugger  debugger.Debugger  // the panels in the trays
	stepHold  debugger.StepHold  // the step key held down, which repeats its step
	stepKey   ebiten.Key         // which key stepHold is holding
	drawer    drawer             // how far the case has opened, and which way it is heading
	window    window             // the OS window, for its title and fullscreen
	size      image.Point        // the window's size, from the last Layout
	screen    image.Point        // the screen the last Layout asked for, which everything is laid out on
	rulerFade int                // ticks the raster ruler has faded in for, up to rulerFadeTicks

	haltPrompt *ebiten.Image // the prompt as the Debugger has it, made as prompt is
	fadeCanvas *ebiten.Image // the Debugger view, to be faded in; made by the first crossfade (caseopens.go)

	input         func() widget.Input // reads the tick's mouse and keys for the widgets
	strip         strip               // the Console view's control strip (strip.go)
	stripMode     stripMode           // whether it comes and goes; a Shot holds it or leaves it out
	pointerHidden bool                // whether the mouse pointer is hidden over the window

	displayPopup displayPopup // the Display settings, over the strip's button (displaypopup.go)

	browser    *rombrowser.Browser // the ROM browser's sheet (browse.go)
	browseKeys func() browseKeys   // reads the tick's keys and gamepad for it
	padEdges   padEdges            // which gamepad buttons go down on a tick, for it

	dropped     func() fs.FS        // the files dropped on the window this tick; nil for none (drop.go)
	dropping    *rombrowser.Dropped // the file being read; nil for none
	refused     refusal             // why the last one dropped wasn't loaded
	plateHeld   widget.Press        // the button the mouse holds on the plate that says what went wrong (errorplate.go)
	plateCanvas *ebiten.Image       // that plate drawn at its own size; made by the first Draw that shows it

	buttons   func() nes.Buttons // reads port 1's buttons
	stillHeld nes.Buttons        // those held since the browser had them, kept from the Console until let go

	noPausedOSD bool // leaves PAUSED off the picture, for a Shot (osd.go)

	recorder    *Recorder // the recording of this run; nil when not recording (record.go)
	recordStart uint64    // the PPU Frame the recording counts from

	player *player // the Replay being played; nil when not playing (playback.go)

	cart  cartridge.Mapper // the ROM plugged in; nil for none
	power powerSequence    // the power-on under way (power.go)

	romHash       string    // the ROM's headerless SHA-256, which a Replay pins; empty with none loaded
	recordFile    string    // where StopRecording writes the recording (transport.go)
	replayMessage string    // how the last Record, Play or Stop went, for the Input tab's row
	playCheck     playCheck // what the Input tab's Play button last found out about its file

	speaker Speaker       // where the sound goes; nil for silence (sound.go)
	batch   []apu.Outputs // the channels' levels, one entry per CPU cycle since the tick's Frame began
	levels  []float32     // the batch mixed, reused from Frame to Frame
	heardOn bool          // whether the TV had a Console's signal last tick, for its click (tvsounds.go)

	volumeKeyDown func(ebiten.Key) bool // whether a key went down this tick, for the volume's keys (volume.go)
	volumeShown   int                   // ticks left to show the volume for

	title      string    // the window's title, which windowTitle adds to while recording; empty with no ROM
	shownTitle string    // the title the window was last given
	log        io.Writer // where the Game prints a recording's checkpoints; stderr
}

// Game is handed to ebiten.RunGame, so it must stay an ebiten.Game.
var _ ebiten.Game = (*Game)(nil)

// NewIdleGame is a Game with no ROM, its TV showing channel 3's snow until
// ChooseROM or Launch gives it one.
func NewIdleGame() *Game {
	size := image.Pt(startWidth, startHeight)
	g := &Game{
		Display: tv.Default(), Volume: startVolume, TVSounds: true, window: ebitenWindow{}, size: size, screen: size,
		log:     os.Stderr,
		browser: rombrowser.New(rombrowser.Disk{}), volumeKeyDown: inpututil.IsKeyJustPressed,
	}
	g.input, g.browseKeys, g.buttons = g.readInput, g.readBrowseKeys, g.pollButtons
	g.dropped = ebiten.DroppedFiles
	g.debugger.ReplayActions = g.replayActions()
	g.debugger.ToggleMute = g.toggleMute
	g.debugger.ChooseROM = g.openBrowser
	return g
}

// NewGame is a Game with a Console already powered on, and the iNES file rom
// plugged in. A ROM that doesn't load leaves Console nil, and Err returns why,
// for the window to show.
func NewGame(rom []byte) *Game {
	g := NewIdleGame()
	g.heardOn = true // already on, so there is no switch to hear
	cart, err := loadROM(rom)
	if err != nil {
		g.loadErr = err
		return g
	}
	g.plugIn("", cart, rom)
	g.powerOn()
	return g
}

// Err returns why emulation stopped: the ROM didn't load, or the CPU hit an
// opcode it doesn't implement. It is nil while emulation runs, and again
// once the Debugger's Reset recovers from the CPU's error.
func (g *Game) Err() error {
	if g.loadErr != nil {
		return g.loadErr
	}
	if err := g.debugger.Run.Err(); err != nil {
		return fmt.Errorf("emulation stopped: %w", err)
	}
	return nil
}

// Picture returns the last Frame Update ran, in colour. It is nil before the
// first Update and with the power off, and stays as it was once emulation
// stops on an error. Each Update redraws the same image, so copy it to keep a
// Frame.
func (g *Game) Picture() *image.RGBA { return g.picture }

// Update opens or shuts the case by a tick (caseopens.go), moves on a power-on under way,
// which starts the Console when it is due (power.go), then runs one Frame through the
// Debugger's run control, which runs nothing while paused and steps on the
// run control keys, and plays the Frame's sound. debugger.ToggleKey starts the
// case opening or shutting from the next tick, and fullscreenKeys take the
// window in and out of fullscreen. While any tray shows, it lays out the
// panels from the state the Frame left, so they match the picture Draw shows.
// Last it colours the picture, so a step made from the panels shows at once,
// part of a Frame and all.
//
// A ROM dropped on the window powers on before any of that (drop.go), and the
// plate that says what went wrong takes its clicks after it (errorplate.go).
//
// While the ROM browser is open it has the tick's input, and the Console is held
// where it was, without a pause (browse.go).
//
// In a window too small for the trays, the slide waits for a Layout to make
// the screen large enough for them: catching up, several Updates can follow
// one Layout.
//
// Update keeps no clock of its own: catching up is Ebitengine calling it
// several times before one Draw (see the package doc), and each call runs
// its own Frame and leaves the picture at the last one.
//
// On the CPU's error, run control stops emulation until the Debugger's
// Reset, and Draw shows a plate that says why; the picture still
// takes the part of the Frame drawn before it, and the panels keep showing
// the state it stopped in. It always returns nil, even then: a non-nil
// error makes Ebitengine close the window, and the window is where the
// error is shown.
func (g *Game) Update() error {
	g.shimmerTick++
	g.fadeRuler()
	if g.screen == screenSize(g.size, g.needsTrayRoom()) {
		g.drawer.step(stride(g.Display.ReduceMotion))
	}
	g.debugger.Run.NextTick()
	g.stepPower()
	g.updateDrop()
	in := g.updateBrowser(g.input())
	g.updateVolume()
	buttons := g.releasedSince(g.buttons())
	if g.Console != nil && !g.browser.IsOpen() {
		if g.recorder != nil && inpututil.IsKeyJustPressed(debugger.StopRecordingKey) {
			_ = g.StopRecording() // the Input tab's row says how it went,
			g.drawer.open = true  // so show it
		}
		if g.player != nil {
			buttons = g.play()
		}
		g.Console.Controllers[0].Buttons = buttons
		g.record(buttons)
		g.runKeys(inpututil.IsKeyJustPressed, ebiten.IsKeyPressed)
		g.runFrame()
	}
	if inpututil.IsKeyJustPressed(debugger.ToggleKey) && !g.browser.IsOpen() {
		g.ToggleDebugger()
	}
	g.fullscreenKeys(inpututil.IsKeyJustPressed, ebiten.IsKeyPressed)
	g.showTitle()
	g.debugger.Replay = g.replayStatus()
	g.showMutes()
	if g.traysOut() {
		g.debugger.Update(g.Console, g.view().Trays, in)
	}
	in = g.updateDisplayPopup(in)
	g.updatePrompt(in)
	g.updatePlate(in)
	g.updateStrip(in)
	g.fullscreen = g.window.IsFullscreen()
	g.updateTVSounds() // after the strip, which can take the power off
	if g.Console != nil {
		g.colour()
	}
	return nil
}

// runKeys pauses, resumes and steps on the run control's keys: pressed
// reports whether a key went down this tick, and held whether it is down.
// The pause key acts once per press. A step key steps on the press, and
// repeats while it is held (see debugger.StepHold); pressing another takes
// over from it. While recording it ignores them all: pausing and stepping
// can't be replayed (see Record). A Replay playing takes them, since its
// presses apply as Frames begin whatever the pace.
func (g *Game) runKeys(pressed, held func(ebiten.Key) bool) {
	if g.recorder != nil {
		g.stepHold.Stop()
		return
	}
	run := &g.debugger.Run
	step := func(key ebiten.Key, once func(*nes.Console)) {
		once(g.Console)
		g.stepHold.Start(once)
		g.stepKey = key
	}
	switch {
	case pressed(debugger.PauseKey):
		run.TogglePause()
	case pressed(debugger.StepInstructionKey):
		step(debugger.StepInstructionKey, run.StepInstruction)
	case pressed(debugger.StepScanlineKey):
		step(debugger.StepScanlineKey, run.StepScanline)
	case pressed(debugger.StepFrameKey):
		step(debugger.StepFrameKey, run.StepFrame)
	default:
		g.stepHold.Tick(run, g.Console, held(g.stepKey))
	}
}

// fullscreenKeys takes the window in and out of fullscreen on Alt+Enter, with
// either Alt and either Enter. pressed and held are as in runKeys.
func (g *Game) fullscreenKeys(pressed, held func(ebiten.Key) bool) {
	if held(ebiten.KeyAlt) && enterPressed(pressed) {
		g.toggleFullscreen()
	}
}

// toggleFullscreen takes the window in or out of fullscreen.
func (g *Game) toggleFullscreen() { g.window.SetFullscreen(!g.window.IsFullscreen()) }

// enterKey reports whether Enter was pressed this tick for the Debugger's
// widgets. With Alt held it is fullscreenKeys' instead.
func enterKey(pressed, held func(ebiten.Key) bool) bool {
	return enterPressed(pressed) && !held(ebiten.KeyAlt)
}

// enterPressed reports whether either of the keyboard's Enter keys went down.
func enterPressed(pressed func(ebiten.Key) bool) bool {
	return pressed(ebiten.KeyEnter) || pressed(ebiten.KeyNumpadEnter)
}

// readInput is the tick's mouse and keys for the widgets, in the Debugger's
// trays and the control strip.
func (g *Game) readInput() widget.Input {
	g.chars = ebiten.AppendInputChars(g.chars[:0])
	in := widget.Input{
		Cursor:     image.Pt(ebiten.CursorPosition()),
		Click:      inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Held:       ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		RightClick: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		Escape:     inpututil.IsKeyJustPressed(ebiten.KeyEscape),
		Tab:        inpututil.IsKeyJustPressed(ebiten.KeyTab),
		Shift:      ebiten.IsKeyPressed(ebiten.KeyShift),
		Enter:      enterKey(inpututil.IsKeyJustPressed, ebiten.IsKeyPressed),
		Space:      inpututil.IsKeyJustPressed(ebiten.KeySpace),
		Backspace:  inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
		Left:       ebiten.IsKeyPressed(ebiten.KeyArrowLeft),
		Right:      ebiten.IsKeyPressed(ebiten.KeyArrowRight),
		Chars:      g.chars,
	}
	// A Shot's Tab presses wait for the trays to open, or the strip to show,
	// so the first lands on controls already laid out.
	if g.tabs > 0 && (g.drawer.opened() || g.strip.fade > 0) {
		in.Tab, in.Shift = true, false
		g.tabs--
	}
	return in
}

// colour converts the frame buffer into picture, which is made on the first
// call and reused after, so a tick allocates nothing.
//
// In the first Frame the rows the beam hasn't finished are black, as a TV has
// them with nothing drawn yet. The frame buffer has zeroes there, which are the
// palette's grey.
func (g *Game) colour() {
	if g.picture == nil {
		g.picture = image.NewRGBA(image.Rect(0, 0, palette.Width, palette.Height))
	}
	p := &g.Console.PPU
	for y, row := range &p.FrameBuffer {
		drawn := p.Frame > 0 || y < p.Scanline
		for x, pixel := range row {
			c := color.RGBA{A: 0xFF}
			if drawn {
				c = palette.RGBA(pixel)
			}
			g.picture.SetRGBA(x, y, c)
		}
	}
}

// view is where everything goes on the screen, with the trays as far out as
// they are this tick.
func (g *Game) view() view { return divide(g.screen, g.stage().Out, g.Display) }

// Draw draws the Console view or the Debugger view, or the way from one to the
// other (caseopens.go).
func (g *Game) Draw(screen *ebiten.Image) {
	if g.picture != nil {
		if g.texture == nil {
			g.texture = ebiten.NewImage(palette.Width, palette.Height)
		}
		g.texture.WritePixels(g.picture.Pix)
	}
	switch {
	case g.consoleShows():
		g.drawConsole(screen)
	case g.crossfading():
		g.drawCrossfade(screen)
	default:
		g.drawDebugger(screen)
	}
	g.browser.Draw(screen)
}

// consoleShows reports whether the window shows the Console view, with none of
// the Debugger's.
func (g *Game) consoleShows() bool { return !g.drawer.showing() }

// received is the picture the TV is receiving: the last Frame or snow, or nil
// for black.
func (g *Game) received() *ebiten.Image {
	switch {
	case g.signal() == signalSnow:
		return g.tv.Snow(g.Display, g.shimmerTick)
	case g.picture != nil:
		return g.texture
	default:
		return nil
	}
}

// drawConsole draws what the TV is receiving, with the channel number or PAUSED
// on it, and over it the prompt when there is no ROM, or the plate that says
// what went wrong, if anything did.
func (g *Game) drawConsole(screen *ebiten.Image) {
	g.tv.Draw(screen, g.received(), g.osd(), g.Display, g.shimmerTick)
	picture := divide(g.screen, 0, g.Display).Picture
	if g.promptShows() {
		g.drawPrompt(screen, picture, false)
	}
	g.drawPlate(screen, picture)
	g.drawDisplayPopup(screen)
	g.drawStrip(screen)
}

// drawDebugger draws the last Frame plain, in the bezel, outlined, and the
// Debugger's trays around it as far as they are out, in the mainframe. While the
// TV lifts away, what is left of it is over the mainframe, the picture in it.
// With no ROM the picture's well is empty but for the prompt.
func (g *Game) drawDebugger(screen *ebiten.Image) {
	v := g.view()
	lifted := g.crossfading() || g.stage().Lift == 1
	g.drawMainframe(screen)
	if !lifted {
		g.tv.DrawLifting(screen, g.received(), g.osd(), g.Display, g.shimmerTick, g.lift())
	} else if g.picture != nil {
		var op ebiten.DrawImageOptions
		// The default filter is nearest, so pixels stay sharp, between
		// whole-number scales too, while the trays slide.
		op.GeoM.Scale(float64(v.Picture.Dx())/palette.Width, float64(v.Picture.Dy())/palette.Height)
		op.GeoM.Translate(float64(v.Picture.Min.X), float64(v.Picture.Min.Y))
		screen.DrawImage(g.texture, &op)
	}
	// The grid and the ruler are laid out for the picture at its whole-number
	// scale, and only show once it is there.
	if g.picture != nil {
		g.debugger.DrawGrid(screen, g.texture, v.Picture.Min, v.Trays.Scale, g.gridAlpha())
	}
	if lifted {
		g.debugger.DrawPictureOutline(screen, v.Picture)
	}
	if alpha := g.rulerAlpha(); alpha > 0 {
		g.debugger.DrawRuler(screen, g.Console, v.Ruler, v.Trays.Scale, alpha)
	}
	if g.promptShows() {
		g.drawPrompt(screen, v.Picture, g.promptHalts())
	}
	g.drawPlate(screen, v.Picture)
	if g.traysOut() {
		g.debugger.Draw(screen)
	}
}

// debuggerInView reports whether any of the Debugger view shows, or is about to.
func (g *Game) debuggerInView() bool { return g.drawer.open || g.drawer.showing() }

// Layout takes the window's size, whatever the player has made it, and returns
// the screen's: the same, so nothing is scaled, unless the window is too small
// for the view. Then the screen is as large as the view needs, and Ebitengine
// shrinks it to fit.
func (g *Game) Layout(width, height int) (int, int) {
	g.size = image.Pt(width, height)
	g.screen = screenSize(g.size, g.needsTrayRoom())
	return g.screen.X, g.screen.Y
}
