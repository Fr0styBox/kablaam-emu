package testroms_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
)

// frameBuffer is a PPU frame buffer, as HashFrame and WritePNG take it.
type frameBuffer = [palette.Height][palette.Width]uint16

// wantHash spells out the bytes HashFrame hashes: each pixel as two bytes,
// low byte first, row by row from the top left.
func wantHash(f *frameBuffer) string {
	var b []byte
	for _, row := range f {
		for _, pixel := range row {
			b = append(b, byte(pixel), byte(pixel>>8))
		}
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// zeroFrameHash is the hash of an all-zero frame buffer: SHA-256 of 122,880
// zero bytes. It pins the encoding apart from wantHash.
const zeroFrameHash = "6d7bd1fa33ee71b2d2c4fc8062f6c4b09804b84449ff73a687fe7cfd568d0625"

func TestHashFrame(t *testing.T) {
	tests := []struct {
		name string
		set  func(f *frameBuffer)
	}{
		{"all zero", func(f *frameBuffer) {}},
		{"one colour, top left", func(f *frameBuffer) { f[0][0] = 0x16 }},
		{"emphasis only, bottom right", func(f *frameBuffer) { f[239][255] = 0x100 }},
		{"colour and emphasis, mid-row", func(f *frameBuffer) { f[120][7] = 0x0C0 | 0x2A }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var f frameBuffer
			tt.set(&f)

			if got, want := testroms.HashFrame(&f), wantHash(&f); got != want {
				t.Errorf("HashFrame = %s, want %s", got, want)
			}
		})
	}
}

func TestHashFrameOfZeroFrame(t *testing.T) {
	var f frameBuffer
	if got := testroms.HashFrame(&f); got != zeroFrameHash {
		t.Errorf("HashFrame = %s, want %s", got, zeroFrameHash)
	}
}

// Emphasis bits are part of the picture, so a frame that differs only in
// them hashes differently.
func TestHashFrameSeesEmphasis(t *testing.T) {
	var plain, emphasized frameBuffer
	plain[10][10] = 0x16
	emphasized[10][10] = 0x40 | 0x16

	if testroms.HashFrame(&plain) == testroms.HashFrame(&emphasized) {
		t.Error("HashFrame ignores emphasis bits")
	}
}

func TestCheckFrame(t *testing.T) {
	var f frameBuffer
	f[0][0] = 0x16
	got := wantHash(&f)
	tests := []struct {
		name    string
		want    string
		wantErr bool
	}{
		{"approved hash matches", got, false},
		{"hash differs", zeroFrameHash, true},
		{"no approved hash", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			png := filepath.Join(dir, "suite", "rom.png")

			err := testroms.CheckFrame(&f, tt.want, dir, "suite/rom")

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("CheckFrame error: %v", err)
				}
				if _, err := os.Stat(png); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("a matching frame wrote %s (Stat error %v)", png, err)
				}
				return
			}
			hashErr, ok := errors.AsType[*testroms.FrameHashError](err)
			if !ok {
				t.Fatalf("CheckFrame error = %v, want a *FrameHashError", err)
			}
			if want := (testroms.FrameHashError{Got: got, Want: tt.want, PNG: png}); *hashErr != want {
				t.Errorf("FrameHashError = %+v, want %+v", *hashErr, want)
			}
			if _, err := os.Stat(png); err != nil {
				t.Errorf("no PNG written: %v", err)
			}
		})
	}
}

func TestFrameHashErrorShowsHashesAndPNG(t *testing.T) {
	tests := []struct {
		name string
		err  testroms.FrameHashError
		want string
	}{
		{
			"mismatch",
			testroms.FrameHashError{Got: "aa", Want: "bb", PNG: "out/rom.png"},
			"frame hash aa, want bb; see out/rom.png",
		},
		{
			"no approved hash",
			testroms.FrameHashError{Got: "aa", PNG: "out/rom.png"},
			"frame hash aa, none approved; see out/rom.png",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestFrameHashRunsWholeBudget(t *testing.T) {
	c := bootROM()
	dir := t.TempDir()

	err := testroms.FrameHash(c, 3, "", dir, "rom")

	checkStoppedAtFrame(t, c, 3)
	hashErr, ok := errors.AsType[*testroms.FrameHashError](err)
	if !ok {
		t.Fatalf("FrameHash error = %v, want a *FrameHashError", err)
	}
	if want := testroms.HashFrame(&c.PPU.FrameBuffer); hashErr.Got != want {
		t.Errorf("Got = %s, want the hash of the Console's FrameBuffer, %s", hashErr.Got, want)
	}
}

func TestFrameHashPassesOnApprovedHash(t *testing.T) {
	// Run once to learn the hash, then again on a fresh Console with it.
	first := bootROM()
	if err := testroms.FrameHash(first, 2, "", t.TempDir(), "rom"); err == nil {
		t.Fatal("FrameHash with no approved hash passed")
	}
	approved := testroms.HashFrame(&first.PPU.FrameBuffer)

	if err := testroms.FrameHash(bootROM(), 2, approved, t.TempDir(), "rom"); err != nil {
		t.Errorf("FrameHash error: %v", err)
	}
}

func TestFrameHashStopsOnUnknownOpcode(t *testing.T) {
	// $02 is an unofficial opcode (JAM) the CPU doesn't implement.
	err := testroms.FrameHash(bootROM([]uint8{0x02}), 3, "", t.TempDir(), "rom")

	if _, ok := errors.AsType[*cpu.UnknownOpcodeError](err); !ok {
		t.Fatalf("FrameHash error = %v, want a *cpu.UnknownOpcodeError", err)
	}
	if !strings.Contains(err.Error(), "frame 0") {
		t.Errorf("FrameHash error = %q, want it to name frame 0", err)
	}
}
