package testroms_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// cacheDir is testdata/cache from this package's directory, where go test
// runs it.
var cacheDir = filepath.Join("..", "..", "testdata", "cache")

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

// readAsset returns a's cached content. It skips t when the file is missing,
// unless KABLAAM_TESTDATA is "require" (as in scripts/check.sh's full run),
// where it fails instead.
func readAsset(t *testing.T, a testroms.Asset) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(cacheDir, filepath.FromSlash(a.Path)))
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
