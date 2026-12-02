# MMC3 IRQ via reported A12 levels

The PPU tells its cartridge every change of **A12**, the PPU address line that selects the pattern table. It does this through one method on its cartridge interface that takes the new level and the PPU's running Dot count. The running Dot count is a `uint64` that only grows; it is exported state, so Save states carry it. The PPU reports only changes, and knows nothing about MMC3. NROM and MMC1 ignore the calls. MMC3 does what the hardware does with the line: it detects rising edges, filters them, and clocks its Scanline counter.

A12 has two sources:

- **While the PPU isn't fetching** (rendering disabled, or Scanlines 240–260), A12 is bit 12 of `v`. `$2006` writes and `$2007` increments move it, and the PPU reports each change when it happens.
- **While the PPU is fetching** (rendering enabled on Scanlines 0–239 and the pre-render line 261), A12 follows the fetch schedule, not `v`. The schedule is 8-Dot fetch groups: 32 background groups at Dots 1–256, 8 sprite groups at Dots 257–320, and 2 background prefetch groups at Dots 321–336. In each group, A12 goes to the level of that group's pattern table at the group's 4th Dot and back to low at its 8th. Background groups use the `$2000` background table. Sprite groups use the `$2000` sprite table for 8×8 sprites; for 8×16 sprites each slot uses tile bit 0 of the sprite in that slot for the next Scanline, and an empty slot fetches tile `$FF`, which is in `$1000`. The PPU reports each change on its exact Dot (ADR 0002), while it still draws each Scanline whole.

Turning rendering on or off switches A12 between the two sources, and the switch can itself be a reported change.

MMC3 counts a rising edge only if A12 has been low for at least **10 Dots**. This stands in for the hardware's "low for three falling edges of M2" and matches Mesen2's A12 watcher. On a counted edge it follows Rev B behavior: it reloads the counter from the latch if the counter is 0 or a reload is pending, otherwise it decrements, and it asserts its IRQ when the counter reaches 0 with IRQs enabled. The cartridge exposes the IRQ as `IRQ() bool`, and the `Console` ORs it into the CPU's `IRQ` after each catch-up (ADR 0003).

These rules give 241 clocks per rendered Frame, at Dot 260 with sprites at `$1000` and the background at `$0000` (SMB3's setup), or Dot 324 with the tables the other way round. Mid-group low gaps last about 4 Dots and are filtered out. CPU-driven gaps last at least 12 Dots and are counted. We chose this because it is the only single mechanism that passes `mmc3_test_2` 1, 2, 3 and 5. Those tests clock the counter through `$2006`/`$2007` as well as through rendering. It also keeps the filter, an MMC3 property, out of the PPU.

## Considered Options

- **A per-Scanline hook** (`Scanline()` at about Dot 260 while rendering, which ADR 0003 first named; FCEUX's approach): the simplest option, and enough for SMB3. It misses every `$2006`/`$2007` edge, so it fails `mmc3_test_2` 1 and 3, and it is wrong whenever the background is at `$1000`.
- **A hook plus A12 notifications for `$2006`/`$2007`**: passes the Gates, but there are two paths into one counter, and the mapper has to reconcile them.
- **One high/low span per fetch phase** instead of per fetch group: far fewer calls, but the PPU would have to know where MMC3's filter merges edges, and it gets 8×16 sprites from both tables wrong.
- **Reporting full PPU addresses**: more general (MMC2 and MMC4 latch on particular addresses), but those mappers are out of scope, and under whole-Scanline drawing there is no real per-fetch address to report.

## Consequences

- Each piece is built and unit-tested where it lands (`docs/plan/milestones.md`): the interface method and the `v` source in milestone 3, background group edges in milestone 4, sprite group edges in milestone 5, and the filter, counter and IRQ in milestone 13. Until milestone 13, PPU unit tests check the calls against a fake cartridge that records them.
- At most about 80 calls per Scanline, and 16 with SMB3's table setup. The cost is negligible.
- 8×16 sprite groups need the next Scanline's sprites by Dot 257. The PPU already holds OAM, so this is a lookup, not per-Dot evaluation.
- A register write that ADR 0002 applies early can move a rendering-on/off switch, and so an edge, by up to about 21 Dots. `mmc3_test_2` 4-scanline_timing stays a Landmark.
