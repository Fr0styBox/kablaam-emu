package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/internal/testroms"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// field is one "name  value" line of -hash or -hash-file output.
type field struct {
	name, value string
}

// printMirrorPin downloads url, the blargg mirror's file at path, and writes the
// fields a Manifest entry needs, then the blargg(...) call to paste into
// manifest.go.
func printMirrorPin(ctx context.Context, client *http.Client, w io.Writer, path, url string) error {
	rom, err := testroms.Download(ctx, client, url)
	if err != nil {
		return err
	}
	sum := sha256Hex(rom)
	fields := []field{
		{"path", "blargg/" + path},
		{"url", url},
		{"sha256", sum},
		{"size", sizeOf(rom)},
	}
	if err := writeFields(w, append(fields, headerFields(rom)...)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "\nblargg(%q, %q),\n", path, sum)
	return err
}

// printFilePin writes the fields of the local file at path, including the
// headerless SHA-256 that game dumps are pinned by.
func printFilePin(w io.Writer, path string) error {
	rom, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	headerless, err := replay.HeaderlessSHA256(rom)
	if err != nil {
		headerless = "n/a (" + err.Error() + ")"
	}
	fields := []field{
		{"file", path},
		{"sha256", sha256Hex(rom)},
		{"headerless", headerless},
		{"size", sizeOf(rom)},
	}
	return writeFields(w, append(fields, headerFields(rom)...))
}

// headerFields describes rom's iNES header: mapper, PRG and CHR sizes, and
// the trainer if there is one. A file that isn't iNES, such as a golden log,
// gets a single "ines" field saying so.
func headerFields(rom []byte) []field {
	h, err := cartridge.ParseHeader(rom)
	if err != nil {
		return []field{{"ines", "not an iNES file (" + err.Error() + ")"}}
	}
	chr := "none (CHR-RAM)"
	if h.CHRBanks > 0 {
		chr = fmt.Sprintf("%d KiB (%d x 8 KiB)", h.CHRBanks*8, h.CHRBanks)
	}
	fields := []field{
		{"mapper", strconv.Itoa(h.Mapper)},
		{"prg", fmt.Sprintf("%d KiB (%d x 16 KiB)", h.PRGBanks*16, h.PRGBanks)},
		{"chr", chr},
	}
	if h.Trainer {
		fields = append(fields, field{"trainer", "512 bytes before PRG"})
	}
	return fields
}

// writeFields writes one line per field, values aligned in one column.
func writeFields(w io.Writer, fields []field) error {
	for _, f := range fields {
		if _, err := fmt.Fprintf(w, "%-11s %s\n", f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func sizeOf(b []byte) string {
	return strconv.Itoa(len(b)) + " bytes"
}
