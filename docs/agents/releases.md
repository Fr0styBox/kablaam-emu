# Releases

A release is cut from a branch named for its version. The author decides when, and publishes it.

1. **Cut the branch** from an up-to-date `main`, once the milestone's Gate is closed: `git switch -c release/v1 && git push -u origin release/v1`. Versions are `v1`, `v1.1` or `v1.1.2`.
2. **The `release` workflow** (`.github/workflows/release.yml`) runs all of CI, builds the zip with `cmd/release`, runs the `.exe`'s `-version`, and drafts a GitHub release with the zip on it.
3. **The author tries the zip from the draft**, edits the notes, and publishes it on GitHub. Publishing makes the tag, on the commit the zip was built from. An agent never publishes a release unless asked to.
4. **Delete the branch.** The tag keeps the commit.

**A fix during a release** goes to `main` by PR as usual, then to the branch with `git cherry-pick -x <commit>`. Each push there replaces the draft. Once a version is published the workflow refuses to build it again, so a later fix is a new version, such as `release/v1.1`.

To build a zip without a release, run `go run ./cmd/release -version v1 -out <folder>`, with a folder outside `Documents` (`docs/agents/windows.md`).
