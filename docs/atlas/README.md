# The atlas

Eighteen linked pages about the NES and how kablaam-emu rebuilds it. Start with `nes.html`, opened in a browser. The pages work offline.

- Click a part, then **Explain**, to read what the real chip does next to what the emulator does.
- The same panel lists the diagrams inside that part.
- A part with only one diagram inside opens it straight away. Alt-click it to see its panel instead.
- **Back to parent** returns to the diagram you came from.
- Each part links to the source lines that back it up.

## Pages

| Page | What it shows |
| --- | --- |
| `nes.html` | The whole console: every chip, and what passes between them |
| `heartbeat.html` | How one step keeps the CPU, PPU and APU in time |
| `cpu.html` | How the CPU runs one instruction |
| `memory-map.html` | What answers at each CPU address |
| `ppu.html` | The parts of the picture chip |
| `background.html` | From scroll position to background pixel |
| `sprites.html` | From 64 stored sprites to the 8 on a line |
| `frame.html` | One Frame on the clock, to scale |
| `scanline.html` | One Scanline on the clock, to scale |
| `apu.html` | The five sound channels and the mixer |
| `pulse.html` | Inside a pulse channel |
| `dmc.html` | Inside the sample channel, and why it stalls the CPU |
| `cartridge.html` | A mapper 0 cartridge, and what a mapper is |
| `controller.html` | How a button press reaches the game |
| `output.html` | From the Core to the window and speakers |
| `smb-frame.html` | One real Frame of Super Mario Bros., from the end of one picture to the jump in the next |
| `smb-frame-clock.html` | The same Frame on the clock, measured |
| `growth.html` | The build history, animated: the emulator as an exploded drawing that grows commit by commit |

## The Super Mario Bros. Frame

It is Frame 1375 of the Replay in `testdata/replays/`. Mario is running right, A goes down on that very Frame, the level scrolls and a new column goes in. The addresses, cycles and Scanlines were logged while kablaam-emu played the Replay. What each routine is for was worked out from what it reads and writes, helped by what is publicly known about the game's code.

## Where the emulator differs from the hardware

The main simplifications, each also noted on its page:

| Real NES | kablaam-emu |
| --- | --- |
| Every chip runs at once | The CPU runs a whole instruction, then the PPU and APU catch up (ADR 0002) |
| The PPU makes one pixel per Dot | Each Scanline is drawn whole at its Dot 0; other PPU events keep their exact Dot |
| Sprites are searched for over Dots 65-256 | The search runs at once, on Dot 256 |
| The sprite overflow flag has a bug | The flag is always right |
| A sample fetch stalls the CPU 1 to 4 cycles | Always 4 |
| 105 unofficial opcodes do something | They stop emulation with an error |
| Unmapped addresses return leftover bus values | They read as 0 |

## Updating

To bring `growth.html` up to date, run `go run ./docs/atlas/src/growth` from the repository root. It rereads the git history, so run it on `main`. The parts, wires and captions are in `src/growth/growth.json`, and the page itself is `src/growth/page.html`. It stops with an error if a file belongs to no part. Commits are named by hash, so rewriting history would break the captions. It doesn't draw the atlas's own files.

The other pages describe commit `586ad6c`, at the end of milestone 8. `src/` holds the source of each of them as JSON; the HTML is generated from it by the Archify skill, so edit the JSON and never the HTML.

1. Edit `src/<page>.json`. If the code moved, set `meta.repository.revision` to the new commit and correct the `sources` line numbers.
2. Run `node <archify>/bin/archify.mjs finalize <diagram_type> src/<page>.json <temp folder>/<page>.html --repo-root <repo> --quality showcase --json`.
3. When it passes, copy the HTML here. Archify also writes receipts beside its output, which don't belong in the repo.

On Windows, Node 22.13.1 makes every `finalize` fail with `finalize-receipt-changed-during-inspection`, because its `lstat` and `fstat` report different device numbers for the same file. A different Node version may avoid it (not tried). This set was built with a small preload script that made both report 0. Build into a separate folder per page to run several at once.
