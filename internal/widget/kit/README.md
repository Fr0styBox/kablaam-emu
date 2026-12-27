# The bench's kit of parts

The modelled parts that the Debugger's trays, wells and controls, and the mainframe and bezel round them, are drawn from (`docs/design/ui.md`, 2, *Shape*). The control strip and the idle TV's prompt use them too. It is an original design that copies no real instrument, and has no brand or logo.

| File | What it is | How it is drawn |
|---|---|---|
| `build_kit.py` | The script that models and renders every part in Blender | |
| `module.png` | A tray, with 16 px of shadow round it | nine-slice |
| `powder.png` | The grain of a tray's face, 256 x 256 | repeated |
| `well.png` | A well, with 1 px of lip round it | nine-slice |
| `key-up.png`, `key-down.png`, `key-selected.png`, `key-disabled.png` | A key: raised, pushed in, selected, and flush because it can't be pressed | nine-slice |
| `key-held.png` | A controller's button held down, in the Input tab | nine-slice |
| `round-up.png`, `round-held.png` | A controller's round button, up and held | fixed |
| `led-lit.png`, `led-unlit.png` | A channel's LED in the Audio tab | fixed |
| `mainframe.png` | The mainframe's crackle finish, behind the trays, 256 x 256 | repeated |
| `bezel.png`, `bezel-thin.png` | The bezel round the picture, 28 or 7 px wide, with its hole left open | nine-slice |
| `handle.png` | A handle on the mainframe, with its shadow | nine-slice |
| `vent.png` | One louvre of the mainframe's vents | nine-slice |
| `screw.png` | A screw on the mainframe | fixed |

`../kit.go` has how far in each part is cut, and draws them; `../mainframe.go` has the mainframe's, the bezel's and the fittings'.

## How it was made

`build_kit.py` models each part from code, with procedural materials: no photos, textures or models from anywhere else. It was written with an AI agent, to the author's direction, first for the prototype on the branch `prototype/debugger-bench`. The renders are Blender 5.3's Cycles at 512 samples, about 25 seconds for all of them:

    blender -b --factory-startup -P build_kit.py -- OUT_DIR 512 [PART...]

- **1 unit is 1 window pixel**, seen square on, so a part is drawn at its own size and only its middle is stretched.
- **The lights are suns and an even sky**, so brightness depends on which way a face points and not on where it is. That is what lets a part stretch without a visible gradient. They are balanced so that a face toward the viewer renders in its own colour, which keeps it true to the design's tokens.
- **The textures' noise is wrapped** so that their opposite edges meet.

After a new render, run `go test ./internal/widget`. It checks that text can be read on every part, that no part shows a gradient where it stretches, and that neither texture has a seam.

## Licence

The files in the table are by [seanscott00](https://github.com/seanscott00), licensed under [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/) (CC BY 4.0, [legal code](https://creativecommons.org/licenses/by/4.0/legalcode)). You may share and change them, commercially too, if you give credit, link to the licence and say what you changed.
