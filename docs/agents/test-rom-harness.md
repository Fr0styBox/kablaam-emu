# Test-ROM harness

How the **Test-ROM harness** runs community test ROMs against the Core. Decided in [Test-ROM harness design](https://github.com/seanscott00/kablaam-emu/issues/8). Which ROMs gate which phase: [Community test-ROM catalogue](https://github.com/seanscott00/kablaam-emu/issues/3).

## Ownership and growth

- The harness is **Tooling**, so agents write it outside the test-first loop, as `ready-for-agent` issues.
- It grows one judge at a time. `cmd/fetchtestdata` first appears in the CPU milestone, fetching SingleStepTests data only. The first harness issue, opened when the Console + NROM milestone starts, builds the manifest, extends `cmd/fetchtestdata` to test ROMs, and adds the golden-log judge. The `$6000`, zero-page, frame-hash and report-only judges each get their own issue when the first milestone that needs them starts. No judge is built ahead of time against Core APIs that don't exist yet.

## Layout

- `internal/testroms`: the **manifest**, a typed Go table with one entry per ROM (path, source URL, SHA-256, judge, `Gate` or `Landmark`, frame budget, optional input script). It also holds the fetch and cache logic.
- `internal/testroms/harness_test.go`: the harness. It sees only exported Core identifiers, the same view as any other Tooling.
- `cmd/fetchtestdata`: a thin `main` over `internal/testroms`.
- `testdata/roms/<suite>/`: committed MIT/zlib ROMs (Holy Mapperel, AccuracyCoin, the SingleStepTests subset), each with its LICENSE file. Their manifest `Asset` has no URL, so `cmd/fetchtestdata` skips it and the harness reads it from here. `TestCommittedAssetsMatchPins` checks each one's hash and LICENSE, even under `-short`.
- `internal/palette`: the fixed NES palette (64 colours, plus emphasis) that turns a frame buffer into RGB. The harness's PNGs and the Frontend both use it.
- `testdata/cache/<suite>/`: fetched ROMs, gitignored. blargg's suites come from the `christopherpow/nes-test-roms` mirror pinned to a commit hash, and nestest comes from qmtpro. A file whose SHA-256 doesn't match is refused.
- `testdata/out/`: gitignored. The harness writes PNGs here.

### Pinning a new ROM

- **From the blargg mirror:** run `go run ./cmd/fetchtestdata -hash <mirror path>`, e.g. `-hash cpu_reset/registers.nes`. It downloads the file from the commit the manifest already pins (`blarggCommit`) and prints the path, URL, SHA-256, size, iNES mapper and PRG/CHR sizes, then a `blargg("<path>", "<sha256>"),` call to paste into the entry in `internal/testroms/manifest.go`. The entry's name, Kind, judge and frame budget are still yours to write. To find a path, list the mirror's tree at that commit with `gh api repos/christopherpow/nes-test-roms/git/trees/<commit>?recursive=1`.
- **A local file** (a ROM from another source, or a game dump): `go run ./cmd/fetchtestdata -hash-file <path>` prints the same fields plus the **headerless** SHA-256 that game dumps are pinned by (see `docs/agents/game-acceptance-checks.md`).
- **A committed ROM:** copy it and its LICENSE into `testdata/roms/<suite>/`, pin it with `-hash-file`, and give its `Asset` a `Path` under `testdata/roms` and no URL (as `holyMapperel` in `manifest.go` does).
- **Every file that holds a pin must be in the `actions/cache` key** in `.github/workflows/ci.yml`. Today those are `internal/testroms/singlesteptests.go` and `internal/testroms/manifest.go`. If pins move to a new file and the key doesn't hash it, CI keeps serving the old cache, and the new ROMs show as missing instead of being fetched.

## Running under go test

- There is one `TestROMs`, with one `t.Parallel()` subtest per manifest entry, named `<suite>/<rom>` (e.g. `blargg/instr_test/01-basics`). Run one ROM with `-run TestROMs/nestest`.
- The whole test skips under `-short`, so the unit-test loop stays fast.
- A missing ROM calls `t.Skip("missing; run go run ./cmd/fetchtestdata")`.
- An `*UnknownOpcodeError` from `Step` stops that ROM at once. Its message (opcode, PC, frames run) becomes the failure reason.

## Gates and Landmarks

- Every entry is a `Gate` or a `Landmark`.
- A Gate ROM enters the manifest when its milestone **starts**, but as a `Landmark`, since CI runs every ROM and a red Gate would fail every Unit PR until the milestone is done. It is promoted to `Gate` once it passes, at the latest when the Gate issue closes. A Gate ROM that already passes when it is added enters as a `Gate`, and a planned Landmark that passes is promoted too. Gates for later milestones are listed in `docs/plan/milestones.md` and on their Gate issues, not in the manifest.
- A `Landmark` runs. If it fails, it calls `t.Skip("Landmark: <reason>")` and never fails the run. If it passes, it shows as PASS and logs "Landmark now passes; consider promoting".
- ROMs that a correct emulator *can't* pass are left out of the manifest, with a comment saying why (e.g. `mmc3_test_2` test 6, which tests the alternate MMC3 revision).

## Judges

### Golden log (nestest)

- Set `CPU.PC = 0xC000` (automation mode) and run.
- Before each instruction, compare PC, A, X, Y, P, SP and CYC with the matching `nestest.log` line. The PPU scanline/dot columns are compared too when the entry's PPU flag is on, as it is for nestest. Opcode bytes and disassembly text are ignored.
- Stop at the first mismatch and show the expected and actual lines side by side.
- Lines 1–5003 are the Gate. Lines 5004 and later are a separate Landmark subtest (unofficial opcodes).
- Then assert `$02 == $03 == $00`.

### `$6000` status (blargg)

- Step until the signature `DE B0 61` appears at $6001–3. Before it appears, the status byte means nothing.
- Then step until the status at $6000 is no longer `$80`.
- `$81`: run about 6 more frames (at least 100 ms), call `Console.Reset()`, and continue.
- `$00` is a pass. Any other code is a fail, reported with the code and the null-terminated text at $6004.
- Each entry has a **frame budget** (default 600 frames, about 10 s emulated; overridable per entry). Running past it is a fail that reports the $6004 text so far.
- Frames are counted on the PPU's frame counter (`Console.PPU.Frame`), from the frame the `Console` is in when the judge starts. The budget runs out as frame *start + budget* begins. Every judge that runs by frames counts them this way.

### Zero-page (blargg 2005 PPU ROMs)

- blargg_ppu_tests_2005 leaves its result at `$F0`; sprite_hit_tests_2005 and sprite_overflow_tests leave theirs at `$F8`.
- Run the entry's frame budget, then `Peek` the result byte. `1` is a pass; any other value is a fail, reported with the value (the ROM's error code).
- This lets these ROMs gate before the PPU renders, instead of being judged by frame hash.

### Frame hash (screen-only ROMs, Holy Mapperel)

- Run the entry's N frames (its frame budget), then take SHA-256 over the frame buffer (palette indices plus emphasis bits): `testroms.HashFrame`, which hashes each pixel as two bytes, low byte first, row by row from the top left.
- Expected hashes are **approved by a human**, never recorded automatically. If an entry has no `Hash`, or the hash doesn't match, the harness writes the frame to `testdata/out/<name>.png` (`testroms.WritePNG`, through `internal/palette`), prints the actual hash, and fails. The author looks at the PNG and, if it shows a pass, pastes the hash into the entry's `Hash` in the manifest.
- A Landmark's failure is a skip, so the hash and PNG path show in its `Landmark:` skip message: run it with `-v -run TestROMs/<name>` to see them.

### Report-only (AccuracyCoin)

- `testroms.ReportOnly` (`JudgeReportOnly`): run the input script (press Start), run N frames, write `testdata/out/<name>.png`, and always `t.Skip("Landmark scorecard: see testdata/out/<name>.png")`. It plays only `Buttons` presses, and refuses power cycles, resets and checkpoints.
- If the run stops early (today AccuracyCoin hits an unofficial opcode in Frame 93), the picture it reached is still written and the skip message gives the reason and the PNG's path.
- If AccuracyCoin's RAM result layout is ever found, a pass-count judge can replace this one.

## Input scripts

- An entry may carry `Input []Press`, where each `Press` is `{Frame int; Kind; Buttons nes.Buttons; ...}` for player 1.
- A press is applied at the start of its frame and held until the next press.
- `Press` also carries an event (power cycle, reset, checkpoint) so **Replays** share the type. See `docs/agents/game-acceptance-checks.md`.

## What the harness needs from the Core

Agents can't change the Core, so each of these becomes a Test-list item on the Core **Unit of work** that first needs it:

- `Console.Reset()`: a soft reset.
- `Console.Peek(addr) byte`: a read with no side effects (reading $2002 through the bus would clear vblank), used for $6000–$60FF and $02/$03.
- An exported PPU frame counter that the harness watches to find frame boundaries.
- An exported total CPU cycle count on the `Console`, starting at 7 after power-on's reset sequence: nestest's `CYC` column, and the clock for the `$81` reset delay, which blargg gives in milliseconds. `cpu.Step` returns only one instruction's cycles.
- NROM always maps 8 KiB of PRG-RAM at $6000, and supports 8 KiB of CHR-RAM when the header declares no CHR-ROM (the 2005 PPU ROMs need it).
- Controller button state as an exported field.
- **Determinism**: power-on RAM, PPU and register state are fixed values (zeros, apart from documented power-on registers). The Core has no randomness and no wall-clock input. Any future RAM randomization would be a Tooling option, off by default.

Free under the state rule (ADR 0003): setting `CPU.PC`, and reading the registers, the cycle count and the PPU scanline/dot.
