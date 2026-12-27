package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestDroppedFileHoldsOnlyItsFile(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"dropped.nes", "beside.nes"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files := droppedFile{filepath.Join(dir, "dropped.nes")}

	entries, err := fs.ReadDir(files, ".")
	if err != nil || len(entries) != 1 || entries[0].Name() != "dropped.nes" {
		t.Errorf("ReadDir = %v, %v, want only dropped.nes", entries, err)
	}
	if got, err := fs.ReadFile(files, "dropped.nes"); err != nil || string(got) != "dropped.nes" {
		t.Errorf("ReadFile(dropped.nes) = %q, %v, want its contents", got, err)
	}
	if _, err := files.Open("beside.nes"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open(beside.nes) = %v, want fs.ErrNotExist", err)
	}
}
