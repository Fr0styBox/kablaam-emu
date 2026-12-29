# kablaam-emu

NES emulator written in Go. Hobby project and a vehicle for learning Go. See `GLOSSARY.md` for terms (**Core**, **Tooling**, **Unit of work**, ...).

## Agent working rules

### Core vs Tooling

- **Core** (CPU, PPU, APU, bus, cartridge, mappers) is hand-written by the author. Agents edit Core's non-test files only in the wrap-up's comment pass, and only comments there, checked by `cmd/codeonly`.
- **Tooling** (Frontend, Save states, Debugger) may be agent-written. Tooling reads and drives the Core; it never changes how it emulates.
- Core keeps each component's state in plain exported structs, so Tooling can serialize and inspect it without Core changes. An event Tooling can't infer from state comes through an optional observer the author writes (ADR 0009).

### Test-first loop

1. The author picks a **Unit of work**.
2. The agent proposes the full **Test list** for it, recorded on the issue as a checklist.
3. The agent writes the next failing test (one row, or a batch the author agreed to); the author writes Core code until it passes; repeat.
4. Agents edit only `_test.go` files and test helpers. Refactoring after green is the author's call. At each mechanism boundary the agent commits without asking, then gives quick review notes; otherwise it reviews implementation code and commits only when asked (see `docs/agents/unit-tests.md`, *Commits*). Handoffs say what a row expects, with no implementation hint unless asked. Tooling issues commit and open their PR as part of the job (`docs/agents/tooling-issues.md`).
5. When the author asks to wrap up a Unit, the agent runs the **wrap-up**, which ends with an open PR. The author merges it.

Checks: `scripts/check.sh` (gofmt, vet, staticcheck, tests; `-short` for the loop) is what CI and the pre-commit hook run.
Test list rules, the loop, commits, fakes and SingleStepTests: see `docs/agents/unit-tests.md`.
Windows quirks (CRLF, curl TLS, Defender, shell pitfalls), for every session: see `docs/agents/windows.md`.
Wrap-up (finishing a Unit after its last Test list item): see `docs/agents/unit-of-work-wrapup.md`.
Tooling issues (`ready-for-agent`: the agent writes code and tests): see `docs/agents/tooling-issues.md`.
Subagents (launching several Tooling issues at once, a retro's log readers, or any other agent of your own): see `docs/agents/subagents.md`.
Test-ROM harness (manifest, judges, Gates vs Landmarks, what it needs from the Core): see `docs/agents/test-rom-harness.md`.
Game acceptance checks (routes, Replays, ROM dumps): see `docs/agents/game-acceptance-checks.md`.
Starting or closing a milestone (Units of work, the Gate issue, Tooling issues, Gate close): see `docs/agents/milestone-kickoff.md`.
Releases (cutting a `release/<version>` branch, the draft, fixes): see `docs/agents/releases.md`.
Author's notes: `KABLAAM_NOTES` names a folder outside the repo, holding the author's Go reference (`idiomatic-go.md`) and the Story notes (`story/`). Edits there need no branch or PR. If the variable is unset or the folder is missing, say so and carry on without it; don't recreate the files in the repo.
Story notes (one per milestone, agent-written at Gate close, material for a possible video after v1): see `$KABLAAM_NOTES/story/README.md`.

### Teaching Go

- `$KABLAAM_NOTES/idiomatic-go.md` is the author's Go reference. Keep it current: when a Unit of work needs a Go concept it doesn't cover, add it; when the author struggles with a topic it covers, deepen that part. Keep its examples project-agnostic. It is long: read its Contents, then only the sections you need.
- When the author restates a rule in their own words, confirm it or correct it before the next test.
- Tests use the standard library only (`testing`, table-driven style); no testify or other assertion libraries.
- When a test uses a Go feature the author may not have met yet, briefly explain it.
- When asked to review, flag non-idiomatic Go as well as bugs.

## Agent skills

### Issue tracker

Issues are tracked in GitHub Issues on `seanscott00/kablaam-emu` via the `gh` CLI. Read issues with `gh issue view <n> --json ...`; tick Test list items with `go run ./cmd/tick`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: root `GLOSSARY.md` + `docs/adr/`. See `docs/agents/domain.md`.
