# Core package layout: one package per component, wired only by the Console

The Core lives under `nes/` as one package per component: `nes/cpu`, `nes/ppu`, `nes/apu` and `nes/cartridge` (iNES parsing plus the NROM, MMC1 and MMC3 **Mappers**). The top-level `nes` package owns the `Console`, the CPU bus, work RAM and controllers. Tooling sits beside it (`frontend/`, `savestate/`, `debugger/`), with binaries under `cmd/`. Components never import each other. Each one declares the small interface it needs (`cpu.Bus`, the APU's memory reader, the PPU's cartridge interface with `ReadCHR`/`WriteCHR`/`Mirroring` and an A12-level report, ADR 0005), and only `nes` knows the wiring. We chose this so the package boundaries enforce ADR 0002's rules at compile time ("the CPU reaches memory only through the bus") and so each component can be unit-tested against a fake.

## Considered Options

- **One flat `nes` package**: no import cycles to design around, but the seams would only be a convention and nothing would enforce them.
- **A separate PPU bus in `nes`**: instead, the PPU owns its nametables and palette and asks the cartridge for CHR and mirroring on each access. That handles MMC1's runtime mirroring and MMC3's mid-frame CHR swaps without the PPU knowing which mapper is present.
- **One `Cartridge` struct with a `switch` on the mapper number**: avoids an interface, but mixes every mapper's state together. We chose a `Mapper` interface with one concrete struct per mapper.
- **Components holding callbacks into the CPU for NMI/IRQ**: instead, the CPU exposes `NMI` and `IRQ` as plain fields, and the `Console` sets them after each catch-up (`IRQ` is the APU's IRQ OR the cartridge's IRQ, a wired-OR like the hardware line).
- **A CPU-side `Stall` input for OAM/DMC DMA**: this matches the hardware's RDY line and would suit a cycle-exact CPU. We rejected it for now because, under catch-up, the stall is just cycles the `Console` adds before advancing the PPU/APU (the `Console` also owns the cycle-count parity that decides 513 vs 514). It is cheap to move if the clock loop is reworked.

## Consequences

- The `Console` is the only clock driver. `Console.Step()` runs `cpu.Step() (cycles, error)`, adds any DMA stall, advances the PPU 3 Dots and the APU 1 step per CPU cycle, then sets the interrupt lines.
- **State rule:** exported fields are state, and are what Tooling serializes and inspects. Unexported fields are wiring that the `Console` rebuilds after a load. ROM bytes are wiring, so a Save state doesn't carry a copy of the game.
- The PPU's frame buffer holds palette indices plus the emphasis bits, not RGB. Converting to colour is the Frontend's job, and the Test-ROM harness can hash frames without depending on a palette.
- An unknown opcode returns an `*UnknownOpcodeError`; the Core never panics on it. An unsupported mapper is an error from `cartridge.Load`.
- Other systems (e.g. SNES, GBA) could later sit beside `nes/`, sharing Tooling.
- Go matches interface methods only on identical types, so a component's interface can't name another component's type (the PPU's cartridge interface can't return `cartridge.Mirroring`). The component declares its own type, or uses a primitive, and a small unexported adapter in `nes` converts between them. Found in [NROM CHR and mirroring](https://github.com/seanscott00/kablaam-emu/issues/41).
- The PPU's cartridge interface first named a per-Scanline `Scanline` hook for MMC3's IRQ counter. ADR 0005 replaces it with a report of every A12 level change. Decided in [MMC3 IRQ clocking under the timing model](https://github.com/seanscott00/kablaam-emu/issues/15).
