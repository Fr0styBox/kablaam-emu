# Tooling observes PPU events through an optional observer

The PPU reports two kinds of event to an optional **observer** that Tooling supplies:

- **Register written**: the register, the value, and the Scanline and Dot the write takes effect at. Under ADR 0002 that is the PPU's position when the instruction starts, since the PPU catches up afterwards. The PPU reports from `WriteRegister`, so an OAM DMA arrives as 256 `$2004` writes, and Tooling can group them.
- **Scanline drawn**: the Scanline and the `V` and `X` it was drawn with, reported as each visible Scanline is drawn whole (ADR 0002).

The observer is wiring, not state (ADR 0003): an unexported field the PPU holds, set through a method, and nil by default, so a PPU with no observer does nothing extra beyond a nil check. Save states don't carry it, and Tooling attaches it again after a load, as it calls `Connect` again. The author writes it test-first like any Core Unit of work. The exact method signatures belong to that Unit's Test list.

Tooling needs this because the Debugger's raster ruler ticks the Scanlines where a PPU register was written, and its tile grid marks real background tile edges, which move with the scroll on each Scanline (split screens such as Super Mario Bros.' status bar). Neither is state: a write is an event, and the scroll a Scanline was drawn with is gone once the PPU moves on. Everything else the ruler shows is state that Tooling checks between the instruction Steps the Debugger already runs: NMI (`PPU.NMI()`), the cartridge's IRQ (`IRQ()` on the Mapper Tooling passed to `New`, once a Mapper has one: MMC3, milestone 13), sprite 0 hit, and breakpoint hits. Those are accurate to one instruction, which is enough for a ruler with one row per Scanline.

This refines the rule that the Core keeps its state in exported structs so Tooling needs no Core changes. State is exported; an event Tooling can't infer from state comes through an observer the author writes. Tooling still never changes how the Core emulates.

## Considered Options

- **Tooling works it out with no Core change**: before each Step, decode the instruction at PC and work out its effective address to find register writes. For the grid, rebuild the drawn scroll from `V` after a Step by undoing the coarse-X increments, or from the log of `$2000`/`$2005`/`$2006` writes. This copies the CPU's addressing modes and the PPU's scroll rules into Tooling, so the Debugger would show what Tooling thinks the Core did. When the Core has a bug, which is when the Debugger is opened, the two disagree silently.
- **A log in the PPU's exported state** (a per-Frame slice, or one entry per Scanline): Tooling reads it like any other state. But every Save state would carry Tooling's data, a nametable upload can write `$2007` about a thousand times in one Frame so the log has no fixed size, and the PPU would need rules for clearing it.
- **A Console-level watch of every CPU bus access**: more general, and it would also serve watchpoints. But the drawn scroll would still need a PPU-side hook, making two seams, and watchpoints wait until a bug calls for them.

## Consequences

- Milestone 5 gains the observer as a Unit of work in `ppu`. Its Tooling list gains the raster ruler's event ticks and the tile grid that follows the scroll (`docs/plan/milestones.md`).
- The ruler ticks on every register write, `$2007` included, grouped per Scanline. The explain line names the registers and the counts (`docs/design/ui.md`, 4.8).
- ADR 0006 says the Core never calls into Tooling. The observer is the one exception, and it is opt-in: with no observer attached, the Core runs exactly as before, and the Test-ROM harness and `TestGames` attach none. Audio stays a batch pulled per Frame. The calls are rare: one per visible Scanline, plus a few writes per Scanline at most, outside uploads.
- A later event Tooling can't see, such as a sprite 0 hit at its exact Dot if one instruction's accuracy proves too coarse, is added to this observer, not as a new mechanism.
