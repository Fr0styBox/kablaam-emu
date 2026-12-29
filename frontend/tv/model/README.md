# The Console view's TV

An original late-80s wood console TV, drawn round the picture in the Console view (`docs/design/ui.md`, 4.2). It copies no real set, and has no brand or logo.

| File | What it is |
|---|---|
| `build_tv.py` | The script that builds the model in Blender: its shapes, materials, lights and camera |
| `tv-frame.png` | The render, 2560 x 1720, that the Frontend embeds. The background and the TV's screen are transparent |

## How it was made

`build_tv.py` models the whole set from code, with procedural materials: no photos, textures or models from anywhere else. It was written with an AI agent, to the author's direction, for a prototype of the Console view. The render is Blender 5.3's Cycles at 128 samples:

    blender -b --factory-startup -P build_tv.py -- OUT_DIR 2560 128

It also saves the scene as `OUT_DIR/tv.blend`, to open in Blender. That file isn't kept here: the script rebuilds it, and Blender writes the folder's path into it.

The PNG's text notes (paths, dates, render times) were removed afterwards; its pixels are as rendered.

After a new render, run `go test ./frontend/tv`. It checks the image's size and where its screen is against `art.go`, and prints the new numbers if they moved.

## Licence

The two files in the table are by [seanscott00](https://github.com/seanscott00), licensed under [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/) (CC BY 4.0, [legal code](https://creativecommons.org/licenses/by/4.0/legalcode)). You may share and change them, commercially too, if you give credit, link to the licence and say what you changed.
