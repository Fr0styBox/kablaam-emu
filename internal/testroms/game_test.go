package testroms_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
)

// gameBackdrop returns the hash of a frame that is all one color, the
// backdrop colors gameROM paints.
func gameBackdrop(color uint16) string {
	var f [palette.Height][palette.Width]uint16
	for y := range f {
		for x := range f[y] {
			f[y][x] = color
		}
	}
	return testroms.HashFrame(&f)
}

// The colors gameROM paints: the backdrop is released with A up and pressed
// with A down. Power-on leaves the picture at color 0.
const (
	gameColorUp   = 0x00
	gameColorDown = 0x10
)

// gameROM returns a small NROM file with rendering off, whose program polls
// port 1 forever and paints the backdrop gameColorDown while A is held and
// gameColorUp otherwise.
func gameROM() []byte {
	const (
		header = 16
		prg    = 0x4000
		reset  = 0x8000
	)
	code := []byte{
		0xA9, 0x01, 0x8D, 0x16, 0x40, // LDA #1; STA $4016
		0xA9, 0x00, 0x8D, 0x16, 0x40, // LDA #0; STA $4016
		0xAD, 0x16, 0x40, // LDA $4016: the A button
		0x29, 0x01, // AND #1
		0x0A, 0x0A, 0x0A, 0x0A, // ASL x4: 0 or $10
		0x48,             // PHA
		0xAD, 0x02, 0x20, // LDA $2002: reset the PPU's address latch
		0xA9, 0x3F, 0x8D, 0x06, 0x20, // LDA #$3F; STA $2006
		0xA9, 0x00, 0x8D, 0x06, 0x20, // LDA #0; STA $2006
		0x68,             // PLA
		0x8D, 0x07, 0x20, // STA $2007: palette entry 0, the backdrop
		0x4C, 0x00, 0x80, // JMP reset
	}
	rom := make([]byte, header+prg)
	copy(rom, "NES\x1A")
	rom[4] = 1 // one 16 KiB PRG bank, no CHR
	copy(rom[header:], code)
	rom[header+0x3FFC] = reset & 0xFF
	rom[header+0x3FFD] = reset >> 8
	return rom
}

func gameReplay(t *testing.T, rom []byte, presses ...replay.Press) *replay.Replay {
	t.Helper()
	hash, err := testroms.HeaderlessSHA256(rom)
	if err != nil {
		t.Fatal(err)
	}
	return &replay.Replay{ROMHash: hash, Presses: presses}
}

func gameCheckpoint(frame int, label, hash string) replay.Press {
	return replay.Press{Frame: frame, Kind: replay.Checkpoint, Label: label, Hash: hash}
}

func TestPlayGame(t *testing.T) {
	rom := gameROM()
	up, down := gameBackdrop(gameColorUp), gameBackdrop(gameColorDown)
	aHeld := replay.Press{Frame: 3, Kind: replay.Buttons, Buttons: nes.ButtonA}
	aReleased := replay.Press{Frame: 8, Kind: replay.Buttons}

	tests := []struct {
		name    string
		presses []replay.Press
		wantErr bool
	}{
		{"buttons reach port 1", []replay.Press{
			gameCheckpoint(2, "before", up), aHeld, gameCheckpoint(6, "held", down),
			aReleased, gameCheckpoint(11, "released", up),
		}, false},
		{"buttons stay held through a reset", []replay.Press{
			aHeld, {Frame: 5, Kind: replay.Reset}, gameCheckpoint(7, "after", down),
		}, false},
		{"buttons stay held through a power cycle", []replay.Press{
			aHeld, {Frame: 5, Kind: replay.Power}, gameCheckpoint(8, "after", down),
		}, false},
		{"a reset keeps the picture", []replay.Press{
			aHeld, {Frame: 5, Kind: replay.Reset}, gameCheckpoint(5, "same", down),
		}, false},
		{"a power cycle blanks the picture", []replay.Press{
			aHeld, {Frame: 5, Kind: replay.Power}, gameCheckpoint(5, "same", up),
		}, false},
		{"frames keep counting after a power cycle", []replay.Press{
			aHeld, {Frame: 5, Kind: replay.Power}, aReleased, gameCheckpoint(11, "late", up),
			{Frame: 12, Kind: replay.Buttons, Buttons: nes.ButtonA}, gameCheckpoint(15, "later", down),
		}, false},
		{"a wrong hash fails", []replay.Press{gameCheckpoint(4, "wrong", down)}, true},
		{"an unapproved checkpoint fails", []replay.Press{gameCheckpoint(4, "unapproved", "")}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			err := testroms.PlayGame(rom, gameReplay(t, rom, tt.presses...), dir, "game")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error: %v", err, tt.wantErr)
			}
		})
	}
}

func TestPlayGameFailedCheckpoints(t *testing.T) {
	rom := gameROM()
	up, down := gameBackdrop(gameColorUp), gameBackdrop(gameColorDown)
	dir := t.TempDir()
	r := gameReplay(t, rom,
		gameCheckpoint(2, "wrong", down),
		gameCheckpoint(3, "unapproved", ""),
		gameCheckpoint(4, "right", up),
	)

	err := testroms.PlayGame(rom, r, dir, "game")

	if _, ok := errors.AsType[*testroms.FrameHashError](err); !ok {
		t.Fatalf("err = %v, want a *FrameHashError", err)
	}
	for _, label := range []string{"wrong", "unapproved"} {
		if !strings.Contains(err.Error(), "checkpoint "+label) {
			t.Errorf("err = %q, want it to name checkpoint %s", err, label)
		}
		if _, statErr := os.Stat(filepath.Join(dir, "game-"+label+".png")); statErr != nil {
			t.Errorf("no PNG for %s: %v", label, statErr)
		}
	}
	if strings.Contains(err.Error(), "checkpoint right") {
		t.Errorf("err = %q, but checkpoint right matched", err)
	}
	if !strings.Contains(err.Error(), up) {
		t.Errorf("err = %q, want it to print the actual hash %s", err, up)
	}
}

func TestPlayGameRefusesWrongROM(t *testing.T) {
	rom := gameROM()
	r := gameReplay(t, rom, gameCheckpoint(1, "x", ""))
	r.ROMHash = strings.Repeat("0", 64)

	err := testroms.PlayGame(rom, r, t.TempDir(), "game")

	if err == nil || !strings.Contains(err.Error(), r.ROMHash) {
		t.Errorf("err = %v, want a refusal naming the pinned hash", err)
	}
}

// gamesEnv names the folder holding the Target games' ROM dumps, outside the
// repo (docs/agents/game-acceptance-checks.md, "ROM dumps").
const gamesEnv = "KABLAAM_GAMES"

var replaysDir = filepath.Join("..", "..", "testdata", "replays")

// TestGames plays every Replay in testdata/replays as a parallel subtest,
// named by its file: go test ./internal/testroms -run TestGames/smb plays
// smb.replay on smb.nes from the folder KABLAAM_GAMES names. It skips,
// saying what is missing, when the variable is unset or the ROM is absent.
func TestGames(t *testing.T) {
	if testing.Short() {
		t.Skip("games are slow; skipped under -short")
	}
	files, err := filepath.Glob(filepath.Join(replaysDir, "*.replay"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		game := strings.TrimSuffix(filepath.Base(file), ".replay")
		t.Run(game, func(t *testing.T) {
			t.Parallel()
			playGameFile(t, game, file)
		})
	}
}

func playGameFile(t *testing.T, game, replayFile string) {
	t.Helper()
	f, err := os.Open(replayFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := replay.Parse(f)
	if err != nil {
		t.Fatalf("%s: %v", replayFile, err)
	}

	folder := os.Getenv(gamesEnv)
	if folder == "" {
		t.Skipf("%s is unset; point it at the folder holding %s.nes", gamesEnv, game)
	}
	rom, err := os.ReadFile(filepath.Join(folder, game+".nes"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skipf("%s.nes is not in %s", game, folder)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := testroms.PlayGame(rom, r, outDir, game); err != nil {
		t.Fatal(err)
	}
}
