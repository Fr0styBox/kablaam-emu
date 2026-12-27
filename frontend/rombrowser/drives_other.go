//go:build !windows

package rombrowser

// systemDrives is none: only Windows has drives above its folders.
func systemDrives() []string { return nil }
