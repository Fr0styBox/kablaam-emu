package main

import (
	"image"
	"reflect"
	"testing"

	"github.com/seanscott00/kablaam-emu/debugger"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// reduced is s with reduced motion.
func reduced(s tv.Settings) tv.Settings {
	s.ReduceMotion = true
	return s
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{"ROM only plays it", []string{"game.nes"}, options{rom: "game.nes", frames: 60, scale: 1}, false},
		{"shot at the default Frame", []string{"-shot", "out.png", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, scale: 1}, false},
		{"shot with every flag", []string{"-shot", "out.png", "-frames", "90", "-debugger", "-grid", "both",
			"-break", "C000", "-break", "$8002", "-break", "0xfffa", "-crop", "10,20,30,40", "-scale", "4", "-tab", "3", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 90, debugger: true, grid: debugger.GridTilesAndPixels,
				breakpoints: []uint16{0xC000, 0x8002, 0xFFFA}, crop: image.Rect(10, 20, 40, 60), scale: 4, tabs: 3}, false},
		{"grid off", []string{"-shot", "out.png", "-debugger", "-grid", "off", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, grid: debugger.GridOff, scale: 1}, false},
		{"grid tiles", []string{"-shot", "out.png", "-debugger", "-grid", "tiles", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, grid: debugger.GridTiles, scale: 1}, false},
		{"grid pixels", []string{"-shot", "out.png", "-debugger", "-grid", "pixels", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, grid: debugger.GridPixels, scale: 1}, false},
		{"record to a file", []string{"-record", "testdata/replays/smb.replay", "game.nes"},
			options{rom: "game.nes", record: "testdata/replays/smb.replay", frames: 60, scale: 1}, false},
		{"record with shot, which exits before anyone plays", []string{"-record", "a.replay", "-shot", "out.png", "game.nes"}, options{}, true},
		{"record with no path", []string{"-record", "", "game.nes"}, options{}, true},
		{"play a Replay", []string{"-play", "smb.replay", "game.nes"},
			options{rom: "game.nes", play: "smb.replay", frames: 60, scale: 1}, false},
		{"play with shot, which exits before the Replay is judged by eye", []string{"-play", "a.replay", "-shot", "out.png", "game.nes"}, options{}, true},
		{"play with record, which can't do both", []string{"-play", "a.replay", "-record", "b.replay", "game.nes"}, options{}, true},
		{"play with no path", []string{"-play", "", "game.nes"}, options{}, true},
		{"tone needs no ROM", []string{"-tone"}, options{tone: true, frames: 60, scale: 1}, false},
		{"version", []string{"-version"}, options{version: true, frames: 60, scale: 1}, false},
		{"version with a ROM, which it doesn't play", []string{"-version", "game.nes"}, options{}, true},
		{"version with shot", []string{"-version", "-shot", "out.png"}, options{}, true},
		{"tone with a ROM, which it doesn't play", []string{"-tone", "game.nes"}, options{}, true},
		{"tone with shot", []string{"-tone", "-shot", "out.png"}, options{}, true},
		{"tone with record", []string{"-tone", "-record", "a.replay"}, options{}, true},
		{"no ROM opens on the idle TV", nil, options{frames: 60, scale: 1}, false},
		{"shot of the idle TV", []string{"-shot", "out.png", "-frames", "9"}, options{shot: "out.png", frames: 9, scale: 1}, false},
		{"shot of the Debugger with no ROM", []string{"-shot", "out.png", "-debugger"},
			options{shot: "out.png", frames: 60, debugger: true, scale: 1}, false},
		{"record with no ROM to record", []string{"-record", "a.replay"}, options{}, true},
		{"play with no ROM to play", []string{"-play", "a.replay"}, options{}, true},
		{"break with no ROM to stop", []string{"-shot", "out.png", "-break", "C000"}, options{}, true},
		{"paused with no ROM to pause", []string{"-shot", "out.png", "-paused"}, options{}, true},
		{"two ROMs", []string{"a.nes", "b.nes"}, options{}, true},
		{"flag after the ROM", []string{"game.nes", "-shot", "out.png"}, options{}, true},
		{"unknown flag", []string{"-fast", "game.nes"}, options{}, true},
		{"Frame 0, which never starts", []string{"-shot", "out.png", "-frames", "0", "game.nes"}, options{}, true},
		{"frames not a number", []string{"-shot", "out.png", "-frames", "ninety", "game.nes"}, options{}, true},
		{"frames without shot", []string{"-frames", "90", "game.nes"}, options{}, true},
		{"debugger without shot", []string{"-debugger", "game.nes"}, options{}, true},
		{"grid without shot", []string{"-grid", "tiles", "game.nes"}, options{}, true},
		{"grid without debugger, which it draws only in", []string{"-shot", "out.png", "-grid", "tiles", "game.nes"}, options{}, true},
		{"grid unknown", []string{"-shot", "out.png", "-debugger", "-grid", "dots", "game.nes"}, options{}, true},
		{"break without shot", []string{"-break", "C000", "game.nes"}, options{}, true},
		{"break not hex", []string{"-shot", "out.png", "-break", "C0G0", "game.nes"}, options{}, true},
		{"break past $FFFF", []string{"-shot", "out.png", "-break", "10000", "game.nes"}, options{}, true},
		{"break empty", []string{"-shot", "out.png", "-break", "$", "game.nes"}, options{}, true},
		{"break with two prefixes", []string{"-shot", "out.png", "-break", "0x$C000", "game.nes"}, options{}, true},
		{"crop without shot", []string{"-crop", "0,0,8,8", "game.nes"}, options{}, true},
		{"crop with 3 numbers", []string{"-shot", "out.png", "-crop", "0,0,8", "game.nes"}, options{}, true},
		{"crop not numbers", []string{"-shot", "out.png", "-crop", "a,b,c,d", "game.nes"}, options{}, true},
		{"crop negative x", []string{"-shot", "out.png", "-crop", "-1,0,8,8", "game.nes"}, options{}, true},
		{"crop 0 wide", []string{"-shot", "out.png", "-crop", "0,0,0,8", "game.nes"}, options{}, true},
		{"crop 0 high", []string{"-shot", "out.png", "-crop", "0,0,8,0", "game.nes"}, options{}, true},
		{"size of the window", []string{"-shot", "out.png", "-size", "1920x1080", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, size: image.Pt(1920, 1080), scale: 1}, false},
		{"size without shot", []string{"-size", "1920x1080", "game.nes"}, options{}, true},
		{"size with one number", []string{"-shot", "out.png", "-size", "1920", "game.nes"}, options{}, true},
		{"size not numbers", []string{"-shot", "out.png", "-size", "axb", "game.nes"}, options{}, true},
		{"size 0 high", []string{"-shot", "out.png", "-size", "1920x0", "game.nes"}, options{}, true},
		{"size with more after it", []string{"-shot", "out.png", "-size", "8x8x8", "game.nes"}, options{}, true},
		{"size too large for a texture", []string{"-shot", "out.png", "-size", "9000x1080", "game.nes"}, options{}, true},
		{"scale without shot", []string{"-scale", "2", "game.nes"}, options{}, true},
		{"scale 0", []string{"-shot", "out.png", "-scale", "0", "game.nes"}, options{}, true},
		{"input opens the Input tab", []string{"-shot", "out.png", "-debugger", "-input", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, inputTab: true, scale: 1}, false},
		{"audio opens the Audio tab", []string{"-shot", "out.png", "-debugger", "-audio", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, audioTab: true, scale: 1}, false},
		{"audio without debugger, whose bottom tray it opens a tab of", []string{"-shot", "out.png", "-audio", "game.nes"}, options{}, true},
		{"audio with input, two tabs at once", []string{"-shot", "out.png", "-debugger", "-audio", "-input", "game.nes"}, options{}, true},
		{"audio without shot", []string{"-audio", "game.nes"}, options{}, true},
		{"input without debugger, whose bottom tray it opens a tab of", []string{"-shot", "out.png", "-input", "game.nes"}, options{}, true},
		{"tab without debugger or strip, whose controls it focuses", []string{"-shot", "out.png", "-tab", "2", "game.nes"}, options{}, true},
		{"strip shows the control strip, with Tab in it", []string{"-shot", "out.png", "-strip", "-tab", "2"},
			options{shot: "out.png", frames: 60, scale: 1, strip: true, tabs: 2}, false},
		{"settings opens the Display settings, with Tab in them", []string{"-shot", "out.png", "-settings", "-tab", "2"},
			options{shot: "out.png", frames: 60, scale: 1, settings: true, tabs: 2}, false},
		{"settings without shot", []string{"-settings", "game.nes"}, options{}, true},
		{"settings with debugger, whose view has none", []string{"-shot", "out.png", "-debugger", "-settings", "game.nes"}, options{}, true},
		{"settings with browse, which hides them", []string{"-shot", "out.png", "-settings", "-browse", "roms"}, options{}, true},
		{"strip without shot", []string{"-strip", "game.nes"}, options{}, true},
		{"strip with debugger, whose view has none", []string{"-shot", "out.png", "-debugger", "-strip", "game.nes"}, options{}, true},
		{"display sets how the Console view looks", []string{"-shot", "out.png", "-display", "heavy,curve=20,frame=none", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, scale: 1, display: tv.Settings{
				Effects: 100, Curve: 20, Scanlines: 85, Glow: 90, Shimmer: 70, Phosphor: 60, Glass: 90,
				RoomLight: 70, Overscan: 25, Frame: tv.FrameNone}}, false},
		{"display without shot", []string{"-display", "heavy", "game.nes"}, options{}, true},
		{"display with debugger, which is always plain", []string{"-shot", "out.png", "-debugger", "-display", "heavy", "game.nes"}, options{}, true},
		{"display unknown", []string{"-shot", "out.png", "-display", "bright", "game.nes"}, options{}, true},
		{"paused shows PAUSED", []string{"-shot", "out.png", "-paused", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, scale: 1, paused: true}, false},
		{"paused without shot", []string{"-paused", "game.nes"}, options{}, true},
		{"paused with debugger, whose control row says it", []string{"-shot", "out.png", "-debugger", "-paused", "game.nes"}, options{}, true},
		{"volume shows the volume, with no ROM too", []string{"-shot", "out.png", "-strip", "-volume", "0"},
			options{shot: "out.png", frames: 60, scale: 1, strip: true, volume: new(0)}, false},
		{"volume without shot", []string{"-volume", "50", "game.nes"}, options{}, true},
		{"volume with debugger, whose view has no TV", []string{"-shot", "out.png", "-debugger", "-volume", "50", "game.nes"}, options{}, true},
		{"volume past 100", []string{"-shot", "out.png", "-volume", "101", "game.nes"}, options{}, true},
		{"volume below 0", []string{"-shot", "out.png", "-volume", "-1", "game.nes"}, options{}, true},
		{"volume not a number", []string{"-shot", "out.png", "-volume", "loud", "game.nes"}, options{}, true},
		{"browse opens the ROM browser", []string{"-shot", "out.png", "-browse", "roms", "-filter", "mario", "-down", "2"},
			options{shot: "out.png", frames: 60, scale: 1, browse: "roms", filter: "mario", down: 2}, false},
		{"browse over the Debugger", []string{"-shot", "out.png", "-debugger", "-browse", "roms", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, scale: 1, debugger: true, browse: "roms"}, false},
		{"drop a file on the window", []string{"-shot", "out.png", "-drop", "bad.nes", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, scale: 1, drop: "bad.nes"}, false},
		{"drop without shot", []string{"-drop", "bad.nes"}, options{}, true},
		{"drop with no file", []string{"-shot", "out.png", "-drop", ""}, options{}, true},
		{"drop with browse, which it shuts", []string{"-shot", "out.png", "-drop", "bad.nes", "-browse", "roms"}, options{}, true},
		{"browse without shot", []string{"-browse", "roms"}, options{}, true},
		{"browse with no folder", []string{"-shot", "out.png", "-browse", ""}, options{}, true},
		{"browse with strip, which it hides", []string{"-shot", "out.png", "-strip", "-browse", "roms"}, options{}, true},
		{"browse with tab, which it doesn't take", []string{"-shot", "out.png", "-debugger", "-tab", "1", "-browse", "roms"}, options{}, true},
		{"filter without browse, whose list it filters", []string{"-shot", "out.png", "-filter", "mario"}, options{}, true},
		{"down without browse, whose list it moves in", []string{"-shot", "out.png", "-down", "1"}, options{}, true},
		{"down negative", []string{"-shot", "out.png", "-browse", "roms", "-down", "-1"}, options{}, true},
		{"slide stops the trays part way", []string{"-shot", "out.png", "-debugger", "-slide", "9", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, slide: 9, scale: 1}, false},
		{"slide without debugger, whose trays it stops", []string{"-shot", "out.png", "-slide", "9", "game.nes"}, options{}, true},
		{"slide with tab, which waits for the trays to open", []string{"-shot", "out.png", "-debugger", "-slide", "9", "-tab", "1", "game.nes"}, options{}, true},
		{"slide with browse, which does too", []string{"-shot", "out.png", "-debugger", "-slide", "9", "-browse", "roms", "game.nes"}, options{}, true},
		{"slide before its first tick", []string{"-shot", "out.png", "-debugger", "-slide", "0", "game.nes"}, options{}, true},
		{"slide all the way open", []string{"-shot", "out.png", "-debugger", "-slide", "24", "game.nes"}, options{}, true},
		{"slide with display, for the TV on its way out", []string{"-shot", "out.png", "-debugger", "-display", "motion=reduced", "-slide", "5", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, slide: 5, scale: 1, display: reduced(tv.Default())}, false},
		{"slide all the way through reduced motion's crossfade", []string{"-shot", "out.png", "-debugger", "-display", "motion=reduced", "-slide", "6", "game.nes"}, options{}, true},
		{"slide with paused, for the TV on its way out", []string{"-shot", "out.png", "-debugger", "-paused", "-slide", "5", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, slide: 5, scale: 1, paused: true}, false},
		{"halted at power-on", []string{"-shot", "out.png", "-debugger", "-halted", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60, debugger: true, halted: true, scale: 1}, false},
		{"halted without debugger, which it halts for", []string{"-shot", "out.png", "-halted", "game.nes"}, options{}, true},
		{"halted with no ROM to halt", []string{"-shot", "out.png", "-debugger", "-halted"}, options{}, true},
		{"halted with frames, which it never runs", []string{"-shot", "out.png", "-debugger", "-halted", "-frames", "3", "game.nes"}, options{}, true},
		{"halted with break, which it never reaches", []string{"-shot", "out.png", "-debugger", "-halted", "-break", "C000", "game.nes"}, options{}, true},
		{"tab negative", []string{"-shot", "out.png", "-debugger", "-tab", "-1", "game.nes"}, options{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A row that leaves display out wants the default.
			if tt.want.display == (tv.Settings{}) {
				tt.want.display = tv.Default()
			}
			got, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseArgs(%q) = %+v, nil; want an error", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%q) error = %v, want nil", tt.args, err)
			}
			// options holds a slice, so == can't compare it; DeepEqual
			// compares the slices element by element.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseArgs(%q) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}
