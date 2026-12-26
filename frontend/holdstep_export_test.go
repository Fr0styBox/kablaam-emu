package frontend

import "github.com/hajimehoshi/ebiten/v2"

// HoldStepTick runs the run control's keys and the tick's Frame, as Update
// does, with pressed and held standing in for the real keyboard.
func (g *Game) HoldStepTick(pressed, held func(ebiten.Key) bool) {
	g.runKeys(pressed, held)
	g.runFrame()
}
