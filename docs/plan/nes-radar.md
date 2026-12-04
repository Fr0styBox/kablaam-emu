# NES Radar

Notes for running [NES Radar](https://github.com/k6lcm/nes-radar) in this emulator, a follow-on for once the five Target games are playable (`milestones.md`, *After the Destination*). Nothing here is scheduled. These notes come from a cursory read of the ROM's repository (last pushed 2026-11-27) and of [nesp32](https://github.com/Armitage64/nesp32)'s link protocol (version 1). They are guesses to check before a kickoff, not decisions.

## What it is

NES Radar turns a real NES into a live air-traffic scope. The player types a four-letter ICAO airport code on controller 1. A **nesp32** (an ESP32 "Stick" plugged into controller port 2) fetches the aircraft near that airport from adsb.fi over Wi-Fi, finds the airport on Wikidata, and hands the console up to eight aircraft as ready-made screen coordinates plus their names. The ROM does no geodesy: it draws what it is sent.

Easier ways to show the same data exist. That is not the point.

## What it needs from the emulator

### 1. CNROM (mapper 3): Core

The ROM is CNROM: 32 KiB PRG fixed at `$8000`, 32 KiB CHR in four 8 KiB banks chosen by a write to `$8000–$FFFF` (`nes_radar/nes/cnrom256.cfg`). It is the simplest mapper after NROM: one cartridge Unit, plus the bus conflict CNROM boards have (the written value is ANDed with the ROM byte at that address). The plan's scope names only NROM, MMC1 and MMC3, and the map leaves room for more mappers as a later effort.

### 2. Controller port 2 as a serial line: Core

This is the real work. The ROM bit-bangs a UART through the controller ports by counting CPU cycles:

- **Console to nesp32**: writes to `$4016` bit 0 (OUT0, which rests at mark), 8N1.
- **nesp32 to console**: reads of `$4017` bit 0 (D0, inverted by the port's buffer), 8N2. The second stop bit is the console's time to store the byte.
- **Rate**: 21 CPU cycles a bit both ways, 85,227 baud on NTSC.
- **Strobe noise**: once a frame the ROM also reads its controller, which holds OUT0 low for 94 cycles. The nesp32's decoder skips it as a non-byte.

So the `Console` needs a pluggable **port device** on port 2 (and, for symmetry, port 1). The device needs two things:

- every write to `$4016`, with the CPU cycle it happened on;
- a way to answer each read of `$4017` with the line's level *at that cycle*.

Guessed feasibility: ADR 0002 keeps the CPU instruction-stepped, but ADR 0004 makes `Step`'s cycle count the number of bus accesses, one access per cycle. A `Console` that counts accesses as they pass through its bus can therefore timestamp each `$4016` write and `$4017` read to the exact cycle, without the cycle-exact CPU upgrade. With 21 cycles a bit and mid-bit sampling, the ROM tolerates a few cycles of error at most. That leaves two things to confirm first:
- every access the ROM's serial routines make lands on the right cycle, OAM DMA stalls included;
- nothing in them depends on PPU catch-up order.

The standard controller (milestone 7) becomes the first port device, and the nesp32 the second.

### 3. A software nesp32: Tooling

A Go stand-in for the Stick that speaks the nesp link protocol on the port device. It never changes how the Core emulates.

- **Frames**: request `$4E, SVC, OP, SEQ, LEN, PAYLOAD, CRC`; reply `$A5, SVC, STATUS, SEQ, LEN, PAYLOAD, CRC`. The CRC is CRC-16/CCITT-FALSE, high byte first. The console speaks first and the device answers each request exactly once. A repeated request gets the stored reply again, byte for byte.
- **Hello and system service**: the ROM says hello and names the services it needs before anything else. The ROM-side library is `nes_radar/vendor/nesp32/` (`nesp.inc`, `link.inc`, `nesp_proto.inc`).
- **RADAR service** (`$12`): `AIRPORT` (`$00`), `SCENE` (`$01`), `IDENTITY` (`$02`), `LAST` (`$03`), with the `SCOPE` states `IDLE`, `NO_WIFI`, `NOT_FOUND`, `WAITING`, `READY`, `LOOKING`, `NO_LOOKUP` (`proto/nesp.toml` in nesp32).
- **Records**, byte for byte as `nes_radar/PROTOCOL.md` describes them:
  - A **scene** record is 9 bytes: slot and flags, X, Y, track, altitude, speed, vertical rate, distance.
  - An **identity** record is 25 bytes: slot, callsign, type, registration, squawk, category.
- **Rate detection**: the real Stick guesses NTSC or PAL from what it hears. This plan is NTSC only, so the stand-in runs at the NTSC rate.

nesp32 is the reference: it tests this ROM on a simulated console over a cycle-exact line (`apps/nes-radar`). Reading that simulator is the first research step.

### 4. Live data: Tooling

- **Fetch**: aircraft near a point from adsb.fi, airport positions from Wikidata, both over HTTPS, refreshed about every 8 seconds as the Stick does.
- **Projection**: latitude and longitude to scope pixels, at 7 pixels a nautical mile around the scope centre (`LAYOUT.md`), clipped to the 9 nm range, at most 8 aircraft.
- **Canned mode**: a fixed traffic file instead of the network, for tests and for playing offline.

### 5. Frontend: Tooling

A setting for what is plugged into port 2 (nothing, a controller, the nesp32 stand-in), and controller 1 keys for the airport editor. The Bluetooth keyboard service (`KBD`) is optional and can be left out.

## Testing it

- **Licence**: the ROM and nesp32 are GPL-3.0. Like the other suites the repo can't commit, fetch the released `.nes` into the SHA-pinned, gitignored cache (`cmd/fetchtestdata`) and never vendor it.
- **Link unit tests**: the stand-in's frame decoding and replies, from byte traces, offline. The UART edge (cycles to bits) is tested apart from the protocol.
- **A Landmark**: the ROM joins the test-ROM manifest as a Landmark. A canned-traffic stand-in plays a fixed scene for KSBA, and a frame-hash judge checks the scope once the scene is drawn. It turns into a Gate once that milestone's work lands.
- **A Game acceptance check**: a route that types an airport, waits for `LIVE`, and steps through the aircraft, replayed against canned traffic so it stays deterministic.

## Open questions

- Does the instruction-stepped CPU really put every serial-routine access on its exact cycle? Check against nesp32's simulator before committing to a design.
- Which nesp32 link version to pin. The ROM vendors a copy of the library at a named nesp32 commit (`vendor/nesp32/VERSION`), so the stand-in follows that commit, not nesp32's head.
- How much of the hello and the system service (events, attention) the ROM really uses.
- Whether a port-device interface on the `Console` belongs in an ADR, since it is the first Core seam for something other than a standard controller.

## Rough size

About one small milestone:
- **Core Units**: CNROM; the port-device seam with cycle timestamps; the standard controller moved onto that seam if milestone 7 didn't already put it there.
- **Tooling issues**: the stand-in's link layer; the RADAR service with canned traffic; live fetching and projection; the Frontend's port setting.
- **Gate**: the canned-traffic frame hash.
