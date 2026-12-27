# Milestone kickoff

How a milestone from `docs/plan/milestones.md` is broken into issues when the author starts it. Decided in [Milestone kickoff: breaking a milestone into Units of work](https://github.com/seanscott00/kablaam-emu/issues/16).

## The procedure

1. The author says which milestone starts. The agent checks that every ticket on the milestone's **Decide first** line in `milestones.md` is closed. If one is open, stop: it is picked up before the kickoff.
2. The agent checks the milestone's Gates against its listed Tooling. If a Gate needs Tooling that isn't listed there (or is scheduled for a later milestone), the agent proposes moving or adding it, and updates `milestones.md` once approved. It also checks each Gate ROM against the Core: it reads the ROM's readme and source at the pinned mirror commit (`gh api "repos/christopherpow/nes-test-roms/contents/<path>?ref=<blarggCommit>" --jq .content | base64 -d`), names the registers, bits and channels it checks, and flags any that belong to a later milestone (milestone 6 listed apu_reset works_immediately, which reads the DMC's `$4015` bits, as a Gate). The Units' issue bodies quote what each Gate ROM expects. With several ROMs to read, hand the reading to subagents (`docs/agents/subagents.md`).
3. The agent proposes the breakdown in the session: each Unit of work's title and one-line scope, the Tooling issues, and the dependency edges between them. It also lists the behavior the milestone leaves out, says for each item which later milestone's Gate covers it (or that none does), and records the list under **Deferred** in `milestones.md` once approved. For each Tooling issue, say whether it can start now or waits on a Core Unit, and offer to split off a part that doesn't need the Core, so an agent can start on it at kickoff. For each interface between Core and Tooling that an issue or ADR names, grep its callers and confirm that the running app reaches it: the Frontend runs Frames through `RunControl.RunFrame`, not `Console.RunFrame`. Nothing goes onto the tracker until the author approves it.
4. The agent creates the issues (see **On the tracker**), then wires the edges in a second pass, once every issue has an id.

## Sizing a Unit of work

- A Unit introduces **one new mechanism** (e.g. "every addressing mode", "carry and overflow arithmetic"), plus whatever instructions or registers exercise it. Expect about 5–8 Units per milestone, each one feature branch of 10–30 table rows.
- A Unit lives in **exactly one package**, so it has one `_test.go` home and one fake. Behavior that crosses components is split into one Unit per package. The wiring half is an `nes` Unit tested through the `Console`.
- Every Unit passes the full `scripts/check.sh` on its own. If a test ROM can reach its new code (turning a channel on, say), the wiring that code needs belongs to that Unit, even when it is a line in another package.
- A Unit is done when its Test list is all ticked. For a CPU Unit, the last item is that SingleStepTests pass for each of its opcodes (see `docs/agents/unit-tests.md`).

## Issue bodies

- **Unit of work**: labelled `ready-for-human`, with the scope only. The Test list is proposed when the author picks the Unit (`CLAUDE.md`, *Test-first loop*), so it can reuse names that earlier Units approved.
- **Tooling**: labelled `ready-for-agent`, with what it builds and which Gate or Unit needs it.
- **Gate issue**: a task list with one checkbox per Gate on the milestone's `milestones.md` line, including a "unit tests" Gate. The agent ticks a Gate only after it has seen it pass. The Gate issue closes last (see **Closing a Gate**), and the GitHub Milestone closes with it.
- **Flowchart**: the Gate issue's **Recommended order** section opens with a Mermaid `flowchart TD` of the milestone's issues, above the ordered checklist. Example: [#280](https://github.com/seanscott00/kablaam-emu/issues/280).
  - One box per issue (`283["#283 Control strip"]`), and one arrow per `blocked_by` edge, blocker to blocked. Leave out an arrow that a longer path already implies.
  - Colour closed issues green (`:::done`) and open issues with no open blocker amber (`:::ready`). Blocked issues keep the default colour. One line under the chart says so.
  - GitHub ticks the checklist when an issue closes, but never recolours the chart. A session that starts one of the milestone's issues first updates the colours to match the tracker. When edges or issues change, update the chart in the same pass. The tracker's edges are the source of truth.

## On the tracker

- Titles: `<package>: <Name>` for Units and Tooling (`cpu: Addressing modes`, `cmd/fetchtestdata: SingleStepTests data`); `Gate: <N>. <Milestone>` for the Gate issue.
- Every issue is assigned to the milestone's GitHub Milestone and added to the Project board: `gh project item-add 1 --owner seanscott00 --url <issue url>`. The board may already have added an issue on its own. "Content already exists in this project" means it's on the board.
- The Gate issue is the parent. Units and Tooling are its sub-issues (see `docs/agents/issue-tracker.md`).
- Create each sub-issue with `gh issue create --milestone "<N>. <Title>" --label <label> --parent <gate number> --body-file <scratch>/<name>.md` (sub-issues: see `docs/agents/issue-tracker.md`). Run `gh` from the repo root, since it reads `{owner}/{repo}` and the milestone from the checkout, and keep the bodies in a scratch folder. Wire an edge with `gh api -X POST repos/{owner}/{repo}/issues/<blocked>/dependencies/blocked_by -F issue_id=<blocker's numeric id>`; the numeric id comes from `gh api repos/{owner}/{repo}/issues/<n> --jq .id`, not the issue number.
- Order uses GitHub's native `blocked_by` edges, added only for real dependencies. Unit titles carry no numbers, and Units with no edge between them can be taken in either order.

## Closing a Gate

The author asks for it once the last sub-issue's PR is merged. It runs in a plain session, not `/tdd`: no Test list, and no branch except the Story note's (step 7).

1. **Preconditions.** Every sub-issue is closed: `gh api repos/{owner}/{repo}/issues/<gate>/sub_issues --jq '.[] | {number, state, title}'`. Local `main` matches `origin/main` (`git fetch && git switch main && git merge --ff-only origin/main`); note `git rev-parse --short HEAD`.
2. **Evidence.** On that `main`, run each Gate's command: `scripts/check.sh` for unit tests and SingleStepTests (`TestSingleStepOpcodes` covers the opcode count), the harness for test ROMs (`docs/agents/test-rom-harness.md`). A "unit tests" Gate passes when every Unit sub-issue's Test list is fully ticked (`go run ./cmd/tick -issue <n>`). Tick each Gate on the issue once seen passing. A Gate ROM still entered as a `Landmark` (see the harness doc, *Gates and Landmarks*) is promoted to `Gate` in the manifest first, in a PR merged before the close.
3. **Comment and close.** Comment on the Gate issue, then close it:
   ```
   Gate passed on `main` @ <sha>.
   - <Gate>: `<command>` → <result, e.g. 151/151 opcodes, 1,510,000 cases>
   - Sub-issues closed: #a, #b, ...
   ```
4. **Close the Milestone**: `gh api -X PATCH repos/{owner}/{repo}/milestones/<number> -f state=closed`, with the number from `gh api repos/{owner}/{repo}/milestones --jq '.[] | {number, title}'`. If the issues sit on a GitHub Project, check each one's Status reads Done.
5. **Wayfinder map.** Append a pointer to the map's (#1) Decisions-so-far: `Milestone <N> closed: <Gate issue link>`.
6. **Offer the retro**: `/mattpocock-skills:retro` with "Milestone <N> retro: read the session logs that worked the milestone's issues, one agent per session, then merge the findings by severity". Brief the agents as in `docs/agents/subagents.md`.
7. **Story note.** In the same pass over the session logs, write the milestone's Story note (`docs/story/README.md`). It needs nothing from the author. It is the one Gate-close output that is a file, so it goes on a `story-<N>` branch with its own PR.

## Worked example: milestone 1 (CPU)

| Unit | New mechanism | Opcodes |
|---|---|---|
| `cpu: Step and immediate loads` | `cpu.CPU`, `cpu.Bus`, `Step() (cycles, error)`, `*UnknownOpcodeError`, N/Z flags | LDA, LDX, LDY immediate |
| `cpu: Addressing modes` | every addressing mode, page-cross cycles, dummy reads | LDA, LDX, LDY, STA, STX, STY in all modes |
| `cpu: Transfers, flags and increments` | implied-mode operations | TAX, TAY, TXA, TYA, TSX, TXS, CLC, SEC, CLI, SEI, CLV, CLD, SED, INX, INY, DEX, DEY, NOP |
| `cpu: Stack` | push and pull, P's B flag and bit 5 | PHA, PLA, PHP, PLP |
| `cpu: ALU` | carry and overflow arithmetic (binary only: the NES has no decimal mode) | ADC, SBC, AND, ORA, EOR, CMP, CPX, CPY, BIT |
| `cpu: Read-modify-write` | the double write, the accumulator form | ASL, LSR, ROL, ROR, INC, DEC |
| `cpu: Branches and jumps` | taken and page-cross branch cycles, the JMP indirect page-wrap bug | BCC, BCS, BEQ, BMI, BNE, BPL, BVC, BVS, JMP, JSR, RTS |
| `cpu: Interrupts` | NMI and IRQ entry between instructions, I-flag masking, CLI/SEI/PLP IRQ latency | BRK, RTI, the `NMI` and `IRQ` fields |

Edges (blocker → blocked):

- Step and immediate loads → Addressing modes
- Addressing modes → Transfers, flags and increments; ALU; Read-modify-write; Branches and jumps
- Transfers, flags and increments → Stack (TXS sets SP)
- Stack → Branches and jumps (JSR, RTS) and Interrupts
- Branches and jumps → Interrupts (RTI follows RTS)

Tooling: `cmd/fetchtestdata: SingleStepTests data` blocks only the Gate issue. Build it first anyway; until then, the SingleStepTests items skip.

The CPU reset sequence is not in this milestone: struct literals set up every test's starting state. It is a `cpu` Unit in milestone 2, alongside the `nes` Unit for `Console.Reset`.
