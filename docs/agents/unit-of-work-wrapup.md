# Unit of work wrap-up

How a Unit of work goes from its last ticked Test list item to an open PR. Decided after [Read-modify-write](https://github.com/seanscott00/kablaam-emu/issues/24).

## When

The wrap-up starts when the author asks for it ("wrap up", "finish up", or similar), after the last Test list item is ticked. It starts only when the author asks, because the author may want to refactor first.

## The procedure

1. **Full suite.** Run `go test ./...` without `-short`, so SingleStepTests run too. Done when it passes and every Test list item on the issue is ticked.
2. **Review.** Review the Unit's Core diff against `main` (`git diff main -- nes/`): bugs, non-idiomatic Go, misleading names, dead code, and comments the code has outgrown. Report the findings in the session, most important first. The author makes any changes. Done when the author says the refactor is finished, or that there is none.
3. **Retest.** Run the full suite again on the refactored code. Done when it passes.
4. **Code commit.** Commit everything still uncommitted for the Unit (implementation, tests, refactor) on the Unit's branch. The message names the instructions or registers and what they do, as earlier Unit commits do. This commit is the baseline the comment pass is checked against.
5. **Comment pass.** Add and update comments in the Unit's Core files. See **Comment pass** below. Done when `go run ./cmd/codeonly <file>...` reports `code unchanged since HEAD` for every Core file the pass touched.
6. **Comment commit.** Commit the comments on their own: `<pkg>: document <the Unit>`, with a body that starts "Comments only; no code changes."
7. **PR.** Push the branch and open a PR to `main`, with its body written by the `pr` skill. The body starts `Closes #<issue>. Part of Gate: <N>. <Milestone> (#<gate issue>).` Then comment on the issue with the PR link and anything a later Unit should know.
8. **Hand over.** Stop with the PR link. The author reviews the PR and merges it. Merge only when the author asks for it.

## Comment pass

This is the one time an agent edits Core's non-test files, and it edits only comments.

- **Baseline for style:** the comments already in the file and in earlier Units' code. Match their density, voice and group-label pattern (`// Loads`, `// Stack` in `Step`'s switch; a group comment above each set of operations).
- **What to cover:** a doc comment on every new function, a group comment for each new set of operations or switch cases, the reason behind anything a reader couldn't work out from the code (a dummy read or write, an order that matters, a bit trick), and any existing comment the Unit's code made wrong.
- **Code changes you notice** (dead code, a bug) go to the author in the session. The comment pass leaves every code token as it is.
- **The check:** `go run ./cmd/codeonly` compares each file's tokens with comments skipped against `HEAD`, which is the code commit from step 4. Pass every Core file the pass touched. It exits 0 when only comments and layout changed. If it reports a difference, undo that edit, which was yours, and run it again.
