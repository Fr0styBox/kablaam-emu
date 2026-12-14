package debugger

import "github.com/hajimehoshi/ebiten/v2"

// CompileGridShader compiles the grid overlay's Kage shader, so the external
// tests can check it compiles without a window to draw it in.
func CompileGridShader() (*ebiten.Shader, error) { return ebiten.NewShader([]byte(gridShaderSource)) }
