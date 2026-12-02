// Command fetchtestdata downloads the external test data into the gitignored
// cache under testdata/cache/. Files already cached with the right hash are
// skipped, so re-running is cheap.
//
// Usage, from anywhere inside the repo:
//
//	go run ./cmd/fetchtestdata
//
// Two flags help pin a new file instead of fetching. -hash downloads a file
// from the blargg mirror at the commit the Manifest pins, given its path in
// the mirror, and prints its SHA-256, size and iNES header, then the
// blargg(...) call to paste into internal/testroms/manifest.go:
//
//	go run ./cmd/fetchtestdata -hash cpu_reset/registers.nes
//
// -hash-file prints the same for a local file, plus the headerless SHA-256
// that game dumps are pinned by:
//
//	go run ./cmd/fetchtestdata -hash-file path/to/game.nes
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fetchtestdata:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("fetchtestdata", flag.ContinueOnError)
	cache := fs.String("cache", "", "cache directory (default <repo root>/testdata/cache)")
	hash := fs.String("hash", "", "print what a Manifest entry needs for `path` in the blargg mirror, instead of fetching")
	hashFilePath := fs.String("hash-file", "", "print the hashes and iNES header of the local file at `path`, instead of fetching")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	switch {
	case *hash != "" && *hashFilePath != "":
		return errors.New("-hash and -hash-file can't be used together")
	case *hash != "":
		return printMirrorPin(ctx, http.DefaultClient, os.Stdout, *hash, testroms.BlarggURL(*hash))
	case *hashFilePath != "":
		return printFilePin(os.Stdout, *hashFilePath)
	}

	if *cache == "" {
		root, err := repoRoot()
		if err != nil {
			return err
		}
		*cache = filepath.Join(root, "testdata", "cache")
	}

	dir := filepath.Join(*cache, "nes6502")
	start := time.Now()
	rep, err := testroms.Fetch(ctx, http.DefaultClient, testroms.SingleStepTests, dir)
	printReport("nes6502", rep, start)
	if err != nil {
		return err
	}

	start = time.Now()
	rep, err = testroms.FetchAssets(ctx, http.DefaultClient, testroms.ManifestAssets(), *cache)
	printReport("test ROMs", rep, start)
	return err
}

func printReport(what string, rep testroms.Report, start time.Time) {
	fmt.Printf("%s: %d downloaded (%.1f MB), %d already cached, in %s\n",
		what, rep.Downloaded, float64(rep.Bytes)/1e6, rep.Skipped, time.Since(start).Round(time.Second))
}

// repoRoot walks up from the working directory to the directory holding
// go.mod.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory; run inside the repo or pass -cache")
		}
		dir = parent
	}
}
