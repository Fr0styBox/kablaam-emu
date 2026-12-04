# Tooling issues

How an agent works a **Tooling** issue (`ready-for-agent`, e.g. `cmd/fetchtestdata`, `cmd/tick`). Core Units follow `docs/agents/unit-tests.md` instead. Windows quirks (CRLF, curl TLS) are in `docs/agents/windows.md`.

- **Starting**: the author starts the session with `/implement #<n>`. First check the issue's blockers (`gh api repos/{owner}/{repo}/issues/<n> --jq .issue_dependencies_summary`). If an open blocker is a Core Unit, stop and tell the author.

- **The agent writes both the code and its tests**, test-first in red→green slices it runs itself. There is no Test list on the issue unless the author asks for one; agree the test boundary (what is faked, what touches the network or `gh`) in the session before the first test.
- **Build what the issue assigns.** When a slice turns out to belong to a sibling issue (its text names one, as in "comparing it needs the Core's PPU and is #83"), ask the author before taking it on.
- **Tooling reads and drives the Core; it never changes how it emulates.** A Tooling change that seems to need a Core edit goes to the author.
- **Tests stay offline**: fake HTTP with `net/http/httptest`, keep pure logic apart from the `exec`/network edge, and test the pure part.
- **Branch and PR**: work on a feature branch cut from an up-to-date `main`; run `scripts/check.sh -short` at each slice boundary and the full `scripts/check.sh` before the PR; commit before running `/code-review`, since it diffs committed work, and put review fixes in a follow-up commit; open a PR whose body starts `Closes #<issue>.` and stop with its link once CI is green. Committing, pushing and opening the PR are part of the job and need no separate ask; this overrides `/implement`'s "commit to the current branch". The author merges.
- **New Go concepts** go into `docs/idiomatic-go.md`, as for Core work.
