# Milestones

The phased order the Core is built in, from an empty repo to all five **Target games** playable. Gate ROMs and their judges: `docs/agents/test-rom-harness.md`. Game routes: `docs/agents/game-acceptance-checks.md`.

## On GitHub

- Each milestone below is one **GitHub Milestone**. Those from 9 on are in this repo, and the finished ones in the private archive (`docs/agents/issue-tracker.md`, *Older issues*). Each has a one-line description linking to its section here.
- When the author starts a milestone, its issues are created, following `docs/agents/milestone-kickoff.md`:
  - one **Gate issue**, whose task list is the milestone's Gates (ROMs, or for a game milestone, its route). It closes last, and the Milestone closes with it.
  - one `ready-for-human` issue per **Unit of work**, holding its **Test list** (see `docs/agents/unit-tests.md`).
  - one `ready-for-agent` issue per piece of **Tooling** the milestone needs.
- One **GitHub Project** board spans all issues, using only the built-in Status field (Todo / In progress / Done), grouped by Milestone.
- Tooling has no milestones of its own. Each piece is listed under the milestone that first needs it.
- A Gate stays a Gate for every later milestone. Landmarks run but never fail (see the harness doc).
- **Decide first** lists the planning tickets that must be closed before the milestone's kickoff, because they shape its seams or Tooling. They can be picked up any time before then. When a ticket closes and moves another one's deadline, update these lines.

## 1. CPU

All 151 official opcodes, addressing modes, flags, stack, cycle counts, NMI/IRQ/BRK entry and the one-instruction IRQ latency of CLI, SEI and PLP, behind the bus interface.

- **Gates**: SingleStepTests `nes6502`, official opcodes (unit tests).
- **Tooling**: `cmd/fetchtestdata`, SingleStepTests data only.

## 2. Console + NROM

iNES loader, NROM (PRG-ROM, 8 KiB PRG-RAM at $6000, CHR-ROM and CHR-RAM), `nes.Console` wiring, `Reset` (a `cpu` Unit for the CPU's reset sequence, an `nes` Unit for the wiring), `Peek`, deterministic power-on.

- **Gates**: nestest lines 1–5003 (golden log); `cpu_reset` ram_after_reset and registers (`$6000`).
- **Landmarks**: nestest 5004+; instr_test-v5 singles 01–11 (they mix in unofficial opcodes).
- **Tooling**: harness manifest, `cmd/fetchtestdata` extended to test ROMs, and golden-log judge; `$6000` judge.

## 3. PPU registers + VBL/NMI

$2000–$2007 and mirrors, the VRAM read buffer, palette RAM and its mirroring, OAM via $2003/$2004, OAM DMA, the vblank flag and NMI, the frame counter, Scanline/Dot timekeeping.

- **Gates**: `ppu_vbl_nmi` 01-vbl_basics; blargg_ppu_tests_2005 palette_ram, vram_access, sprite_ram (zero-page); `oam_read`.
- **Landmarks**: `ppu_vbl_nmi` 02–03; `vbl_clear_time`; `ppu_open_bus` (the open-bus bits of `$2002` and the other registers are left out).
- **Tooling**: zero-page judge; nestest PPU columns switched on; the judges' frame clock switched from 29,781 CPU cycles to the PPU frame counter.
- **A12** (ADR 0005): the PPU's cartridge interface gains the A12-level report, and the PPU reports A12 from `v` while not fetching (`$2006` writes, `$2007` increments). Unit-tested against a fake cartridge that records the calls. NROM gets a no-op.
- **Decided first**: MMC3 IRQ clocking under the timing model, closed.

## 4. PPU background

Background fetch and drawing into the palette-index frame buffer, scrolling, nametable mirroring, left-column clipping, the odd-frame Dot skip (Dot 339 of the pre-render line, only while rendering is on). A12 edges from the background fetch groups, including the pre-render line (ADR 0005; unit tests).

- **Gates**: Holy Mapperel, mapper-0 build (frame hash).
- **Landmarks**: `ppu_vbl_nmi` 09-even_odd_frames, 10-even_odd_timing.
- **Debugger hooks** (Units of work): `(*PPU).Peek`, a side-effect-free read of PPU addresses $0000-$3FFF (CHR through the cartridge, nametables through Mirroring, palette); and CPU dispatch moved from the switch to a `[256]` opcode table, since the Debugger's disassembler is ADR 0004's trigger (SingleStepTests guard the refactor).
- **Frontend hook** (Unit of work): `Console.RunFrame`, which the Frontend runs once per 60 Hz tick (ADR 0006). Added at the milestone 4 kickoff.
- **Tooling**: frame-hash judge and PNG output; the Frontend as a video-only window that opens a ROM file, running one Frame per fixed 60 Hz tick (ADR 0006); the Debugger's first slice, as panels in trays around the picture in that window (CPU left, PPU right, PPU memory below). It shows CPU registers, decoded flags and `Cycles`; PPU timing, decoded `Ctrl`/`Mask` and `V`/`T`/`X`/`W`; palette swatches; all four nametables with the scroll window outlined; both pattern tables in a chosen palette; a raw OAM table; and disassembly around PC with breakpoints marked. Run control: pause/resume, step instruction, step Scanline, step Frame, run to Frame N, PC breakpoints. Watchpoints and Scanline/Dot breakpoints wait until a bug calls for them.
- **Decided first**: Debugger UI: what it shows and its form, closed; Emulation pacing and audio/video sync, closed (ADR 0006); Frontend choice, closed (ADR 0007: Ebitengine, with debugui for the Debugger).

## 5. PPU sprites

Sprite evaluation with the 8-per-Scanline limit, 8x8 and 8x16 sprites, priority (including sprites behind the background), sprite 0 hit at its exact Dot (also when behind the background), the overflow flag, A12 edges from the sprite fetch groups (8×16 per slot, ADR 0005; unit tests). The sprite limit must be in place before the first Replay is recorded, since frame hashes capture it.

- **Gates**: sprite_hit_tests_2005 01–06, sprite_overflow_tests 1–2 (zero-page).
- **Landmarks**: sprite_hit_tests_2005 07–11; sprite_overflow_tests 3-Timing, 4-Obscure (the evaluation bug, Deferred) and 5-Emulator.
- **Debugger hook** (Unit of work): a PPU observer that reports register writes, with the Scanline and Dot they take effect at, and the `V`/`X` each visible Scanline was drawn with (ADR 0009).
- **Tooling**: the sprite ROMs' manifest entries (added at the milestone 5 kickoff); Debugger sprite previews (rendered OAM entries), checked against the Core's sprite drawing; the raster ruler itself (the strip, the beam marker and the vblank band) and its event ticks (register writes from the observer; NMI, cartridge IRQ, sprite 0 hit and breakpoint hits from state between Steps); the grid overlay (off, tiles, pixels, both, added at the milestone 5 kickoff) and a tile grid that follows each Scanline's drawn scroll. The ruler and the grid are plain Ebitengine drawing (ADR 0007), so they don't wait for the custom-widget rebuild; the sprite previews go on debugui until it lands. The ruler's explain-line hover comes with the rebuild, and its cartridge IRQ tick with MMC3 (milestone 13), the first Mapper with `IRQ()`.
- **Decided first**: Per-Scanline PPU events for Tooling, closed (ADR 0009).

## 6. APU timing

Frame counter and frame IRQ, length counters, $4015 and $4017. No sound yet.

- **Gates**: apu_test 1, 2, 3, 5, and 6 (planned as a Landmark, a Gate since it passed when added); apu_reset, except works_immediately, which reads the DMC's `$4015` bits and moved to milestone 8; cpu_interrupts_v2 1-cli_latency (the CPU side is built in milestone 1; this is its first test with a real IRQ source); instr_timing 2-branch_timing.
- **Landmarks**: apu_test 4 (cycle-parity jitter); cpu_interrupts_v2 2 and 3 (mid-instruction NMI hijack), 4 (IRQ timing during DMA) and 5 (branch-delayed IRQ), all cycle-exact polling, see ADR 0002; instr_timing 1 (times unofficial opcodes).
- **Tooling**: the APU ROMs' manifest entries; `cmd/kablaam`'s `-shot` flags for Debugger state and cropping, which the agents checking the rebuild's drawing use (both added at the milestone 6 kickoff); the Debugger's panels rebuilt on custom widgets (ADR 0007, *UI substrate*; `docs/design/ui.md`), with the explain line, keyboard focus and text fields, and debugui removed. The rebuild is here because no Gate needs it, and so milestone 7's input panel and milestone 8's audio panel are built once (added at the milestone 5 kickoff). It covers the Debugger view of 4.8, 4.9 and 4.11; the Console view and TV (4.2–4.6), the case-open transition (4.7), the halted-at-power-on prompt (4.10) and tray collapse and the full-width switch (4.12) are not scheduled. (Milestone 8.5 takes all of these but 4.12.)

## 7. Super Mario Bros.

Controller ports ($4016/$4017), with an unconnected port and the unused D1 line reading 0 (SMB1 ORs D0 and D1 of both ports, so anything else blocks Start on the title screen). Then the first Game acceptance check.

- **Gates**: the Super Mario Bros. route.
- **Landmarks**: AccuracyCoin scorecard (it needs controller input).
- **Tooling**: Frontend input (its video arrives in milestone 4), record mode, Replay files, `TestGames`; report-only judge, with AccuracyCoin committed and the `Press` input-script type it needs (shared with Replays). Added at the milestone 7 kickoff: Replay playback in the Frontend, which milestone 8's Gate plays back by ear; and the Debugger's Input tab (`docs/design/ui.md`, 4.8), with each port's buttons, the strobe and the next read, and the Replay transport, so the widgets milestone 6 rebuilt get their input panel built once.

## 8. APU sound

Pulse, triangle, noise and DMC channels, DMC DMA (ADR 0002), mixing, sample output.

- **Gates**: apu_test 7-dmc_basics, 8-dmc_rates; apu_reset works_immediately (moved from milestone 6: it expects `$4015` to read `$1F` then `$8F`, and bits 4 and 7 come from the DMC); the Super Mario Bros. Replay played back in the Frontend and judged by ear.
- **Tooling**: Frontend audio: output filters, resampling, ring buffer and rate control (ADR 0006), built against a test tone first, then fed the Core's per-Frame batch: each CPU cycle's five raw channel outputs, mixed by the `apu` package's exported mixer. The apu_test 7 and 8 manifest entries. Added at the milestone 8 kickoff: the Debugger's Audio tab (`docs/design/ui.md`, 4.8), with a scope trace and register summary per channel, and click-to-mute, which only changes which channels the Frontend passes to the mixer.

From here on, every game route is recorded with sound.

## 8.5. Console view (v1)

The Frontend becomes a player: the Console view of `docs/design/ui.md` (4.2–4.7, 4.10), from the idle TV on channel 3 to a ROM chosen, played and adjusted on a CRT. It ends in **v1**, the first release: a player for NROM games, tagged before the Mappers start. The look was settled in a prototype. It is all Tooling, with no Units of work: the Core already has what it needs (`nes.New`, `Reset`, and a typed error for an unsupported Mapper).

- **Gates**: the Console view route, a checklist the author plays: launch to the idle TV, choose Super Mario Bros. from the browser, play with sound, change the display settings, open the Debugger and close it, then relaunch and find the settings kept. `scripts/check.sh` passes, with every earlier Gate in it.
- **Tooling**: a resizable, fullscreen-capable window that the Debugger divides instead of growing (ADR 0008), built first because the rest sits on it; the TV frame and CRT shader; the idle TV, power on and off; the control strip; the ROM browser, usable from a gamepad; drag-and-drop and load errors; the Display settings popup; volume and the TV's sounds; the settings file; the Debugger's modelled bench: its trays, wells and controls drawn from a kit of rendered parts, then the mainframe and the scope's bezel; the case-open transition and the Debugger opened with no ROM; the v1 build, README and tag.
- **Left out**: tray collapse and the full-width switch (4.12), the System picker (4.1), installers and key rebinding.

## 9. MMC1

The shift-register interface, PRG and CHR banking modes, runtime mirroring control, PRG-RAM enable.

- **Gates**: MMC1 unit tests; Holy Mapperel `M1_P128K_C128K_S8K` (CHR-ROM) and `M1_P128K_CR8K` (CHR-RAM, as Metroid, Zelda and Final Fantasy use); instr_test-v5 `official_only.nes`.
- **Excluded**: `MMC1_A12` (an interactive demo with no result).
- **Tooling** (all added at the kickoff): the MMC1 ROMs' manifest entries; the Frontend tests that use mapper 1 as their unsupported Mapper, moved to another; a fresh cartridge when Record or Play restarts the Console, so that no bank or RAM carries over from the game before it.

## 10. Metroid

- **Gates**: the Metroid route.
- **Tooling**: none.

## 11. The Legend of Zelda

- **Gates**: the Zelda route, including the Battery save across a power cycle.
- **Tooling**: Battery save files; a Replay's power cycle, in the Frontend and in `PlayGame`, on a fresh cartridge that keeps only the Battery save RAM (added at the milestone 9 kickoff: until then it reuses the cartridge, MMC1's registers included).
- **Decide first**: [Battery save handling](https://github.com/seanscott00/kablaam-emu/issues/1) (#1).

## 12. Final Fantasy

- **Gates**: the Final Fantasy route.
- **Tooling**: none.

## 13. MMC3

PRG and CHR banking, mirroring, PRG-RAM protect, the Scanline IRQ counter: the A12 filter (low for at least 10 Dots), Rev B counter and reload, and `IRQ() bool`, which the `Console` ORs with the APU's IRQ (ADR 0005). MMC1 gets the A12 no-op in milestone 9.

- **Gates**: MMC3 unit tests; mmc3_test_2 1, 2, 3, 5; Holy Mapperel, mapper-4 build.
- **Landmarks**: mmc3_test_2 4-scanline_timing.
- **Excluded**: mmc3_test_2 6 (the alternate MMC3 revision).
- **Tooling**: none.

## 14. Super Mario Bros. 3

- **Gates**: the Super Mario Bros. 3 route.
- **Tooling**: Save states, scheduled after this milestone's Gate; no Gate needs them, and record mode refuses them.
- **Decide first**: [Save state format and versioning](https://github.com/seanscott00/kablaam-emu/issues/2) (#2).

## After the Destination

Work for once the five Target games are playable, in the order the author plans it (`ROADMAP.md`). None of it has a milestone, Gates or a kickoff yet. After the last item the NES is finished.

1. **UxROM** (mapper 2), with Contra as its game.
2. **A second controller and key rebinding.** The controller is the port 2 part of *Other port devices* under Deferred.
3. **CNROM** (mapper 3).
4. **macOS and Linux builds.**
5. **Accuracy**: the unofficial opcodes, then cycle-exact timing, measured by AccuracyCoin. A target score is set at its kickoff, so the phase has an end. **Decide first**: what replaces ADR 0002's timing model, and how far ADR 0001 still limits detail to what games need. New timing can change frame hashes, so some Replays may need recording again.
6. **MMC2** (mapper 9, Punch-Out!!) and **MMC5** (mapper 5, Castlevania III, with its expansion audio). **Decide first**: what the PPU reports to the cartridge. ADR 0005 reports only A12, and MMC2 latches on particular pattern addresses.

Later, and only a wish: other Systems, with the System picker (ADR 0008) drawn as shelves of consoles. The picker is built with the second System.

**NES Radar** ([k6lcm/nes-radar](https://github.com/k6lcm/nes-radar)) may become a separate project of the author's, outside this repo. It would need CNROM, and a port device on the `Console` that sees controller-port accesses at their exact CPU cycle. Notes: [`nes-radar.md`](nes-radar.md).

## Releases

- **v1**: milestone 8.5.
- **v2**: after milestone 12. Not sooner, because from milestone 9 until Battery saves arrive in 11, Zelda could start but not keep a save.
- **v3**: after milestone 14 and its Save states.

## Out of scope

- Mappers other than 0 to 5 and 9.
- Installers.
- PAL and other non-NTSC regions.
- Netplay.
- Circuit-level accuracy (ADR 0001). It would be a rewrite or a second emulator.

## Deferred

Behaviour no milestone builds, because no Gate or Target game needs it and no test ROM checks it. Each entry says what would bring it into a milestone.

- **PPU state on reset**: `Console.Reset` clears `$2000` and `$2001`, and the PPU ignores writes to `$2000`, `$2001`, `$2005` and `$2006` until the end of the first vblank (about 29,658 CPU cycles). The Target games wait two vblanks after reset, so neither changes what they do, and the pinned blargg mirror has no ROM for it (`cpu_reset` and `apu_reset` cover only their own components). Bring it in when a Replay that resets misbehaves, or when a ROM that tests it is found. Left out at the milestone 3 kickoff.
- **Greyscale** (`$2001` bit 0): no Gate ROM checks it. Bring it in when a Target game or a Gate ROM is seen to use it. Left out at the milestone 4 kickoff.
- **`$2007` accesses during rendering**: on hardware they move V by both the coarse X and the Y increment at once. No Target game relies on it and no Gate checks it. Bring it in when a ROM that tests it is promoted to a Gate. Left out at the milestone 4 kickoff.
- **Four-screen mirroring**: needs extra nametable RAM on the cartridge, which none of the Mappers in milestones 1 to 14 has. Single-screen mirroring arrives with MMC1 (milestone 9). Left out at the milestone 4 kickoff.
- **The sprite overflow bug**: past the eighth sprite on a Scanline, hardware evaluation steps through OAM diagonally, so the overflow flag gives false positives and negatives. No Target game relies on it; sprite_overflow_tests 4-Obscure checks it and stays a Landmark. Bring it in when that ROM is promoted to a Gate. Left out at the milestone 5 kickoff.
- **The overflow flag's exact Dot**: the flag is set during the previous Scanline's evaluation, at a Dot that depends on where the ninth sprite sits in OAM. sprite_overflow_tests 3-Timing checks it and stays a Landmark. Bring it in when that ROM is promoted. Left out at the milestone 5 kickoff.
- **OAMADDR during rendering**: hardware resets it to 0 on Dots 257–320 of each rendering Scanline, and a Frame that starts rendering with OAMADDR at 8 or more copies part of OAM over its first 8 bytes. The Target games write `$2003` before each OAM DMA. Bring it in when a Target game or a Gate ROM is seen to need it. Left out at the milestone 5 kickoff.
- **`$2004` reads during rendering**: they return what evaluation is reading, and `$FF` while it clears secondary OAM. No Target game reads them. Bring it in when a Gate ROM checks it. Left out at the milestone 5 kickoff.
- **OAM decay**: OAM is DRAM and fades when rendering stays off for a while. Games refresh it with OAM DMA every Frame. Bring it in when a Gate ROM checks it. Left out at the milestone 5 kickoff.
- **APU clock jitter**: a `$4017` write takes effect 3 or 4 cycles later depending on CPU cycle parity, and the frame IRQ flag's exact cycle follows from it. apu_test 4-jitter checks it and stays a Landmark (6-irq_flag_timing passes without it and is a Gate); under ADR 0002 a write lands up to an instruction early anyway. Bring it in when 4-jitter is promoted. Left out at the milestone 6 kickoff.
- **Length counter races**: a length reload or halt change on the same cycle the counter is clocked. No Gate ROM checks it. Bring it in when one that does is promoted to a Gate. Left out at the milestone 6 kickoff.
- **APU open bus**: `$4015` bit 5 and reads of the write-only APU registers. No Target game relies on it and no Gate checks it. Bring it in when a Gate ROM checks it. Left out at the milestone 6 kickoff.
- **Cycle-exact interrupt polling**: NMI hijacking BRK or an IRQ mid-sequence, IRQ timing around OAM DMA, and the taken branch that delays an IRQ (cpu_interrupts_v2 2–5). ADR 0002 checks interrupts between instructions only; these stay Landmarks. Bring them in with a cycle-exact CPU. Left out at the milestone 6 kickoff.
- **Unofficial opcode timing**: instr_timing 1 times the unofficial opcodes, which the CPU doesn't run. It stays a Landmark. Left out at the milestone 6 kickoff.
- **Controller open bus**: reads of `$4016` and `$4017` return 0 in bits 1-7; on hardware the upper bits come from open bus (usually `$40`). The AccuracyCoin scorecard may count it, but it is a Landmark, and no Target game relies on it. Bring it in when a Gate ROM or Target game needs it. Left out at the milestone 7 kickoff.
- **Controller reads during DMC DMA**: on hardware a DMC fetch that lands on a `$4016` read clocks the shift register an extra time and drops a bit. DMC DMA arrives in milestone 8, and no Gate checks this. Bring it in when a Target game is seen to misread its input. Left out at the milestone 7 kickoff.
- **Other port devices**: a second controller, the Zapper, the Four Score and Famicom expansion devices. The routes are one-player, so port 2 reads as unconnected. The second controller is planned (*After the Destination*); the rest are not. Left out at the milestone 7 kickoff.
- **DMC DMA's exact stall**: on hardware a DMC fetch stalls the CPU 1-4 cycles, by alignment and by whether the CPU is reading or writing. ADR 0002 fixes it at 4. No Gate checks it (dmc_dma_during_read4 is not in the manifest). Bring it in with a cycle-exact CPU, or when a Target game is seen to need it. Left out at the milestone 8 kickoff.
- **Reads repeated by DMC DMA**: a fetch that lands on a `$2007` read repeats it, so the VRAM address moves twice (the `$4016`/`$4017` case is the entry above). No Target game relies on it and no Gate checks it. Bring it in when a ROM that tests it is promoted to a Gate. Left out at the milestone 8 kickoff.
- **The cycle a `$4015` write's first DMC fetch lands**: 2-3 cycles after the write on hardware (dmc_tests latency). Under ADR 0002 it lands in the write's catch-up. No Gate checks it. Bring it in when a ROM that tests it is promoted to a Gate. Left out at the milestone 8 kickoff.
- **Expansion audio** (VRC6, MMC5, FDS and the like): none of the Mappers in milestones 1 to 14 has it. MMC5's comes with that Mapper (*After the Destination*). Left out at the milestone 8 kickoff.
- **MMC1 writes on consecutive CPU cycles**: MMC1 ignores the second, which a read-modify-write instruction's double write produces, except that a bit 7 reset always counts. A Mapper isn't told the cycle of a write, so it would need an interface change. No Gate checks it. NESdev names Bill & Ted's Excellent Adventure and Shinsenden as relying on it. Bring it in when a Target game is seen to need it. Left out at the milestone 9 kickoff.
- **MMC1 boards with 512 KiB of PRG-ROM or banked PRG-RAM** (SUROM, SOROM, SXROM): the CHR bank registers' upper bits choose the 256 KiB half and the PRG-RAM bank. No Target game uses them. `Load` refuses the 512 KiB ROMs. An iNES 1.0 header can't tell a banked-RAM board apart, so such a game gets 8 KiB. Holy Mapperel's `M1_P512K` builds check them. Bring them in when one of those is promoted to a Gate. Left out at the milestone 9 kickoff.
- **SNROM's PRG-RAM disable in 4 KiB CHR mode**: there the disable follows whichever CHR bank register the PPU's fetch selects, so `$C000` bit 4 counts too. Only `$A000` bit 4 is built. No Gate checks the rest. Bring it in when a Target game is seen to need it. Left out at the milestone 9 kickoff.
- **MMC1A and the fixed 32 KiB PRG boards** (SEROM, SHROM, SH1ROM): MMC1A can't disable PRG-RAM and uses the PRG bank register's bit 3 differently; the fixed boards ignore that register. An iNES 1.0 header identifies neither. No Gate checks them. Bring them in when a game is seen to need one. Left out at the milestone 9 kickoff.
