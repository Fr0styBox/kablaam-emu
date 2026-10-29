# Timing model: instruction-stepped catch-up with exact Dot timekeeping

The CPU executes one whole instruction, then the PPU catches up 3 Dots per CPU cycle and the APU one step per CPU cycle (OAM DMA counts as 513/514 stalled CPU cycles, and each DMC DMA sample fetch as 4). The PPU keeps exact Scanline/Dot time and fires its events on their exact Dot, but draws each visible Scanline whole when it reaches the Scanline's start; sprite 0 hit is still flagged at its exact Dot. The CPU checks NMI/IRQ between instructions. This is the coarsest model that satisfies every Target game (see the "Hardware demands of the Target games" research), per ADR 0001: Final Fantasy needs exact CPU cycle counts, Zelda and SMB3 need splits on the right Scanline, and none needs per-Dot rendering or mid-instruction timing.

## Considered Options

- **Per-CPU-cycle stepping** (every memory access at its exact moment): most faithful, but circuit-level detail no Target game needs. Kept reachable as a later upgrade, not the starting point.
- **Scanline-only timekeeping** (events at Scanline boundaries): cheaper, but puts SMB3's MMC3 IRQ at the wrong point in the Scanline and tears its status bar.
- **Drawing at Dot 256** instead of the Scanline's start: same mid-Scanline write error on the other side, but sprite 0 hit would be flagged up to 256 Dots late.

## Consequences

- A register write can take effect up to ~21 Dots early; mid-Scanline writes show from the next Scanline. Worst case is a split one Scanline off, which is cosmetic.
- The `$2002`-read/vblank race and cycle-exact interrupt polling are not reproduced, so `ppu_vbl_nmi` 02/03 and similar cycle-exact test ROMs are **Landmarks**, not gates.
- To keep a cycle-exact upgrade confined to the CPU, the Core follows three rules from day one: the CPU reaches memory only through the bus; the PPU and APU expose "advance N Dots / N CPU cycles", never "run one instruction"; the interrupt check lives in one place in the CPU.
