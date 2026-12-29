# Subagents

How a session (the **coordinator**) hands work to agents of its own. Everything here is for a coordinator and the agents it launches; a session the author started, working one issue, follows that issue's own doc.

## When to delegate

Delegate a job that reads a lot and returns a little, or one that stands on its own to an open PR. An agent spends about 20k tokens before its first useful step, so a lookup of a few files stays inline.

| Job | Split | Comes back |
| --- | --- | --- |
| Tooling issues in a **wave** | one agent per issue, each in its own worktree | an open PR |
| Milestone retro | one agent per session log, or per group of related short ones | a findings file |
| Gate ROM sources at a kickoff, when there are several | one agent per group of ROMs | what each ROM checks, with the source lines |

- A wave starts when the author asks for one. Suggest it when two or more open Tooling issues are independent: no blocker between them, no shared interface still to be agreed, and no layout to settle with the author. Settle those first, or run the issues one after the other.
- Core Units stay in the author's session: the loop is a conversation with the author.

## The coordinator's context

Every call re-reads the whole conversation, so the coordinator's own history is a large part of what a wave costs. At milestone 4, a wave launched from a session already near 290k tokens took most of a usage window.

- Start a wave or a retro from a fresh session. Continuing straight from a short kickoff is fine.
- Run agents in the background, so the author can keep talking to the coordinator.
- Start each agent with a fresh context: its brief is all it knows of the session.
- Send a follow-up on an agent's work to that same agent, which still has the context.

## The brief

Communicate through **context pointers**: an issue number, a doc and its section, a commit, a file path. The brief adds only what no pointer reaches:

- **Goal**: the issue, and one sentence on the result wanted.
- **Read first**: the docs that apply, narrowed to sections where the doc is long. For a Tooling issue: `CLAUDE.md`, `docs/agents/tooling-issues.md`, *Worktree agents* below, and `docs/agents/windows.md`.
- **Decisions**: whatever the author settled in the session that isn't written down yet, such as the test boundary. The agent can't ask the author.
- **Boundaries**: what belongs to a sibling issue, the feature name for its test helpers, and the files siblings also edit. A new `-shot` flag touches `cmd/kablaam/main.go`, `frontend/shot.go` and the *Screenshots* bullet of `tooling-issues.md`, which is where past waves conflicted.
- **How**: for a Tooling issue, "test-first, in red→green slices". Repeat it in a follow-up that starts the build after a design phase.
- **Done when**: a check the agent can run itself.
- **Report**: the shape below.

## The report

A report is short: the PR, commit or file path, the result of the "done when" check, any code written before its test and why (the PR body says so too), and anything surprising or left undone. Longer findings go in a file, and the report gives its path.

The coordinator checks a report against the diff or the repo before passing it on. Retro reviewers in particular have reported problems that were already fixed.

## Worktree agents

For an agent working a Tooling issue in a wave, on top of `docs/agents/tooling-issues.md`:

- **Get the test data before the full check**: `tooling-issues.md`, *In a worktree*.
- **Name test helpers for your feature.** Put new ones in a file named for it, with names that carry it (`newViewConsole`, not `newConsole`). Parallel branches in one package then never define the same helper, a clash git doesn't flag.
- **Review your own diff** in place of `/code-review`, which would launch agents of its own. Read all of `git diff origin/main...HEAD`, tests included, one file at a time so that no output is cut short. Check it against both the repo's standards and the issue's text, and say in the PR body what the review changed.
- **Finish background commands before reporting**, the CI watch included. A running one keeps the worktree locked.

## Closing a wave

1. **Remove each worktree** once its agent has reported and any follow-up is done, so the author can check the branch out: `scripts/remove-worktree.sh <path>` from the main checkout, in the Bash tool. It refuses uncommitted or unpushed work. It also refuses a locked worktree, which means that the agent is still running something: wait for it, or stop that task. A scratch worktree of your own, such as step 2's, goes with `-discard`.
2. **Test the branches together**: merge them in a scratch worktree and run `scripts/check.sh -short` on the result.
3. **Report** the PRs, the order to merge them in, any conflict between them, and everything the agents left undone or know to be wrong. Each of those is in a PR body or an issue too (`tooling-issues.md`, *Known problems*).
4. **Keep the later PRs mergeable.** Where step 2 found a conflict, or the author wants no second CI run, merge the first branch into the second, and so on in merge order, run the full check, and put "Merge #N first" at the top of each later PR. Otherwise, update the next PR as soon as the author has merged one, without being asked.
