# Play first, one design language across Systems

The Frontend is a player first. The Debugger is a fundamental part of it, but it is hidden until asked for. The Frontend should also be usable by people who didn't build it. And although the NES is the only System this plan builds, the Frontend and Debugger are designed as one tool shared across Systems (Game Boy, GBA, SNES, N64, PS1, DS). Each System supplies its own picture, input, frame art and Debugger panels inside a shared frame, layout and look. The aim is that opening the Debugger on a PS1 game feels like the same tool as on an NES game. We decided this before building more panels (#141) so that later Systems and the player-facing flow don't force a rebuild.

- **Flow**: the System picker, then that System's Console view, idling (for the NES, a TV on channel 3). A ROM is chosen from an in-app ROM browser or dropped on the window. The screen flashes to black and the System powers on. Choosing a new ROM powers off and goes back to the idle screen first. The System picker is designed now and built when a second System exists. Until then the Frontend starts at the NES's idle TV.
- **Console view**: the default view. It shows the picture inside an original TV or handheld frame, with display effects (CRT filter, screen curve, scanlines) that the player can turn down or off. The frames copy no real hardware's logos or trade dress, and their licence is recorded next to the art files.
- **The Debugger opens the case**: opening it leaves the Console view for the plain picture, at whole-number scale, with trays around it. If it is opened before a ROM is chosen, the System powers on halted before its first instruction.
- **The window divides itself**: the window can be resized and made fullscreen, and never resizes itself. When the Debugger opens, the trays slide in and the picture eases to the largest whole-number scale that fits the space left. This replaces ADR 0007's "the window grows around the picture". The full Debugger view must be usable on a 1920x1080 screen with the picture at 2x or more.
- **Vernacular**: the shared frame draws on bench instruments (logic analysers, oscilloscopes) and datasheets. Each System adds an accent from its own world (for the NES, its palette and the 8x8 tile grid). Labels use hardware names first (`PPUCTRL $2000`), with a plain explanation one step away.

## Considered Options

- **Debugger first, for the author alone**: the draft brief. It is simpler, but it builds the wrong product if the Frontend is ever shared, and every panel would need redesigning for strangers later.
- **NES-only vernacular** (the 2C02 palette, CHR sheets as the whole look): strong for one System, but it doesn't carry over to a PS1 or DS.
- **The window grows as trays open** (ADR 0007, #119): keeps the picture still, but can't work in fullscreen, and two behaviours would have to be maintained.

## Consequences

- Building other Systems stays out of scope. Only the design is shared now. NES-specific Frontend code lives in its own package when this design is implemented, and a generic System interface waits for a second System.
- Making the Frontend a release was first left as a follow-on after the Destination. Milestone 8.5 brings part of it forward as v1: a Windows build, a settings file and a README for players. Installers and key rebinding stay a follow-on.
- The design pass and the choice of UI substrate (a debugui fork, custom widgets, or ebitenui) follow as their own tickets. The substrate's outcome amends ADR 0007 again.
