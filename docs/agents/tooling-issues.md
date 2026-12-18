# Tooling issues

How an agent works a **Tooling** issue (`ready-for-agent`, e.g. `cmd/fetchtestdata`, `cmd/tick`). Core Units follow `docs/agents/unit-tests.md` instead. Windows quirks (CRLF, curl TLS) are in `docs/agents/windows.md`.

- **Starting**: the author starts the session with `/implement #<n>`. First bring `main` up to date (`git switch main && git pull --ff-only`), before reading any code: a stale `main` shows old code and fills the review's diff with commits that aren't yours. Then check the issue's blockers (`gh api repos/{owner}/{repo}/issues/<n> --jq .issue_dependencies_summary`). If an open blocker is a Core Unit, stop and tell the author. Then check the issue's stopgaps against `main`. A line such as "a temporary loop until `RunFrame` exists" or "a placeholder picture" is stale once the thing it waits for has merged. If it has, propose the narrower scope before the first test, and edit any sibling issue whose text it changes.
- **On-screen work**: when the issue draws anything in the window, agree the layout, the placement and any motion along with the test boundary, before the first test. The look comes from ADR 0007 and the spike branch `prototype/frontend-ebitengine`. With the Debugger's trays open, the window already fills a 1920x1080 screen, so new information scrolls or collapses rather than adding height. A hotkey that starts a mode or does an action shows that it happened (the title, a status line or a stderr line), and a test covers that.
- **Screenshots**: to see the window, run `go run ./cmd/kablaam -shot <out.png> [-frames n] [-debugger [-grid off|tiles|pixels|both] [-tab n]] [-break addr]... [-crop x,y,w,h] [-scale n] <rom.nes>`. It saves what the window shows at the start of Frame n (default 60) and exits, or, if a `-break` breakpoint (hex, repeatable) stops the run first, what it shows stopped there. `-crop` keeps a rectangle of the window, in its own pixels, and `-scale` then enlarges it with square pixels, for a detail such as the raster ruler. Set the Debugger up with these flags, not by editing the code and reverting it; a panel or state they can't reach gets a new flag. Don't capture the screen from the shell or write a wrapper of your own. Save outside the repo, in a scratch or temp folder: a Go program can't overwrite a file under `Documents` (`docs/agents/windows.md`).

  Commands that show each part of the Debugger doing something, each run as `go run ./cmd/kablaam -shot $T/out.png <flags> <rom>` with `$T` a scratch folder. ROMs under `testdata/cache` come from `go run ./cmd/fetchtestdata`. With the trays open the window is 1568x994: the CPU tray is x 0-375, the raster ruler x 376-399, the picture x 400-1167, y 0-719, and the PPU tray x 1168 on. These rectangles follow today's panel layout: when a change moves a panel, update its row.

  | Shows | Flags | ROM |
  | --- | --- | --- |
  | CPU tray, PPU tray (Timing, Registers, Palette), the bottom tray's control row, nametables, pattern tables and palette picker, the state message and picture caption in its right column, the paused picture's silk outline, the ruler's NMI tick | `-debugger` | `testdata/cache/nestest/nestest.nes` |
  | A breakpoint stop: the state message, the Disassembly's `▶` and `●`, the Breakpoints list, the ruler's breakpoint tick (`$C5AF` is nestest's NMI handler; it stops in Frame 3) | `-debugger -break C5AF` | `testdata/cache/nestest/nestest.nes` |
  | The grid over the picture | `-debugger -grid tiles -crop 400,0,768,720` | `testdata/cache/nestest/nestest.nes` |
  | The CPU tray up close: registers, gutter marks, the explain line | `-debugger -break C5AF -crop 0,0,376,994 -scale 2` | `testdata/cache/nestest/nestest.nes` |
  | The ruler's register-write ticks | `-frames 5 -debugger -crop 376,0,24,800 -scale 2` | `testdata/cache/blargg/sprite_hit_tests_2005.10.05/02.alignment.nes` |
  | The ruler's sprite 0 hit tick | `-frames 9 -debugger -crop 376,0,24,800 -scale 2` | `testdata/cache/blargg/sprite_hit_tests_2005.10.05/02.alignment.nes` |
  | The PPU tray up close: registers decoded, swatches, the explain line | `-debugger -crop 1168,0,400,994 -scale 2` | `testdata/cache/nestest/nestest.nes` |
  | The bottom tray up close | `-debugger -crop 400,720,768,274 -scale 2` | `testdata/cache/nestest/nestest.nes` |
  | The error: the fault mark, the message and Reset, with the run controls dim (it stops before Frame 600) | `-frames 600 -debugger -crop 400,720,768,274 -scale 2` | `testdata/cache/blargg/instr_test-v5/rom_singles/03-immediate.nes` |
  | Keyboard focus: the outline round the first gutter line; a larger `-tab` moves it on, through the CPU tray, the bottom tray, then the PPU tray | `-debugger -tab 1 -crop 0,180,376,120 -scale 2` | `testdata/cache/nestest/nestest.nes` |
  | The Input tab up close: the controllers' buttons, the strobe and shift register, the Replay row with its transport dimmed (`-input` opens the tab; `Video` is the other) | `-debugger -input -crop 400,720,768,274 -scale 2` | `testdata/cache/nestest/nestest.nes` |
  | Sprites (OAM): 64 sprites in all four palettes and flips, the selected sprite's details | `-frames 4 -debugger -crop 1168,472,400,200 -scale 2` | `$T/oam.nes`, written by `go run ./cmd/oamrom $T/oam.nes` |

  blargg's test ROMs write the PPU only in their first few Frames and while printing a result, so a later Frame of one shows little.

- **The agent writes both the code and its tests**, test-first in red→green slices it runs itself. There is no Test list on the issue unless the author asks for one; agree the test boundary (what is faked, what touches the network or `gh`) in the session before the first test.
- **Build what the issue assigns.** When a slice turns out to belong to a sibling issue (its text names one, as in "comparing it needs the Core's PPU and is #83"), ask the author before taking it on.
- **Tooling reads and drives the Core; it never changes how it emulates.** A Tooling change that seems to need a Core edit goes to the author.
- **Round trips**: Tooling that writes a format something else reads (a Replay the Frontend records and `TestGames` plays) gets a test that writes it, reads it back with the real reader and checks the result. A path only a live window reaches (a hotkey, a gamepad) goes in the PR body as an author smoke test: the command to run and what to look for.
- **Tests stay offline**: fake HTTP with `net/http/httptest`, keep pure logic apart from the `exec`/network edge, and test the pure part.
- **Test style is the Core's**: table rows run as named subtests (`docs/agents/unit-tests.md`, *Test structure*), and numbers are named for what they are (*Review notes*), e.g. `palette.Width`, not 256. A test's expected values are written in the case, never taken from the code it checks.
- **Branch and PR**: work on a feature branch cut from an up-to-date `main`; run `scripts/check.sh -short` at each slice boundary; before the PR, merge `origin/main` (a PR that conflicts with `main` gets no CI) and run the full `scripts/check.sh`; commit, then run `/code-review` against `origin/main` (it spawns its two reviewers; a session started by the author always runs it), and put review fixes in a follow-up commit; open a PR whose body starts `Closes #<issue>.` and stop with its link once CI is green: `gh run list --branch <branch> --limit 1`, then `gh run watch <id> --exit-status`. Right after a push, `gh pr checks` can say "no checks" because the run hasn't registered yet. Committing, pushing and opening the PR are part of the job and need no separate ask; this overrides `/implement`'s "commit to the current branch". The author merges.
- **New Go concepts** go into `docs/idiomatic-go.md`, as for Core work.

## Parallel agents

When one session runs several Tooling issues at once, each in its own agent and git worktree:

- **Orchestrate from a fresh session.** Every call re-reads the whole conversation, so a wave run from a long session pays for that history on every turn. At milestone 4, a session at about 290k tokens of context launched one wave, and the wave took most of a usage window.
- **Run the agents on a mid-tier model** (Sonnet, today), not the top one. Tooling issues rarely need more, and five top-tier agents at once cost about half of that same window. Move an agent up a tier only when its issue needs the stronger model.

- **Each agent's prompt names its feature.** The agent puts new test helpers in a file named for that feature, with names that carry it (`newViewConsole`, not `newConsole`). Parallel branches in one package then never define the same helper, a clash git doesn't flag.
- **A worktree agent reviews its own diff**: `/code-review` spawns agents, which a spawned agent can't. It reviews its committed diff against both the repo's standards and the issue's text, and says in the PR body that it did. This holds only for agents an orchestrator launched.
- **The orchestrator removes each worktree once its agent reports**, so the author can check the branch out: `git worktree remove --force <path>`. If Windows refuses with "Permission denied", delete the folder with `rm -rf <path>` from the Bash tool, then run `git worktree prune`.
- **Before the author merges**, the orchestrator merges the wave's branches together in a scratch worktree and runs `scripts/check.sh -short` on the result. It reports any conflict, and which PR should rebase.
