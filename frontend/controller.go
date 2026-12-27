package frontend

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/nes"
)

// The keyboard's controller keys. None is a Debugger key: F1, F5 and F10-F12
// run it, and Enter, Space, Tab and Escape move focus in it and the control
// strip. Nor is any a volume key (volume.go).
var keyMap = []struct {
	key    ebiten.Key
	button nes.Buttons
}{
	{ebiten.KeyW, nes.ButtonUp},
	{ebiten.KeyA, nes.ButtonLeft},
	{ebiten.KeyS, nes.ButtonDown},
	{ebiten.KeyD, nes.ButtonRight},
	{ebiten.KeyK, nes.ButtonA},
	{ebiten.KeyJ, nes.ButtonB},
	{ebiten.KeyE, nes.ButtonStart},
	{ebiten.KeyQ, nes.ButtonSelect},
}

// KeyButtons returns the controller buttons whose keys held reports as down.
func KeyButtons(held func(ebiten.Key) bool) nes.Buttons {
	var b nes.Buttons
	for _, m := range keyMap {
		if held(m.key) {
			b |= m.button
		}
	}
	return b
}

// StickDeadzone is how far, from 0 to 1, the left stick must lean on an axis
// before it counts as a D-pad press.
const StickDeadzone = 0.5

// Pad is a gamepad in Ebitengine's standard layout: the D-pad, the face
// buttons by position, and the left stick's axes, -1 to 1 with negative Y up.
type Pad struct {
	Up, Down, Left, Right bool
	South, West           bool // the bottom and left face buttons
	Start, Back           bool
	StickX, StickY        float64
}

// PadButtons returns the controller buttons the pad presses.
func PadButtons(p Pad) nes.Buttons {
	var b nes.Buttons
	set := func(on bool, button nes.Buttons) {
		if on {
			b |= button
		}
	}
	set(p.Up || p.StickY < -StickDeadzone, nes.ButtonUp)
	set(p.Down || p.StickY > StickDeadzone, nes.ButtonDown)
	set(p.Left || p.StickX < -StickDeadzone, nes.ButtonLeft)
	set(p.Right || p.StickX > StickDeadzone, nes.ButtonRight)
	set(p.South, nes.ButtonA)
	set(p.West, nes.ButtonB)
	set(p.Start, nes.ButtonStart)
	set(p.Back, nes.ButtonSelect)
	return b
}

// CombineButtons ORs the keyboard's buttons with the pad's. A real controller
// can't press Left with Right or Up with Down, and games misbehave when the
// console reads them, so each opposed pair cancels.
func CombineButtons(keys, pad nes.Buttons) nes.Buttons {
	b := keys | pad
	if b&(nes.ButtonLeft|nes.ButtonRight) == nes.ButtonLeft|nes.ButtonRight {
		b &^= nes.ButtonLeft | nes.ButtonRight
	}
	if b&(nes.ButtonUp|nes.ButtonDown) == nes.ButtonUp|nes.ButtonDown {
		b &^= nes.ButtonUp | nes.ButtonDown
	}
	return b
}

// pollButtons reads port 1's buttons from the keyboard and the gamepads. The
// keys play even while the Debugger has a text field focused: its only field
// takes digits, and no game key is one. The ROM browser's filter takes letters,
// so releasedSince keeps the keys from the Console while it is open.
func (g *Game) pollButtons() nes.Buttons {
	pad, _ := g.pollPads()
	return CombineButtons(KeyButtons(ebiten.IsKeyPressed), pad)
}

// pollPads reads the buttons every gamepad with a standard layout presses, and
// whether any presses its right face button, which plays nothing but is where
// many pads have B.
func (g *Game) pollPads() (pad nes.Buttons, east bool) {
	g.padIDs = ebiten.AppendGamepadIDs(g.padIDs[:0])
	for _, id := range g.padIDs {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		pressed := func(b ebiten.StandardGamepadButton) bool {
			return ebiten.IsStandardGamepadButtonPressed(id, b)
		}
		east = east || pressed(ebiten.StandardGamepadButtonRightRight)
		pad |= PadButtons(Pad{
			Up:     pressed(ebiten.StandardGamepadButtonLeftTop),
			Down:   pressed(ebiten.StandardGamepadButtonLeftBottom),
			Left:   pressed(ebiten.StandardGamepadButtonLeftLeft),
			Right:  pressed(ebiten.StandardGamepadButtonLeftRight),
			South:  pressed(ebiten.StandardGamepadButtonRightBottom),
			West:   pressed(ebiten.StandardGamepadButtonRightLeft),
			Start:  pressed(ebiten.StandardGamepadButtonCenterRight),
			Back:   pressed(ebiten.StandardGamepadButtonCenterLeft),
			StickX: ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal),
			StickY: ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical),
		})
	}
	return pad, east
}
