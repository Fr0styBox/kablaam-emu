// Package frontend is the window the Core plays in (ADR 0007). It runs one
// Frame per 60 Hz tick (ADR 0006) and draws the PPU's frame buffer through the
// shared palette. It is video only for now: input arrives in milestone 7 and
// audio in milestone 8.
package frontend

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// Scale is how many window pixels wide and high each NES pixel is drawn.
const Scale = 3

// The window's size in its own pixels: the NES picture at Scale.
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

	err      error             // why emulation stopped, or never started; nil while it runs
	picture  *image.RGBA       // the last Frame in colour; nil before the first
	texture  *ebiten.Image     // the picture on the GPU, made by the first Draw that has one
	debugger debugger.Debugger // the Debugger's panels, drawn over the picture
}

// Game is handed to ebiten.RunGame, so it must stay an ebiten.Game.
var _ ebiten.Game = (*Game)(nil)

// NewGame powers on a Console with the iNES file rom plugged in. A ROM that
// doesn't load leaves Console nil, and Err returns why, for the window to show.
func NewGame(rom []byte) *Game {
	cart, err := cartridge.Load(rom)
	if err != nil {
		return &Game{err: fmt.Errorf("load ROM: %w", err)}
	}
	return &Game{Console: nes.New(cart)}
}

// Err returns why emulation stopped: the ROM didn't load, or the CPU hit an
// opcode it doesn't implement. It is nil while emulation runs.
func (g *Game) Err() error { return g.err }

// Picture returns the last Frame Update ran, in colour. It is nil before the
// first Update, and stays as it was once emulation stops. Each Update
// redraws the same image, so copy it to keep a Frame.
func (g *Game) Picture() *image.RGBA { return g.picture }

// Update runs one Frame, unless emulation has stopped, then lays out the
// Debugger's panels from the state the Frame left, so they match the picture
// Draw shows. On the CPU's error it stops emulation for good and keeps the
// error for Draw to show; the picture still takes the part of the Frame drawn
// before it, and the panels keep showing the state it stopped in.
//
// It returns nil even then, because a non-nil error makes Ebitengine close
// the window, and the window is where the error is shown. Only a Debugger
// error, a bug in its layout, closes the window.
func (g *Game) Update() error {
	if g.err == nil {
		if err := g.Console.RunFrame(); err != nil {
			g.err = fmt.Errorf("emulation stopped: %w", err)
		}
		g.colour()
	}
	if err := g.debugger.Update(g.Console); err != nil {
		return fmt.Errorf("debugger: %w", err)
	}
	return nil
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

// Draw draws the last Frame at Scale, with the error that stopped emulation,
// if any, written over it, and the Debugger's open panels on top.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.picture != nil {
		if g.texture == nil {
			g.texture = ebiten.NewImage(palette.Width, palette.Height)
		}
		g.texture.WritePixels(g.picture.Pix)
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(Scale, Scale) // the default filter is nearest, so pixels stay sharp
		screen.DrawImage(g.texture, &op)
	}
	if g.err != nil {
		ebitenutil.DebugPrint(screen, g.err.Error())
	}
	g.debugger.Draw(screen)
}

// Layout returns the window's fixed size, whatever size the window is: the
// picture is drawn at Scale, and Ebitengine scales the result to fit.
func (g *Game) Layout(_, _ int) (int, int) {
	return WindowWidth, WindowHeight
}
