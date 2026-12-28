// Command kablaam plays an NES ROM in a window (ADR 0007).
//
//	go run ./cmd/kablaam [path/to/game.nes]
//
// With no ROM it opens on an idle TV: channel 3, with nothing but snow, and a
// prompt to choose one. With a ROM and no flags, the TV is black for a
// moment, as one is when a console is switched on, and then the game starts.
//
// It plays the game's sound on the default audio device, and falls silent while
// the game is paused or stepped. Without a device it plays on in silence. A ROM
// that doesn't load, or an opcode the CPU doesn't implement, is shown in the
// window on a plate with buttons for what can be done about it.
//
// While the game is paused, PAUSED shows at the picture's top right, unless the
// Debugger is open, where the control row says it, and why.
//
// The window opens on the Console view: the game on an old TV, with a CRT's
// curve, scanlines and glow. It can be resized, and Alt+Enter makes it
// fullscreen and back, and the TV is fitted to it.
//
// Moving the mouse shows the control strip along the bottom of the window, and
// the pointer; both go 2.5 s after it stops, unless it rests on the strip. The
// strip pauses and resumes, resets, takes the power off, turns the volume down
// and up and opens the Debugger.
// Its Reset runs on, where the Debugger's pauses. A button that can't act is dim,
// and pointing at it says why. Tab shows the strip too, and moves keyboard focus
// through it, which holds it open until Esc.
//
// - and =, or the numpad's - and +, turn the volume down and up, and the TV shows
// it for a second. In the Debugger the window's title shows it instead. The TV has
// sounds of its own, at the same volume: quiet static on channel 3, and a click as
// the power goes on or off.
//
// The strip's Display button opens the Display settings over it: the presets, a
// slider for each effect, the picture's shape and frame, fullscreen, reduced
// motion and the TV's sounds, each heard or seen at once. Tab moves through them, and Left
// and Right move the focused slider. The strip still works while they are open, so
// the game can be paused to tune it on a still picture. Esc, or a click on the TV,
// shuts them.
//
// The Display settings, the volume and the ROM folder are kept between runs, in
// kablaam/settings.json in the user's configuration folder (%AppData% on Windows).
// They are saved as the window closes, if any has changed. Deleting the file brings
// the defaults back. -shot, -record and -play neither read nor write it, so they
// start from the defaults.
//
// Ctrl+O, or either Choose a ROM button, opens the ROM browser: a sheet that
// lists a folder's ROMs, and says which run here and why the others don't. It
// starts in the folder of the ROM on the command line, or else the last one it was
// in, or the one kablaam was run from if there is none. The arrows move, Enter or a
// double-click powers a ROM on or opens a folder, typing filters the list, and Esc
// clears the filter, then closes. On a
// gamepad, A or Start opens it from the idle TV, the D-pad moves, A chooses and
// B goes back. A running game is held while it is open.
//
// A ROM dropped on the window powers on too, in place of any there already. A
// file that can't run changes nothing, and a plate over the picture says why.
//
// F1 lifts the TV away from the plain picture, and slides the Debugger's trays open
// around it, and shut again; with reduced motion one fades into the other. The
// CPU's tray is on the left, the PPU's on the right, and the control row and
// video memory below. The window stays the size it is, and the picture eases
// to the scale that fits between them. In a short window the PPU's tray leaves
// out its last panels, and a window too small for the trays shows it all
// shrunk to fit. Opened with no ROM, it has the prompt to choose one, and that ROM
// halts before its first instruction. The CPU's tray shows the registers, the Disassembly
// panel, the code around PC, where clicking a line's gutter sets or clears
// a breakpoint, and the Breakpoints list, where clicking one clears it. Each
// side tray's last line explains whatever the mouse is over, the bottom
// tray's controls included; right-click pins that, and Esc unpins it.
//
// The bottom tray's control row runs, pauses and steps the Console, and
// runs it to the Frame typed in its field. Its keys work with the trays
// shut too: F5 pauses and resumes, F10 steps an instruction, F11 a Scanline
// and F12 a Frame. A step's key, or its button with the mouse, repeats the
// step while it is held. Under the control row are three tabs, Video, Audio and
// Input, beside the state message and the picture caption. Video, open at
// first, has the nametables and the pattern tables in a palette picked under
// them. The caption names the picture's scale; its # button cycles a
// grid over the picture: off, tiles, pixels, tiles and pixels. When the CPU
// hits an opcode it doesn't run, the message says so, and Reset starts the
// Console again.
//
// In the Debugger, Tab and Shift+Tab move keyboard focus through every
// control, and Enter or Space presses the focused one. With nothing
// focused, Enter runs while paused.
//
// Down the picture's left edge, the raster ruler marks the Scanline the PPU
// is on, with vblank's Scanlines below the picture, and ticks where the NMI
// went high, where a breakpoint stopped it, where the CPU wrote a PPU
// register and where the sprite 0 hit flag was set.
//
// The Debugger's Audio tab, under the control row, has a row for each of the
// APU's channels: its registers, what they mean, and a trace of its level over
// the latest Frame. Clicking a channel's name mutes it, or lets it be heard
// again. It changes only what is heard, not what the Console plays.
//
// With -record, it plays as usual and records the run as a Replay
// (docs/agents/game-acceptance-checks.md):
//
//	go run ./cmd/kablaam -record testdata/replays/SuperMarioBros.replay $KABLAAM_GAMES/SuperMarioBros.nes
//
// The run starts from power-on, and the file is written when the recording
// stops, with the ROM's headerless SHA-256 in its header: F7 stops it, or
// closing the window. A recording started from the Debugger's Input tab is
// written on closing too. Each change of port 1's buttons is recorded at its
// Frame. F6 marks a checklist item, as checkpoints cp1, cp2 and so on, and
// the last Frame is always a checkpoint, named final. While recording, the
// window's title adds REC and how many checkpoints are marked, and each
// checkpoint prints a line such as "checkpoint cp1 at Frame 812" to stderr,
// final included. While recording, the pause and step keys do nothing and F1
// keeps the Debugger shut, since a Replay can't reproduce them. Power cycles
// and resets aren't recorded yet. Rename the labels in the file afterwards if
// you like.
//
// The Debugger's Input tab can do both without the flags. Its Replay row has
// Record, Play and Stop and a field naming the Replay file, relative to where
// kablaam was run. Record and Play restart the Console from power-on. Record
// won't overwrite a file that exists, Play refuses one that doesn't read as a
// Replay or pins another ROM, and a button that can't act is dim and says why.
// Record shuts the trays, as -record does, so F7 stops it and writes the file;
// during playback, Stop ends it.
//
// With -play, it plays a Replay back from power-on instead:
//
//	go run ./cmd/kablaam -play testdata/replays/SuperMarioBros.replay $KABLAAM_GAMES/SuperMarioBros.nes
//
// It refuses, saying why, a Replay recorded on another ROM (its header pins
// the ROM's headerless SHA-256). While the Replay plays, the keyboard and
// gamepads are ignored, but F1 opens the Debugger and the pause and step keys
// work, so the Replay can be watched step by step: its presses still apply
// once per Frame, as each Frame begins. The Debugger's Reset is dimmed, since
// a Replay can't reproduce it. When the Replay's last event is reached, the
// game pauses on that Frame, and the keyboard and gamepads work again: F5
// resumes, to take over from there, and the step keys step. Checkpoints are
// not judged here; the test harness does that.
//
// With -tone, it plays no ROM but a 440 Hz test tone, through the same audio
// pipeline the Console's audio uses, at 60 Frames a second (milestone 8):
//
//	go run ./cmd/kablaam -tone
//
// The window's title shows the buffer's fill in Frames and the count of
// underruns. Close the window to stop.
//
// With -version, it prints its version, which the window's title also shows while
// no ROM is in: "dev", or in a release (cmd/release) the one it was built as.
//
// A release has no console window of its own, but still prints to the terminal it
// was started from, or wherever its output is redirected. cmd and PowerShell don't
// wait for such a program, so what it prints can come after their next prompt.
// For the same reason Ctrl+C there doesn't end it, but closing that terminal does.
//
// With -shot, it saves a screenshot instead and exits:
//
//	go run ./cmd/kablaam -shot out.png -frames 90 -debugger path/to/game.nes
//
// It runs the ROM to the start of Frame -frames (60 if not given), pauses
// there, and saves the window's contents as a PNG: the Console view, with any
// error over it, or with -debugger the Debugger view, its trays all the way
// open, but not the window's frame, and not PAUSED. It counts Frames, not
// seconds, so the same command gives the same picture each time, and it runs
// them as fast as it can rather than at 60 a second. The window opens without
// taking focus. The flags go before the ROM. With no ROM it saves the idle TV,
// with the snow Frame -frames would have.
//
// -display sets how the Console view looks, for the screenshot only:
//
//	go run ./cmd/kablaam -shot out.png -display heavy,curve=20,frame=none path/to/game.nes
//
// It takes any of these, with commas between, each applied in turn to the
// defaults: a preset (light, medium or heavy; medium is the default); a slider
// from 0 to 100 (effects, curve, scanlines, glow, shimmer, phosphor, glass, room
// or overscan); shape=fill or shape=nes; frame=tv or frame=none; and motion=full
// or motion=reduced. effects=0 turns every effect off. -paused shows PAUSED on
// the TV, -volume the volume from 0 to 100, as when it has just changed, -strip
// the control strip, and -settings the strip with the Display settings popup open
// over it. None goes with -debugger, whose picture is always plain, but -display
// and -paused do where -slide shows the TV on its way out.
//
// -browse opens the ROM browser at a folder, with -filter typed into its filter
// and Down pressed -down times:
//
//	go run ./cmd/kablaam -shot out.png -browse path/to/roms -filter mario -down 1
//
// It goes with -debugger too, but not with -strip, -settings or -tab.
//
// -drop drops a file on the window once the game has reached Frame -frames, to
// show the plate that says why it wasn't loaded:
//
//	go run ./cmd/kablaam -shot out.png -drop notes.txt path/to/game.nes
//
// It goes with -debugger too, but not with -browse, and it is an error for the
// file to be a ROM that runs.
//
// More flags set up the Debugger for the screenshot, and trim it:
//
//	go run ./cmd/kablaam -shot out.png -frames 9 -debugger -grid tiles -tab 3 \
//		-break C000 -crop 0,0,300,200 -scale 2 path/to/game.nes
//
// -grid turns on the grid over the picture, as # does: off, tiles, pixels or
// both. It needs -debugger, since the grid shows only with the trays open.
// -audio opens the bottom tray's Audio tab and -input its Input tab, one or the
// other; both need -debugger.
// -break sets a breakpoint at a hex address, with or without a $ or 0x, and
// can be given more than once; a breakpoint that stops the run before Frame
// -frames is what the screenshot shows. -size lays the screenshot out for a
// window of WxH pixels, in place of 1568x994, the size it opens at; one
// too small for the trays is saved at the size they need, before the window
// would shrink it. -crop keeps only the rectangle
// x,y,w,h of the window, in its own pixels, and -scale then enlarges that n
// times, each pixel an n x n block. -tab presses Tab that many times once
// the trays are open, or in the strip or the Display settings, to show the focus
// outline; it needs -debugger, -strip or -settings. -slide stops the way from the TV
// to the Debugger that many ticks into its 24, from 1 to 23, or into the 6 of
// -display motion=reduced, from 1 to 5; shutting shows the same frames backwards.
// It needs -debugger, and can't go with -tab or -browse. -halted halts the ROM
// before its first instruction, as the first one chosen with the Debugger open
// does; it needs -debugger, and can't go with -frames or -break.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/audio"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
	"github.com/seanscott00/kablaam-emu/internal/replay"
)

const usage = "usage: kablaam [rom.nes]\n" +
	"       kablaam -version\n" +
	"       kablaam -tone\n" +
	"       kablaam -record out.replay <rom.nes>\n" +
	"       kablaam -play in.replay <rom.nes>\n" +
	"       kablaam -shot out.png [-frames n] [-debugger [-grid off|tiles|pixels|both] [-audio|-input] [-halted] [-tab n|-slide n]]\n" +
	"                    [-display settings] [-paused] [-volume n] [-strip|-settings [-tab n]] [-browse folder [-filter text] [-down n]] [-drop file]\n" +
	"                    [-break addr]... [-size WxH] [-crop x,y,w,h] [-scale n] [rom.nes]"

// version is the release this is. cmd/release sets it with the linker.
var version = "dev"

// options is what the command line asks for.
type options struct {
	rom         string          // the ROM to play; "" opens on the idle TV
	record      string          // the Replay file to record the run to, written when the window closes; "" doesn't record
	play        string          // the Replay file to play back from power-on; "" plays live
	shot        string          // the PNG to save the screenshot to; "" plays the ROM instead
	frames      uint64          // the Frame the screenshot is taken at the start of
	debugger    bool            // whether the screenshot shows the Debugger's trays
	grid        debugger.Grid   // the grid over the picture in the screenshot
	breakpoints []uint16        // the PCs to set breakpoints at before the screenshot's run
	size        image.Point     // the window size the screenshot is laid out for; zero for the usual one
	crop        image.Rectangle // the part of the window the screenshot keeps; empty keeps it all
	scale       int             // how many times the screenshot is enlarged
	inputTab    bool            // whether to open the Debugger's Input tab for the screenshot
	audioTab    bool            // whether to open its Audio tab instead
	strip       bool            // whether the screenshot shows the Console view's control strip
	slide       int             // the tick of the case opening the screenshot stops at; 0 opens it all the way
	halted      bool            // whether the screenshot's ROM halts at power-on
	settings    bool            // whether the screenshot shows the Display settings popup, with the strip under it
	tabs        int             // how many times to press Tab in the Debugger, the strip or the popup before the screenshot
	display     tv.Settings     // how the Console view looks in the screenshot
	paused      bool            // whether the screenshot shows PAUSED on the TV
	volume      *int            // the volume the screenshot shows on the TV; nil for none
	browse      string          // the folder the screenshot's ROM browser is open at; "" leaves it shut
	filter      string          // what is typed into its filter
	down        int             // how many times to press Down in it
	drop        string          // the file the screenshot has dropped on the window; "" for none
	tone        bool            // play the audio test tone instead of a ROM
	version     bool            // print the version instead of opening a window
}

// grids are -grid's values.
var grids = map[string]debugger.Grid{
	"off":    debugger.GridOff,
	"tiles":  debugger.GridTiles,
	"pixels": debugger.GridPixels,
	"both":   debugger.GridTilesAndPixels,
}

// parseArgs reads the command line's arguments, without the program name.
func parseArgs(args []string) (options, error) {
	o := options{display: tv.Default()}
	fs := flag.NewFlagSet("kablaam", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error and usage itself
	fs.StringVar(&o.record, "record", "", "record the run to this Replay file, written when the window closes")
	fs.StringVar(&o.play, "play", "", "play back this Replay file from power-on")
	fs.StringVar(&o.shot, "shot", "", "save a screenshot to this PNG and exit")
	fs.Uint64Var(&o.frames, "frames", 60, "take the screenshot at the start of this Frame")
	fs.BoolVar(&o.debugger, "debugger", false, "open the Debugger's trays for the screenshot")
	fs.Func("grid", "the grid over the picture: off, tiles, pixels or both", func(s string) error {
		g, ok := grids[s]
		if !ok {
			return fmt.Errorf("want off, tiles, pixels or both, not %q", s)
		}
		o.grid = g
		return nil
	})
	fs.Func("break", "set a breakpoint at this hex address; repeatable", func(s string) error {
		pc, err := parseAddr(s)
		if err != nil {
			return err
		}
		o.breakpoints = append(o.breakpoints, pc)
		return nil
	})
	fs.Func("size", "lay the screenshot out for a window this size: WxH", func(s string) (err error) {
		o.size, err = parseSize(s)
		return err
	})
	fs.Func("crop", "keep only this rectangle of the window: x,y,w,h", func(s string) (err error) {
		o.crop, err = parseCrop(s)
		return err
	})
	fs.Func("display", "how the Console view looks: a preset, settings such as curve=20, or both", func(s string) (err error) {
		o.display, err = parseDisplay(s)
		return err
	})
	fs.StringVar(&o.browse, "browse", "", "open the ROM browser at this folder for the screenshot")
	fs.StringVar(&o.filter, "filter", "", "type this into the ROM browser's filter")
	fs.IntVar(&o.down, "down", 0, "press Down this many times in the ROM browser")
	fs.StringVar(&o.drop, "drop", "", "drop this file on the window for the screenshot, to show why it isn't loaded")
	fs.BoolVar(&o.paused, "paused", false, "show PAUSED on the TV, which a screenshot leaves out")
	fs.Func("volume", "show the TV as the volume changes to this, from 0 to 100", func(s string) error {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 || v > audio.MaxVolume {
			return fmt.Errorf("want a volume from 0 to %d, not %q", audio.MaxVolume, s)
		}
		o.volume = &v
		return nil
	})
	fs.BoolVar(&o.strip, "strip", false, "show the Console view's control strip, which a screenshot leaves out")
	fs.BoolVar(&o.settings, "settings", false, "open the Display settings popup, over the control strip")
	fs.IntVar(&o.scale, "scale", 1, "enlarge the screenshot this many times")
	fs.BoolVar(&o.inputTab, "input", false, "open the Debugger's Input tab, in the bottom tray")
	fs.BoolVar(&o.audioTab, "audio", false, "open the Debugger's Audio tab, in the bottom tray")
	fs.BoolVar(&o.tone, "tone", false, "play a 440 Hz test tone through the audio pipeline, with no ROM")
	fs.BoolVar(&o.version, "version", false, "print the version and exit")
	fs.IntVar(&o.slide, "slide", 0, "stop this many ticks into the case opening from the TV to the Debugger")
	fs.BoolVar(&o.halted, "halted", false, "halt the ROM at power-on, as the first one chosen in the Debugger does")
	fs.IntVar(&o.tabs, "tab", 0, "press Tab this many times in the Debugger, the control strip or the Display settings, to show the focus outline")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if o.version && (fs.NFlag() != 1 || fs.NArg() != 0) {
		return options{}, errors.New("-version prints the version and exits, and can't go with a ROM or another flag")
	}
	if o.tone {
		if fs.NArg() != 0 || o.shot != "" || o.record != "" || o.play != "" {
			return options{}, errors.New("-tone plays a test tone with no ROM, and can't go with a ROM, -shot, -record or -play")
		}
	} else {
		if fs.NArg() > 1 {
			return options{}, errors.New("want one ROM at most, after any flags")
		}
		o.rom = fs.Arg(0)
	}
	var err error
	fs.Visit(func(f *flag.Flag) {
		switch {
		case err != nil:
		case f.Name == "play" && o.play == "":
			err = errors.New("-play needs a Replay file to play")
		case f.Name == "play" && (o.shot != "" || o.record != ""):
			err = errors.New("-play can't go with -shot or -record: a screenshot exits before anyone watches, and a recording can't also play one")
		case f.Name == "record" && o.shot != "":
			err = errors.New("-record can't go with -shot: a screenshot exits before anyone plays")
		case f.Name == "record" && o.record == "":
			err = errors.New("-record needs a file to write the Replay to")
		case o.shot == "" && !slices.Contains([]string{"shot", "record", "play", "tone", "version"}, f.Name):
			err = fmt.Errorf("-%s needs -shot", f.Name)
		case o.rom == "" && slices.Contains([]string{"record", "play", "break", "paused", "halted"}, f.Name):
			err = fmt.Errorf("-%s needs a ROM", f.Name)
		case f.Name == "grid" && !o.debugger:
			err = errors.New("-grid needs -debugger: the grid shows only with the trays open")
		case f.Name == "input" && !o.debugger:
			err = errors.New("-input needs -debugger: the Input tab is in the Debugger's bottom tray")
		case f.Name == "audio" && !o.debugger:
			err = errors.New("-audio needs -debugger: the Audio tab is in the Debugger's bottom tray")
		case f.Name == "audio" && o.inputTab:
			err = errors.New("-audio can't go with -input: the bottom tray shows one tab at a time")
		case f.Name == "display" && o.debugger && o.slide == 0:
			err = errors.New("-display can't go with -debugger, but for -slide: the Debugger view's picture is always plain")
		case f.Name == "paused" && o.debugger && o.slide == 0:
			err = errors.New("-paused can't go with -debugger, but for -slide: the control row says it is paused, and the TV isn't there")
		case f.Name == "volume" && o.debugger:
			err = errors.New("-volume can't go with -debugger: the TV shows it, and isn't there")
		case f.Name == "strip" && o.debugger:
			err = errors.New("-strip can't go with -debugger: the control strip is in the Console view")
		case f.Name == "settings" && o.debugger:
			err = errors.New("-settings can't go with -debugger: the Display settings are for the Console view")
		case f.Name == "browse" && o.browse == "":
			err = errors.New("-browse needs a folder to open the ROM browser at")
		case f.Name == "drop" && o.drop == "":
			err = errors.New("-drop needs a file to drop on the window")
		case f.Name == "drop" && o.browse != "":
			err = errors.New("-drop can't go with -browse: dropping a file shuts the ROM browser")
		case (f.Name == "filter" || f.Name == "down") && o.browse == "":
			err = fmt.Errorf("-%s needs -browse: it is for the ROM browser's list", f.Name)
		case (f.Name == "strip" || f.Name == "settings" || f.Name == "tab") && o.browse != "":
			err = fmt.Errorf("-%s can't go with -browse: the ROM browser takes the strip's place, and all the keys", f.Name)
		case f.Name == "slide" && !o.debugger:
			err = errors.New("-slide needs -debugger: it stops the case opening part way")
		case f.Name == "slide" && (o.tabs != 0 || o.browse != ""):
			err = errors.New("-slide can't go with -tab or -browse: they wait for the trays to open")
		case f.Name == "slide" && (o.slide < 1 || o.slide > frontend.MaxSlide(o.display.ReduceMotion)):
			err = fmt.Errorf("-slide must be from 1 to %d", frontend.MaxSlide(o.display.ReduceMotion))
		case f.Name == "halted" && !o.debugger:
			err = errors.New("-halted needs -debugger: only a ROM chosen there halts at power-on")
		case (f.Name == "frames" || f.Name == "break") && o.halted:
			err = fmt.Errorf("-%s can't go with -halted: the ROM doesn't run", f.Name)
		case f.Name == "tab" && !o.debugger && !o.strip && !o.settings:
			err = errors.New("-tab needs -debugger, -strip or -settings: it focuses their controls")
		}
	})
	if err != nil {
		return options{}, err
	}
	if o.frames == 0 {
		return options{}, errors.New("-frames must be 1 or more: Frame 0 never starts")
	}
	if o.scale < 1 {
		return options{}, errors.New("-scale must be 1 or more")
	}
	if o.down < 0 {
		return options{}, errors.New("-down must be 0 or more")
	}
	if o.tabs < 0 {
		return options{}, errors.New("-tab must be 0 or more")
	}
	return o, nil
}

// parseAddr reads a 16-bit address in hex, with or without a $ or 0x in
// front: C000, $C000 or 0xC000.
func parseAddr(s string) (uint16, error) {
	digits := s
	if rest, ok := strings.CutPrefix(s, "$"); ok {
		digits = rest
	} else if rest, ok := strings.CutPrefix(strings.ToLower(s), "0x"); ok {
		digits = rest
	}
	pc, err := strconv.ParseUint(digits, 16, 16)
	if err != nil {
		return 0, fmt.Errorf("want a hex address from 0000 to FFFF, not %q", s)
	}
	return uint16(pc), nil
}

// maxShotSize is the widest and highest -size goes, a little past a 4K
// screen, so that a slip of the keyboard doesn't ask for a vast picture.
const maxShotSize = 4096

// parseSize reads a window size written WxH, from the smallest the window can
// be to maxShotSize each way.
func parseSize(s string) (image.Point, error) {
	ws, hs, _ := strings.Cut(s, "x")
	w, errW := strconv.Atoi(ws)
	h, errH := strconv.Atoi(hs)
	minWidth, minHeight := frontend.MinSize()
	if errW != nil || errH != nil || w < minWidth || h < minHeight || w > maxShotSize || h > maxShotSize {
		return image.Point{}, fmt.Errorf("want WxH from %dx%d to %dx%d, not %q", minWidth, minHeight, maxShotSize, maxShotSize, s)
	}
	return image.Pt(w, h), nil
}

// parseCrop reads a rectangle written x,y,w,h: its top-left corner, then
// its width and height, at least 1 each.
func parseCrop(s string) (image.Rectangle, error) {
	fields := strings.Split(s, ",")
	if len(fields) != 4 {
		return image.Rectangle{}, fmt.Errorf("want x,y,w,h, not %q", s)
	}
	var n [4]int
	for i, f := range fields {
		v, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil {
			return image.Rectangle{}, fmt.Errorf("want x,y,w,h as whole numbers, not %q", s)
		}
		n[i] = v
	}
	x, y, w, h := n[0], n[1], n[2], n[3]
	if x < 0 || y < 0 || w < 1 || h < 1 {
		return image.Rectangle{}, fmt.Errorf("want x and y 0 or more, w and h 1 or more, not %q", s)
	}
	return image.Rect(x, y, x+w, y+h), nil
}

func main() {
	attachTerminal()
	o, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if o.version {
		fmt.Println("kablaam", version)
		return
	}
	if o.tone {
		if err := playTone(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	var rom []byte
	if o.rom != "" {
		if rom, err = os.ReadFile(o.rom); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := run(o, rom); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// recordRun plays game in the window, recording it, and writes the Replay to
// o.record when the recording stops: with F7, the Input tab's Stop, or the
// window closing. The file is only written, or an old one replaced, when there
// is a whole Replay to put in it.
func recordRun(o options, game *frontend.Game) error {
	if err := game.StartRecording(o.record); err != nil {
		return err
	}
	return runWindow(game)
}

// runWindow plays game in the window. A recording still going when the window
// closes, one started from the Input tab too, is written then, even when an
// error closed it, such as the audio device failing.
func runWindow(game *frontend.Game) error {
	err := runWithSound(game)
	if game.Recording() { // otherwise F7 or Stop wrote it already
		err = errors.Join(err, game.StopRecording())
	}
	return err
}

// runWithSound runs game in the window until it closes, with its sound on the
// audio device. If the player can't be made, that is reported and the game runs
// silent. Ebitengine opens the device itself only once the window runs: with no
// device it plays to nowhere, and any other failure ends RunGame with its error.
func runWithSound(game *frontend.Game) error {
	pipeline := audio.NewPipeline()
	out, err := audio.NewOutput(pipeline)
	if err != nil {
		fmt.Fprintln(os.Stderr, "no sound: open the audio device:", err)
		return ebiten.RunGame(game)
	}
	defer out.Close()
	game.PlaySound(pipeline)
	return ebiten.RunGame(game)
}

// playRun plays the Replay in o.play on game, in the window. It refuses, and
// says why, a Replay that doesn't parse or was recorded on another ROM, before
// opening the window.
func playRun(o options, rom []byte, game *frontend.Game) error {
	hash, err := replay.HeaderlessSHA256(rom)
	if err != nil {
		return fmt.Errorf("play: hash the ROM: %w", err)
	}
	f, err := os.Open(o.play)
	if err != nil {
		return err
	}
	defer f.Close()
	r, err := replay.Parse(f)
	if err != nil {
		return fmt.Errorf("play: %s: %w", o.play, err)
	}
	if err := game.Play(filepath.Base(o.play), hash, r); err != nil {
		return err
	}
	return runWithSound(game)
}

// openWindow sets up the window: resizable, and as large as the Debugger needs
// where the screen has room. After that its size is the player's to change
// (ADR 0008).
func openWindow() {
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	minWidth, minHeight := frontend.MinSize()
	ebiten.SetWindowSizeLimits(minWidth, minHeight, -1, -1)
	if m := ebiten.Monitor(); m != nil {
		ebiten.SetWindowSize(frontend.StartSize(m.Size()))
	}
}

// newGame is the Game o asks for, with rom unless o has none. One only to be
// played powers on as a TV shows it. A Replay counts Frames from the first tick
// and a screenshot from the first Frame, so those have the power on already.
func newGame(o options, rom []byte) *frontend.Game {
	if o.rom == "" {
		return frontend.NewIdleGame()
	}
	folder, name := filepath.Dir(o.rom), filepath.Base(o.rom)
	if o.shot == "" && o.play == "" && o.record == "" {
		game := frontend.NewIdleGame()
		game.ROMFolder = folder
		game.Launch(name, rom)
		return game
	}
	game := frontend.NewGame(rom)
	game.ROMFolder = folder
	game.SetTitle(frontend.Title(name))
	return game
}

// run opens the window and plays rom, or takes the screenshot o asks for. With
// no ROM in o, both have the idle TV.
func run(o options, rom []byte) error {
	game := newGame(o, rom)
	game.Version = version
	if o.shot == "" {
		openWindow()
		switch {
		case o.play != "":
			return playRun(o, rom, game)
		case o.record != "":
			return recordRun(o, game)
		}
		configDir, err := os.UserConfigDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "the settings won't be kept:", err)
		}
		return withSettings(settingsPath(o, configDir), game, os.Stderr, func() error { return runWindow(game) })
	}

	game.Display = o.display
	// The PNG goes to memory first, so the file is only written, or an old
	// one replaced, once there is a screenshot to put in it.
	var buf bytes.Buffer
	shot := &frontend.Shot{
		Game:        game,
		Frame:       o.frames,
		Debugger:    o.debugger,
		Slide:       o.slide,
		Halted:      o.halted,
		Grid:        o.grid,
		Breakpoints: o.breakpoints,
		Size:        o.size,
		Crop:        o.crop,
		Scale:       o.scale,
		InputTab:    o.inputTab,
		AudioTab:    o.audioTab,
		Strip:       o.strip,
		Settings:    o.settings,
		Tabs:        o.tabs,
		Paused:      o.paused,
		Volume:      o.volume,
		Out:         &buf,

		Browse:       o.browse,
		BrowseFilter: o.filter,
		BrowseDown:   o.down,
	}
	if o.drop != "" {
		shot.Drop = droppedFile{o.drop}
	}
	// The Shot counts ticks, not seconds, so it needn't wait for the clock:
	// one tick per drawn frame, with no vsync, runs as fast as it can.
	ebiten.SetVsyncEnabled(false)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGameWithOptions(shot, &ebiten.RunGameOptions{InitUnfocused: true}); err != nil {
		return err
	}
	if buf.Len() == 0 {
		return errors.New("window closed before the screenshot was taken")
	}
	return os.WriteFile(o.shot, buf.Bytes(), 0o644)
}
