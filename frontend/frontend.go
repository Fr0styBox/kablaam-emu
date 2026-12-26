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
	"io"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// Scale is how many window pixels wide and high each NES pixel is drawn.
const Scale = 3

// The window's size in its own pixels with the Debugger's trays shut: the
// NES picture at Scale. Open trays add debugger.SideTrayWidth each side and
// debugger.BottomTrayHeight below.
const (
	WindowWidth  = palette.Width * Scale
	WindowHeight = palette.Height * Scale
)

// Game is the Frontend's ebiten.Game: Ebitengine calls Update once per 60 Hz
// tick, and Draw and Layout whenever it redraws the window.
type Game struct {
	// Console is the running NES, for Tooling such as the Debugger to read.
	// It is nil when the ROM didn't load.
	Console *nes.Console

	// Muted is the channels left out of the sound; none to begin with.
	Muted Mutes

	loadErr   error              // why the ROM didn't load; nil if it did
	chars     []rune             // the characters typed this tick, reused from tick to tick
	padIDs    []ebiten.GamepadID // the connected gamepads, reused from tick to tick
	tabs      int                // Tab presses a Shot has asked for, one a tick once the trays are open
	picture   *image.RGBA        // the last Frame in colour; nil before the first
	texture   *ebiten.Image      // the picture on the GPU, made by the first Draw that has one
	canvas    *ebiten.Image      // the picture and the trays all the way open, which the window shows a crop of; made by the first Draw
	debugger  debugger.Debugger  // the panels in the trays
	stepHold  debugger.StepHold  // the step key held down, which repeats its step
	stepKey   ebiten.Key         // which key stepHold is holding
	drawer    drawer             // how far the trays are out, and where they are heading
	window    window             // the OS window, which the trays move and resize
	shifted   int                // how far left the window has moved to make room for the left tray
	rulerFade int                // ticks the raster ruler has faded in for, up to rulerFadeTicks

	noPausedOSD bool // leaves PAUSED off the picture, for a Shot (osd.go)

	recorder    *Recorder // the recording of this run; nil when not recording (record.go)
	recordStart uint64    // the PPU Frame the recording counts from

	player *player // the Replay being played; nil when not playing (playback.go)
	cart   cartridge.Mapper

	romHash       string    // the ROM's headerless SHA-256, which a Replay pins; empty if it didn't load
	recordFile    string    // where StopRecording writes the recording (transport.go)
	replayMessage string    // how the last Record, Play or Stop went, for the Input tab's row
	playCheck     playCheck // what the Input tab's Play button last found out about its file

	speaker Speaker       // where the sound goes; nil for silence (sound.go)
	batch   []apu.Outputs // the channels' levels, one entry per CPU cycle since the tick's Frame began
	levels  []float32     // the batch mixed, reused from Frame to Frame

	title      string    // the window's title, which windowTitle adds to while recording
	shownTitle string    // the title the window was last given
	log        io.Writer // where the Game prints a recording's checkpoints; stderr
}

// Game is handed to ebiten.RunGame, so it must stay an ebiten.Game.
var _ ebiten.Game = (*Game)(nil)

// NewGame powers on a Console with the iNES file rom plugged in. A ROM that
// doesn't load leaves Console nil, and Err returns why, for the window to show.
func NewGame(rom []byte) *Game {
	g := &Game{window: ebitenWindow{}, log: os.Stderr}
	cart, err := cartridge.Load(rom)
	if err != nil {
		g.loadErr = fmt.Errorf("load ROM: %w", err)
		return g
	}
	g.cart = cart
	g.powerOn()
	g.romHash, _ = testroms.HeaderlessSHA256(rom) // a ROM that loaded hashes
	g.debugger.ReplayActions = g.replayActions()
	g.debugger.ToggleMute = g.toggleMute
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
// first Update, and stays as it was once emulation stops. Each Update
// redraws the same image, so copy it to keep a Frame.
func (g *Game) Picture() *image.RGBA { return g.picture }

// Update runs one Frame through the Debugger's run control, which runs
// nothing while paused and steps on the run control keys, and plays the
// Frame's sound. Then it slides the Debugger's trays a tick, opening or
// shutting them on debugger.ToggleKey, and while any tray shows, it lays out
// the panels from the state the Frame left, so they match the picture Draw
// shows. Last it colours the picture, so a step made from the panels shows at
// once, part of a Frame and all.
//
// Update keeps no clock of its own: catching up is Ebitengine calling it
// several times before one Draw (see the package doc), and each call runs
// its own Frame and leaves the picture at the last one.
//
// On the CPU's error, run control stops emulation until the Debugger's
// Reset, and Err returns the error for Draw to show; the picture still
// takes the part of the Frame drawn before it, and the panels keep showing
// the state it stopped in. It always returns nil, even then: a non-nil
// error makes Ebitengine close the window, and the window is where the
// error is shown.
func (g *Game) Update() error {
	g.debugger.Run.NextTick()
	if g.Console != nil {
		if g.recorder != nil && inpututil.IsKeyJustPressed(debugger.StopRecordingKey) {
			_ = g.StopRecording() // the Input tab's row says how it went,
			g.drawer.open = true  // so show it
		}
		buttons := g.pollButtons()
		if g.player != nil {
			buttons = g.play()
		}
		g.Console.Controllers[0].Buttons = buttons
		g.record(buttons)
		g.runKeys(inpututil.IsKeyJustPressed, ebiten.IsKeyPressed)
		g.runFrame()
	}
	if inpututil.IsKeyJustPressed(debugger.ToggleKey) {
		g.ToggleDebugger()
	}
	g.showTitle()
	g.fadeRuler()
	g.slideTrays()
	g.debugger.Replay = g.replayStatus()
	g.showMutes()
	if g.drawer.showing() {
		g.debugger.Update(g.Console, trays, g.input())
	}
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

// input is the tick's mouse and keys for the Debugger's widgets, with the
// cursor in the canvas's coordinates, where the trays are drawn.
func (g *Game) input() widget.Input {
	g.chars = ebiten.AppendInputChars(g.chars[:0])
	in := widget.Input{
		Cursor:     g.canvasPoint(image.Pt(ebiten.CursorPosition())),
		Click:      inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Held:       ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		RightClick: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		Escape:     inpututil.IsKeyJustPressed(ebiten.KeyEscape),
		Tab:        inpututil.IsKeyJustPressed(ebiten.KeyTab),
		Shift:      ebiten.IsKeyPressed(ebiten.KeyShift),
		Enter:      inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter),
		Space:      inpututil.IsKeyJustPressed(ebiten.KeySpace),
		Backspace:  inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
		Chars:      g.chars,
	}
	// A Shot's Tab presses wait for the trays to open, so the first lands
	// on controls already laid out.
	if g.tabs > 0 && g.drawer.opened() {
		in.Tab, in.Shift = true, false
		g.tabs--
	}
	return in
}

// colour converts the frame buffer into picture, which is made on the first
// call and reused after, so a tick allocates nothing.
func (g *Game) colour() {
	if g.picture == nil {
		g.picture = image.NewRGBA(image.Rect(0, 0, palette.Width, palette.Height))
	}
	for y, row := range &g.Console.PPU.FrameBuffer {
		for x, pixel := range row {
			g.picture.SetRGBA(x, y, palette.RGBA(pixel))
		}
	}
}

// Draw draws the last Frame at Scale, and the Debugger's trays around it as
// far as they are out, with the picture outlined. With the trays shut, the
// error that stopped emulation, if any, is written over the picture, or
// PAUSED while it is paused.
//
// Everything is drawn onto a canvas with the trays all the way open, and
// the screen shows the part of it the trays' slide has reached, centred on
// the picture. The trays so slide out from behind the picture, and keep one
// place in the canvas whatever the slide.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.canvas == nil {
		g.canvas = ebiten.NewImage(openCanvasWidth, openCanvasHeight)
	}
	g.canvas.Clear()
	if g.picture != nil {
		if g.texture == nil {
			g.texture = ebiten.NewImage(palette.Width, palette.Height)
		}
		g.texture.WritePixels(g.picture.Pix)
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(Scale, Scale) // the default filter is nearest, so pixels stay sharp
		op.GeoM.Translate(debugger.SideTrayWidth, 0)
		g.canvas.DrawImage(g.texture, &op)
	}
	// The grid goes over the picture but under the error, which it would
	// otherwise cut through.
	if g.drawer.showing() && g.texture != nil {
		g.debugger.DrawGrid(g.canvas, g.texture, image.Pt(debugger.SideTrayWidth, 0), Scale, g.gridAlpha())
	}
	// The Debugger view shows the error in its control row, so the picture
	// shows it only while the trays are shut.
	if err := g.Err(); err != nil && !g.drawer.showing() {
		ebitenutil.DebugPrintAt(g.canvas, err.Error(), debugger.SideTrayWidth, 0)
	}
	g.drawPausedOSD()
	if g.drawer.showing() {
		g.debugger.DrawPictureOutline(g.canvas, pictureRect)
		g.debugger.Draw(g.canvas)
		g.debugger.DrawRuler(g.canvas, g.Console, rulerGutter, Scale, g.rulerAlpha())
	}

	side, _ := g.drawer.extent()
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(side-debugger.SideTrayWidth), 0)
	screen.DrawImage(g.canvas, &op)
}

// Layout returns the canvas size the screen shows, whatever size the window
// is: the picture at Scale, with the Debugger's trays around it as far as
// they are out. The trays' slide keeps the window the same size, so nothing
// is scaled.
func (g *Game) Layout(_, _ int) (int, int) {
	side, bottom := g.drawer.extent()
	return WindowWidth + 2*side, WindowHeight + bottom
}
