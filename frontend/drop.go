package frontend

// This file is dropping a ROM on the window (docs/design/ui.md, 4.3), in either
// view. Ebitengine says nothing of a file until it lands, so nothing shows while
// one is dragged over.

import (
	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
)

// refusal is why the file last dropped wasn't loaded, for the plate to say
// (errorplate.go). The zero refusal is none.
type refusal struct {
	text      string
	recording bool // it was because a Replay is recording
}

// updateDrop runs a tick of drag-and-drop: it starts reading a file that has
// landed, and powers on one that has been read. It shuts the ROM browser, which
// would hide what came of it. While recording it refuses whatever lands, since a
// Replay can't reproduce a change of ROM.
func (g *Game) updateDrop() {
	if files := g.dropped(); files != nil {
		g.stopDrop()
		g.browser.Close()
		if g.recorder != nil {
			g.refused = refusal{"A Replay is recording, and can't reproduce a change of ROM. Nothing was loaded.", true}
			return
		}
		g.dropping = rombrowser.ReadDropped(files)
	}
	rom, done, err := g.dropping.Poll()
	if !done {
		return
	}
	g.dropping = nil
	if err == nil {
		err = g.ChooseROM(rom.Name, rom.Data)
	}
	if err != nil {
		g.refused = refusal{text: rombrowser.LoadError(rom.Name, err)}
	}
}

// stopDrop forgets the file last dropped: one still being read, and why one
// wasn't loaded.
func (g *Game) stopDrop() {
	g.dropping.Stop()
	g.dropping, g.refused = nil, refusal{}
}

// refusedPlate is the plate for g.refused. It can be closed, since what was
// there before the drop still is.
func (g *Game) refusedPlate() plate {
	p := plate{text: g.refused.text}
	if g.refused.recording {
		p.note = debugger.StopRecordingKey.String() + " stops the recording."
	} else {
		p.controls = append(p.controls, g.chooseControl())
	}
	p.controls = append(p.controls, stripControl{label: "Close", press: done(g.stopDrop)})
	return p
}
