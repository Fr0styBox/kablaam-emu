//go:build !windows

package main

// attachTerminal does nothing: only Windows keeps a program with no console
// window from the terminal it was started from.
func attachTerminal() {}
