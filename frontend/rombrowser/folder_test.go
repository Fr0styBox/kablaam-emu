package rombrowser_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// ines returns an iNES file for a mapper number, with its PRG-ROM in 16 KiB
// banks and its CHR-ROM in 8 KiB banks.
func ines(mapper byte, prgBanks, chrBanks int) []byte {
	header := []byte{'N', 'E', 'S', 0x1A, byte(prgBanks), byte(chrBanks), mapper << 4, mapper & 0xF0, 0, 0, 0, 0, 0, 0, 0, 0}
	return append(header, make([]byte, prgBanks*0x4000+chrBanks*0x2000)...)
}

// romFolder makes a folder holding files, by name, and the folders named.
func romFolder(t *testing.T, files map[string][]byte, folders ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range folders {
		if err := os.Mkdir(filepath.Join(dir, f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// names is the entries' names, in order.
func names(entries []rombrowser.Entry) []string {
	var ns []string
	for _, e := range entries {
		ns = append(ns, e.Name)
	}
	return ns
}

func TestListOrdersFoldersThenROMs(t *testing.T) {
	rom := ines(0, 1, 1)
	dir := romFolder(t, map[string][]byte{
		"zelda.nes": rom, "Balloon.NES": rom, "arkanoid.nes": rom, "notes.txt": []byte("hello"), "nes": rom, ".hidden.nes": rom,
	}, "Zap", "homebrew", "folder.nes", ".git", "$RECYCLE.BIN")

	got, err := rombrowser.Disk{}.List(context.Background(), dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	// Case doesn't count, a folder is one whatever its name ends in, and
	// hidden ones and files of other kinds are left out.
	want := []string{"folder.nes", "homebrew", "Zap", "arkanoid.nes", "Balloon.NES", "zelda.nes"}
	if !slices.Equal(names(got), want) {
		t.Errorf("List = %q, want %q", names(got), want)
	}
	for i, e := range got {
		if e.Folder != (i < 3) {
			t.Errorf("%s: Folder = %t, want %t", e.Name, e.Folder, i < 3)
		}
	}
}

func TestListSaysWhatRunsHere(t *testing.T) {
	truncated := ines(0, 1, 1)[:0x4000]
	tests := []struct {
		name       string
		file       []byte
		mapper     string
		runs       string
		why        string
		unreadable error // what the Entry's Err wraps; nil for one that runs, or checked by mapper
	}{
		{"NROM runs", ines(0, 2, 1), "0  NROM", "Yes", "", nil},
		{"MMC1 doesn't", ines(1, 8, 0), "1  MMC1", "No: needs MMC1",
			"Mapper 1 (MMC1) isn't supported yet, so this ROM can't be powered on.", nil},
		{"MMC3 doesn't", ines(4, 16, 16), "4  MMC3", "No: needs MMC3",
			"Mapper 4 (MMC3) isn't supported yet, so this ROM can't be powered on.", nil},
		{"a Mapper with no name here", ines(200, 1, 1), "200", "No: needs mapper 200",
			"Mapper 200 isn't supported yet, so this ROM can't be powered on.", nil},
		{"no iNES header", []byte("a text file with the wrong name"), "", "No: not an NES ROM",
			"This file has no iNES header, so it isn't an NES ROM.", cartridge.ErrBadMagic},
		{"empty", nil, "", "No: incomplete",
			"This file is shorter than an NES ROM of its kind should be, so it is damaged or incomplete.", cartridge.ErrTruncated},
		{"cut short", truncated, "0  NROM", "No: incomplete",
			"This file is shorter than an NES ROM of its kind should be, so it is damaged or incomplete.", cartridge.ErrTruncated},
		{"more banks than NROM has", ines(0, 4, 1), "0  NROM", "No: bad header",
			"This file's header gives a size its Mapper can't have, so it can't be powered on.", cartridge.ErrBankCount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := romFolder(t, map[string][]byte{"game.nes": tt.file})
			got, err := rombrowser.Disk{}.List(context.Background(), dir)
			if err != nil || len(got) != 1 {
				t.Fatalf("List = %v, %v, want one ROM", got, err)
			}
			e := got[0]
			if e.MapperText() != tt.mapper {
				t.Errorf("MapperText() = %q, want %q", e.MapperText(), tt.mapper)
			}
			if e.RunsText() != tt.runs {
				t.Errorf("RunsText() = %q, want %q", e.RunsText(), tt.runs)
			}
			if e.Why() != tt.why {
				t.Errorf("Why() = %q, want %q", e.Why(), tt.why)
			}
			if tt.unreadable != nil && !errors.Is(e.Err, tt.unreadable) {
				t.Errorf("Err = %v, want one wrapping %v", e.Err, tt.unreadable)
			}
			// What the list says is what the Core does.
			if _, err := cartridge.Load(tt.file); (err == nil) != (e.Err == nil) {
				t.Errorf("Err = %v, but Load gives %v", e.Err, err)
			}
		})
	}
}

func TestListGivesSizesInKB(t *testing.T) {
	dir := romFolder(t, map[string][]byte{"a.nes": ines(0, 2, 1), "b.nes": ines(4, 16, 16), "c.nes": []byte("tiny")})
	got, err := rombrowser.Disk{}.List(context.Background(), dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for i, want := range []string{"40 KB", "384 KB", "1 KB"} {
		if s := got[i].SizeText(); s != want {
			t.Errorf("%s: SizeText() = %q, want %q", got[i].Name, s, want)
		}
	}
}

func TestListOfAFolderThatIsNotThere(t *testing.T) {
	_, err := rombrowser.Disk{}.List(context.Background(), filepath.Join(t.TempDir(), "gone"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("List = %v, want one wrapping fs.ErrNotExist", err)
	}
}

func TestListStopsWhenCancelled(t *testing.T) {
	dir := romFolder(t, map[string][]byte{"a.nes": ines(0, 1, 1)})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (rombrowser.Disk{}).List(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("List = %v, want context.Canceled", err)
	}
}

func TestDrivesAreAboveEachRoot(t *testing.T) {
	root := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)
	disk := rombrowser.Disk{Drives: func() []string { return []string{`C:\`, `D:\`} }}

	got, err := disk.List(context.Background(), rombrowser.DriveList)
	if err != nil || !slices.Equal(names(got), []string{`C:\`, `D:\`}) || !got[0].Folder {
		t.Errorf("List(DriveList) = %+v, %v, want folders C:\\ and D:\\", got, err)
	}

	noDrives := rombrowser.Disk{Drives: func() []string { return nil }}
	tests := []struct {
		name   string
		disk   rombrowser.Disk
		folder string
		want   string
		ok     bool
	}{
		{"a folder", disk, filepath.Join(root, "games", "nes"), filepath.Join(root, "games"), true},
		{"a folder on the root", disk, filepath.Join(root, "games"), root, true},
		{"the root, with drives", disk, root, rombrowser.DriveList, true},
		{"the root, on a system without drives", noDrives, root, "", false},
		{"the drives", disk, rombrowser.DriveList, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := tt.disk.Parent(tt.folder); got != tt.want || ok != tt.ok {
				t.Errorf("Parent(%q) = %q, %t, want %q, %t", tt.folder, got, ok, tt.want, tt.ok)
			}
		})
	}
}
