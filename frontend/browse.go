package frontend

// This file is the ROM browser in the Game (docs/design/ui.md, 4.3): what opens
// it, the input it takes from everything else, and powering on what is chosen.
// The sheet itself is the rombrowser package's.

import (
	"image"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes"
)

// browseKeys is a tick's keys and gamepad for the ROM browser: the sheet's own,
// without the mouse and typing, and those that open it.
type browseKeys struct {
	rombrowser.Input
	Open     bool // Ctrl+O went down
	PadStart bool // a gamepad's Start went down
}

// readBrowseKeys reads the real keyboard, mouse wheel and gamepads. It must run
// each tick, to see which gamepad buttons go down.
func (g *Game) readBrowseKeys() browseKeys {
	pad, east := g.pollPads()
	if east {
		pad |= nes.ButtonB
	}
	went := g.padEdges.next(pad)
	_, wheel := ebiten.Wheel()
	pressed, held := inpututil.IsKeyJustPressed, ebiten.IsKeyPressed
	padUp, padDown := pad&nes.ButtonUp != 0, pad&nes.ButtonDown != 0
	return browseKeys{
		Input: rombrowser.Input{
			Up:       held(ebiten.KeyArrowUp) || padUp,
			Down:     held(ebiten.KeyArrowDown) || padDown,
			PageUp:   pressed(ebiten.KeyPageUp),
			PageDown: pressed(ebiten.KeyPageDown),
			Home:     pressed(ebiten.KeyHome),
			End:      pressed(ebiten.KeyEnd),
			Wheel:    wheel,
			Choose:   went&nes.ButtonA != 0,
			Back:     went&nes.ButtonB != 0,
			Pad:      padUp || padDown || went != 0,
		},
		Open:     browseKey(pressed, held),
		PadStart: went&nes.ButtonStart != 0,
	}
}

// browseKey reports whether Ctrl+O went down this tick. pressed and held are as
// in runKeys.
func browseKey(pressed, held func(ebiten.Key) bool) bool {
	return pressed(ebiten.KeyO) && held(ebiten.KeyControl)
}

// padEdges finds the gamepad buttons that go down on a tick.
type padEdges struct {
	last nes.Buttons
}

// next is the buttons of pad that weren't down on the last tick.
func (e *padEdges) next(pad nes.Buttons) nes.Buttons {
	went := pad &^ e.last
	e.last = pad
	return went
}

// openBrowser opens the ROM browser at ROMFolder, and holds the Console until it
// shuts. It gives up on a file just dropped. While recording it does nothing,
// since a Replay can't reproduce a change of ROM.
func (g *Game) openBrowser() {
	if g.recorder != nil || g.browser.IsOpen() {
		return
	}
	folder, err := filepath.Abs(g.ROMFolder) // of "", the folder kablaam was run from
	if err != nil {
		folder = rombrowser.DriveList
	}
	g.stepHold.Stop()
	g.stopDrop()
	g.browser.Open(folder)
}

// updateBrowser runs a tick of the ROM browser on in, the tick's mouse and keys,
// and powers on the ROM the player chose. It returns the input it leaves for the
// rest of the window: none while any of the sheet shows.
func (g *Game) updateBrowser(in widget.Input) widget.Input {
	if g.browser.IsOpen() {
		// Before the sheet can shut, so that the button that shuts it counts.
		g.stillHeld = ^nes.Buttons(0)
	}
	keys := g.browseKeys()
	keys.Input.Input = in
	rom, chosen := g.browser.Update(keys.Input, g.screen, g.Display.ReduceMotion)
	if g.browser.Listed() && g.browser.Folder() != rombrowser.DriveList {
		g.ROMFolder = g.browser.Folder()
	}
	g.leaveMissingFolder()
	if chosen {
		if err := g.ChooseROM(rom.Name, rom.Data); err != nil {
			_, why := rombrowser.Reason(err)
			g.browser.Fail(why)
		} else {
			g.browser.Close()
		}
	}

	// With the power off a gamepad has nothing to play, so it can start here.
	if keys.Open || g.idle() && (keys.Choose || keys.PadStart) {
		g.openBrowser()
	}
	if g.browser.Showing() {
		return widget.Input{Cursor: image.Pt(-1, -1)}
	}
	return in
}

// releasedSince is buttons without those held since the ROM browser had them:
// the A that chose a ROM, or a letter typed into the filter, isn't a press in
// the game. Letting go of one gives it back.
func (g *Game) releasedSince(buttons nes.Buttons) nes.Buttons {
	g.stillHeld &= buttons
	return buttons &^ g.stillHeld
}
