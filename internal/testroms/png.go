package testroms

import (
	"image/png"
	"os"
	"path/filepath"

	"github.com/seanscott00/kablaam-emu/internal/palette"
)

// WritePNG writes frame, a PPU frame buffer, to <dir>/<name>.png through the
// shared palette, so a human can see what a ROM drew. name is an entry's
// slash-separated Name, so its suite becomes a subdirectory. It replaces any
// PNG already there and returns the file's path.
func WritePNG(dir, name string, frame *[palette.Height][palette.Width]uint16) (path string, err error) {
	path = filepath.Join(dir, filepath.FromSlash(name)+".png")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	// A failed Close can lose buffered data, so its error counts unless
	// Encode already failed.
	defer func() {
		if cerr := f.Close(); err == nil && cerr != nil {
			path, err = "", cerr
		}
	}()
	if err := png.Encode(f, palette.Image(frame)); err != nil {
		return "", err
	}
	return path, nil
}
