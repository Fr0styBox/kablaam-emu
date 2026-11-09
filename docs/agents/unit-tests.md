# Unit-test conventions

How agents write Core unit tests in the test-first loop. Decided in [Unit-test conventions](https://github.com/seanscott00/kablaam-emu/issues/7).

## The Unit of work issue

- One GitHub issue per **Unit of work**, labelled `ready-for-human` (the author implements; an agent works it only in a live session with the author, never AFK).
- The issue body holds the **Test list** as a checklist. One checklist item is one table row (see below).
- The Test list names every new exported identifier the tests will use. Approving the list approves the names. Names already fixed by an ADR (e.g. `Step() (cycles, error)`, `NMI`, `IRQ`, `*UnknownOpcodeError` in ADR 0003) are reused, not reinvented.
- Work happens on a feature branch per Unit of work.

## The loop

1. The author says "green" (or "next").
2. The agent runs the package's tests (`go test -short ./nes/<pkg>`) and confirms everything passes.
3. The agent ticks that item on the issue. It ticks only what it has seen pass.
4. The agent writes the next failing test, runs it, and confirms it fails for the expected reason: an assertion failure, or a compile error naming an identifier approved in the Test list. Either counts as red.
5. The agent stops with a one-line summary of what to implement.

The author commits at green. Agents never commit during the loop.

If `go test` fails with "the file contains a virus or potentially unwanted software", Windows Defender has blocked the test binary in `%TEMP%\go-build*`, which is a false positive. Build the binary elsewhere and run it from the package directory, because tests load data by paths relative to it: `go test -c -o <scratch>/cpu.test.exe ./nes/cpu`, then `cd nes/cpu` and run `<scratch>/cpu.test.exe -test.short`.

## Test structure

- **External test packages**: tests are `package cpu_test`, `package ppu_test`, ..., and see only exported identifiers, the same view Tooling has.
- **One `TestXxx` per instruction or register** (`TestLDA`, `TestPPUCTRL`), table-driven, each row run as a subtest with a sentence-like name: `t.Run("immediate sets zero flag", ...)`.
- **The table grows one row per loop step.** A new `TestXxx` appears only when the first row for a new instruction or register is written.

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

- The SingleStepTests JSON runs as an ordinary unit test in `cpu_test`: a loader with one subtest per case.
- For each instruction in a Unit of work, the last Test list item is "SingleStepTests pass for its opcodes". Hand-written rows build the behavior first, and the suite then sweeps the edge cases.
- Gates per case: final registers, final RAM, the cycle count returned by `Step`, and the **sequence** of bus accesses (compared against the bus log). Per-cycle timing is ignored (ADR 0002).
- Unofficial opcodes are Landmarks: the loader calls `t.Skip` with a reason like `unofficial opcode $XX: Landmark` (see [Unofficial opcode scope](https://github.com/seanscott00/kablaam-emu/issues/13)).
- If the gitignored test-data cache is missing, the test calls `t.Skip` with a message naming the fetch command.
- Slow data-driven tests skip under `-short` (`testing.Short()`). The loop uses `-short`. The full suite runs before the SingleStepTests item is ticked.

## Style

- Standard library only (`testing`, plus `reflect` in the diff helper). No assertion libraries.
- When a test uses a Go feature the author may not have met, explain it briefly in the session.
