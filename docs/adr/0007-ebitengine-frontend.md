# Ebitengine for the Frontend

The Frontend uses Ebitengine (`github.com/hajimehoshi/ebiten/v2`) for the window, frame drawing, keyboard and gamepad input, and audio output. The Debugger's panels use `github.com/ebitengine/debugui`. The spike pinned Ebitengine v2.10.6 and debugui v0.3.1.

The author chose it after trying a spike (branch `prototype/frontend-ebitengine`, `cmd/frontend-prototype`). The spike put a fake Core inside the Frontend described by ADR 0006. It had a palette-index picture scaled 3x, a `debugui` panel beside it, a gamepad or the keyboard mapped to an NES controller byte, and a sine wave resampled to 48 kHz. The sine went through a ring buffer, with rate control and a fade to silence on underrun.

- **Pure Go on Windows**: no cgo, no DLLs, no C toolchain. It needs no change to `scripts/check.sh`.
- **It fits ADR 0006**: Ebitengine's fixed 60 Hz `Update` runs one `RunFrame`. The audio `Player` pulls stereo `float32` from an `io.Reader` on its own goroutine, and that reader is the ring buffer.
- **The Debugger lives in the same window**, as #63 decided: its `debugui` panels sit in trays around the game screen, as the spike's panel sat beside it. The CPU's tray is on the left, the PPU's on the right, and views of the PPU's memory below. The window grows around the picture as the trays slide open, so the picture stays still on screen (superseded by ADR 0008: the window now divides its own space, and the picture rescales as the trays slide in). Panels drawn over the game screen were tried first (#119) and dropped: they hid the picture they were there to explain.
- **Presentation effects have a home**: Kage shaders, Ebitengine's pure-Go shader language, can do display filters later without new dependencies.

## Considered Options

- **SDL3 via `Zyko0/go-sdl3`**: push audio suits an audio-paced loop, but ADR 0006 chose video pacing. It loads the SDL3 DLL at run time and has no cgo-free UI toolkit for the Debugger. It stays the fallback if Ebitengine hits a wall.
- **SDL2 (`veandco/go-sdl2`)**, **raylib-go**, raw GLFW with an audio library: ruled out in the research behind this decision (cgo, C-like APIs, or building the whole Frontend by hand). See branch `research/go-frontend-libraries`.

## Consequences

- debugui warns that "the API is subject to frequent changes". Keep it pinned, and treat each upgrade as a deliberate change.
- Ebitengine owns the main loop and the window. There is one window per process, so every Debugger view is a panel in that window.
- Audio crosses goroutines in exactly one place, the ring buffer, so that buffer needs a lock (or a lock-free design) and tests for both sides.
