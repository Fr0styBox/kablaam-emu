package rombrowser_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/seanscott00/kablaam-emu/frontend/rombrowser"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// deniedFS holds one file, secret.nes, which can't be opened.
type deniedFS struct{ fstest.MapFS }

func newDeniedFS() deniedFS {
	return deniedFS{fstest.MapFS{"secret.nes": {}}}
}

func (d deniedFS) Open(name string) (fs.File, error) {
	if name == "." {
		return d.MapFS.Open(name)
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
}

// readDropped reads what was dropped, waiting for it.
func readDropped(t *testing.T, files fs.FS) (rombrowser.ROM, error) {
	t.Helper()
	d := rombrowser.ReadDropped(files)
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if rom, done, err := d.Poll(); done {
			return rom, err
		}
	}
	t.Fatal("the dropped file was never read")
	return rombrowser.ROM{}, nil
}

func TestReadDroppedGivesTheFile(t *testing.T) {
	want := ines(0, 1, 1)
	got, err := readDropped(t, fstest.MapFS{"smb.nes": {Data: want}})
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if got.Name != "smb.nes" || !bytes.Equal(got.Data, want) {
		t.Errorf("Poll = %q with %d bytes, want smb.nes with %d", got.Name, len(got.Data), len(want))
	}
}

func TestReadDroppedStopsAtTheLongestROM(t *testing.T) {
	// A film dropped by mistake isn't read whole. The longest ROM is a header,
	// a trainer and 255 banks of each kind.
	const longest = 16 + 512 + 255*(prgBank+chrBank)
	got, err := readDropped(t, fstest.MapFS{"film.mkv": {Data: make([]byte, longest+1000)}})
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if len(got.Data) != longest {
		t.Errorf("read %d bytes, want %d", len(got.Data), longest)
	}
}

func TestLoadErrorSaysWhyNothingWasLoaded(t *testing.T) {
	load := func(rom []byte) func(*testing.T) error {
		return func(t *testing.T) error {
			_, err := cartridge.Load(rom)
			return fmt.Errorf("load ROM: %w", err)
		}
	}
	drop := func(files fs.FS) func(*testing.T) error {
		return func(t *testing.T) error {
			_, err := readDropped(t, files)
			return err
		}
	}
	rom := &fstest.MapFile{Data: ines(0, 1, 1)}
	tests := []struct {
		name string
		err  func(*testing.T) error
		want string
	}{
		{"a Mapper with a name", load(ines(4, 1, 1)), "This ROM uses mapper 4 (MMC3), which isn't supported yet. Nothing was loaded."},
		{"a Mapper with no name here", load(ines(200, 1, 1)), "This ROM uses mapper 200, which isn't supported yet. Nothing was loaded."},
		{"no iNES header", load([]byte("a text file with the wrong name")), "That file isn't an NES ROM: it has no iNES header. Nothing was loaded."},
		{"cut short", load(ines(0, 1, 1)[:prgBank]), "That file is shorter than an NES ROM of its kind should be, so it is damaged or incomplete. Nothing was loaded."},
		{"more banks than NROM has", load(ines(0, 4, 1)), "That file's header gives a size its Mapper can't have. Nothing was loaded."},
		{"a file that can't be read", drop(newDeniedFS()), "Couldn't read secret.nes: access is denied."},
		{"a folder", drop(fstest.MapFS{"games/smb.nes": rom}), "That is a folder, not an NES ROM. Nothing was loaded."},
		{"two files", drop(fstest.MapFS{"a.nes": rom, "b.nes": rom}), "Drop one ROM at a time. Nothing was loaded."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.err(t)
			if err == nil {
				t.Fatal("no error to describe")
			}
			if got := rombrowser.LoadError("secret.nes", err); got != tt.want {
				t.Errorf("LoadError = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadErrorWithoutAName(t *testing.T) {
	want := "Couldn't read that file: it isn't there any more."
	if got := rombrowser.LoadError("", fs.ErrNotExist); got != want {
		t.Errorf("LoadError = %q, want %q", got, want)
	}
}

func TestLoadErrorShortensALongName(t *testing.T) {
	name := strings.Repeat("x", 200) + ".nes"
	got := rombrowser.LoadError(name, fs.ErrPermission)
	if len(got) > 100 || !strings.HasPrefix(got, "Couldn't read xxx") || !strings.HasSuffix(got, ": access is denied.") {
		t.Errorf("LoadError = %q, want the name cut to fit a line", got)
	}
}
