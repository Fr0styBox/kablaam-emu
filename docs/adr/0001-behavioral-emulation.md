# Behavioral emulation, not circuit emulation

The Core reproduces what the NES does as observed by software (register effects, timing that games depend on), not how its circuits produce it: no signal-edge or bus-line modeling unless a Target game's behavior requires it. The project exists to learn Go by building a system that plays real ROMs, so simpler, readable components are worth more than fidelity on edge cases no Target game exercises.

## Consequences

- Accuracy questions are settled against the Target games and community test ROMs, not hardware schematics.
- Where a game does depend on low-level timing (e.g. SMB3's MMC3 scanline IRQ), model the observable effect at the coarsest granularity that makes the game correct.
