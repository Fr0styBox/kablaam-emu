# kablaam-emu

An NES emulator written in Go. It is a hobby project, and a way to learn Go.

## How it was made

The author wrote the emulator's core by hand: the CPU, PPU, APU, bus and cartridges, all under `nes/`. AI agents wrote its tests and comments, and much of the tooling around it, such as the window and the debugger.

## Licence

The code is under the [MIT licence](LICENSE). These parts have their own:

- The TV and debugger art, by seanscott00: CC BY 4.0 ([TV](frontend/tv/model/README.md#licence), [debugger](internal/widget/kit/README.md#licence))
- The fonts in `internal/widget/fonts/`: the SIL Open Font License, beside each font
- The test ROMs in `testdata/roms/`: the `LICENSE` in each folder
- The diagrams in `docs/atlas/` include code from Archify, whose notices are in each page
