package testroms_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// cacheDir, romsDir and outDir are testdata/cache, testdata/roms and
// testdata/out from this package's directory, where go test runs it. The
// harness writes its PNGs to outDir.
var (
	cacheDir = filepath.Join("..", "..", "testdata", "cache")
	romsDir  = filepath.Join("..", "..", "testdata", "roms")
	outDir   = filepath.Join("..", "..", "testdata", "out")
)

// TestROMs runs every Manifest entry as a parallel subtest, named by the
// entry: go test ./internal/testroms -run TestROMs/nestest runs nestest's.
// See docs/agents/test-rom-harness.md.
func TestROMs(t *testing.T) {
	if testing.Short() {
		t.Skip("test ROMs are slow; skipped under -short")
	}
	for _, e := range testroms.Manifest {
		t.Run(e.Name, func(t *testing.T) {
			t.Parallel()
			report(t, e, runEntry(t, e))
		})
	}
}

// runEntry powers on a Console with e's ROM and judges it. Problems with the
// cached files fail or skip t directly; the returned error is the ROM's
// verdict.
func runEntry(t *testing.T, e testroms.Entry) error {
	t.Helper()
	cart, err := cartridge.Load(readAsset(t, e.ROM))
	if err != nil {
		return err
	}
	c := nes.New(cart)

	switch e.Judge {
	case testroms.JudgeGoldenLog:
		return testroms.GoldenLog(c, bytes.NewReader(readAsset(t, e.Log)), e.Lines, e.PPU)
	case testroms.JudgeStatus6000:
		return testroms.Status6000(c, e.FrameBudget())
	case testroms.JudgeZeroPage:
		return testroms.ZeroPage(c, e.Result, e.FrameBudget())
	case testroms.JudgeFrameHash:
		return testroms.FrameHash(c, e.FrameBudget(), e.Hash, outDir, e.Name)
	case testroms.JudgeReportOnly:
		path, err := testroms.ReportOnly(c, e.FrameBudget(), e.Input, outDir, e.Name)
		if err != nil {
			// The run stopped early: the harness skips with the reason,
			// and the picture it reached is at path.
			return fmt.Errorf("%w (picture: %s)", err, path)
		}
		t.Skip("Landmark scorecard: see " + path)
		return nil
	default:
		t.Fatalf("unknown judge %d", e.Judge)
		return nil
	}
}

// report turns a verdict into the test result: a Gate fails on err, and a
// Landmark never fails.
func report(t *testing.T, e testroms.Entry, err error) {
	t.Helper()
	switch {
	case e.Kind == testroms.Landmark && err != nil:
		t.Skipf("Landmark: %v", err)
	case e.Kind == testroms.Landmark:
		t.Log("Landmark now passes; consider promoting")
	case err != nil:
		t.Fatal(err)
	}
}

// readAsset returns a's content, from testdata/roms if it is Committed and
// from the cache otherwise. It skips t when a cached file is missing, unless
// KABLAAM_TESTDATA is "require" (as in scripts/check.sh's full run), where it
// fails instead. A missing committed file is caught by
// TestCommittedAssetsMatchPins.
func readAsset(t *testing.T, a testroms.Asset) []byte {
	t.Helper()
	b, err := os.ReadFile(assetPath(a))
	switch {
	case errors.Is(err, fs.ErrNotExist) && os.Getenv("KABLAAM_TESTDATA") == "require":
		t.Fatalf("%s missing and KABLAAM_TESTDATA=require; run go run ./cmd/fetchtestdata", a.Path)
	case errors.Is(err, fs.ErrNotExist):
		t.Skip("missing; run go run ./cmd/fetchtestdata")
	case err != nil:
		t.Fatal(err)
	}
	return b
}

// assetPath returns where a lives: under testdata/roms if it is Committed,
// under the cache otherwise.
func assetPath(a testroms.Asset) string {
	dir := cacheDir
	if a.Committed() {
		dir = romsDir
	}
	return filepath.Join(dir, filepath.FromSlash(a.Path))
}

// TestCommittedAssetsMatchPins checks every Committed asset in the Manifest:
// it is in testdata/roms, matches its pinned SHA-256, and has a LICENSE
// file beside it. It reads no ROM through the Core, so it runs under -short.
func TestCommittedAssetsMatchPins(t *testing.T) {
	for _, a := range testroms.ManifestAssets() {
		if !a.Committed() {
			continue
		}
		path := assetPath(a)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v", a.Path, err)
			continue
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != a.SHA256 {
			t.Errorf("%s: sha256 %s, want %s", a.Path, got, a.SHA256)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(path), "LICENSE")); err != nil {
			t.Errorf("%s: no LICENSE beside it: %v", a.Path, err)
		}
	}
}
