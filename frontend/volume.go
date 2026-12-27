package frontend

// This file is the volume control: its buttons in the control strip, its keys,
// and what the TV shows as it changes (docs/design/ui.md, 4.5).

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
	"github.com/seanscott00/kablaam-emu/internal/widget"
)

const (
	startVolume = 80
	volumeStep  = 10 // how much a press changes it by

	// volumeShowTicks is how long the TV shows the volume after a press: 1 s,
	// as it does the channel number after a power-on.
	volumeShowTicks = ticksPerSecond
)

// volumeGap is the space between the level's own padding and each button.
const volumeGap = widget.Unit / 2

// updateVolume runs a tick of the volume's keys. The ROM browser has them while
// it is open, to type with.
func (g *Game) updateVolume() {
	g.volumeShown = max(g.volumeShown-1, 0)
	if g.browser.IsOpen() {
		return
	}
	if g.volumeKeyDown(ebiten.KeyMinus) || g.volumeKeyDown(ebiten.KeyNumpadSubtract) {
		g.changeVolume(-volumeStep)
	}
	if g.volumeKeyDown(ebiten.KeyEqual) || g.volumeKeyDown(ebiten.KeyNumpadAdd) {
		g.changeVolume(volumeStep)
	}
}

// changeVolume turns the volume up by by, or down if it is negative, as far as
// it goes, and shows it.
func (g *Game) changeVolume(by int) {
	g.Volume = max(0, min(g.Volume+by, audio.MaxVolume))
	g.volumeShown = volumeShowTicks
}

// volumeControls is the volume in the strip: the level between two buttons. The
// level is as wide at 100 as at 0, so they stay under the mouse.
func (g *Game) volumeControls() []stripControl {
	var least, most widget.Explanation // why each button is dim
	if g.Volume <= 0 {
		least = because("Volume", "already at 0, silent")
	}
	if g.Volume >= audio.MaxVolume {
		most = because("Volume", "already at 100, the loudest")
	}
	level := func(volume int) string { return fmt.Sprintf("Volume %d", volume) }
	return []stripControl{
		stripControl{label: "-", gap: volumeGap}.able(least, done(func() { g.changeVolume(-volumeStep) })),
		{label: level(g.Volume), widest: level(audio.MaxVolume), gap: volumeGap, text: true},
		stripControl{label: "+", gap: stripGroupGap}.able(most, done(func() { g.changeVolume(volumeStep) })),
	}
}
