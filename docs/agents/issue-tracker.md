# Issue tracker: GitHub

Issues and specs for this repo live as GitHub issues. Use the `gh` CLI for all operations.

## Conventions

- **Create an issue**: `gh issue create --title "..." --body-file <file>`. Write multi-line bodies, PR bodies and comments to a file with a quoted heredoc (`<<'EOF'`), which keeps backticks and `$4016` literal, and pass it with `--body-file`.
- **Read an issue**: `gh issue view <number> --json number,title,body,labels,comments`, as its own command. Plain `--comments` output, chained with other commands, came back empty in past sessions.
- **Tick a Test list item**: `go run ./cmd/tick -issue <n> -test <TestXxx> "<row prefix>"...`; it first runs those rows' subtests with `go test -short` and ticks nothing unless all pass (if several packages define the test, tick picks the one whose `_test.go` files differ from `origin/main`; `-pkg` names the package when that is not exactly one, and always wins; `-no-verify` skips the run, for a row ticked after the fact). With no prefix it lists open items and the ticked count.
- **Edit a Test list**: `go run ./cmd/tick -issue <n> -test <TestXxx> -add-after "<row prefix>" "<new row>"...` inserts unticked rows right after the one row the prefix matches; `go run ./cmd/tick -issue <n> -test <TestXxx> -untick "<row prefix>"...` unticks rows (a row whose test was edited after ticking). Neither runs tests; both support `-n`, and change nothing, saying why, when a prefix matches no row or several, or a new row's text is already under the heading. Hand edits of the body (sed, `--body-file`) overwrite any change made on GitHub since the body was fetched.
- **Link to a repo file** from an issue or PR body with a full URL, `https://github.com/seanscott00/kablaam-emu/blob/main/<path>`; relative paths don't resolve there. A file new on a branch gets its link once merged.
- **List issues**: `gh issue list --state open --json number,title,body,labels,comments --jq '[.[] | {number, title, body, labels: [.labels[].name], comments: [.comments[].body]}]'` with appropriate `--label` and `--state` filters.
- **Make an issue a sub-issue of a parent**: `gh issue create --parent <parent> ...`, or `gh issue edit <parent> --add-sub-issue <child>` afterwards (`gh` 2.94+). Older `gh`: `gh api --method POST repos/<owner>/<repo>/issues/<parent>/sub_issues -F sub_issue_id=<child-db-id>` (database id, as in **Blocking** below). Without sub-issues, put `Part of #<parent>` at the top of the child body.
- **Comment on an issue**: `gh issue comment <number> --body "..."`
- **Apply / remove labels**: `gh issue edit <number> --add-label "..."` / `--remove-label "..."`
- **Close**: `gh issue close <number> --comment "..."`
- **Close a Milestone**: `gh api -X PATCH repos/{owner}/{repo}/milestones/<number> -f state=closed` (numbers: `gh api repos/{owner}/{repo}/milestones --jq '.[] | {number, title}'`).
- **Branches after merge**: once a PR merges, its local and remote branch can be deleted; the PR page and merge commit are the record. Never delete `research/*` or `prototype/*` branches. They never merge, are the primary source for a closed ticket, and the ticket's Resolution links to them.
- **Long `--jq` expressions** go through the Bash tool; PowerShell splits quoted arguments containing spaces.

Infer the repo from `git remote -v`; `gh` does this automatically when run inside a clone.

## Pull requests as a triage surface

**PRs as a request surface: no.** _(Set to `yes` if this repo treats external PRs as feature requests; `/triage` reads this flag.)_

When set to `yes`, PRs run through the same labels and states as issues, using the `gh pr` equivalents:

- **Read a PR**: `gh pr view <number> --comments` and `gh pr diff <number>` for the diff.
- **List external PRs for triage**: `gh api --paginate 'repos/{owner}/{repo}/pulls?state=open' --jq '.[] | select(.author_association | IN("OWNER","MEMBER","COLLABORATOR") | not) | {number, title, author: .user.login, author_association, labels: [.labels[].name]}'`.
- **Comment / label / close**: `gh pr comment`, `gh pr edit --add-label`/`--remove-label`, `gh pr close`.

GitHub shares one number space across issues and PRs, so a bare `#42` may be either: resolve with `gh pr view 42` and fall back to `gh issue view 42`.

## When a skill says "publish to the issue tracker"

Create a GitHub issue.

## When a skill says "fetch the relevant ticket"

Read it as in **Read an issue** above.

## Wayfinding operations

Used by `/wayfinder`. The **map** is a single issue with **child** issues as tickets.

- **Map**: a single issue labelled `wayfinder:map`, holding the Notes / Decisions-so-far / Fog body. `gh issue create --label wayfinder:map`.
- **Child ticket**: an issue linked to the map as a GitHub sub-issue (see **Make an issue a sub-issue of a parent**). Where sub-issues aren't enabled, add the child to a task list in the map body and put `Part of #<map>` at the top of the child body. Labels: `wayfinder:<type>` (`research`/`prototype`/`grilling`/`task`). Once claimed, the ticket is assigned to the driving dev.
- **Blocking**: GitHub's **native issue dependencies**, the canonical, UI-visible representation. Add an edge with `gh api --method POST repos/<owner>/<repo>/issues/<child>/dependencies/blocked_by -F issue_id=<blocker-db-id>`, where `<blocker-db-id>` is the blocker's numeric **database id** (`gh api repos/<owner>/<repo>/issues/<n> --jq .id`, _not_ the `#number` or `node_id`). GitHub reports `issue_dependencies_summary.blocked_by` (open blockers only, the live gate). Where dependencies aren't available, fall back to a `Blocked by: #<n>, #<n>` line at the top of the child body. A ticket is unblocked when every blocker is closed.
- **Frontier query**: list the map's open children (`gh issue list --state open`, scoped to the map's sub-issues / task list), drop any with an open blocker (`issue_dependencies_summary.blocked_by > 0`, or an open issue in the `Blocked by` line) or an assignee; first in map order wins.
- **Claim**: `gh issue edit <n> --add-assignee @me`, the session's first write.
- **Resolve**: `gh issue comment <n> --body "<answer>"`, then `gh issue close <n>`, then append a context pointer (gist + link) to the map's Decisions-so-far.
