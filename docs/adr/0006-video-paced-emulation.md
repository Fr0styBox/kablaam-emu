# Video-paced emulation, with audio resampled by the Frontend

The Frontend paces emulation by video. A fixed 60 Hz logical tick runs one Frame (`Console.RunFrame`), whatever the display's refresh rate. The display redraws the latest Frame at its own rate. The NES's real rate is about 60.0988 Hz, so the game runs about 0.16% slow, which nobody can perceive. On a display that isn't 60 Hz, motion judders slightly, and we accept that. If emulation falls behind, the Frontend runs extra Frames to catch up rather than slowing the game down.

The Core knows nothing of real-world time. It counts only CPU cycles, Dots and Frames. Pacing lives entirely in the Frontend, so the Test-ROM harness, `TestGames` and Replays run the Core headless and as fast as they can.

Audio leaves the Core as its raw mixer output: one mono `float32` level per CPU cycle, about 29,780 per Frame. The Console collects each Frame's levels during `RunFrame`, and the Frontend pulls that batch once `RunFrame` returns. Everything runs in one goroutine, and the Core never calls into Tooling. The exact Go shape is decided in the milestone 8 Test list.

Everything after the mixer is Tooling, in the Frontend:

- **Output filters**: the NES's high-pass filters (about 90 Hz and 440 Hz) and its low-pass filter (about 14 kHz). No game can observe them, so under ADR 0001 they are presentation, not behavior.
- **Resampling** down to the device rate (48 kHz), band-limited so it doesn't alias.
- **Rate control**: each Frame, the Frontend compares the fill of a ring buffer with a target (about 3 Frames, ~50 ms). It then adjusts the resampling ratio by at most ±0.5% to move back towards the target. That absorbs the 60 vs 60.0988 Hz gap and the device clock's own drift, without an audible pitch change. These numbers are starting points, to be tuned by ear in milestone 8.
- **Underrun**: when the buffer runs dry (debugger pause, lost focus, a slow load), the output fades out to silence. On resume, it waits for the buffer to reach the target fill again before playing. Stepping in the debugger is silent.

## Considered Options

- **Audio-paced** (emulate whenever the device queue runs low): audio never crackles and the rate is exact, but video drifts against the display, and a Frame gets shown twice or skipped about every 10 seconds. It works against Ebitengine's engine-owned loop and favors SDL3's push audio. It also gives pausing and stepping in the debugger, and milestones 4–7 (which have no audio at all), nothing to pace them.
- **Fixed resampling ratio, dropping or padding samples on overflow or underrun**: simpler, but it clicks audibly.
- **The Core resamples to an output rate it is given**: the Frontend gets finished samples, but the author would hand-write DSP that isn't NES behavior (ADR 0001), and rate control would need a hook into the Core.
- **An `AudioSink` the Core calls every CPU cycle**: no buffer in the Core, but that is 1.79 million interface calls a second, and the Core would call into Tooling.

## Consequences

- From milestone 4 to milestone 7 the Frontend is video-only: one `RunFrame` per tick, and pausing or stepping is just not calling it.
- The catch-up is Ebitengine's own, not a loop of ours: when frames come late, it calls `Update` once per tick due before one `Draw`, and each `Update` runs a Frame. It catches up at most 5 ticks (about 83 ms) per frame and drops any lag beyond that, so a longer stall, such as a slow load, loses that time rather than racing through it (#118).
- Milestone 8 adds the Core's per-Frame batch of levels (Core), and the filters, resampler, ring buffer and rate control (Tooling, agent-written).
- Ebitengine's fixed tick and pull audio fit this model. The pull happens on another goroutine, so the ring buffer is the one place where goroutines meet.
- Fast-forward isn't planned. If it is ever wanted, the Frontend calls `RunFrame` several times per tick and discards the audio, with no change to the Core.
