#!/bin/sh
# Revert the most recent merge on main through a PR labelled release:patch and
# merge it; Auto Release then ships the reverted state.   usage: rollback.sh
set -eu
# shellcheck source=scripts/loop/lib.sh
. "$(dirname "$0")/lib.sh"
cd "$LOOP_ROOT"
git fetch origin main --quiet
# Skip the merge tag.sh makes when a changelog entry lands after a newer PR.
merge="$(git rev-list --merges -n1 --invert-grep --grep='changelog entry$' origin/main)"
[ -n "$merge" ] || { echo "no merge commit to revert" >&2; exit 1; }
short="$(printf '%.8s' "$merge")"
wt="$LOOP_DIR/worktrees/revert-$short"
rm -rf "$wt"
git worktree add -q -B "loop/revert-$short" "$wt" origin/main
(
  cd "$wt"
  git revert -m 1 --no-edit "$merge"
  git push -u origin HEAD
  url="$(gh pr create --fill --label release:patch --title "Revert $short: failed production verification" \
    --body "Automatic revert by the dev loop after a post-release smoke test failed.

## Release note

Fixed: reverted the previous release's change after it failed production checks.")"
  sh "$LOOP_ROOT/scripts/pr_merge.sh" "$url"
)
git worktree remove --force "$wt"
