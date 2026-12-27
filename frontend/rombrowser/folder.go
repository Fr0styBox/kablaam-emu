// Package rombrowser is the Frontend's ROM browser (docs/design/ui.md, 4.3): a
// sheet over the bottom of the window that lists a folder's ROMs, and says which
// of them run here.
//
// A Disk reads folders, and a Browser is the sheet: it is given each tick's input
// and says when a ROM is chosen. It never waits for the disk (load.go), and knows
// nothing of the Frontend's Game.
package rombrowser

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// DriveList is the folder above every drive's root, whose folders are the drives.
const DriveList = ""

// romExt is how a ROM's file name ends, in either case.
const romExt = ".nes"

// Entry is a folder, or a ROM, in a folder.
type Entry struct {
	Name   string
	Folder bool

	Size      int64 // a ROM's file size, in bytes
	Mapper    int   // from its header
	HasHeader bool  // whether it has a header, and so a Mapper
	Err       error // why it can't be powered on; nil if it can
}

// Files is where a Browser finds ROMs. Its methods are called from goroutines
// of their own, except Parent, which must not wait for the disk.
type Files interface {
	// List is what is in folder, folders first. It gives up when ctx is done.
	List(ctx context.Context, folder string) ([]Entry, error)
	// Parent is the folder above folder, if there is one.
	Parent(folder string) (string, bool)
	// Read is the ROM in the file at path.
	Read(path string) ([]byte, error)
}

// Disk is the computer's own Files.
type Disk struct {
	// Drives lists the drives' roots, or none on a system without them. Nil
	// asks the system.
	Drives func() []string
}

var _ Files = Disk{}

// drives is d's drives' roots.
func (d Disk) drives() []string {
	if d.Drives != nil {
		return d.Drives()
	}
	return systemDrives()
}

// Parent is the folder above folder: DriveList above a drive's root, on a system
// with drives, and nothing above that.
func (d Disk) Parent(folder string) (string, bool) {
	if folder == DriveList {
		return "", false
	}
	if up := filepath.Dir(folder); up != folder {
		return up, true
	}
	return DriveList, len(d.drives()) > 0
}

// List is the folders in folder, then its ROMs, each in the order of their names
// whatever their case. It leaves out files of any other
// kind, names that start with a dot, which are hidden, and Windows' own folders.
func (d Disk) List(ctx context.Context, folder string) ([]Entry, error) {
	if folder == DriveList {
		var es []Entry
		for _, root := range d.drives() {
			es = append(es, Entry{Name: root, Folder: true})
		}
		return es, nil
	}
	files, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var es []Entry
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if strings.HasPrefix(f.Name(), ".") {
			continue
		}
		path := filepath.Join(folder, f.Name())
		switch {
		case isFolder(f, path):
			if strings.HasPrefix(f.Name(), "$") { // Windows' own, such as $RECYCLE.BIN
				continue
			}
			es = append(es, Entry{Name: f.Name(), Folder: true})
		case strings.EqualFold(filepath.Ext(f.Name()), romExt):
			es = append(es, readEntry(f.Name(), path))
		}
	}
	slices.SortStableFunc(es, func(a, b Entry) int {
		if a.Folder != b.Folder {
			if a.Folder {
				return -1
			}
			return 1
		}
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return es, nil
}

// isFolder reports whether f, at path, is a folder, or a link to one.
func isFolder(f fs.DirEntry, path string) bool {
	if f.IsDir() || f.Type().IsRegular() {
		return f.IsDir()
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// The parts of the largest file an iNES header can describe, in bytes.
const (
	headerSize  = 16
	trainerSize = 512
	maxBanks    = 255 // of each kind
	prgBankSize = 0x4000
	chrBankSize = 0x2000
	maxROMSize  = headerSize + trainerSize + maxBanks*(prgBankSize+chrBankSize)
)

// readEntry is the Entry for the file at path.
//
// The Core says whether it runs. The header alone is enough for it to refuse a
// Mapper or a size, so only a ROM it asks for more of is read whole, and a
// folder of ROMs that don't run here is quick to list.
func readEntry(name, path string) Entry {
	e := Entry{Name: name}
	f, err := os.Open(path)
	if err != nil {
		e.Err = err
		return e
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil {
		e.Size = info.Size()
	}

	rom, err := io.ReadAll(io.LimitReader(f, headerSize))
	if err != nil {
		e.Err = err
		return e
	}
	if h, err := cartridge.ParseHeader(rom); err == nil {
		e.Mapper, e.HasHeader = h.Mapper, true
	}
	_, e.Err = cartridge.Load(rom)
	if !errors.Is(e.Err, cartridge.ErrTruncated) {
		return e
	}
	rest, err := io.ReadAll(io.LimitReader(f, maxROMSize-headerSize))
	if err != nil {
		e.Err = err
		return e
	}
	_, e.Err = cartridge.Load(append(rom, rest...))
	return e
}

// Read is the ROM in the file at path. A file longer than any ROM is cut off.
func (d Disk) Read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxROMSize))
}

// mapperNames are the commonest Mappers' names, by iNES number.
var mapperNames = map[int]string{
	0: "NROM", 1: "MMC1", 2: "UxROM", 3: "CNROM", 4: "MMC3", 5: "MMC5", 7: "AxROM",
	9: "MMC2", 10: "MMC4", 11: "Color Dreams", 66: "GxROM", 69: "FME-7",
}

// SizeText is the ROM's size as the list shows it, in KB, and at least 1.
func (e Entry) SizeText() string {
	const kb = 1024
	return fmt.Sprintf("%d KB", max(1, (e.Size+kb/2)/kb))
}

// MapperText is the ROM's Mapper as the list shows it: its number, and its name
// if it is a common one. It is empty with no header to say.
func (e Entry) MapperText() string {
	if !e.HasHeader {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%d  %s", e.Mapper, mapperNames[e.Mapper]))
}

// RunsText is whether the ROM runs here, and if not, the reason in a few words.
func (e Entry) RunsText() string {
	if e.Err == nil {
		return "Yes"
	}
	short, _ := Reason(e.Err)
	return "No: " + short
}

// Why is why the ROM can't be powered on, in a sentence, or "" if it can.
func (e Entry) Why() string {
	if e.Err == nil {
		return ""
	}
	_, full := Reason(e.Err)
	return full
}

// Reason is why err, from reading or loading a ROM, stops it from being powered
// on: in a few words, and in a sentence.
func Reason(err error) (short, full string) {
	if e, ok := errors.AsType[*cartridge.UnsupportedMapperError](err); ok {
		if name := mapperNames[e.Mapper]; name != "" {
			return "needs " + name, fmt.Sprintf("Mapper %d (%s) isn't supported yet, so this ROM can't be powered on.", e.Mapper, name)
		}
		return fmt.Sprintf("needs mapper %d", e.Mapper), fmt.Sprintf("Mapper %d isn't supported yet, so this ROM can't be powered on.", e.Mapper)
	}
	switch {
	case errors.Is(err, cartridge.ErrBadMagic):
		return "not an NES ROM", "This file has no iNES header, so it isn't an NES ROM."
	case errors.Is(err, cartridge.ErrTruncated):
		return "incomplete", "This file is shorter than an NES ROM of its kind should be, so it is damaged or incomplete."
	case errors.Is(err, cartridge.ErrBankCount):
		return "bad header", "This file's header gives a size its Mapper can't have, so it can't be powered on."
	default:
		return "can't be read", "This file couldn't be read: " + cause(err) + "."
	}
}

// cause is what went wrong in err, from the disk, without the file's path, which
// the player can see already.
func cause(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "access is denied"
	case errors.Is(err, fs.ErrNotExist):
		return "it isn't there any more"
	}
	if e, ok := errors.AsType[*fs.PathError](err); ok {
		err = e.Err
	}
	return strings.TrimSuffix(err.Error(), ".")
}
