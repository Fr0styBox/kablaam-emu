package frontend

import "github.com/seanscott00/kablaam-emu/debugger"

// AudioTabOpen reports whether the Debugger's Audio tab is the open one.
func (g *Game) AudioTabOpen() bool { return g.debugger.AudioOpen() }

// AudioTabDebugger returns the Game's Debugger, as its trays are drawn from.
func (g *Game) AudioTabDebugger() *debugger.Debugger { return &g.debugger }
