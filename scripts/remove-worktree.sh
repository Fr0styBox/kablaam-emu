#!/usr/bin/env bash
# remove-worktree.sh removes finished worktrees, their records under
# .git/worktrees, and the worktree-<folder> branch each was created on.
#
#   scripts/remove-worktree.sh <path>...
#   scripts/remove-worktree.sh -discard <path>...   scratch worktrees: drop unpushed work
#
# It refuses a worktree that is locked (an agent is still running in it), has
# uncommitted changes, or holds commits no remote branch has. -discard skips the
# last two checks, never the lock. The branch the work was pushed from stays.
#
# On Windows, `git worktree remove` and `prune` can fail with "Permission
# denied" on folders that rm deletes without trouble, so rm finishes the job.
set -euo pipefail

discard=""
if [[ "${1:-}" == "-discard" ]]; then
	discard=1
	shift
fi
if [[ $# -eq 0 ]]; then
	echo "usage: scripts/remove-worktree.sh [-discard] <path>..." >&2
	exit 2
fi

common=$(cd "$(git rev-parse --git-common-dir)" && pwd)

refuse() {
	echo "remove-worktree: kept $1: $2" >&2
	failed=1
}

failed=0
for path in "$@"; do
	if [[ ! -e "$path/.git" ]]; then
		refuse "$path" "not a worktree"
		continue
	fi
	tree=$(cd "$path" && pwd)
	record=$(cd "$(git -C "$tree" rev-parse --absolute-git-dir)" && pwd)
	if [[ "$(dirname "$record")" != "$common/worktrees" ]]; then
		refuse "$path" "not a linked worktree of this repo"
		continue
	fi
	if [[ -e "$record/locked" ]]; then
		refuse "$path" "locked: $(cat "$record/locked")"
		continue
	fi
	if [[ -z "$discard" ]]; then
		changes=$(git -C "$tree" status --porcelain)
		if [[ -n "$changes" ]]; then
			refuse "$path" "uncommitted changes"
			continue
		fi
		pushed=$(git -C "$tree" branch -r --contains HEAD)
		if [[ -z "$pushed" ]]; then
			refuse "$path" "HEAD is on no remote branch"
			continue
		fi
	fi

	git worktree remove --force "$tree" 2>/dev/null || true
	# A folder some program still has open makes rm fail. Report it below and
	# go on to the next path.
	rm -rf "$tree" "$record" || true
	if [[ -e "$tree" || -e "$record" ]]; then
		refuse "$path" "could not delete all of it"
		continue
	fi
	echo "removed $path"

	branch="worktree-$(basename "$tree")"
	if git show-ref --verify --quiet "refs/heads/$branch"; then
		git branch -d "$branch" || refuse "$branch" "branch not merged"
	fi
done
exit "$failed"
