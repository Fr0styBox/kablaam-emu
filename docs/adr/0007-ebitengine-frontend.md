# Ebitengine for the Frontend

The Frontend uses Ebitengine (`github.com/hajimehoshi/ebiten/v2`) for the window, frame drawing, keyboard and gamepad input, and audio output. The Debugger's panels were first built with `github.com/ebitengine/debugui`; they move to custom widgets drawn on Ebitengine (see *UI substrate* below). The spike pinned Ebitengine v2.10.6 and debugui v0.3.1.

The author chose it after trying a spike (branch `prototype/frontend-ebitengine`, `cmd/frontend-prototype`). The spike put a fake Core inside the Frontend described by ADR 0006. It had a palette-index picture scaled 3x, a `debugui` panel beside it, a gamepad or the keyboard mapped to an NES controller byte, and a sine wave resampled to 48 kHz. The sine went through a ring buffer, with rate control and a fade to silence on underrun.

- **Pure Go on Windows**: no cgo, no DLLs, no C toolchain. It needs no change to `scripts/check.sh`.
- **It fits ADR 0006**: Ebitengine's fixed 60 Hz `Update` runs one `RunFrame`. The audio `Player` pulls stereo `float32` from an `io.Reader` on its own goroutine, and that reader is the ring buffer.
- **The Debugger lives in the same window**, as #63 decided: its `debugui` panels sit in trays around the game screen, as the spike's panel sat beside it. The CPU's tray is on the left, the PPU's on the right, and views of the PPU's memory below. The window grows around the picture as the trays slide open, so the picture stays still on screen (superseded by ADR 0008: the window now divides its own space, and the picture rescales as the trays slide in). Panels drawn over the game screen were tried first (#119) and dropped: they hid the picture they were there to explain.
- **Presentation effects have a home**: Kage shaders, Ebitengine's pure-Go shader language, can do display filters later without new dependencies.

## UI substrate

The design in `docs/design/ui.md` (ADR 0008) is built from custom widgets: the Frontend's own small set of controls, drawn with Ebitengine's `vector` and `text/v2` packages, with Kage shaders for picture effects. No widget library. The author chose this after a prototype ([UI substrate](https://github.com/seanscott00/kablaam-emu/issues/149), branch `prototype/ui-substrate`, `cmd/ui-substrate-prototype`). It built the CPU tray twice from a real Console, once custom and once in ebitenui, with the explain line's hover and pin, breakpoint gutter clicks and the value flash working in both.

- **The design's rules are easy to draw directly**: two type families at four sizes, a channel colour per chip, 1 px rules, 3 px control radius, values flashing in wells. The custom tray took about a third of the ebitenui tray's code.
- **The hard parts aren't widgets anyway**: the raster ruler, the grid overlay, the Console view's frame and effects, and the eased transitions are plain Ebitengine drawing whichever library draws the trays.
- **Still to build**: keyboard focus with the design's visible outline, and text fields (Run to Frame). These are what a library would have given for free.

**Amended in milestone 8.5** ([Debugger as a modelled oscilloscope bench](https://github.com/seanscott00/kablaam-emu/issues/291)): the custom widgets draw trays, wells and controls from nine-slice images of modelled parts (`internal/widget/kit`), in place of vector shapes with 1 px rules. They are still the Frontend's own widgets, with no library: the image is only a control's surface, and values, labels, flashes and channel marks are drawn live on top.

Considered:

- **A debugui fork**: debugui has one bitmap font, one unexported style, no colour per widget and no rounded controls. A fork would rewrite its whole drawing layer and keep only its layout and input. Dropped before prototyping.
- **ebitenui v0.7.3**: themable, with focus and text inputs, but every look is a nine-slice image, so a flash or a 1 px rule means building images, and its grid layout stretched rules and ticks until each was given a maximum size. It felt worse to use.

## Considered Options

- **SDL3 via `Zyko0/go-sdl3`**: push audio suits an audio-paced loop, but ADR 0006 chose video pacing. It loads the SDL3 DLL at run time and has no cgo-free UI toolkit for the Debugger. It stays the fallback if Ebitengine hits a wall.
- **SDL2 (`veandco/go-sdl2`)**, **raylib-go**, raw GLFW with an audio library: ruled out in the research behind this decision (cgo, C-like APIs, or building the whole Frontend by hand). See branch `research/go-frontend-libraries`.

## Consequences

- debugui warns that "the API is subject to frequent changes". Keep it pinned, and treat each upgrade as a deliberate change, until the Debugger's panels are rebuilt on custom widgets and it is removed.
- The fonts (Atkinson Hyperlegible Next and Mono, Departure Mono) are SIL OFL and embedded in the binary, with their licences beside them.
- Ebitengine owns the main loop and the window. There is one window per process, so every Debugger view is a panel in that window.
- Audio crosses goroutines in exactly one place, the ring buffer, so that buffer needs a lock (or a lock-free design) and tests for both sides.
