package main

import (
	"io/fs"
	"os"
	"path/filepath"
)

// droppedFile is a file system with only the file or folder at path in it, at
// its root, as Ebitengine gives what is dropped on the window. -drop's file goes
// to the Shot as one.
type droppedFile struct{ path string }

var _ fs.ReadDirFS = droppedFile{}

// Open opens the file, whose name is the last part of its path.
func (d droppedFile) Open(name string) (fs.File, error) {
	if name != filepath.Base(d.path) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return os.Open(d.path)
}

// ReadDir lists the root: the file alone.
func (d droppedFile) ReadDir(name string) ([]fs.DirEntry, error) {
	if name != "." {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	info, err := os.Stat(d.path)
	if err != nil {
		return nil, err
	}
	return []fs.DirEntry{fs.FileInfoToDirEntry(info)}, nil
}
