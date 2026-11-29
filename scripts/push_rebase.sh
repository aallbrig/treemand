#!/bin/sh
# push_rebase.sh [remote] [branch]: push HEAD to a branch that may have moved
# since the checkout (a CI job committing to main while merges land). On a
# rejected push, rebase onto the remote branch and try again, up to
# PUSH_ATTEMPTS times (default 5), waiting PUSH_SLEEP seconds (default 5)
# between tries. A failed rebase (a conflict) is aborted: nothing is pushed.
# The rebase commits, so git needs a committer identity.
set -eu
remote="${1:-origin}"
branch="${2:-main}"
attempts="${PUSH_ATTEMPTS:-5}"
pause="${PUSH_SLEEP:-5}"

n=1
while :; do
  if git push "$remote" "HEAD:$branch"; then
    exit 0
  fi
  if [ "$n" -ge "$attempts" ]; then
    echo "push_rebase: $remote/$branch still rejects the push after $attempts attempts" >&2
    exit 1
  fi
  echo "push_rebase: push rejected (attempt $n of $attempts); rebasing onto $remote/$branch" >&2
  git fetch "$remote" "$branch"
  if ! git rebase FETCH_HEAD; then
    git rebase --abort
    echo "push_rebase: the rebase onto $remote/$branch failed (a conflict?); nothing pushed" >&2
    exit 1
  fi
  n=$((n + 1))
  sleep "$pause"
done
