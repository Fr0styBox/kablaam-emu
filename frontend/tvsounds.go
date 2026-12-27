package frontend

// This file is what the TV itself sounds like (docs/design/ui.md, 4.2 and 4.4):
// quiet static on channel 3, and a click as the power goes on or off. The audio
// package makes the sounds.

// updateTVSounds tells the Speaker the volume, and what the TV is doing. The
// power going on is heard at the cut to black, where it is seen. It must run each
// tick, Speaker or not, to know when the power goes on or off.
func (g *Game) updateTVSounds() {
	on := g.signal() != signalSnow
	switched := on != g.heardOn
	g.heardOn = on
	if g.speaker == nil {
		return
	}
	g.speaker.SetVolume(g.Volume)
	heard := g.TVSounds && !g.debuggerInView() // the Debugger view has no TV
	g.speaker.SetStatic(heard && !on)
	if heard && switched {
		g.speaker.Click()
	}
}
