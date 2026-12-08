package frontend

// SetWindow swaps the OS window for w, so the external tests can see how the
// Debugger's trays move and resize it. It lives in a _test.go file, so it
// isn't part of the package's API. A caller outside the package can't name
// window, but can still pass any value that has its methods.
func (g *Game) SetWindow(w window) { g.window = w }
