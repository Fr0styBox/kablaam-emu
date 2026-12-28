package main

import (
	"os"
	"os/signal"

	"golang.org/x/sys/windows"
)

// attachParentProcess asks AttachConsole for the console of the process that
// started this one.
const attachParentProcess = ^uintptr(0)

var procAttachConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")

// attachTerminal gives a release its stdout and stderr back when it is run from a
// terminal. Windows doesn't connect them for a program built with no console
// window (-H windowsgui). Output that is redirected stays where it was sent, and
// with no terminal, as when Explorer starts it, nothing changes. Any other build
// has both already.
func attachTerminal() {
	needOut, needErr := !connected(windows.STD_OUTPUT_HANDLE), !connected(windows.STD_ERROR_HANDLE)
	if !needOut && !needErr {
		return
	}
	if ok, _, _ := procAttachConsole.Call(attachParentProcess); ok == 0 {
		return
	}
	console, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return
	}
	if needOut {
		os.Stdout = console
	}
	if needErr {
		os.Stderr = console
		// The runtime prints a panic to this handle, not to os.Stderr. If it
		// can't be set, only that is lost.
		_ = windows.SetStdHandle(windows.STD_ERROR_HANDLE, windows.Handle(console.Fd()))
	}

	// The shell doesn't wait for this program, so a Ctrl+C there is meant for
	// something else, and mustn't end the game. Notify drops what nobody reads.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)
}

// connected reports whether the standard handle std leads anywhere.
func connected(std uint32) bool {
	h, err := windows.GetStdHandle(std)
	if err != nil || h == 0 || h == windows.InvalidHandle {
		return false
	}
	_, err = windows.GetFileType(h)
	return err == nil
}
