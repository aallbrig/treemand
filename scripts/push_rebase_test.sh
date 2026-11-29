#!/bin/sh
# Tests for push_rebase.sh: a push that survives a branch moving under it.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
# Hermetic: no host git config, and an identity the rebase can commit with.
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@e GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@e
export GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL
fail=0
ok() { echo "  ok   $1"; }
bad() {
  echo "  FAIL $1"
  fail=1
}
g_in() {
  dir="$1"
  shift
  git -C "$dir" -c user.email=t@e -c user.name=t "$@"
}

# setup <name>: a bare remote with one commit on main, and two clones of it.
setup() {
  root="$work/$1"
  git init -q --bare -b main "$root/remote.git"
  git clone -q "$root/remote.git" "$root/a" 2>/dev/null
  g_in "$root/a" commit -q --allow-empty -m base
  g_in "$root/a" push -q origin main
  git clone -q "$root/remote.git" "$root/b"
}
push() { (cd "$1" && PUSH_SLEEP=0 sh "$here/push_rebase.sh" origin main) >"$1.out" 2>&1; }

# Main moved since the checkout: the push rebases onto it and lands on top.
setup moved
echo gif >"$root/a/demo.gif" && g_in "$root/a" add demo.gif && g_in "$root/a" commit -q -m gifs
echo code >"$root/b/code.go" && g_in "$root/b" add code.go && g_in "$root/b" commit -q -m merge && g_in "$root/b" push -q origin main
if push "$root/a"; then
  log="$(git -C "$root/remote.git" log --format=%s main | tr '\n' ' ')"
  if [ "$log" = "gifs merge base " ]; then ok "a moved main: rebased and pushed on top"; else bad "a moved main: remote log is '$log'"; fi
else
  bad "a moved main: push failed: $(cat "$root/a.out")"
fi

# Up to date: a plain push.
setup plain
g_in "$root/a" commit -q --allow-empty -m gifs
if push "$root/a" && [ "$(git -C "$root/remote.git" log -1 --format=%s main)" = gifs ]; then ok "an up-to-date branch pushes"; else bad "an up-to-date branch: $(cat "$root/a.out")"; fi

# Rejected every time: gives up after PUSH_ATTEMPTS tries, exit non-zero.
setup rejected
printf '#!/bin/sh\necho x >>"%s"\nexit 1\n' "$root/tries" >"$root/remote.git/hooks/pre-receive"
chmod +x "$root/remote.git/hooks/pre-receive"
g_in "$root/a" commit -q --allow-empty -m gifs
if (cd "$root/a" && PUSH_SLEEP=0 PUSH_ATTEMPTS=3 sh "$here/push_rebase.sh" origin main) >"$root/a.out" 2>&1; then
  bad "always rejected: exited 0"
else
  tries="$(wc -l <"$root/tries" | tr -d ' ')"
  if [ "$tries" = 3 ]; then ok "always rejected: gives up after 3 attempts"; else bad "always rejected: $tries attempts, want 3"; fi
fi

# Rejected once, then accepted: the retry lands it.
setup flaky
printf '#!/bin/sh\n[ -f "%s" ] && exit 0\ntouch "%s"\nexit 1\n' "$root/seen" "$root/seen" >"$root/remote.git/hooks/pre-receive"
chmod +x "$root/remote.git/hooks/pre-receive"
g_in "$root/a" commit -q --allow-empty -m gifs
if push "$root/a" && [ "$(git -C "$root/remote.git" log -1 --format=%s main)" = gifs ]; then ok "rejected once: the retry pushes"; else bad "rejected once: $(cat "$root/a.out")"; fi

# A conflicting change: no push, the rebase is aborted, exit non-zero.
setup conflict
echo ours >"$root/a/demo.gif" && g_in "$root/a" add demo.gif && g_in "$root/a" commit -q -m gifs
echo theirs >"$root/b/demo.gif" && g_in "$root/b" add demo.gif && g_in "$root/b" commit -q -m other && g_in "$root/b" push -q origin main
if push "$root/a"; then
  bad "conflict: exited 0"
elif [ -d "$root/a/.git/rebase-merge" ] || [ -d "$root/a/.git/rebase-apply" ]; then
  bad "conflict: left a rebase in progress"
elif [ "$(git -C "$root/remote.git" log -1 --format=%s main)" != other ]; then
  bad "conflict: the remote changed"
else
  ok "conflict: aborts the rebase and fails"
fi

exit "$fail"
