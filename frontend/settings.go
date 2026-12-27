package frontend

// This file is what the Game keeps between runs (docs/design/ui.md, 4.6). The
// settingsfile package reads and writes it, and kablaam says where and when.

import (
	"path/filepath"

	"github.com/seanscott00/kablaam-emu/frontend/settingsfile"
)

// Settings is the player's settings as they are now, or as they were when the
// window closed.
func (g *Game) Settings() settingsfile.Settings {
	folder := g.ROMFolder
	if folder != "" {
		// kablaam may be run from another folder next time. On an error, folder
		// becomes "", the default.
		folder, _ = filepath.Abs(folder)
	}
	return settingsfile.Settings{
		Display:    g.Display,
		Volume:     g.Volume,
		TVSounds:   g.TVSounds,
		Fullscreen: g.fullscreen,
		ROMFolder:  folder,
	}
}

// UseSettings puts s in place of the settings now. If its ROMFolder can't be read
// when the ROM browser opens there, the browser opens where it would with none.
func (g *Game) UseSettings(s settingsfile.Settings) {
	g.Display, g.Volume, g.TVSounds = s.Display, s.Volume, s.TVSounds
	g.fullscreen = s.Fullscreen
	g.window.SetFullscreen(s.Fullscreen)
	g.ROMFolder, g.savedFolder = s.ROMFolder, s.ROMFolder
}

// leaveMissingFolder takes the ROM browser from the settings' folder, when it
// couldn't be read, to the one kablaam was run from: the folder may have been
// deleted since, or be on a drive that isn't there.
func (g *Game) leaveMissingFolder() {
	if g.savedFolder == "" || !g.browser.Failed() || g.browser.Folder() != filepath.Clean(g.savedFolder) {
		return
	}
	g.ROMFolder, g.savedFolder = "", ""
	g.browser.Close()
	g.openBrowser()
}
