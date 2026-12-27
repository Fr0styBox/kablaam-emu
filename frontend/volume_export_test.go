package frontend

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// PressVolumeKeys has the volume's keys see keys go down each tick, not the
// real ones, until it is called again.
func (g *Game) PressVolumeKeys(keys ...ebiten.Key) {
	g.volumeKeyDown = func(k ebiten.Key) bool { return slices.Contains(keys, k) }
}
