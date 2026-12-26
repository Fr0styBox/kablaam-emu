# Unit of work wrap-up

How a Unit of work goes from its last ticked Test list item to an open PR. Decided after [Read-modify-write](https://github.com/seanscott00/kablaam-emu/issues/24).

## When

The wrap-up starts when the author asks for it ("wrap up", "finish up", or similar), after the last Test list item is ticked. It starts only when the author asks, because the author may want to refactor first.

## The procedure

1. **Full check.** Run `scripts/check.sh` (gofmt, vet, staticcheck, and the full suite with SingleStepTests). Done when it prints `check: ok` and `go run ./cmd/tick -issue <n>` reports every item ticked. If Defender blocks a test binary, see `docs/agents/windows.md`.
2. **Review.** Review the Unit's Core diff against `main` (`git diff main -- nes/`): bugs, non-idiomatic Go, misleading names, dead code, and comments the code has outgrown. `staticcheck` already covers naming and mechanical style, so spend the review on judgement, following **Review notes** in `docs/agents/unit-tests.md`. Report the findings in the session, most important first. The author makes any changes. Done when the author says the refactor is finished, or that there is none.
3. **Recheck.** Run `scripts/check.sh` again on the refactored code. Done when it prints `check: ok`. Then run each Landmark the Unit's behavior covers (the milestone's **Landmarks** line in `docs/plan/milestones.md`), one ROM per run: `go test ./internal/testroms -run 'TestROMs/<suite>/<rom>' -v`. Done when each one has been run. A pass logs "Landmark now passes; consider promoting": report it, and ask the author whether to promote it in this PR. A Landmark's skip message is its result on `main`, so no comparison run is needed. If a Landmark has no entry in `internal/testroms/manifest.go` yet, because the Tooling issue that adds it is still open, say so in the PR body and move on. Don't search for it.
4. **Code commit.** Commit everything still uncommitted for the Unit (implementation, tests, refactor) on the Unit's branch. The message names the instructions or registers and what they do, as earlier Unit commits do. This commit is the baseline the comment pass is checked against.
5. **Comment pass.** Add and update comments in the Unit's Core files. See **Comment pass** below. Done when `go run ./cmd/codeonly <file>...` reports `code unchanged since HEAD` for every Core file the pass touched, and `go run ./cmd/codeonly -docs` reports nothing.
6. **Comment commit.** Commit the comments on their own: `<pkg>: document <the Unit>`, with a body that starts "Comments only; no code changes."
7. **PR.** Push the branch and open a PR to `main`, with its body written by the `pr` skill. The body starts `Closes #<issue>. Part of Gate: <N>. <Milestone> (#<gate issue>).` Then comment on the issue with the PR link and anything a later Unit should know about the code. A lesson about writing tests or Test lists goes into `docs/agents/unit-tests.md` on this branch instead, where every later Unit reads it.
8. **Hand over.** Stop with the PR link once CI is green: `gh run list --branch <branch> --limit 1`, then `gh run watch <id> --exit-status`. Right after a push, `gh pr checks` can report "no checks" because the run hasn't registered yet. A PR that conflicts with `main` gets no CI at all, so if no run appears, check `gh pr view <n> --json mergeable`. The author reviews the PR and merges it. Merge only when the author asks for it.

Steps 1–3 run even when the Unit's code is already committed (at mechanism boundaries, or because the author asked for an early commit). Review the whole Unit's diff against `main`, and commit any refactor on its own. Skip the review only when the author says so.

The author's uncommitted work stays in the working tree for the whole wrap-up. To run something against `main`, check it out beside the tree with `git worktree add <scratch> main`, so nothing in it is stashed or switched away.

If the author struggled with a Go topic during the Unit, deepen that part of `docs/idiomatic-go.md` on this branch, project-agnostic as always, and say so in the PR body.

The wrap-up leaves the Wayfinder map (#1) alone; Gate close updates it (see `docs/agents/milestone-kickoff.md`).

## Comment pass

This is the one time an agent edits Core's non-test files, and it edits only comments. The same rules and check apply when the author asks for a comment fix mid-loop.

- **Baseline for style:** the comments already in the file and in earlier Units' code. Match their density, voice and group-label pattern (`// ADC - Add with Carry` in the opcode table; a group comment above each set of operations).
- **What to cover:** a doc comment on every new function, a group comment for each new set of operations or switch cases, the reason behind anything a reader couldn't work out from the code (a dummy read or write, an order that matters, a bit trick), and any existing comment the Unit's code made wrong.
- **Code changes you notice** (dead code, a bug) go to the author in the session. The comment pass leaves every code token as it is.
- **If the author changes code during the pass**, commit their change on its own first (stage it with `git add -p` when it is a separate hunk), then rerun `codeonly` against the new `HEAD`. Better still, ask for code changes before the pass starts.
- **The check:** `go run ./cmd/codeonly` compares each file's tokens with comments skipped against `HEAD`, which is the code commit from step 4. Pass every Core file the pass touched. It exits 0 when only comments and layout changed. If it reports a difference, undo that edit, which was yours, and run it again.
- **The doc check:** `go run ./cmd/codeonly -docs` lists every exported top-level name with no doc comment, as `file:line: Name`, in the non-test Go files the branch changed since `main`. A group's doc comment covers its members, and so does a member's line comment. Neither staticcheck nor the pre-commit hook checks this, so run it here. It exits 0 when it finds none.
