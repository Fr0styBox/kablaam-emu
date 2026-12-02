package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// These argument errors are caught before anything is fetched.
func TestRunRejectsBadArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"both hash flags", []string{"-hash", "a.nes", "-hash-file", "b.nes"}},
		{"positional argument", []string{"cpu_reset/registers.nes"}},
		{"unknown flag", []string{"-nope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := run(tt.args); err == nil {
				t.Errorf("run(%q): no error", tt.args)
			}
		})
	}
}

// smallROM is an NROM file with one PRG bank of $11 and CHR-RAM. Its hashes
// were computed with sha256sum: smallSHA over the whole file,
// smallHeaderless over the PRG bank alone.
var smallROM = append(
	[]byte{'N', 'E', 'S', 0x1A, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	bytes.Repeat([]byte{0x11}, 0x4000)...)

const (
	smallSHA        = "2d9a1f08acab11a1e9f449e4e8e843d372f5c44261e957edc194b4960d6ad1f1"
	smallHeaderless = "dffb468c8b41f81358bbbf9d710036419a36818ac662481720a665ea5b410073"
)

func TestHashMirror(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cpu_reset/small.nes" {
			http.NotFound(w, r)
			return
		}
		w.Write(smallROM)
	}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/cpu_reset/small.nes"

	var out bytes.Buffer
	if err := printMirrorPin(context.Background(), srv.Client(), &out, "cpu_reset/small.nes", url); err != nil {
		t.Fatalf("printMirrorPin: %v", err)
	}

	want := "path        blargg/cpu_reset/small.nes\n" +
		"url         " + url + "\n" +
		"sha256      " + smallSHA + "\n" +
		"size        16400 bytes\n" +
		"mapper      0\n" +
		"prg         16 KiB (1 x 16 KiB)\n" +
		"chr         none (CHR-RAM)\n" +
		"\n" +
		`blargg("cpu_reset/small.nes", "` + smallSHA + `"),` + "\n"
	if got := out.String(); got != want {
		t.Errorf("printMirrorPin printed:\n%s\nwant:\n%s", got, want)
	}
}

func TestHashMirrorNotFound(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	var out bytes.Buffer
	if err := printMirrorPin(context.Background(), srv.Client(), &out, "nope.nes", srv.URL+"/nope.nes"); err == nil {
		t.Error("printMirrorPin of a missing file: no error")
	}
}

func TestHashFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "small.nes")
	if err := os.WriteFile(path, smallROM, 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := printFilePin(&out, path); err != nil {
		t.Fatalf("printFilePin: %v", err)
	}

	want := "file        " + path + "\n" +
		"sha256      " + smallSHA + "\n" +
		"headerless  " + smallHeaderless + "\n" +
		"size        16400 bytes\n" +
		"mapper      0\n" +
		"prg         16 KiB (1 x 16 KiB)\n" +
		"chr         none (CHR-RAM)\n"
	if got := out.String(); got != want {
		t.Errorf("printFilePin printed:\n%s\nwant:\n%s", got, want)
	}
}

// TestHeaderFields reads only the iNES header, so most rows are 16-byte
// headers with no PRG or CHR behind them.
func TestHeaderFields(t *testing.T) {
	header := func(b4, b5, b6, b7 byte) []byte {
		return []byte{'N', 'E', 'S', 0x1A, b4, b5, b6, b7, 0, 0, 0, 0, 0, 0, 0, 0}
	}
	tests := []struct {
		name string
		rom  []byte
		want []field
	}{
		{
			name: "NROM-256 with CHR-ROM",
			rom:  header(2, 1, 0x01, 0),
			want: []field{{"mapper", "0"}, {"prg", "32 KiB (2 x 16 KiB)"}, {"chr", "8 KiB (1 x 8 KiB)"}},
		},
		{
			name: "mapper number split across flags 6 and 7",
			rom:  header(8, 16, 0x10, 0x40), // mapper $41 = 65
			want: []field{{"mapper", "65"}, {"prg", "128 KiB (8 x 16 KiB)"}, {"chr", "128 KiB (16 x 8 KiB)"}},
		},
		{
			name: "MMC1 with CHR-RAM",
			rom:  header(16, 0, 0x12, 0),
			want: []field{{"mapper", "1"}, {"prg", "256 KiB (16 x 16 KiB)"}, {"chr", "none (CHR-RAM)"}},
		},
		{
			name: "trainer",
			rom:  header(1, 1, 0x04, 0),
			want: []field{{"mapper", "0"}, {"prg", "16 KiB (1 x 16 KiB)"}, {"chr", "8 KiB (1 x 8 KiB)"}, {"trainer", "512 bytes before PRG"}},
		},
		{
			name: "not iNES",
			rom:  []byte("JUST A LOG FILE, NOT A ROM\n"),
			want: []field{{"ines", "not an iNES file (" + cartridge.ErrBadMagic.Error() + ")"}},
		},
		{
			name: "shorter than a header",
			rom:  []byte("NES\x1A"),
			want: []field{{"ines", "not an iNES file (" + cartridge.ErrTruncated.Error() + ")"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := headerFields(tt.rom)
			if !slices.Equal(got, tt.want) {
				t.Errorf("headerFields = %v, want %v", got, tt.want)
			}
		})
	}
}
