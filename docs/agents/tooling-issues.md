# Tooling issues

How an agent works a **Tooling** issue (`ready-for-agent`, e.g. `cmd/fetchtestdata`, `cmd/tick`). Core Units follow `docs/agents/unit-tests.md` instead. Windows quirks (CRLF, curl TLS) are in `docs/agents/windows.md`.

- **Starting**: the author starts the session with `/implement #<n>`. First check the issue's blockers (`gh api repos/{owner}/{repo}/issues/<n> --jq .issue_dependencies_summary`). If an open blocker is a Core Unit, stop and tell the author. Then check the issue's stopgaps against `main`. A line such as "a temporary loop until `RunFrame` exists" or "a placeholder picture" is stale once the thing it waits for has merged. If it has, propose the narrower scope before the first test, and edit any sibling issue whose text it changes.
- **On-screen work**: when the issue draws anything in the window, agree the layout, the placement and any motion along with the test boundary, before the first test. The look comes from ADR 0007 and the spike branch `prototype/frontend-ebitengine`. With the Debugger's trays open, the window already fills a 1920x1080 screen, so new information scrolls or collapses rather than adding height.
- **Screenshots**: to see the window, run `go run ./cmd/kablaam -shot <out.png> [-frames n] [-debugger] <rom.nes>`, which saves what the window shows at the start of Frame n (default 60) and exits. Don't capture the screen from the shell or write a wrapper of your own. Save outside the repo, in a scratch or temp folder: a Go program can't overwrite a file under `Documents` (`docs/agents/windows.md`).

- **The agent writes both the code and its tests**, test-first in red→green slices it runs itself. There is no Test list on the issue unless the author asks for one; agree the test boundary (what is faked, what touches the network or `gh`) in the session before the first test.
- **Build what the issue assigns.** When a slice turns out to belong to a sibling issue (its text names one, as in "comparing it needs the Core's PPU and is #83"), ask the author before taking it on.
- **Tooling reads and drives the Core; it never changes how it emulates.** A Tooling change that seems to need a Core edit goes to the author.
- **Tests stay offline**: fake HTTP with `net/http/httptest`, keep pure logic apart from the `exec`/network edge, and test the pure part.
- **Test style is the Core's**: table rows run as named subtests (`docs/agents/unit-tests.md`, *Test structure*), and numbers are named for what they are (*Review notes*), e.g. `palette.Width`, not 256. A test's expected values are written in the case, never taken from the code it checks.
- **Branch and PR**: work on a feature branch cut from an up-to-date `main`; run `scripts/check.sh -short` at each slice boundary; before the PR, merge `origin/main` (a PR that conflicts with `main` gets no CI) and run the full `scripts/check.sh`; commit before running `/code-review`, since it diffs committed work, and put review fixes in a follow-up commit; open a PR whose body starts `Closes #<issue>.` and stop with its link once CI is green (wait for it as in `docs/agents/unit-of-work-wrapup.md`, step 8). Committing, pushing and opening the PR are part of the job and need no separate ask; this overrides `/implement`'s "commit to the current branch". The author merges.
- **New Go concepts** go into `docs/idiomatic-go.md`, as for Core work.

## Parallel agents

When one session runs several Tooling issues at once, each in its own agent and git worktree:

- **Orchestrate from a fresh session.** Every call re-reads the whole conversation, so a wave run from a long session pays for that history on every turn. At milestone 4, a session at about 290k tokens of context launched one wave, and the wave took most of a usage window.
- **Run the agents on a mid-tier model** (Sonnet, today), not the top one. Tooling issues rarely need more, and five top-tier agents at once cost about half of that same window. Move an agent up a tier only when its issue needs the stronger model.

- **Each agent's prompt names its feature.** The agent puts new test helpers in a file named for that feature, with names that carry it (`newViewConsole`, not `newConsole`). Parallel branches in one package then never define the same helper, a clash git doesn't flag.
- **An agent can't run `/code-review`**, because that spawns agents of its own. It reviews its own committed diff against both the repo's standards and the issue's text, and says in the PR body that it did.
- **The orchestrator removes each worktree once its agent reports**, so the author can check the branch out: `git worktree remove --force <path>`. If Windows refuses with "Permission denied", delete the folder with `rm -rf <path>` from the Bash tool, then run `git worktree prune`.
- **Before the author merges**, the orchestrator merges the wave's branches together in a scratch worktree and runs `scripts/check.sh -short` on the result. It reports any conflict, and which PR should rebase.
