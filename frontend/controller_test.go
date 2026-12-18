package frontend_test

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/nes"
)

// margin is how far past or inside the deadzone a stick test leans.
const margin = 0.1

func heldKeys(keys ...ebiten.Key) func(ebiten.Key) bool {
	return func(k ebiten.Key) bool {
		for _, h := range keys {
			if h == k {
				return true
			}
		}
		return false
	}
}

func TestKeyButtons(t *testing.T) {
	tests := []struct {
		name string
		held []ebiten.Key
		want nes.Buttons
	}{
		{"none", nil, 0},
		{"W is Up", []ebiten.Key{ebiten.KeyW}, nes.ButtonUp},
		{"A is Left", []ebiten.Key{ebiten.KeyA}, nes.ButtonLeft},
		{"S is Down", []ebiten.Key{ebiten.KeyS}, nes.ButtonDown},
		{"D is Right", []ebiten.Key{ebiten.KeyD}, nes.ButtonRight},
		{"K is the A button", []ebiten.Key{ebiten.KeyK}, nes.ButtonA},
		{"J is the B button", []ebiten.Key{ebiten.KeyJ}, nes.ButtonB},
		{"E is Start", []ebiten.Key{ebiten.KeyE}, nes.ButtonStart},
		{"Q is Select", []ebiten.Key{ebiten.KeyQ}, nes.ButtonSelect},
		{"several at once", []ebiten.Key{ebiten.KeyD, ebiten.KeyK, ebiten.KeyJ}, nes.ButtonRight | nes.ButtonA | nes.ButtonB},
		{"Debugger keys press nothing", []ebiten.Key{debugger.ToggleKey, debugger.PauseKey, debugger.StepInstructionKey, debugger.StepScanlineKey, debugger.StepFrameKey, ebiten.KeyEnter, ebiten.KeySpace, ebiten.KeyTab, ebiten.KeyEscape}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.KeyButtons(heldKeys(tt.held...)); got != tt.want {
				t.Errorf("KeyButtons = %08b, want %08b", got, tt.want)
			}
		})
	}
}

func TestPadButtons(t *testing.T) {
	tests := []struct {
		name string
		pad  frontend.Pad
		want nes.Buttons
	}{
		{"none", frontend.Pad{}, 0},
		{"D-pad up", frontend.Pad{Up: true}, nes.ButtonUp},
		{"D-pad down", frontend.Pad{Down: true}, nes.ButtonDown},
		{"D-pad left", frontend.Pad{Left: true}, nes.ButtonLeft},
		{"D-pad right", frontend.Pad{Right: true}, nes.ButtonRight},
		{"south is A", frontend.Pad{South: true}, nes.ButtonA},
		{"west is B", frontend.Pad{West: true}, nes.ButtonB},
		{"start", frontend.Pad{Start: true}, nes.ButtonStart},
		{"back is Select", frontend.Pad{Back: true}, nes.ButtonSelect},
		{"stick past the deadzone, right", frontend.Pad{StickX: frontend.StickDeadzone + margin}, nes.ButtonRight},
		{"stick past the deadzone, left", frontend.Pad{StickX: -frontend.StickDeadzone - margin}, nes.ButtonLeft},
		{"stick past the deadzone, up is negative Y", frontend.Pad{StickY: -frontend.StickDeadzone - margin}, nes.ButtonUp},
		{"stick past the deadzone, down", frontend.Pad{StickY: frontend.StickDeadzone + margin}, nes.ButtonDown},
		{"stick inside the deadzone", frontend.Pad{StickX: frontend.StickDeadzone - margin, StickY: -frontend.StickDeadzone + margin}, 0},
		{"stick diagonal", frontend.Pad{StickX: 1, StickY: 1}, nes.ButtonRight | nes.ButtonDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.PadButtons(tt.pad); got != tt.want {
				t.Errorf("PadButtons = %08b, want %08b", got, tt.want)
			}
		})
	}
}

func TestCombineButtons(t *testing.T) {
	tests := []struct {
		name      string
		keys, pad nes.Buttons
		want      nes.Buttons
	}{
		{"keys and pad are ORed", nes.ButtonA, nes.ButtonB | nes.ButtonUp, nes.ButtonA | nes.ButtonB | nes.ButtonUp},
		{"Left and Right together press neither", nes.ButtonLeft, nes.ButtonRight | nes.ButtonA, nes.ButtonA},
		{"Up and Down together press neither", nes.ButtonUp | nes.ButtonDown, 0, 0},
		{"opposites cancel on one axis only", nes.ButtonLeft | nes.ButtonRight | nes.ButtonUp, 0, nes.ButtonUp},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontend.CombineButtons(tt.keys, tt.pad); got != tt.want {
				t.Errorf("CombineButtons = %08b, want %08b", got, tt.want)
			}
		})
	}
}
