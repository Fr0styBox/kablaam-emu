# Roadmap

What KablaamEmu is, where it's going, and what it will never be. This is a hobby project, so there are no dates, and plans can change.

## What it is

An NES emulator written in Go. I started it to learn Go, and to play some favourite NES games on something I built by hand.

It's a player first: you pick a game and it runs on an old wooden TV. Behind the TV is a debugger that shows what the console is doing.

The current release, v1, runs on Windows and plays games on NROM cartridges, the simplest kind, such as Super Mario Bros. and Donkey Kong.

## What's next

NES cartridges contain different extra hardware, called mappers, and each kind has to be emulated before its games run. Most of the plan is adding them, roughly in this order.

**v2**
- MMC1 cartridges, for Metroid, The Legend of Zelda and Final Fantasy
- Battery saves, so Zelda and Final Fantasy keep your progress

**v3**
- MMC3 cartridges, for Super Mario Bros. 3
- Save states

**Then, to finish the NES**
1. UxROM cartridges, for games such as Contra, Mega Man and Castlevania
2. A second controller, and controls you can change
3. CNROM cartridges
4. macOS and Linux versions
5. Better accuracy: the CPU's unofficial opcodes, then finer timing. I'll set a target score on the [AccuracyCoin](https://github.com/100thCoin/AccuracyCoin) test ROM when I get there.
6. MMC2, for Punch-Out!!, and MMC5, for Castlevania III

That covers mappers 0 to 5, and 9. After that I'll call the NES finished.

## Someday, maybe

More consoles, each with its own hand-written core, sharing the same player and debugger. You'd pick one from a set of shelves instead of a list. The ones I'd like to try, in no particular order:

- Game Boy
- Game Boy Advance
- SNES
- Sega Genesis
- Nintendo 64
- PlayStation
- Nintendo DS

I may not get to all of these, or any of them. Other emulators already play their games well.

## Not planned

- Every NES mapper. There are hundreds, and the list above is the one I'm aiming for.
- PAL and other non-NTSC consoles.
- Online play.
- An installer. Extracting a zip is enough for now.
- Circuit-level emulation. KablaamEmu reproduces what the console does, not how its circuits do it. I might try the other approach one day, but it would be a rewrite or a separate emulator.

## What it will never be

- **A source of ROMs or BIOS files.** None are included, and I won't help you find them.
- **An emulator with an AI-written core.** AI agents write the tests, the comments and much of the tooling. The code that emulates a console is written by hand, and that will hold for any console I add.
- **Something you pay for.** It's free and open source, and it will stay that way. It will never need an account or collect data about you.

## Bugs, requests and code

Bug reports and feature requests are welcome as [issues](https://github.com/seanscott00/kablaam-emu/issues). A request is unlikely to add something I wasn't already planning, but it can change what I work on next. If something on this page matters to you, say so.

I don't take pull requests, because writing it myself is the point. The code is under the [MIT licence](LICENSE), so you're welcome to fork it.

## More detail

The working plan, with each milestone and the tests it has to pass, is in [docs/plan/milestones.md](docs/plan/milestones.md).
