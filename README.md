# KablaamEmu

An NES emulator for Windows that plays your games on an old wooden TV. Behind the TV is a debugger, which shows what the console is doing as it runs.

## What it plays

NES games in `.nes` files, on NROM cartridges only so far. Those are the simplest and mostly the earliest, such as Super Mario Bros. and Donkey Kong. Games on other cartridges, such as The Legend of Zelda and Super Mario Bros. 3, don't run yet: the list of ROMs shows them dimmed, and says why.

**No ROMs are included.** You need your own.

## Starting it

Extract the zip and run `kablaam.exe`. There is nothing to install. It needs 64-bit Windows 10 or later.

The first time, Windows SmartScreen may say "Windows protected your PC". It does that for any program that isn't signed with a paid certificate, and this one isn't. If you downloaded it from its own release page, choose **More info**, then **Run anyway**.

The TV starts on channel 3. Drop a ROM on the window, or press Ctrl+O to choose one.

## Controls

| NES | Keyboard | Gamepad |
|---|---|---|
| D-pad | W A S D | D-pad or left stick |
| A | K | Bottom button |
| B | J | Left button |
| Start | E | Start |
| Select | Q | Back |

The keys can't be changed yet.

| Key | What it does |
|---|---|
| Ctrl+O | Choose a ROM |
| F5 | Pause, and resume |
| - and = | Volume down and up |
| Alt+Enter | Fullscreen, and back |
| F1 | Open the debugger, and shut it |
| F10, F11, F12 | Step an instruction, a scanline or a frame |

Move the mouse to show the buttons along the bottom. They do most of the above, and also reset the game, turn the power off and open the Display settings, which have the TV's effects. Turn on "Reduce motion" there for less movement.

There is no way to save a game yet.

Your settings are kept in `%AppData%\kablaam\settings.json`. Delete that file to go back to the defaults.

## Building it

With Go installed, this plays a game from the source:

    go run ./cmd/kablaam path/to/game.nes

The command's documentation, in [cmd/kablaam/main.go](cmd/kablaam/main.go), covers its flags and the debugger. This builds the Windows download:

    go run ./cmd/release -version v1 -out <folder>

## What's next

More cartridge types, saves, and in time perhaps more consoles. The [roadmap](ROADMAP.md) has the plan, and what KablaamEmu will never be.

## How it was made

The author wrote the emulator's core by hand: the CPU, PPU, APU, bus and cartridges, all under `nes/`. AI agents wrote its tests and comments, and much of the tooling around it, such as the window and the debugger.

## Licence

The code is under the [MIT licence](LICENSE). These parts have their own:

- The TV and debugger art, by seanscott00: CC BY 4.0 ([TV](frontend/tv/model/README.md#licence), [debugger](internal/widget/kit/README.md#licence))
- The fonts in `internal/widget/fonts/`: the SIL Open Font License, beside each font
- The test ROMs in `testdata/roms/`: the `LICENSE` in each folder
- The diagrams in `docs/atlas/` include code from Archify, whose notices are in each page
