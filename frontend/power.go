package frontend

// This file is the power switch: the idle TV, choosing a ROM, and power on and
// off, as a TV on channel 3 shows them (docs/design/ui.md, 4.2 and 4.4).

import (
	"errors"
	"fmt"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// When each step of the power-on comes, in 60 Hz ticks since the ROM was
// chosen. The cut is hard, and the black after it makes it read as a switch,
// not a glitch.
const (
	cutTick         = 7                        // 120 ms: the snow cuts to black
	powerOnTick     = 19                       // 320 ms: the Console powers on
	channelGoneTick = cutTick + ticksPerSecond // the channel number goes, 1 s after the cut
)

// ticksPerSecond is the rate Ebitengine calls Update at.
const ticksPerSecond = 60

// channelOSDText is the channel a console's signal comes in on, which the TV
// shows while it has none, and for a second after.
const channelOSDText = "3"

// signal is what the TV is receiving.
type signal int

const (
	signalGame  signal = iota // the Console's picture
	signalSnow                // nothing: channel 3 with the power off
	signalBlack               // black: a Console about to start, or a ROM that didn't load
)

// String names s, as the constant does.
func (s signal) String() string {
	switch s {
	case signalGame:
		return "signalGame"
	case signalSnow:
		return "signalSnow"
	case signalBlack:
		return "signalBlack"
	default:
		return fmt.Sprintf("signal(%d)", int(s))
	}
}

// powerSequence is the power-on under way. The zero value is none.
type powerSequence struct {
	running bool
	tick    int // ticks since the ROM was chosen
}

// ChooseROM plugs in the iNES file rom, called name, in place of any there
// already, and powers it on. The TV cuts to snow, then to black, and then the
// Console starts, all from the next Updates. With the Debugger open there is no
// TV to show that, and the Console is powered on at once. It runs in place of
// another ROM, but the first ROM halts before its first instruction.
//
// It changes nothing, and the error says why, when the ROM doesn't load, or
// while recording: a Replay can't reproduce a change of ROM.
func (g *Game) ChooseROM(name string, rom []byte) error {
	if g.recorder != nil {
		return errors.New("choose a ROM: a Replay is recording; stop it first")
	}
	cart, err := loadROM(rom)
	if err != nil {
		return err
	}
	first := g.cart == nil
	g.unplug()
	g.plugIn(name, cart, rom)
	if g.drawer.open {
		g.powerOn()
		if first {
			g.debugger.Run.HaltAtPowerOn()
		}
		return nil
	}
	g.power = powerSequence{running: true}
	return nil
}

// loadROM is the cartridge in the iNES file rom.
func loadROM(rom []byte) (cartridge.Mapper, error) {
	cart, err := cartridge.Load(rom)
	if err != nil {
		return nil, fmt.Errorf("load ROM: %w", err)
	}
	return cart, nil
}

// plugIn puts cart, loaded from rom, in the Game with the power off.
func (g *Game) plugIn(name string, cart cartridge.Mapper, rom []byte) {
	g.cart = cart
	g.rom = rom
	g.romHash, _ = replay.HeaderlessSHA256(rom) // a ROM that loaded hashes
	g.title = Title(name)
}

// unplug takes the power off and the cartridge out, and forgets everything that
// belonged to that ROM: its picture, Replay, and run control with its
// breakpoints and any pause. It gives up on a file dropped before now. The
// player's settings, mutes and open trays stay.
func (g *Game) unplug() {
	g.stopDrop()
	g.Console, g.cart, g.rom, g.loadErr = nil, nil, nil, nil
	g.picture = nil
	g.power = powerSequence{}
	g.debugger.Run = debugger.RunControl{}
	g.stepHold.Stop()
	g.batch = g.batch[:0]
	g.player = nil
	g.romHash, g.replayMessage, g.playCheck = "", "", playCheck{}
	g.title = ""
}

// stepPower moves a power-on under way on a tick. It counts on for a while
// after the Console starts, for the channel number.
func (g *Game) stepPower() {
	if !g.power.running {
		return
	}
	g.power.tick++
	switch g.power.tick {
	case powerOnTick:
		g.powerOn()
	case channelGoneTick:
		g.power = powerSequence{}
	}
}

// signal is what the TV is receiving now. A ROM that didn't load leaves it
// black, behind the error.
func (g *Game) signal() signal {
	switch {
	case g.Console != nil:
		return signalGame
	case g.loadErr != nil, g.power.running && g.power.tick >= cutTick:
		return signalBlack
	default:
		return signalSnow
	}
}

// promptShows reports whether the prompt to choose a ROM shows, in either view: with
// no ROM in, no plate to say what went wrong, and the ROM browser shut.
func (g *Game) promptShows() bool {
	_, wrong := g.plate()
	return g.idle() && !wrong
}

// idle reports whether there is nothing to play, and the ROM browser is shut.
func (g *Game) idle() bool { return g.cart == nil && !g.browser.IsOpen() }

// Title is the window's title for the ROM file called name, or for none if it
// is empty.
func Title(name string) string {
	if name == "" {
		return "kablaam"
	}
	return "kablaam - " + name
}

// Launch is ChooseROM for the ROM kablaam was started with. It skips the snow,
// and starts at the cut to black. A ROM that doesn't load leaves the TV black,
// and Err returns why, for the window to show.
func (g *Game) Launch(name string, rom []byte) {
	if err := g.ChooseROM(name, rom); err != nil {
		g.loadErr = err
		g.title = Title(name)
		return
	}
	g.power.tick = cutTick
}

// PowerOff takes the power off and the ROM out, and leaves the TV on the snow.
// A recording ends there and its Replay is written, as when the window closes.
// If the file can't be written, the power stays on, and the error says why; the
// recording is over all the same, so a second PowerOff goes without it.
func (g *Game) PowerOff() error {
	if g.recorder != nil {
		if err := g.StopRecording(); err != nil {
			return fmt.Errorf("power off: save the recording: %w", err)
		}
	}
	g.unplug()
	return nil
}
