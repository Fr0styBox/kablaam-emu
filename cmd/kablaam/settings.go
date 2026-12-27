package main

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/seanscott00/kablaam-emu/frontend"
	"github.com/seanscott00/kablaam-emu/frontend/settingsfile"
)

// settingsPath is the settings file in the user's configuration folder, or "" for
// a run that keeps none: with no such folder, or one that has to give the same
// result on every machine.
func settingsPath(o options, configDir string) string {
	if configDir == "" || o.shot != "" || o.record != "" || o.play != "" {
		return ""
	}
	return filepath.Join(configDir, "kablaam", "settings.json")
}

// withSettings gives game the settings in the file at path, plays it, and saves
// what the player changed. The folder of a ROM that game was launched with stays
// its ROM folder. With path "", it only plays.
//
// Its error is play's. A file that can't be read or written is only logged, since
// the game can be played without it.
func withSettings(path string, game *frontend.Game, log io.Writer, play func() error) error {
	if path == "" {
		return play()
	}
	launched := game.ROMFolder
	defaults := game.Settings()
	defaults.ROMFolder = "" // so that launched counts as a change, and is saved
	saved, err := settingsfile.Load(path, defaults)
	if err != nil {
		fmt.Fprintln(log, "using the default settings:", err)
	}
	game.UseSettings(saved)
	if launched != "" {
		game.ROMFolder = launched
	}

	err = play()
	if now := game.Settings(); now != saved {
		if err := settingsfile.Save(path, now); err != nil {
			fmt.Fprintln(log, err)
		}
	}
	return err
}
