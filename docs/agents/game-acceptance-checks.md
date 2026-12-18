# Game acceptance checks

How a **Target game** is proven playable. Decided in [Game acceptance check approach](https://github.com/seanscott00/kablaam-emu/issues/9). Judging reuses the **Test-ROM harness** (`docs/agents/test-rom-harness.md`).

## Approach

- The author plays the game's checklist route once in the Frontend's record mode. That run proves the milestone.
- The recording becomes a **Replay** with human-approved checkpoint hashes. From then on it runs headless and keeps the game proven.
- Replays are only recorded in this emulator. Movies from other emulators (e.g. FCEUX `.fm2`) would desync because the timing differs.
- Audio is judged by ear during the recorded run. Replays hash only frames.

## Routes

A route covers the hardware demands of its game, not the whole game:

- **Super Mario Bros.**: title → 1-1 with a steady status bar (sprite-0 split) and horizontal scrolling → down the pipe to the underground bonus room and back out → grab a power-up → flagpole → 1-2 starts.
- **Metroid**: title → start → Brinstar with horizontal and vertical scrolling (runtime mirroring switch) → collect the Morph Ball → enter a password from the title screen.
- **The Legend of Zelda**: create a save file with name entry → overworld scrolling with a steady status bar (sprite-0 split) → enter a cave and Level 1 → save and quit → power-cycle → the save loads (**Battery save**).
- **Final Fantasy**: create the party → Coneria dialogue box and screen wipe (cycle-counted raster effects) → one battle → save at the inn → power-cycle → the save loads.
- **Super Mario Bros. 3**: title → World 1 map → finish 1-1 with a stable status bar (MMC3 IRQ) and 8x16 sprites → back on the map.

## As Gates

- During the milestone, the **checklist** is the Gate. It's a task list on the milestone's Gate issue (see `docs/plan/milestones.md`), ticked off during the recorded run.
- When the milestone closes, the **Replay** joins `TestGames`. It stays a Gate for every later milestone.

## ROM dumps

- Commercial ROMs are never committed. They live outside the repo (which sits under OneDrive) in the folder named by `KABLAAM_GAMES`.
- Each game is pinned by the SHA-256 of one specific dump (revision). A ROM with the wrong hash is refused. If the variable is unset or a ROM is missing, `TestGames` calls `t.Skip` with a message saying what's missing.
- The hash is **headerless**: strip the 16-byte iNES/NES 2.0 header, then hash PRG followed by CHR, sized as the header declares. A 512-byte trainer and any bytes after CHR are not hashed. Sizes are read from the iNES 1.0 fields only, which is right for any dump under 4 MiB of PRG (all the targets). Header bytes for the same game data differ between sources (No-Intro, GoodNES, the disassemblies), so a headered hash would refuse a good dump. Check a dump with `go run ./cmd/fetchtestdata -hash-file <path>`, which prints its headerless SHA-256.
- Pinned dumps, chosen in [Target game ROM revisions and hashes](https://github.com/seanscott00/kablaam-emu/issues/14) and [Super Mario Bros. ROM revision, hash and hardware demands](https://github.com/seanscott00/kablaam-emu/issues/17). Confirm each against your own dump the first time; the SHA-256 values have only one source.

| Game | No-Intro dump | Headerless SHA-256 |
|---|---|---|
| Super Mario Bros. | `Super Mario Bros. (World)` | `fcb6a0ef3a20c19b356005fbb21dc8009563b1cb5a9aaebc8e9386b4a8c5912e` |
| Metroid | `Metroid (USA)` | `649db8035018f2512ccea70aca6606c3b3a6988cd9ed43953b38dc5103dec7bb` |
| The Legend of Zelda | `Legend of Zelda, The (USA)` (PRG0) | `085e5397a3487357c263dfa159fb0fe20a5f3ea8ef82d7af6a7e848d3b9364e8` |
| Final Fantasy | `Final Fantasy (USA)` | `fa456d852372173ea31b192459ba1a2026f779df67793327ba6e132476c1d034` |
| Super Mario Bros. 3 | `Super Mario Bros. 3 (USA) (Rev 1)` (PRG1) | `959fdd32c71735d6fb2bd16a646d39f4ee65623273dd035e6a968e991bd13ef8` |

## Replay files

- `testdata/replays/<game>.replay`, plain text, committed. It holds only the author's inputs and no game content.
- `TestGames` pairs each Replay with the ROM of the same name: `<game>.replay` is played on `$KABLAAM_GAMES/<game>.nes` (`SuperMarioBros.replay` on `SuperMarioBros.nes`). Name the recording after the author's dump file. A mismatch shows only as a skip ("missing").
- The header is two lines: `kablaam-replay 1`, then `rom <headerless SHA-256>`.
- Buttons are eight characters, `RLDUTSBA` in that order, with `.` for a button not held (`....T...` is Start).
- `checkpoint <label>` takes an optional approved frame hash after the label (`checkpoint <label> <hash>`); one without it fails until approved.
- Parsing and writing live in `internal/replay`, apart from `internal/testroms`, so the Frontend's record mode doesn't import the harness.
- The body has one line per event, in frame order:
  - `<frame> <buttons>`: the player 1 button state, held until the next change.
  - `<frame> power`: a power cycle that keeps Battery save RAM.
  - `<frame> reset`: a soft reset (`Console.Reset()`).
  - `<frame> checkpoint <label>`: a frame-hash check at that frame.
- `replay.Press` carries the event kind, so test-ROM input scripts and Replays share one type.

## Start state

- Recording and Replay always start from deterministic power-on with zeroed Battery save RAM. They ignore any `.sav` on disk, and nothing is primed.
- In record mode the Frontend refuses to load Save states or `.sav` files, because the input file alone couldn't reproduce the run.
- Final Fantasy's cold-boot check of uninitialised RAM (`$F9`) therefore always sees zero.

## Checkpoints

- While recording, the author marks each checklist item with a Frontend hotkey, which writes a `checkpoint` line. The final frame is always a checkpoint.
- A checkpoint with no hash, or a mismatched one, fails. The harness writes `testdata/out/<game>-<label>.png` and prints the actual hash. The author approves hashes by looking at the PNGs, the same flow as the frame-hash judge.

## Running

- `TestGames` lives in `internal/testroms`, alongside `TestROMs`. It has one `t.Parallel()` subtest per game and skips under `-short`.

## When a Replay breaks

A legitimate Core fix can shift timing and desync a Replay.

- **The checkpoint shows the right moment, rendered differently**: re-approve the hash.
- **The run went off route**: re-record by playing the checklist again. Never hand-edit the inputs.
