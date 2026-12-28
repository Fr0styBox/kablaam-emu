# Unit-test conventions

How agents write Core unit tests in the test-first loop. Decided in [Unit-test conventions](https://github.com/seanscott00/kablaam-emu/issues/7).

## The Unit of work issue

- One GitHub issue per **Unit of work**, labelled `ready-for-human` (the author implements; an agent works it only in a live session with the author, never AFK).
- The issue body holds the **Test list** as a checklist. One checklist item is one table row (see below).
- The Test list names every new exported identifier the tests will use. Approving the list approves the names. Names already fixed by an ADR (e.g. `Step() (cycles, error)`, `NMI`, `IRQ`, `*UnknownOpcodeError` in ADR 0003) are reused, not reinvented.
- Work happens on a feature branch per Unit of work, cut from an up-to-date `main`: `git fetch && git switch main && git merge --ff-only origin/main && git switch -c <unit>`.

## Writing the Test list

- **Every row can fail.** Pick inputs a plausible wrong implementation gets wrong. For a "leaves X unchanged" row, start X at a value that updating it would change.
- **Cover every bit of a multi-bit field.** Across a field's rows, each bit is written as 1 in some row (so a mask that drops it fails) and cleared from 1 to 0 in some row (so a missing clear fails). One row can't do both for every bit, so split it in two when needed, but don't enumerate combinations. Two fields filled from one write get different values, so swapping them fails. Two rows of one mechanism use different values, so a hard-coded result fails.
- **Cross every edge.** Each row group includes the case one step past a boundary, at the step size the Console really uses: a clocked event the call overshoots by 1 or 2 Dots (the CPU advances the PPU 3 Dots at a time), an address with bits set above the width its decode uses, an access through each mirror of a region the code reads through.
- **Fill every range.** A condition over a range (Dots 280–304, Scanlines 241–260) gets a row inside it, a row just past each end, and a row that runs across the whole range at once. A stretch the rule excludes gets the same rows, not only its first member.
- **Scope from the plan.** Before calling any behavior out of scope or a Landmark, grep `docs/plan/milestones.md` for the test ROMs that cover it; a later milestone's Gate is still a Gate.
- **Name what SingleStepTests alone covers.** Under each instruction, list the modes no hand-written row reaches: `Other modes ($16 $0E): SingleStepTests only.`
- **New exported field on a Core struct:** find every struct literal of that type in the repo's tests, in every package (`grep -rn 'PPU{' --include=*_test.go .`), and list in the Test list each start state that needs the field. Other packages' whole-struct compares break on it too. For a CPU field, also add a `TestUnknownOpcode` row with the field non-zero, so the error path's state restore covers it.
- **A "none" value can't also be a real value.** When a new field uses a value (often 0) to mean "nothing pending", add a row where a real value equals it, such as Dot 0 with no hit due. Otherwise the first implementation that fires on the real value turns every older row red at once.
- **Something that runs while idle.** When a Unit adds a timer or counter that is clocked on every `Advance` or `Step`, work out what the zero-value component does. If a gate keeps it still, that gate's rows come before the row that moves it. If it moves anyway, extend the shared idle state (`internal/aputest.IdleChannels` for the APU) along with that row. Either way, count the older rows it turns red, in every package, and give the number and the reason in the handoff.
- **An existing event that does more.** When a row makes a register write, a reset or a frame-counter step change new state, list the older rows that run that event, in every package, `nes` included.
- **A rule that ignores a flag gets a row for each value of the flag.** "Resets even when disabled" needs an enabled row too. A rule two channels follow gets rows on both.
- **Check that the output can tell the layers apart.** When a mechanism combines two sources (sprites over the background), ask what one part must learn from the other, and whether the output the rows check can tell the cases apart. `FrameBuffer` can't tell a background pixel of `$21` from the `$21` backdrop. If it can't, raise it in the proposal, before row 1.
- **Row text is unique within its `TestXxx` heading.** `cmd/tick` matches rows by heading plus text prefix.
- **A heading is exactly the test name**: `**TestConsoleObserver**` or `### TestConsoleObserver`, with nothing after it. `cmd/tick` compares the whole heading, so a suffix such as `(nes)` makes every row under it unmatchable. Put a package note on the line below.

## The loop

1. The author confirms green: "green", "next", or any casual pass confirmation. Read it as exactly that; if the author's wording seems to change the loop, ask.
2. The agent runs `scripts/check.sh -q -short` and confirms it passes, so a vet or staticcheck finding in the author's code reaches the author with the green, not at the commit. After editing a helper SingleStepTests uses, it runs the full `scripts/check.sh` as well. Green means the whole package passes, older rows included. When the author's change turns an older row red, say which. If that row pinned behavior the new row proves wrong, the agent updates it and says why. Otherwise it stands, and the change has overreached.
3. The agent ticks the item on the issue: `go run ./cmd/tick -issue <n> -test <TestXxx> "<row prefix>"...`. It ticks only what it has seen pass, and tick enforces that: it first runs `go test -short` on the subtests of `TestXxx` whose names start with each prefix, and ticks nothing if any fails, is skipped, or matches no subtest. So pass a prefix of the subtest name, not row text the name leaves out (Markdown, a *bus log* note). tick finds the package that defines `TestXxx`; if several do (`TestPowerOn`, `TestNMI`), it picks the one whose `_test.go` files differ from `origin/main` and prints which, and only if that is not exactly one does it stop and list them, so pass `-pkg ./nes/<pkg>` then. To add rows to the list or untick a row whose test you edited after ticking it, use `-add-after "<row prefix>" "<new row>"...` or `-untick "<row prefix>"...` with the same `-issue` and `-test`; never hand-patch the issue body.
4. The agent writes the next failing test, runs it, and confirms it fails for the expected reason: an assertion failure, or a compile error naming an identifier approved in the Test list. Either counts as red.
   - **Batching:** when the next rows only vary data over a code path the author has already built (a shared helper, one more opcode of a family), offer to write them together, and batch once the author agrees. One row at a time for new mechanism.
   - **Green on arrival:** a row that passes on its first run is reported as such, with the reason read from the code path. Keep it when it pins behavior, and tick it.
5. The agent stops with the **handoff**: what the next row expects, and nothing about how to implement it. Suggestions about code already written (duplication, a helper to extract) wait for the quick review notes. Working that out is the author's part. Constraints aren't hints, so the handoff states them: what a new method does when it is called (stores something, or acts now), and which existing signatures the tests rely on. Give a hint only when the author asks, and more help only if the hint isn't enough. Exception: when the requirement is unusual or esoteric (hardware trivia, a Go construct the Core hasn't used yet), write the hint up front, but after a clear break: a `---` line, then **Hint (optional):**, so the author chooses whether to read it. Any hint that needs a Go construct names its section of `$KABLAAM_NOTES/idiomatic-go.md`, adding the section first if it is missing.
6. At an instruction boundary (its SingleStepTests item ticked), the agent waits for the author's go-ahead before writing the next instruction's first row.

### Commits

Commit at a **mechanism boundary**, not per green row: when a `TestXxx` heading is finished (or, in the CPU, an instruction or a family sharing one mechanism) and the next row starts new behavior. Rows that are green on arrival ride along in that commit. Don't ask first: once the boundary's last row is green and ticked, commit, then end the turn without writing the next red row, so a commit never holds a failing test. If one is already in the tree, `git add -p` alone isn't enough, since the pre-commit hook tests the working tree, not the index. Stage the commit's hunks, then `git stash push --keep-index` (the working tree now matches the index, so the hook sees no red row), commit, and `git stash pop` to bring the red row back. Write the message from `git diff --cached`, not from the Test list.

Right after that commit, give **quick review notes** on the author's code since the previous commit: a few lines at most (duplication, an ignored result, a misleading name), never edits. They follow **Review notes** below. They cover code only: comments are written in the wrap-up's comment pass, so leave missing or stale comments to it. Judge layout and blank lines from a `Read` of the file; `sed` and `grep` excerpts drop the lines between matches. The author takes them, adapts them, or skips them. If the author refactors, commit the refactor on its own once the tests pass again, before the next red row. Outside these two points, agents commit and review only when the author asks.

Chain test, tick and commit with `&&`, each one unpiped, so a failure stops the chain. The pre-commit hook runs `scripts/check.sh -q -short`; enable it once per clone with `git config core.hooksPath .githooks`.

### Review notes

The quick review notes and the wrap-up review (`docs/agents/unit-of-work-wrapup.md`, step 2) both apply these. Each one is a convention the author agreed to after it came up in several Units, so cite it rather than argue it afresh.

- **Raise a pattern once, with every site.** Grep for each copy of a condition, a bare number or a rule, and list all of them in one note. A note raised once and declined (a constant kept for a later Unit, say) stays declined for the rest of the Unit.
- **Name a number for what it is**: a bit position, a field width, a size, a Dot, a count. A size and a shift differ: 4 colours per palette is a shift of 2. Two constants with the same value by coincidence (Dot 256, a screen 256 pixels wide) keep separate names.
- **Constants sit with what they name**: one group per concept, in the file that uses them. Shared layouts, such as V and T's bit fields, have a group of their own.
- **Suggest only code gofmt keeps.** Run a style suggestion through `gofmt` before giving it. gofmt splits a one-line `if` body, for example.

## Test structure

- **External test packages**: tests are `package cpu_test`, `package ppu_test`, ..., and see only exported identifiers, the same view Tooling has.
- **One `TestXxx` per instruction or register** (`TestLDA`, `TestPPUCTRL`), table-driven, each row run as a subtest with a sentence-like name: `t.Run("immediate sets zero flag", ...)`.
- **The table grows by the loop's rows**: one per step, or an agreed batch. A new `TestXxx` appears only when the first row for a new instruction or register is written.

## Setting up state

- Each row builds the component as a **struct literal of its exported fields** (`cpu.CPU{A: 0x10, PC: 0x8000, ...}`), with nothing hidden in builders.
- Each row connects that literal to a **fake** for the component's consumer-declared interface: a fake bus for the CPU, a fake cartridge (`ReadCHR`/`WriteCHR`/`Mirroring`/...) for the PPU, and so on.
- The CPU's fake bus is a flat `[0x10000]byte` with `Read`/`Write` methods. It also keeps an ordered **bus log** of every access (address, value, read or write). Tests assert on the log only when the access pattern is the behavior under test (read-modify-write double writes, dummy reads on page crossings).
- Fakes and helpers live in the package's `helpers_test.go`. One moves to a shared `internal/` package only once a second package needs it.
- Time is driven through the component's own exported step method. How much time one row advances is decided in its Test list.

## Checking results

- Each row states `want` as the setup struct plus the fields that should change, then compares the **whole** struct: `got != want`. This checks that an operation has its intended effect and no other effect.
- Component state structs must therefore stay comparable (no slices or maps in state).
- On a mismatch, a single generic `reflect`-based helper in `helpers_test.go` prints only the fields that differ.

## SingleStepTests

- The SingleStepTests JSON runs as an ordinary unit test in `cpu_test`: a loader with one subtest per case. `TestSingleStepOpcodes` checks that its opcode table is exactly the 151 official opcodes.
- For each instruction in a Unit of work, the last Test list item is "SingleStepTests pass for its opcodes". A family sharing one mechanism (the eight branches, say) may share one item. Hand-written rows build the behavior first, and the suite then sweeps the edge cases.
- Gates per case: final registers, final RAM, the cycle count returned by `Step`, and the **sequence** of bus accesses (compared against the bus log). Per-cycle timing is ignored (ADR 0002).
- Unofficial opcodes are Landmarks: the loader calls `t.Skip` with a reason like `unofficial opcode $XX: Landmark` (see [Unofficial opcode scope](https://github.com/seanscott00/kablaam-emu/issues/13)).
- If the gitignored test-data cache is missing, the test calls `t.Skip` with a message naming the fetch command. With `KABLAAM_TESTDATA=require`, as `scripts/check.sh` sets it for the full suite, it fails instead.
- Slow data-driven tests skip under `-short` (`testing.Short()`). The loop uses `-short`. The full suite (`scripts/check.sh`) runs before the SingleStepTests item is ticked. tick's own check uses `-short`, so it reports that item as skipped: once `scripts/check.sh` has passed, tick it with `-no-verify`.

## Style

- Standard library only (`testing`, plus `reflect` in the diff helper). No assertion libraries.
- When a test uses a Go feature the author may not have met, explain it briefly in the session.
