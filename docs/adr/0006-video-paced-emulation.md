# Video-paced emulation, with audio resampled by the Frontend

The Frontend paces emulation by video. A fixed 60 Hz logical tick runs one Frame (through the Debugger's `RunControl.RunFrame`, which stops at breakpoints), whatever the display's refresh rate. The display redraws the latest Frame at its own rate. The NES's real rate is about 60.0988 Hz, so the game runs about 0.16% slow, which nobody can perceive. On a display that isn't 60 Hz, motion judders slightly, and we accept that. If emulation falls behind, the Frontend runs extra Frames to catch up rather than slowing the game down.

The Core knows nothing of real-world time. It counts only CPU cycles, Dots and Frames. Pacing lives entirely in the Frontend, so the Test-ROM harness, `TestGames` and Replays run the Core headless and as fast as they can.

Audio leaves the Core as its five raw channel outputs per CPU cycle (pulse 1, pulse 2, triangle, noise, DMC), about 29,780 cycles per Frame. The Frontend owns the batch, a `[]apu.Outputs`, and attaches it with `Console.CollectAudio`; while it is attached, every `Step` appends one entry per CPU cycle. The Frontend empties the batch before each Frame and reads it once the Frame has run. The `apu` package exports the NES's mixer as a pure function, and the Frontend calls it on each cycle's outputs to get one mono level. A channel the Debugger mutes is passed to the mixer as silent; the Core still emits it, and nothing the Frontend does changes the APU's state. (Amended at the milestone 8 kickoff: the batch was one mixed mono `float32` per cycle, which can't be muted per channel or drawn as per-channel traces. Amended again in `nes: Audio batch`, #249: `Step` collects rather than `RunFrame`, because the Debugger's run control, which the Frontend runs Frames through, has its own `Step` loop. The attached batch is wiring, not state, like the PPU observer of ADR 0009: Save states don't carry it, and headless runs attach none.) Everything runs in one goroutine, and the Core never calls into Tooling.

Everything after the mixer is Tooling, in the Frontend:

- **Output filters**: the NES's high-pass filters (about 90 Hz and 440 Hz) and its low-pass filter (about 14 kHz). No game can observe them, so under ADR 0001 they are presentation, not behavior.
- **Resampling** down to the device rate (48 kHz), band-limited so it doesn't alias.
- **Rate control**: each Frame, the Frontend compares the fill of a ring buffer with a target (about 3 Frames, ~50 ms). It then adjusts the resampling ratio by at most ±0.5% to move back towards the target. That absorbs the 60 vs 60.0988 Hz gap and the device clock's own drift, without an audible pitch change. These numbers are starting points, to be tuned by ear in milestone 8.
- **Underrun**: when the buffer runs dry (debugger pause, lost focus, a slow load), the output fades out to silence. On resume, it waits for the buffer to reach the target fill again before playing. Stepping in the debugger is silent: `Step` still collects, and the Frontend doesn't play it.

## Considered Options

- **Audio-paced** (emulate whenever the device queue runs low): audio never crackles and the rate is exact, but video drifts against the display, and a Frame gets shown twice or skipped about every 10 seconds. It works against Ebitengine's engine-owned loop and favors SDL3's push audio. It also gives pausing and stepping in the debugger, and milestones 4–7 (which have no audio at all), nothing to pace them.
- **Fixed resampling ratio, dropping or padding samples on overflow or underrun**: simpler, but it clicks audibly.
- **The Core resamples to an output rate it is given**: the Frontend gets finished samples, but the author would hand-write DSP that isn't NES behavior (ADR 0001), and rate control would need a hook into the Core.
- **An `AudioSink` the Core calls every CPU cycle**: no buffer in the Core, but that is 1.79 million interface calls a second, and the Core would call into Tooling.

## Consequences

- From milestone 4 to milestone 7 the Frontend is video-only: one `RunFrame` per tick, and pausing or stepping is just not calling it.
- The catch-up is Ebitengine's own, not a loop of ours: when frames come late, it calls `Update` once per tick due before one `Draw`, and each `Update` runs a Frame. It catches up at most 5 ticks (about 83 ms) per frame and drops any lag beyond that, so a longer stall, such as a slow load, loses that time rather than racing through it (#118).
- Milestone 8 adds the Core's per-Frame batch of channel outputs and its exported mixer (Core), and the filters, resampler, ring buffer and rate control (Tooling, agent-written).
- Ebitengine's fixed tick and pull audio fit this model. The pull happens on another goroutine, so the ring buffer is the one place where goroutines meet.
- Fast-forward isn't planned. If it is ever wanted, the Frontend calls `RunFrame` several times per tick and discards the audio, with no change to the Core.
