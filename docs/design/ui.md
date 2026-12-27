# Frontend and Debugger UI design

The design language for the Frontend and Debugger, shared across Systems (ADR 0008). From [UI design pass](https://github.com/seanscott00/kablaam-emu/issues/148), which records the review decisions; the draft and its self-critique are on the branch `prototype/ui-design-pass`. Wireframes are ASCII, so colour, type and motion are specified in section 2. Colour and type have been checked on screen (section 6). So has the Console view's look (4.2, 4.6), in the prototype on the branch `prototype/console-view`. The rest of the motion has not. The Debugger's modelled look was chosen in [Debugger as a modelled oscilloscope bench](https://github.com/seanscott00/kablaam-emu/issues/291), from the prototype on the branch `prototype/debugger-bench`.

## Contents

1. Concept
2. Tokens: colour, type, layout, shape, motion
3. What's shared and what each System supplies
4. Wireframes
   - 4.1 System picker (sketch)
   - 4.2 NES idle TV (channel 3)
   - 4.3 ROM browser and drag-and-drop
   - 4.4 Flash to black and power-on
   - 4.5 Console view, running
   - 4.6 Display settings
   - 4.7 Console view to Debugger view
   - 4.8 Debugger view, running, every tray
   - 4.9 Paused
   - 4.10 Halted at power-on
   - 4.11 Error
   - 4.12 Small windows, collapsed trays, the bottom tray full width
5. Paper test: a Game Boy Debugger view
6. Open risks

## 1. Concept

A bench oscilloscope has one rule that every engineer learns on day one: **each probe has a colour, and that colour means the same thing everywhere**. Channel 1 is yellow on the screen, on the probe's ring, on the knob and on the label. Kablaam's Debugger takes that rule. Each chip gets a channel, and its colour marks *where a value comes from*, wherever that value appears: a tray's edge, a panel name, a lane on the raster ruler, a highlight in a memory view, the flash when a value changes after a step.

Everything else is quiet: a blue-graphite instrument bezel, darker recessed wells for values and the picture, silkscreen-grey labels. The colours mean something or they aren't used.

The memorable thing is the **raster ruler**: a narrow strip down the picture's left edge, one row per Scanline and lined up with the picture's own rows, marking where the PPU is in its Frame and what happened on each Scanline (NMI, sprite 0 hit, a scroll write, a breakpoint hit). It turns "the PPU draws one Scanline at a time" from a sentence into something you can see.

The Console view is the opposite: no instrument at all. A TV on a dark room-coloured background, and a control strip that appears only when the mouse moves.

## 2. Tokens

### Colour

The shared frame (every System):

| Name | Hex | Role |
|---|---|---|
| bezel | `#2F3B45` | Tray surface, the instrument's body |
| well | `#171E23` | Recessed areas: value fields, memory views, the raster ruler, the screen with no picture on it. The scope's screen glass |
| mainframe | `#222A31` | What the trays are mounted in, before its texture darkens it. It fills the spare space round the picture |
| rule | `#4C5B67` | The picture's outline, a trace's graticule |
| silk | `#D3DADF` | Text and labels, like a front panel's silkscreen |
| dim | `#A1AEB6` | Secondary text: field names, units, explanations, disabled controls |
| fault | `#E5584F` | Errors only. Never a channel colour, never decoration |

The room (Console view only): `#121417`, the dark of a room with the TV on. It is the background around the TV art, and nothing else uses it.

The TV's on-screen display (OSD), over the picture only: osd green `#33FF66`, a CPU terminal's, with an osd shadow of `#0B1A10`, one font pixel down and right, so it reads over a white picture too. It isn't ch4, which is a chip's.

The four channels (the shared slots; each System says which chip sits on which):

| Channel | Hex | NES | Game Boy |
|---|---|---|---|
| ch1 | `#E8C547` yellow | CPU (2A03 core) | CPU (SM83) |
| ch2 | `#4FC3D9` cyan | PPU (2C02) | PPU |
| ch3 | `#D46BB3` magenta | APU | APU |
| ch4 | `#7CC46A` green | Cartridge and controllers (outside the console's chips) | Cartridge and joypad |

The unlit LED of the Audio tab (4.8): ch3 unlit, about `#744665`, ch3 as a lamp's plastic looks with no light behind it.

Rules for channel colours:

- A channel colour says **which chip a value belongs to**. It is never used for state (running, paused), for buttons, or for decoration. The one exception, made on purpose, is the LED on each channel's button in the Audio tab (4.8), lit while the channel is heard: its colour still says which chip, and the crossed speaker and the pushed-in key say it is muted without colour.
- It appears as a 4 px spine let into a tray's face down its left side, the tick before a panel's name, a lane on the raster ruler, the outline of a highlight in a memory view, and the flash on a value that changed.
- Text stays silk or dim on bezel or well. Dim is never used on a raised key, where it is only 3.6:1. Channel colour is never used for body text, so legibility doesn't depend on telling yellow from green. Every coloured mark also has a label or a position that says the same thing (accessible without colour vision).

**The System's own accent** sits inside the frame, never on it: for the NES, the picture, real palette swatches, and the 8x8 tile grid (the layout unit below and the optional dot grid from #106).

### Type

| Role | Face | Size / line | Use |
|---|---|---|---|
| Heading | Atkinson Hyperlegible Next SemiBold | 19 / 24 | Tray and dialog titles |
| Label | Atkinson Hyperlegible Next Regular | 15 / 24 | Panel names, field names, buttons, messages |
| Value | Atkinson Hyperlegible Mono Regular | 15 / 24 | Anything read in columns: hex, registers, disassembly, addresses, counters |
| Caption | Atkinson Hyperlegible Next Regular | 12 / 16 | Units, scale readout, the explain line's second sentence |
| OSD | Departure Mono, at whole multiples of 11 px | 33 / 42 | The TV's on-screen display only (channel number, PAUSED, volume), in osd green with its shadow |

- Atkinson Hyperlegible was drawn for low-vision readers by the Braille Institute: 0/O, 1/l/I and 8/B are all distinct, which matters when most of what you read is hex. Both families are SIL OFL, so they can be embedded in the binary.
- Mono only where columns must line up. Labels next to values are proportional, so the panels don't read as a terminal.
- Hardware names are written as the hardware names them (`PPUCTRL $2000`, `LCDC $FF40`). Everything else is sentence case. No tracked-out all-caps labels.
- Numbers: hex with `$`, decimal without. Counters (Cycles, Frame) right-aligned in their field, so the digits that change stay in one place.
- Departure Mono is a pixel face drawn on an 11 px grid, so at 33 px it is sharp with no anti-aliasing, like a real TV's OSD. It is written on the picture at 3x, where each of its pixels is the size of an NES pixel, and scales with it.

### Layout

- **The unit is 8 px**, the NES tile. Tray widths, gaps and panel heights are multiples of it. Padding inside a panel is 8; the gap between panels is 16 with an engraved groove in the middle.
- **Side trays are 400 px wide** (50 units), the left one's last 24 px left free for the raster ruler: about 38 value characters, enough for a disassembly line with its bytes.
- **The bottom tray is 274 px tall**: a 32 px control row, then 240 px of content (the four nametables at half size), then 2 px of padding. There is no separate row for the tabs: they sit at the right end of the control row, before the tray's place control.
- **The picture takes what's left**: the largest whole-number scale that fits the space between the trays, centred in it, behind a bezel. Spare space is mainframe, never stretched picture.
- **The bezel** goes round the picture and the raster ruler, and makes them the scope's own screen. The ruler's vblank band has a slot of its own under the bezel's lower left corner. The picture keeps its outline (4.9).
- **The mainframe's fittings** (handles, vents and screws) stand between the bezel and the side trays. The bezel and the fittings use only what the picture leaves spare, and go as that shrinks:

| Window | Bezel | Handles, vents, screws |
|---|---|---|
| 1920x1080 | 28 px | yes |
| 1920x1009 | 7 px | yes |
| 1920x780 | 7 px | left side; screws only on the right |
| 1568x994 and smaller | none | none |

- **Alignment**: labels left-aligned; values in fixed mono columns, left-aligned, except counters (right). The picture is centred in its space. Dialog text is left-aligned, never centred, except the one-line prompt on the idle TV.
- **The explain line**: each tray ends in one fixed line that answers "what is this?" for whatever the mouse is over (`PPUCTRL $2000: PPU control. Bit 7 turns on the NMI at the start of vblank.`). Right-click pins the explanation, marked with a pin, so it stays while the mouse moves off to act on it; right-click elsewhere or Esc unpins. This is the "plain explanation one step away" from ADR 0008: someone can poke around and ask what anything is, with no popups covering the panel, for one line per tray.
- **The bottom tray's place is the user's choice**: *between* the side trays (the default: side trays full height, more disassembly lines) or *full width* under all three (the side trays end above it). A control at the right end of the control row switches it, and the trays ease to their new places. The space left for the picture is the same either way. The choice lasts for the run: the settings file (4.6) doesn't keep it.

The numbers at 1920x1080:

| Window | Space for the picture | NES picture |
|---|---|---|
| Fullscreen 1920x1080 | 1120 x 806 | 3x (768 x 720), 86 px spare |
| Maximised window, about 1920 x 1009 inside | 1120 x 735 | 3x, 15 px spare |
| Same, if Windows leaves less than 994 px | 1120 x <720 | 2x (512 x 480), the minimum |

The 3x case in a maximised window is tight by a few pixels (taskbar height varies). The 2x floor holds with room to spare; 3x there is a target, not a promise.

### Shape

- **Depth says what a thing is.** Raised is pressable, or a separate instrument, as each tray is. Sunken holds a value or an image. Flush can't be pressed. The exception is the Input tab's controller buttons: they picture a real controller's, so they are raised, though the mouse can't press them.
- **One light**: warm from the upper left, with a cool fill from the right, as on the TV.
- Panels are sections of a tray, divided by engraved grooves.
- Texture goes on a tray's face and the mainframe, never behind a value in a well.
- The bottom tray's lower edge runs off the window, because its views leave no room for one.
- Decoration goes only in spare space, and never takes any from the picture or a tray.
- A tray's shadow never falls on the picture or the raster ruler: it would change the picture's colours.
- The trays, wells and controls are images of modelled parts, with every value, label, trace and channel mark drawn live on top. `internal/widget/kit/README.md` says how they are made, cut and scaled.
- Things you press (buttons, tabs, the slider's thumb) are keys. A key is raised when it can be pressed, with silk text. Disabled, it is flush with the tray, with a hairline round it and dim text. Selected, as the open tab is, it is pushed in and silk, with bezel text. A key that stays pressed in, such as a muted channel's, is pushed in and keeps its colour. The mouse pushes a key in at once, and it comes up when the button is let go or the mouse slides off. The control strip and the idle TV's prompt have the same keys and surface.
- Focus (keyboard): a 2 px silk outline, offset 2 px. Always visible.

### Motion

Every motion answers something the user did, except the channel-3 snow and the shimmer. Nothing flashes the whole picture: that is a photosensitivity risk.

| Motion | Duration | Curve | Reduced motion |
|---|---|---|---|
| Trays slide in or out | 300 ms | smoothstep (as now, #119) | 100 ms crossfade |
| Picture eases to its new scale | 300 ms, with the trays | smoothstep; nearest-neighbour while moving | jumps |
| The bezel follows the picture, and the fittings ride in with the side trays | 300 ms, with the trays | smoothstep. All solid: fading them in looked like ghosts passing through each other | with the trays |
| Case opens (Console to Debugger, 4.7) | 400 ms total | staged | 100 ms crossfade |
| Value changed after a step | flash in its channel colour, fades over 600 ms | ease-out | stays marked until the next step |
| Console control strip shows / hides | 120 ms fade; hides 2.5 s after the mouse stops | linear | instant |
| Display settings open / shut (4.6) | 120 ms fade | linear | instant |
| Channel 3 snow | continuous | n/a | a still frame of snow |
| ROM browser rises / drops away (4.3) | 300 ms / 120 ms | smoothstep | instant |
| Shimmer (4.6) | a faint band rolls down the picture every 7 s | soft edges | off |

Reduced motion is a switch in Display settings (4.6). It is kept in the settings file (4.6).

## 3. What's shared and what each System supplies

| Shared frame (written once) | Each System supplies |
|---|---|
| Window, Console view layout, control strip, ROM browser, Display settings | Its TV or handheld frame art, and its idle screen |
| Tray positions and sizes, tray spines, panel headers, explain line | Which chip sits on which channel; its panels' content |
| Control row: run, pause, step buttons; run-to field; state message | Its step sizes (NES: instruction, Scanline, Frame; GB: instruction, line, Frame) |
| Raster ruler mechanics (one row per line, lanes, beam marker) | Its line count, visible lines, and which events get a tick |
| The picture well and whole-number scaling | Its picture size, and its layout when there are two screens (DS) |
| Tokens: colour, type, motion | Its accent: palette swatches, tile grid |
| Error and empty states, wording patterns | Its errors' content (`unknown opcode $02`) |

Tray roles, shared:

- **Left tray, ch1**: the processor. Registers, disassembly, breakpoints.
- **Right tray, ch2**: the picture chip. Its registers and timing, palette, sprites.
- **Bottom tray**: the control row, with tabs at its right end for the larger views: video memory (ch2), audio (ch3), input and Replay (ch4).

## 4. Wireframes

One character is about 19 px across and one row about 40 px down, so a full-width wireframe is a 1920 x 1080 window. `▌` is a channel spine; its channel is named next to it, since the wireframes have no colour.

### 4.1 System picker (sketch)

Built when a second System exists; v1 starts at the NES's idle TV. The Systems are listed like modules in an instrument rack: one row each, the System's own accent as a small mark, and its state. Choosing one opens its idle Console view.

```
┌────────────────────────────────────────────────────────────────────────────────────────────┐
│                                                                                            │
│   Choose a System                                                                          │
│                                                                                            │
│   ┌──────────────────────────────────────────────────────────────────────────────────┐     │
│   │ ▦  NES            Nintendo Entertainment System, 1985        Ready         ( > ) │     │
│   ├──────────────────────────────────────────────────────────────────────────────────┤     │
│   │ ▦  Game Boy       1989                                       Ready         ( > ) │     │
│   ├──────────────────────────────────────────────────────────────────────────────────┤     │
│   │ ▦  SNES           1990                                       Not built yet       │     │
│   └──────────────────────────────────────────────────────────────────────────────────┘     │
│                                                                                            │
│   ▦ = the System's accent mark (NES: four palette swatches; GB: its four greens)          │
│                                                                                            │
└────────────────────────────────────────────────────────────────────────────────────────────┘
```

### 4.2 NES idle TV (channel 3)

The Frontend's first screen. Room-coloured background, with the TV framed as below. The TV shows channel 3 with no signal: snow, and the channel number in the OSD's face, green and shadow (section 2), top right of the screen, as a real TV shows it for a few seconds after changing channel (here it stays).

One prompt over the snow, centred because it is the only thing on the screen. The control strip at the bottom is shown here as if the mouse just moved.

```
┌────────────────────────────────────────────────────────────────────────────────────────────┐
│                                                                                            │
│            ╭──────────────────────────────────────────────────────────────────╮            │
│            │  ╭────────────────────────────────────────────────────────────╮  │            │
│            │  │░░▒░░░▒░░░░▒░░░░░▒▒░░░░▒░░░░░░▒░░░░░▒░░░░▒░░░░░░░▒░░  3  ░│  │            │
│            │  │░▒░░░░░▒░░▒░░░░░░░▒░░░░░░▒░░░▒░░░░░░░▒░░░░▒░░░░░▒░░░░░░░░│  │            │
│            │  │░░░░▒░░░░░░░▒░░░░▒░░░░░░░░░░▒░░░░▒░░░░░░░░░░▒░░░░░░▒░░░▒░│  │            │
│            │  │░░▒░░░░▒░░░░░┌──────────────────────────────┐░░░░▒░░░░░░░░│  │            │
│            │  │░░░░░▒░░░░░░░│ Drop a ROM here, or          │░▒░░░░░░▒░░░░│  │            │
│            │  │░▒░░░░░░▒░░░░│ [ Choose a ROM... ]   Ctrl+O │░░░░░░░░░░▒░░│  │            │
│            │  │░░░░▒░░░░░░▒░└──────────────────────────────┘░░▒░░░░░░░░░░│  │            │
│            │  │░░▒░░░░░▒░░░░░▒░░░░░░░▒░░░░░░▒░░░░░░▒░░░░░░░▒░░░░░▒░░░░░░│  │            │
│            │  │▒░░░░▒░░░░░░░░░░▒░░░░░░░░▒░░░░░░░░▒░░░░▒░░░░░░░░░░░▒░░░░░│  │            │
│            │  ╰────────────────────────────────────────────────────────────╯  │            │
│            │                                          ( ) ( )   ▭▭▭▭▭▭▭▭▭     │            │
│            ╰──────────────────────────────────────────────────────────────────╯            │
│                                                                                            │
│ [Choose a ROM]  [Pause F5] [Reset] [Power off]  [-] Volume 80 [+]  [Display] [Debugger F1] │
└────────────────────────────────────────────────────────────────────────────────────────────┘
```

- The prompt sits on a raised plate with a tray's face: the shared frame's material, not the TV's, so it reads as the app talking, not the TV. On a glass too small for it, it shrinks to 90% of the glass.
- Pause, Reset and Power off are disabled (dim) with no ROM (4.5 has the strip). Every action is a button; the shortcut is printed beside it where there is one.
- The TV art is original: a late-80s wood console set, with ribbed speaker grilles each side, two knobs and a channel display reading 03 on a brushed metal strip. No brand, no logo. It is modelled in Blender by a script (`frontend/tv/model/build_tv.py`) and rendered to a PNG with a transparent background and a transparent, 4:3 screen opening, so the picture is drawn under it. Commissioned pixel art is a later option, and only swaps the PNG. `frontend/tv/model/README.md` records how it was made and its licence, CC BY 4.0.
- **Framing**: a third of the way from the whole set to a crop on its screen, in both scale and centre. The whole set is the art at 97% of the largest scale that fits the window; the crop puts the screen opening at 86% of the largest that fits. In a 1920 x 1000 window the opening is about 680 px tall, the top, speakers and controls all show, and the plinth runs off the bottom.
- **Launching with a ROM** (`kablaam game.nes`) skips the idle TV and goes straight to the power-on (4.4).
- **Sound**: quiet static, at the player's volume and with its own switch in Display settings (4.6), which covers the power's click (4.4) too. It fades in and out over 5 ms, so it never pops. In the Debugger view there is no TV, so neither is heard.

### 4.3 ROM browser and drag-and-drop

**Browser.** A sheet rises over the bottom 60% of the window in 300 ms, eased like the Debugger's trays, and drops away in 120 ms; the TV stays visible above it, dimmed to 40%. With reduced motion it comes and goes at once. Left-aligned list, one ROM per row, read from the iNES header so a stranger knows before choosing whether it will run.

```
┌────────────────────────────────────────────────────────────────────────────────────────────┐
│            (TV, dimmed)                                                                    │
│                                                                                            │
├────────────────────────────────────────────────────────────────────────────────────────────┤
│  Choose a ROM                                                                   [ Close ]  │
│  Folder  C:\Users\...\nes                                       Filter [              ]   │
│    Name                                     Mapper            Size      Runs here?         │
│ ┌────────────────────────────────────────────────────────────────────────────────────────┐ │
│ │  ▤ Up to Games                                                                         │ │
│ │  ▤ homebrew                                                                            │ │
│ │  Dr. Mario (USA).nes                      1  MMC1           64 KB     No: needs MMC1   │ │
│ │  Super Mario Bros. (World).nes            0  NROM           40 KB     Yes              │ │
│ │▶ Super Mario Bros. 3 (USA) (Rev 1).nes    4  MMC3          384 KB     No: needs MMC3   │ │
│ └────────────────────────────────────────────────────────────────────────────────────────┘ │
│  Up/Down to move.   Typing filters the list.   Esc closes.                                 │
│  Mapper 4 (MMC3) isn't supported yet, so this ROM can't be powered on.                     │
└────────────────────────────────────────────────────────────────────────────────────────────┘
```

- "Runs here?" says plainly what will happen, and it is the Core's own answer. A row that can't run is drawn dim and can't be powered on: no button offers to do something that can't be done. It can still be selected (keyboard or mouse), and the footer then says why, in full, and leaves out powering on.
- **Folders are in the list**, first, starting with the way up; above a drive's root are the drives. There is no separate mode for changing folder, so it works from a gamepad too. The browser stays at the last folder the player was in, which is kept in the settings file (4.6). Launching kablaam with a ROM makes that ROM's folder the last one. With none kept, or one that can't be read any more, it starts in the folder kablaam was run from.
- **Only `.nes` files are listed**, so a folder of downloads stays readable. One without an iNES header, or cut short, is listed dim with the reason. Names that start with a dot are left out as hidden.
- **Opening it**: Ctrl+O, over the TV or the Debugger view; the strip's button; the prompt's button; and from the idle TV, a gamepad's A or Start. Not while a Replay is recording (4.4).
- **A running game is held** while the sheet is open, silent, and plays on when it closes. It isn't a pause: the TV doesn't say `PAUSED`, and a game the player had paused stays paused. A key still down as the sheet closes doesn't reach the game until it is let go and pressed again.
- **Filter**: typing shows the names with every word typed in them, in any order and either case. Esc clears it, and a second Esc closes the sheet.
- **Gamepad**: the D-pad moves, A chooses, B goes back to the last folder, or closes. Every choice in the browser can be made without a mouse or a keyboard; the filter is the exception. The footer names the controls of whichever was used last.
- **Folders are read in the background**, so a slow drive never stalls the window. After 200 ms the list says it is reading, and the way up works meanwhile.

**Drag-and-drop.** A ROM dropped anywhere on the window powers on, in the Console view (4.4) and in the Debugger view. There is no drop target while a file is dragged over: Ebitengine 2.10 says nothing until the file lands (on Windows it takes only `WM_DROPFILES`), so the window can't know one is there.

- Dropping a file that can't run changes nothing: a game that was running plays on. The plate (4.11) says why, at the top of the picture in either view, with the browser's reasons in its own words.
- It stays until it is closed, with its button or Esc, or until something replaces it: another drop, the ROM browser, power off. On the idle TV it takes the prompt's place.
- One ROM at a time: two files, or a folder, are refused.
- While a Replay is recording a drop is refused, as any change of ROM is (4.4), and the plate says that F7 stops the recording.
- A drop shuts the ROM browser, which would hide what came of it.
- The file is read in the background, as the browser reads one. Choosing another, or opening the browser, gives up on it.

### 4.4 Flash to black and power-on

What a real TV on channel 3 does when the console is switched on: the snow cuts to black at once, because the console's signal takes over, and the game's first Frames are usually black too.

```
 t = 0          the ROM is chosen or dropped; the browser sheet drops away (120 ms)
 t = 120 ms     snow cuts to black: a hard cut, no fade, with a power click, and the static
                stops. The OSD "3" stays for 1 s, then goes
 t = 120-320    200 ms of black, so the cut reads as a switch, not a glitch
 t = 320 ms     the System powers on and runs; the game draws whatever it draws first
```

The prompt goes as soon as a ROM is chosen. `kablaam game.nes` starts at the cut to black.

Choosing a new ROM while one runs: the picture cuts to the idle snow (powered off), and the same sequence runs from there. Power off on its own: cut to snow, with the same click and the static, and the prompt returns. In the Debugger view there is no TV, so changing the ROM powers the new one on at once; the first ROM, chosen with the Debugger open, halts at power-on (4.10). Breakpoints and a pause go with the old ROM.

While a Replay is recording, choosing a ROM is refused, since a Replay can't reproduce it. Power off ends the recording and writes its file, as closing the window does; if the file can't be written, the power stays on and the reason is shown, but the recording is over.

With effects at 0 or reduced motion on, the cut and the timing are the same: they are what a TV does, not an effect.

### 4.5 Console view, running

The picture fills the TV's screen at whatever scale fits (the shader smooths non-whole scales here; whole-number scale is a Debugger rule). The control strip shows when the mouse moves and fades after 2.5 s. Nothing else is on the screen.

**The control strip** is a 40 px bar with a tray's face across the window's bottom edge, over the TV, so the picture never moves for it. In a window too narrow for its buttons it shrinks to fit.

- It stays while the mouse rests on it, or keyboard focus is on it. The mouse pointer hides with the strip, and moving the mouse brings both back.
- Tab shows it and moves focus through it, dim buttons included; Enter or Space presses, and Esc lets go. A click shows a hidden strip but presses nothing.
- Pointing at a dim button, or focusing it, says why on a plate just above it: no ROM loaded, a Replay recording, and so on. The plate also says why Power off failed.
- Pause says Resume while paused. Reset runs on, as a NES's does, even from a pause or an error; the Debugger's Reset pauses.
- Display opens the Display settings (4.6), and is pushed in while they are open.

**Volume** is two small buttons round the level, always in the strip: `[-] Volume 80 [+]`. It goes from 0 to 100, 10 a press, and starts at 80.

- At 0 the minus is dim, and at 100 the plus, and each says why. The buttons stay put as the level changes, so the mouse can press one again and again.
- On the keyboard, `-` and `=` do the same, and the numpad's `-` and `+`. While the ROM browser is open they type in its filter instead.
- A press from either shows `VOLUME 80` in the TV's OSD for 1 s, in the channel number's place and style (4.2), over the channel number or `PAUSED` if one is there. The Debugger view has no TV, so there the keys show it in the window's title.
- The level is squared to scale the sound, so that the steps sound even. It scales everything heard, the TV's sounds included, and changes nothing the Console plays or the Debugger's traces.

Alt+Enter goes fullscreen and back: F11 steps a Scanline in the Debugger.

```
┌────────────────────────────────────────────────────────────────────────────────────────────┐
│            ╭──────────────────────────────────────────────────────────────────╮            │
│            │  ╭────────────────────────────────────────────────────────────╮  │            │
│            │  │                                                            │  │            │
│            │  │                     (the game, with the                    │  │            │
│            │  │                  CRT filter, curve and                     │  │            │
│            │  │                       scanlines)                           │  │            │
│            │  │                                                            │  │            │
│            │  ╰────────────────────────────────────────────────────────────╯  │            │
│            │                                          ( ) ( )   ▭▭▭▭▭▭▭▭▭     │            │
│            ╰──────────────────────────────────────────────────────────────────╯            │
│                                                                                            │
│ [Choose a ROM]  [Pause F5] [Reset] [Power off]  [-] Volume 80 [+]  [Display] [Debugger F1] │
└────────────────────────────────────────────────────────────────────────────────────────────┘
```

Paused in the Console view: the picture holds, and the TV's OSD says `PAUSED`, like a paused VCR's, in the channel number's place and style (4.2): its top right corner 12 NES pixels in from the edges the overscan leaves, so it is never hidden. It is written on the picture before the effects, so it bends and glows with it, and a strong curve brings it a few pixels nearer the edge. It appears and goes at once, with no blink or fade, whatever the reason for the pause, a Replay that finished included. No dimming: you can still study the picture. A stop on an error shows the error instead, and screenshots (`-shot`) leave `PAUSED` out unless `-paused` asks for it.

### 4.6 Display settings

A popup anchored above the strip's Display button. It is closed until the player opens it, and every control is in it, with nothing folded away: the player tunes by eye, with the picture updating live behind it.

```
                                                      ┌──────────────────────────────────┐
                                                      │ Display                [ Close ] │
                                                      │                                  │
                                                      │ Start from                       │
                                                      │ [ Light ] [▌Medium▐] [ Heavy ]   │
                                                      │                                  │
                                                      │ Effects     ├──────────────● 100 │
                                                      │ Curve       ├───────●──────┤  55 │
                                                      │ Scanlines   ├──────●───────┤  45 │
                                                      │ Glow        ├───────●──────┤  50 │
                                                      │ Shimmer     ├─────●────────┤  35 │
                                                      │ Phosphor    ├───●──────────┤  20 │
                                                      │ Glass       ├───────●──────┤  50 │
                                                      │ Room light  ├──────────●───┤  70 │
                                                      │ Overscan    ├────●─────────┤  25 │
                                                      │                                  │
                                                      │ Picture [▌Fill the glass▐] [NES] │
                                                      │ Frame   [▌TV▐]  [ None ]         │
                                                      │ Fullscreen     [ ]  Alt+Enter    │
                                                      │ Reduce motion  [ ]               │
                                                      │ TV sounds      [x]               │
                                                      │──────────────────────────────────│
                                                      │ Esc closes.                      │
                                                      └──────────────────────────────────┘
                                                                 [ Display ]
```

| Slider | What it does | Light | Medium (default) | Heavy |
|---|---|---|---|---|
| Effects | Scales the six below it together; 0 is off | 100 | 100 | 100 |
| Curve | Bulges the picture like a tube's face | 25 | 55 | 100 |
| Scanlines | Darkens the gaps between rows, less where the picture is bright | 20 | 45 | 85 |
| Glow | Bright areas spill into their surroundings | 25 | 50 | 90 |
| Shimmer | A faint band rolling down every 7 s, and a slow drift between rows | 15 | 35 | 70 |
| Phosphor | Red, green and blue stripes | 0 | 20 | 60 |
| Glass | Darker corners, and a soft reflection near the top | 25 | 50 | 90 |
| Room light | How bright the TV's cabinet is | not changed by a preset; 70 by default | | |
| Overscan | How much of the picture's edge is lost behind the frame, up to 8% each side | not changed by a preset; 25 by default | | |

- **Opening and shutting it**: the Display button does both, and fades it over 120 ms, as the strip. Close, Esc or a click on the TV shuts it too, and so does whatever takes the strip away (the ROM browser, the Debugger). While it is open the strip stays, and its buttons work, so the player can pause and tune a still picture.
- **Sliders**: the thumb is a key that runs in a well. It follows the mouse until the button is let go, and a click beside it brings it there. Left and Right move the focused one by 5, and repeat while held.
- **Keyboard**: opened with Enter or Space, it has focus on its first control. Tab stays inside it, and Esc shuts it and gives focus back to the Display button.
- **A control that would change nothing is dim**, and the line at the foot says why when it is pointed at or focused: the six effects at Effects 0, Shimmer with Reduce motion on, Room light with no TV, Scanlines in a picture too small for them.
- **Size**: 352 x 528. It has its own size in a window 584 px high or more, inside. In a smaller one it shrinks to fit, down to the smallest the Console view supports, 256 x 240, where it is at about 40%, with every control still on it.
- At Effects 0 the shader draws the plain picture (#106: the slider is the shader's strength value). The preset whose values match the sliders shows as selected; once a slider moves off them, none does.
- **Fill the glass** (the default) stretches the picture to the TV's 4:3 screen, about 9% wider than the NES's own shape, and enlarges it until the curve leaves no corner black, as a real set does, which loses a little of the middle of each edge. **NES shape** keeps the 8:7 pixels and leaves black at the sides and corners.
- **Frame, None** drops the TV and draws the picture, effects and all, as large as fits: 4:3, or the NES's own shape with **NES shape**, with no black at its sides.
- Below about 3 screen pixels to an NES row the scanlines fade out, and at 2 they are gone, since too few pixels turn them into moiré.
- **Settings file**: these settings, the volume and the ROM folder are kept between runs, in a small file in the user's configuration folder, `kablaam/settings.json`. It is saved as the window closes, if anything in it changed. A file that is missing or damaged means the defaults, never a failure to start, and so does a single setting that is missing or out of range. A setting it doesn't know is ignored. A file that can't be written never stops kablaam closing. `-shot`, `-record` and `-play` neither read nor write it, so they give the same result on every machine.

### 4.7 Console view to Debugger view: the case opens

Pressing Debugger (F1) in the Console view, staged over 400 ms:

```
 0-150 ms     the effects ease to 0 and the TV art lifts away: it scales to 106% and fades out.
              The room colour cross-fades to the mainframe.
 100-400 ms   the trays slide in (300 ms, smoothstep), and the picture eases from its place in
              the TV to its whole-number Debugger scale and place, nearest-neighbour while moving.
 400 ms       at rest: whole-number scale, sharp pixels, raster ruler fades in (100 ms).
```

```
   Console view                 at about 200 ms                    Debugger view
 ┌──────────────────┐        ┌──────────────────┐           ┌────┬───────────┬────┐
 │   ╭──────────╮   │        │ ▌            ▐   │           │ ▌  │ ┊┌───────┐│ ▌  │
 │   │ ╭──────╮ │   │        │ ▌  ┌───────┐ ▐   │           │ ▌  │ ┊│ game  ││ ▌  │
 │   │ │ game │ │   │  -->   │ ▌  │ game  │ ▐   │   -->     │ ▌  │ ┊└───────┘│ ▌  │
 │   │ ╰──────╯ │   │        │ ▌  └───────┘ ▐   │           │ ▌  ├───────────┤ ▌  │
 │   ╰──────────╯   │        │ ▌  ▁▁▁▁▁▁▁▁▁ ▐   │           │ ▌  │ controls  │ ▌  │
 └──────────────────┘        └──────────────────┘           └────┴───────────┴────┘
                              trays partly in, TV gone
```

Closing the Debugger plays it backwards: trays out, picture eases into the TV's screen, the art settles back, effects ease up. The raster ruler goes at once, as the picture leaves its scale.

- The game's picture never fades: the TV's effects and overscan ease off it, and it carries on as the Debugger's. Snow, or the black before a power-on, fades with the TV into the empty well.
- F1 part way turns it around from where it is. The game runs on throughout.
- With reduced motion, everything is in its place in both views, and one fades into the other.

### 4.8 Debugger view, running, every tray

Fullscreen 1920 x 1080. Side trays full height; the bottom tray sits between them, under the picture. Panels not built yet (sprites, audio, input and Replay) are drawn as they will be.

```
┌──────────────────────┬───────────────────────────────────────────────────────┬──────────────────────┐
│▌ch1 CPU  2A03        │                                                       │▌ch2 PPU  2C02        │
│▌                     │ ┊   ┌─────────────────────────────────────────┐       │▌                     │
│▌ Registers           │ ┊   │                                         │       │▌ Timing              │
│▌ PC $C7A4  SP $FD    │ ┊   │                                         │       │▌ Scanline      128   │
│▌ A $1F  X $00  Y $0A │ ┊·  │                                         │       │▌ Dot           201   │
│▌ P  $24  nv-bdIzc    │ ┊   │                                         │       │▌ Frame       1 204   │
│▌ Cycles   6 838 112  │ ┊·  │        picture, 3x, 768 x 720           │       │▌                     │
│▌                     │ ┊   │                                         │       │▌ Registers           │
│▌ Disassembly         │ ━━▶ │                                         │       │▌ PPUCTRL $2000  $90  │
│▌   C79C  LDA $0E     │ ┊   │                                         │       │▌   NMI on  NT $2000  │
│▌   C79E  AND #$03    │ ┊   │                                         │       │▌   BG $1000 SPR $0000│
│▌   C7A0  BEQ $C7A7   │ ┊·  │                                         │       │▌ PPUMASK $2001  $1E  │
│▌ ▶ C7A4  LDA $2002   │ ┊   │                                         │       │▌   BG on  SPR on     │
│▌   C7A7  BPL $C7A4   │ ┊   │                                         │       │▌ V $23C4   T $2000   │
│▌ ● C7A9  LDA #$00    │ ┊   └─────────────────────────────────────────┘       │▌ X 0  W 0            │
│▌   C7AB  STA $2005   │ ┊NMI                       256 x 240 at 3x  [#]       │▌                     │
│▌   ...               │                                                       │▌ Palette             │
│▌                     ├───────────────────────────────────────────────────────┤▌ BG ■■■■■■■■■■■■■■■■ │
│▌ Breakpoints         │ [▶ Run] [‖ Pause]  Step [Instr] [Line] [Frame]        │▌ SPR■■■■■■■■■■■■■■■■ │
│▌  ● $C7A9  on        │ To Frame [ 1300 ] [Go]       Running                  │▌                     │
│▌  [ Add... ]         │ ║Video memory▌  ║Audio▌  ║Input▌                      │▌ Sprites (OAM)       │
│▌                     │ ┌──────────────────────┐ ┌───────────┐┌───────────┐   │▌ ▪▪▪▪▪▪▪▪ ▪▪▪▪▪▪▪▪   │
│▌                     │ │ $2000    ┊ $2400     │ │ ▦▦▦▦▦▦▦▦▦ ││ ▦▦▦▦▦▦▦▦▦ │   │▌ ▪▪▪▪▪▪▪▪ ▪▪▪▪▪▪▪▪   │
│▌                     │ │ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─  │ │ ▦▦▦▦▦▦▦▦▦ ││ ▦▦▦▦▦▦▦▦▦ │   │▌ ▪▪▪▪▪▪▪▪ ▪▪▪▪▪▪▪▪   │
│▌                     │ │ $2800    ┊ $2C00     │ │ ▦▦▦▦▦▦▦▦▦ ││ ▦▦▦▦▦▦▦▦▦ │   │▌ ▪▪▪▪▪▪▪▪ ▪▪▪▪▪▪▪▪   │
│▌                     │ │ [scroll outline]     │ │ $0000     ││ $1000     │   │▌ 64 sprites at 2x    │
│▌                     │ └──────────────────────┘ └───────────┘└───────────┘   │▌ #12  Y 120  X 88    │
│▌                     │ Nametables (half size)   Pattern tables               │▌   tile $3A  pal 1   │
├──────────────────────┤                                                       ├──────────────────────┤
│ Explain: LDA abs     │                                                       │ Explain: PPUCTRL     │
└──────────────────────┴───────────────────────────────────────────────────────┴──────────────────────┘
```

Reading it:

- **Spines** `▌`: the left tray is ch1 yellow (CPU), the right tray ch2 cyan (PPU). The bottom tray's tabs each carry their own channel spine: Video memory cyan, Audio magenta, Input green.
- **Raster ruler** `┊` down the picture's left edge: 240 rows lined up with the picture, then a short vblank band below it (Scanlines 240-261) in a slot of its own. The beam marker `━━▶` is the current Scanline, in ch2 cyan. Ticks `·` mark Scanlines where something happened this Frame: a PPU register write (cyan), a sprite 0 hit (cyan, in a narrow lane of its own right of the writes), an IRQ from the cartridge (green), a breakpoint hit (ch1 yellow). NMI is labelled in the vblank band. The mouse over a tick explains it in the explain line: `Scanline 31: write to PPUSCROLL $2005 (split scroll)`. Every register write counts, `$2007` included, and several on one Scanline share a tick whose explanation names the registers and counts: `Scanline 245: 64 writes to PPUDATA $2007`.
- **Control row**: the run controls are the shared frame; step sizes are the System's. Holding a step, its button with the mouse or its key, repeats it: once on the press, again after 0.5 s, then 30 times a second, until release, the cursor leaving the button, a breakpoint or an error. Enter or Space on a focused step button steps once (#269). The state message sits in the middle (`Running`), in silk, with no colour: state is words, not a colour.
- **Picture caption**: `256 x 240 at 3x`, and `[#]` cycles the grid overlay: off, tiles, pixels, tiles and pixels (#106). The pixel grid darkens the last screen pixel of each Dot; the tile grid marks the background's tile edges, which move with the scroll each Scanline was drawn with (#167), darkening light colours and lightening dark ones so it shows on any game colour. The caption names the grid that is on. Debugger view only, never the Console view.
- **Disassembly**: `▶` is PC; `●` a breakpoint, in silk, since fault red is for errors only (click a line's gutter to toggle, as now). The wireframe leaves out the instruction bytes; at 384 px there is room for them (`AD 02 20`) between the address and the mnemonic.
- **Value flash**: after a step, a changed register's value flashes in its chip's colour and fades (600 ms). So after `LDA $2002` you see A flash yellow and, because reading PPUSTATUS clears its vblank flag and resets W, the PPU's W flashes cyan if it was 1.

**Bottom tray tabs not shown above.**

Audio (ch3): a row for each of the APU's channels, with its name, its registers and what they mean, and its trace, drawn as a scope trace in magenta over a graticule in the well. The state message and the picture caption stay in the right-hand column, as on every tab.

```
│ [▶ Run] [‖ Pause]  Step [Instr][Line][Frame]  To Frame [      ] [Go]  ║Video▌ ║Audio▌ ║Input▌│
│                  Control Period        One Frame, 16.6 ms, ending now   Paused: reached     │
│ [● ◀) Pulse 1  ] $BF     $0FD          ┌─┐ ┌─┐ ┌─┐ ┌─┐ ┌─┐              Frame 30.           │
│ 440 Hz  duty 1/2  vol 15  length held  ┘ └─┘ └─┘ └─┘ └─┘ └                                  │
│ [○ ◀x Pulse 2  ] $36     $0A9                                                               │
│ 658 Hz  duty 1/8  vol 6  length held   __|___|___|___|___|_                                 │
│ [● ◀) Triangle ] $FF     $0FD                                                               │
│ 220 Hz  linear 127  length held        /\/\/\/\/\/\/\/\/\/\                                 │
│ [● ◀) Noise    ] $2A     $8            ▖▝▘▗▖▝▗▘▖▝▖▗▘▝▖▗▘▖▝▖             256 x 240 at 3x     │
│ mode 0  vol 5  length held                                                                  │
│ [● ◀) DMC      ] $4F                   ~~~~~~~~~~~~~~~~~~~~             Grid off     [#]    │
│ level 96  looping  125 bytes left                                                           │
```

- **Sizes**: a 16 px line of headings, then five 40 px rows, 4 px apart. The left block is 208 px wide, with 104 px for the name; the traces are 320 px; the right-hand column is 200 px.
- **Registers**: Control is `$4000`, `$4004`, `$4008`, `$400C` or `$4010`, with bits the hardware ignores as 0. Period is the 11-bit timer period, or noise's period index; the DMC's rate is in its Control. Both flash after a step that changed them. The line under them decodes them, and for a silent channel says why in place of its pitch: `silent: off in $4015`, `length 0`, `linear 0` or `swept out of range`.
- **Muting**: clicking a channel's name mutes it in the Frontend's mix, and clicking again lets it be heard. The Core still emits it, the way unplugging the audio lead or turning the TV down doesn't change what the console puts out. The name is a button with an LED (`●`), a speaker and the name. Heard, the LED is lit in ch3 magenta. Muted, it goes to ch3 unlit, the speaker is crossed, the key stays pushed in, and the trace dims but keeps moving. The change is instant. The LED shows only the mute: a silent channel that isn't muted stays lit.
- **Traces**: one Frame across, 93 CPU cycles to a pixel, each column drawn from the lowest level to the highest in its cycles, so a pulse one cycle wide still shows. The scale is fixed: 0 to 15, and 0 to 127 for the DMC.
- **While running**, the pulses and the triangle are held steady, as a scope's trigger does: the wave rises at the first division, so a held note stands still. Noise and the DMC have no one wave to hold, and show the latest Frame.
- **Otherwise** (paused, stepped, at a breakpoint or an error) every trace's right edge is now, and the heading adds `ending now`. A reset keeps the traces; a new Console clears them.

Input and Replay (ch4), when milestone 7 builds them: each port's controller drawn as its buttons lit when held, the Replay transport, and the record mode.

```
│ ║Video mem▌ ║Audio▌ ║Input▌                                                      │
│ Port 1  Controller     ( ↑ )        [Sel][Sta]   (B)(A)     $4016 strobe 0         │
│                     (←)   (→)                                read 3 of 8: B        │
│                        (↓)                                                         │
│ Port 2  Empty (reads 0)                                                            │
│ ─────────────────────────────────────────────────────────────────────────────────  │
│ Replay  [● Record]  [▶ Play]  [■ Stop]    smb1-world-1-1.replay  Frame 1 204/3 600 │
│         ├───────────●────────────────────────────────────┤  checkpoint ◆ at 1 800  │
```

### 4.9 Paused

Same layout. What changes:

- The control row: `[▶ Run]` is the default (Enter), and the message says why it paused, in words:
  - `Paused: breakpoint at $C7A9.`
  - `Paused: reached Frame 1300.`
  - `Paused after one instruction.` / `...one Scanline.` / `...one Frame.`
  - `Paused: the Replay finished.`
  - `Paused by you.`
- There is no `PAUSED` over the picture (4.5): the message says it. It goes as the trays start to open, and comes back once they are fully shut.
- The picture gets a 1 px silk outline in its well (where it was rule-coloured): a small, steady "this is held" without covering anything.
- The value flash plays once for each step, a held step's repeats included; nothing pulses while paused.

```
│ [▶ Run] [‖ Pause]  Step [Instr][Line][Frame]  To Frame [ 1300 ] [Go]                │
│ Paused: breakpoint at $C7A9.                       ║Video mem▌ ║Audio▌ ║Input▌       │
```

### 4.10 Halted at power-on

The Debugger was opened before a ROM was chosen. First, no ROM yet: the trays are in, the picture's well is empty, and the well holds the same prompt as the idle TV, in the same plate.

```
│▌ch1 CPU  2A03        │                                                     │▌ch2 PPU  2C02        │
│▌                     │       ┌──────────────────────────────────────┐      │▌                     │
│▌ No ROM yet.         │       │ Drop a ROM here, or                  │      │▌ No ROM yet.         │
│▌                     │       │ [ Choose a ROM... ]           Ctrl+O │      │▌                     │
│▌                     │       │ It will power on and halt before its │      │▌                     │
│▌                     │       │ first instruction.                   │      │▌                     │
│▌                     │       └──────────────────────────────────────┘      │▌                     │
```

The picture and memory views' wells are empty, and the controls that need a ROM are dim and say so. The last line is on the prompt from the F1 that opens the Debugger to the one that shuts it: a ROM chosen after that powers on as the TV shows it (4.4).

Then the ROM is chosen: no flash to black (there is no TV here); the System powers on and halts. The picture is black, because nothing has been drawn; stepping through the first Frame shows its rows as the beam finishes them. The registers show power-on state, and the disassembly shows the reset vector's target with `▶`.

```
│ [▶ Run] [‖ Pause]  Step [Instr][Line][Frame]  To Frame [     ] [Go]                 │
│ Halted at power-on, before the first instruction. PC came from the reset vector     │
│ at $FFFC.                                          ║Video mem▌ ║Audio▌ ║Input▌       │
```

### 4.11 Error

The Core stopped and reported, for example on an unofficial opcode (the Core runs official opcodes only). ROMs that can't run are never loaded (4.3), so their reasons appear at load time instead. The pattern for every error: what happened, in hardware terms; what it means, in plain terms; what you can do, as buttons.

In the Debugger view, the message replaces the state message in the control row, with a 4 px fault-red mark on its left, and the disassembly shows the instruction that stopped it.

```
│ [▶ Run] (disabled)  Step (disabled)                                                 │
│▌Stopped: unknown opcode $02 at $C123. This emulator runs official 6502 opcodes      │
│▌only. [ Reset ] [ Choose a ROM ]                   ║Video mem▌ ║Audio▌ ║Input▌       │
```

Choose a ROM opens the ROM browser over the Debugger.

In the Console view, the picture holds its last Frame, and the plate sits at the top of the TV's screen, with a button into the Debugger, since that is where the reason can be seen.

```
            │  │ ┌──────────────────────────────────────────────────────┐ │  │
            │  │ │▌ The game stopped: it used an instruction this         │ │  │
            │  │ │▌ emulator doesn't run (opcode $02 at $C123).           │ │  │
            │  │ │▌ [ Reset ]  [ Choose a ROM ]  [ Open the Debugger ]    │ │  │
            │  │ └──────────────────────────────────────────────────────┘ │  │
```

A button that can't act is dim, and a line under the text says why: a Replay is recording, or playing. The plate's buttons take the mouse; from the keyboard, the control strip has the same three.

Other errors, same pattern, on the same plate in both views. Each has `[ Choose a ROM ]`, and after a drop `[ Close ]` too, since what was there before still is. A ROM named on the command line that can't run leaves the TV black behind the plate.

- `This ROM uses mapper 4 (MMC3), which isn't supported yet. Nothing was loaded.`
- `That file isn't an NES ROM: it has no iNES header. Nothing was loaded.`
- `Couldn't read Super Mario Bros. (World).nes: access is denied.`

### 4.12 Small windows, collapsed trays, the bottom tray full width

Each tray's title is a control: clicking it collapses the tray to its 24 px spine with the name running down it, and the picture eases to the scale the new space allows. The bottom tray collapses to its control row (32 px), which always stays.

```
┌─┬────────────────────────────────────────────────────────────────────┬──────────────────────┐
│C│                                                                    │▌ch2 PPU  2C02        │
│P│ ┊   ┌────────────────────────────────────────────────────────┐     │▌ ...                 │
│U│ ┊   │                picture, now 4x if it fits              │     │                      │
│ │ ┊   └────────────────────────────────────────────────────────┘     │                      │
│ ├────────────────────────────────────────────────────────────────────┤                      │
│ │ [▶ Run] [‖ Pause]  Step [Instr][Line][Frame] ... Running  ║Tabs▌    │                      │
└─┴────────────────────────────────────────────────────────────────────┴──────────────────────┘
```

**Bottom tray full width.** The same picture space; the side trays end above the bottom tray. The switch is the `[▭ Full width]` / `[⊔ Between]` control at the right end of the control row.

```
┌──────────────────────┬───────────────────────────────────────────────────────┬──────────────────────┐
│▌ch1 CPU  2A03        │ ┊   ┌─────────────────────────────────────────┐       │▌ch2 PPU  2C02        │
│▌ Registers           │ ┊   │        picture, 3x, 768 x 720           │       │▌ Timing              │
│▌ Disassembly (fewer  │ ┊   └─────────────────────────────────────────┘       │▌ Registers           │
│▌ lines)              │ ┊NMI                       256 x 240 at 3x  [#]       │▌ Palette             │
├──────────────────────┴───────────────────────────────────────────────────────┴──────────────────────┤
│ [▶ Run] [‖ Pause]  Step [Instr] [Line] [Frame]   To Frame [ 1300 ] [Go]   Running       [⊔ Between] │
│ ║Video memory▌  ║Audio▌  ║Input▌                                                                    │
│ (wider views: nametables, pattern tables, and room for the audio traces)                            │
└─────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

Below 2x with everything open, the picture goes to 1x and the caption says `Make the window larger for 2x.` above `256 x 240 at 1x` (and offers collapsing a tray, once that is built). It never resizes the window (ADR 0008).

**As built (#281)**, with every tray open, by the inside height of a window at least 1568 px wide:

| Height | Picture | PPU tray |
|---|---|---|
| 994 up | 3x or more, where the width allows | everything |
| 793 to 993 | 2x | everything |
| 754 to 792 | 2x | no Sprites panel; a note says to make the window taller |
| 549 to 753 | 1x | the same |
| 514 to 548 | 1x | no Palette or Sprites panel, with the note |

- Below 1568 x 514 the trays can't fit, so the whole view is laid out on a larger screen and shrunk evenly to the window. The window itself goes no smaller than 256 x 240.
- The window opens at 1568 x 994, or as much of that as the screen has room for, so the Debugger opens with the picture at 3x.
- The bottom tray starts at the picture's left edge and is at least 768 px wide. The raster ruler so stays against the picture, with vblank's band beside the tray. Where that leaves the tray too little width, the picture sits left of the middle.
- Dragging the window's edge refits the view at once, with no easing, and drops keyboard focus. Alt+Enter goes fullscreen and back.

## 5. Paper test: a Game Boy Debugger view

The same frame, with the Game Boy's chips on the same channels. Picture 160 x 144; in 1152 x 800 it is 5x (800 x 720).

```
┌──────────────────────┬─────────────────────────────────────────────────────┬──────────────────────┐
│▌ch1 CPU  SM83        │ ┊    ┌─────────────────────────────────────────┐    │▌ch2 PPU              │
│▌                     │ ┊    │                                         │    │▌                     │
│▌ Registers           │ ┊    │                                         │    │▌ Timing              │
│▌ AF $01B0  BC $0013  │ ┊    │                                         │    │▌ LY  88   Dot 204    │
│▌ DE $00D8  HL $014D  │ ┊    │       picture, 5x, 800 x 720            │    │▌ Mode 0 (HBlank)     │
│▌ SP $FFFE  PC $0150  │ ━━▶  │                                         │    │▌ Frame 640           │
│▌ F  Z n h C  IME on  │ ┊    │                                         │    │▌                     │
│▌                     │ ┊·   │                                         │    │▌ Registers           │
│▌ Disassembly         │ ┊    └─────────────────────────────────────────┘    │▌ LCDC $FF40  $91     │
│▌▶ 0150  F3     DI    │ ┊VBlank 144-153                  160 x 144 at 5x [#]│▌   LCD on  BG on     │
│▌  0151  31 FE FF LD  │                                                     │▌ STAT $FF41  $85     │
│▌  ...                ├─────────────────────────────────────────────────────┤▌ SCY 0  SCX 0        │
│▌                     │ [▶ Run] [‖ Pause]  Step [Instr][Line][Frame] Run to │▌ WY 0   WX 7         │
│▌ Breakpoints         │ Frame [    ] [Go]   Running   ║Video mem▌ ║Audio▌ ║Input▌│▌                     │
│▌                     │ ┌──────────────────────┐ ┌──────────────────────┐  │▌ Palette             │
│▌                     │ │ BG map $9800 (half)  │ │ Tile data $8000-97FF │  │▌ BGP  ■■■■  $E4      │
│▌                     │ │ [scroll outline]     │ │ 384 tiles            │  │▌ OBP0 ■■■■  OBP1 ■■■■│
│▌                     │ └──────────────────────┘ └──────────────────────┘  │▌ Sprites (OAM) 40    │
├──────────────────────┤                                                     ├──────────────────────┤
│ Explain: DI          │                                                     │ Explain: LCDC ...    │
└──────────────────────┴─────────────────────────────────────────────────────┴──────────────────────┘
```

Does it feel like the same tool? Checked point by point:

- Same tray places, spines and channels: the processor is yellow on the left, the picture chip cyan on the right. Someone who knows one knows where to look in the other.
- The raster ruler works unchanged: 144 visible lines lined up with the picture, a VBlank band for lines 144-153. Only the counts and the event list differ.
- The control row is the same; step sizes are the System's (a Game Boy "Line" is LY).
- The accent changes: the Game Boy's four greens in BGP's swatches, the same 8x8 tile grid. The frame doesn't change colour.
- In the Console view the Game Boy supplies a handheld frame instead of a TV, and an idle screen of its own (a blank, unlit LCD), with the same prompt plate.

Where it strains (for later Systems, not the NES):

- **DS**: two screens. The picture well must take a System-supplied layout; side by side (512 x 192) fits 2x in the same space, stacked would not.
- **PS1**: a 640 x 480 picture is 1x in this space. The 2x minimum is an NES rule (ADR 0008); a later System sets its own, or collapses trays by default.
- **Systems with more chips** (a SNES has two processors and a separate audio CPU): four channels may not be enough. The rule would be: channels are per tray role, not per chip, and a second processor shares ch1 with a label. Decide when it happens.

## 6. Open risks

- **Four colours on a dark ground could still read as a "hacker" theme** if the channels leak into decoration. The rule in section 2 is what stops it; it needs holding to during implementation.
- **The dark well `#171E23` is close to a tinted near-black**, one of the defaults. It is kept on purpose (a scope screen, and a dark surround for the game picture), and was confirmed on the rendered still (last item).
- **The TV art does a lot of the Console view's work** (settled, 4.2). Without good art the first screen falls flat. The Blender render was tried in the prototype with the game running in it, and confirmed.
- **3x in a maximised window at 1080p is a few pixels from failing.** The 2x floor holds, but the default experience may be 2x for some taskbar sizes.
- **Contrast** is measured at the worst pixel of each rendered part, and `internal/widget`'s tests keep it at 4.5:1 or more:

  | Text and surface | Contrast |
  |---|---|
  | silk / dim on a tray | 7.6:1 / 4.7:1 |
  | silk / dim in a well | 11.9:1 / 7.4:1 |
  | silk on a raised key | 5.8:1 |
  | silk on a pushed-in key | 7.4:1 |
  | dim on a disabled key | 5.0:1 |
  | bezel colour on a selected key | 7.1:1 |

  Dim passes on a tray because the tray is darker than the flat bezel was (`#34414C`). A changed value's flash is the exception: it starts at 2.4:1 to 3.9:1 behind its text, and fades past 4.5:1 within about 0.2 s.
- **The tile grid follows the background's scroll, not the screen** (settled, #167). Once a game scrolls, its background tiles sit up to 7 Dots off the screen's 8 Dot grid, and a split screen (the status bar in Super Mario Bros.) scrolls each part differently. A grid that marks real tile edges needs the scroll on each Scanline, and the raster ruler's ticks need the register writes. Neither is state, so the PPU reports both to an optional observer, added in milestone 5 (ADR 0009). The tile grid now follows each Scanline's drawn scroll, and falls back to the screen's grid where the background is off.
- **ASCII can't show colour, type or motion.** This document settles structure. The palette and type were confirmed on a rendered still of 4.8 in the real fonts and colours, drawn by [UI substrate](https://github.com/seanscott00/kablaam-emu/issues/149) (`cmd/ui-substrate-prototype/stills/debugger-view-4.8-confirmed.png` on the branch `prototype/ui-substrate`, never merged).
