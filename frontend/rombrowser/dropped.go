package rombrowser

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// This file reads a ROM dropped on the window, in the background as the sheet
// reads one chosen in it (load.go), and says why a ROM wasn't loaded when there
// is no sheet to say it.

// Why what was dropped can't be a ROM.
var (
	ErrFolder    = errors.New("a folder was dropped, not a ROM")
	ErrNotOneROM = errors.New("one ROM can be dropped at a time")
)

// Dropped is a file dropped on the window, being read. A nil Dropped is none.
type Dropped struct {
	reading *job[ROM]
}

// ReadDropped starts reading the one file in files, as Ebitengine gives what was
// dropped: a file system with it at its root.
func ReadDropped(files fs.FS) *Dropped {
	return &Dropped{start(func(context.Context) (ROM, error) { return readDropped(files) })}
}

// Poll returns the ROM once it has been read, or why it couldn't be, without
// waiting. done is true once. The ROM has its Name even if the file couldn't
// be read.
func (d *Dropped) Poll() (rom ROM, done bool, err error) {
	if d == nil {
		return ROM{}, false, nil
	}
	r, done := d.reading.poll()
	return r.value, done, r.err
}

// Stop gives up on the file.
func (d *Dropped) Stop() {
	if d != nil {
		d.reading.stop()
	}
}

// readDropped is the one file in files, cut off if it is longer than any ROM.
func readDropped(files fs.FS) (ROM, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return ROM{}, err
	}
	if len(entries) != 1 {
		return ROM{}, ErrNotOneROM
	}
	rom := ROM{Name: entries[0].Name()}
	if entries[0].IsDir() {
		return rom, ErrFolder
	}
	f, err := files.Open(rom.Name)
	if err != nil {
		return rom, err
	}
	defer f.Close()
	rom.Data, err = io.ReadAll(io.LimitReader(f, maxROMSize))
	return rom, err
}

// errorNameWidth is the most room LoadError gives a file's name.
const errorNameWidth = 40 * widget.Unit

// LoadError is what the window says when err kept the file called name from
// being loaded (docs/design/ui.md, 4.11). name is empty if it isn't known. Reason says the same of a file in the
// list.
func LoadError(name string, err error) string {
	const nothing = " Nothing was loaded."
	if e, ok := errors.AsType[*cartridge.UnsupportedMapperError](err); ok {
		mapper := fmt.Sprintf("mapper %d", e.Mapper)
		if known := mapperNames[e.Mapper]; known != "" {
			mapper += " (" + known + ")"
		}
		return "This ROM uses " + mapper + ", which isn't supported yet." + nothing
	}
	switch {
	case errors.Is(err, cartridge.ErrBadMagic):
		return "That file isn't an NES ROM: it has no iNES header." + nothing
	case errors.Is(err, cartridge.ErrTruncated):
		return "That file is shorter than an NES ROM of its kind should be, so it is damaged or incomplete." + nothing
	case errors.Is(err, cartridge.ErrBankCount):
		return "That file's header gives a size its Mapper can't have." + nothing
	case errors.Is(err, ErrFolder):
		return "That is a folder, not an NES ROM." + nothing
	case errors.Is(err, ErrNotOneROM):
		return "Drop one ROM at a time." + nothing
	}
	if name == "" {
		name = "that file"
	}
	return "Couldn't read " + fit(name, widget.Label, errorNameWidth) + ": " + cause(err) + "."

}
