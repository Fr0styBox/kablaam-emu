# kablaam-emu

A hand-written NES emulator that plays real cartridge ROMs by reproducing the console's observable behavior.

## Language

### Code ownership

**Core**:
The emulation itself (CPU, PPU, APU, bus, cartridge and mappers), written by hand by the project's author, test-first.
_Avoid_: engine, backend

**Tooling**:
Everything that reads or drives the Core without changing how it emulates: save states, the Debugger, the frontend. Agents may write Tooling.
_Avoid_: extras, add-ons

**Frontend**:
The Tooling that presents the Core to a player: window, frame drawing, controller input, audio output. Shared across Systems; each System supplies its own picture, input and frame art.
_Avoid_: UI, shell, host

**Debugger**:
The Tooling inside the Frontend's window that pauses, steps and inspects the running Core. Shared across Systems; each System supplies its own panels.
_Avoid_: debugger UI, monitor, inspector

### Systems and views

**System**:
An emulated console or handheld, each with its own Core. The NES is the first; others may follow.
_Avoid_: platform, machine, emulator

**System picker**:
The Frontend's first screen, where the player chooses a System.
_Avoid_: launcher, menu, home screen

**Console view**:
The Frontend's default view: the System's picture inside its TV or handheld frame, with display effects. Opening the Debugger leaves it for the plain picture.
_Avoid_: TV mode, CRT view, play mode

### Working method

**Unit of work**:
A small, nameable slice of Core behavior (e.g. "LDA addressing modes", "PPUCTRL register") worked through one test at a time.
_Avoid_: task, story, feature

**Test list**:
The full set of tests an agent proposes for a Unit of work before the first one is written.
_Avoid_: test plan, spec

**Test-ROM harness**:
The headless runner that executes community test ROMs against the Core and checks their reported result.
_Avoid_: integration suite, ROM runner

**Gate**:
A test ROM or Game acceptance check that must pass for a milestone to count as done.
_Avoid_: exit criteria, blocker

**Landmark**:
A test ROM the Core is not yet expected to pass, kept as a marker of a future accuracy upgrade.
_Avoid_: stretch goal, known failure

**Game acceptance check**:
A checklist route through one Target game that proves it playable: first by the author playing the route, then kept proven by its Replay.
_Avoid_: playtest, smoke test

**Replay**:
A recorded sequence of player inputs, power cycles and resets that reproduces a session on the Core from power-on, without a player.
_Avoid_: movie, TAS, demo

**Story note**:
A per-milestone record of the human side of the build (firsts, hard parts, insights, Go learned, quotes), kept for a narrated video after v1. Drafted by the agent at Gate close, finished by the author.
_Avoid_: journal, diary, devlog

### Time

**CPU cycle**:
One clock of the NES CPU; the unit instruction costs and DMA stalls are counted in.
_Avoid_: tick, clock

**Dot**:
One clock of the PPU, three per CPU cycle; most visible dots produce a pixel, but not all dots do.
_Avoid_: PPU cycle, pixel

**Scanline**:
One row of PPU time, 341 Dots long; 240 of them are visible.
_Avoid_: line, row

**Frame**:
One full PPU pass of 262 Scanlines, beginning a new picture.
_Avoid_: field

### Emulation

**Behavioral emulation**:
Reproducing what the NES does as seen by software, not how its circuits do it; signal-level detail is modeled only when a game's behavior depends on it.
_Avoid_: circuit emulation, hardware-accurate

**Target game**:
One of the five games that define done: Super Mario Bros., Metroid, The Legend of Zelda, Final Fantasy, Super Mario Bros. 3.
_Avoid_: test game

**Mapper**:
The cartridge hardware that maps the cartridge's PRG and CHR banks into the console's address spaces, identified by its iNES mapper number (NROM, MMC1, MMC3, ...).
_Avoid_: MMC (names only Nintendo's chips), board

**A12**:
PPU address line 12, which selects the pattern table: low for $0000–$0FFF, high for $1000–$1FFF. MMC3 watches its rising edges to count Scanlines.
_Avoid_: bit 12 (ambiguous with `v`'s bit 12, one of A12's two sources)

**Battery save**:
Cartridge memory a game expects to persist across power cycles, as Zelda and Final Fantasy use.
_Avoid_: SRAM save (ambiguous with Save state)

**Save state**:
A Tooling snapshot of the entire emulated machine at an instant, restorable later.
_Avoid_: snapshot, quicksave, savegame

**Unofficial opcode**:
One of the 105 CPU opcodes the 6502 designers left undocumented, which the hardware nonetheless executes; distinct from the 151 official opcodes.
_Avoid_: illegal opcode, undocumented instruction
