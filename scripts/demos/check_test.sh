#!/bin/sh
# Hermetic tests for scripts/demos/check.sh: fixture tapes and frames only,
# no VHS. Each case states the exit it wants and, for a failure, the reason.
set -u
cd "$(dirname "$0")/../.." || exit 1
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0

# expect <want-exit> <label> <tape> <frames> [<text the reason must contain>]
expect() {
  want=$1 label=$2 got=0
  sh scripts/demos/check.sh "$3" "$4" >"$work/out" 2>&1 || got=$?
  if [ "$got" != "$want" ]; then
    echo "FAIL  $label (exit $got, want $want)"; cat "$work/out"; fail=1; return
  fi
  if [ -n "${5:-}" ] && ! grep -qF -- "$5" "$work/out"; then
    echo "FAIL  $label (reason lacks \"$5\")"; cat "$work/out"; fail=1; return
  fi
  echo "ok    $label"
}

rule='────────────────────────────────────────────────────────────────────────────────'

printf 'Set FontSize 14\nSet Width 900\nSet Padding 12\n' >"$work/settings.tape"
printf 'Source %s\nType "treemand git"\n' "$work/settings.tape" >"$work/good.tape"
printf 'Set FontSize 14\nSet Width 1100\nSet Padding 20\n' >"$work/small.tape"
printf 'Set FontSize 24\nSet Width 900\nSet Padding 12\n' >"$work/narrow.tape"
printf 'Type "treemand git"\n' >"$work/unset.tape"

frame() { # frame <file> <lines...>: the first frame, then a later frame
  f=$1; shift
  { printf '%s\n' "$@"; echo "$rule"; printf '> treemand version\ntreemand v0.27.0 (95b83be)\n>\n'; } >"$f"
}
frame "$work/good.txt" '> treemand --depth=1 git' 'git' '├── add' '└── commit' '>'
frame "$work/empty.txt" '>' '' '>'
frame "$work/tui.txt" ' ► git' "$rule──────────" '│▼ git     ││Help: git│' '╰──────────╯╰─────────╯'
frame "$work/oneline.txt" '> treemand' '>'
frame "$work/home.txt" '> treemand config set icons unicode' 'Set icons = unicode in /home/runner/.config/treemand/config.yaml' '>'
frame "$work/mac.txt" '> treemand config view' '# Config file: /Users/someone/.config/treemand/config.yaml' 'depth: 3' '>'
frame "$work/tmp.txt" '> treemand config view' '# Config file: /var/folders/xy/T/tmp.1/.config/treemand/config.yaml' 'depth: 3' '>'
frame "$work/tilde.txt" '> treemand config view' '# Config file: ~/.config/treemand/config.yaml' 'depth: 3' '>'
frame "$work/describe.txt" '> treemand version' 'treemand v0.27.0-3-g95b83be (95b83be)' '>'
frame "$work/dirty.txt" '> treemand version' 'treemand v0.27.0-dirty (95b83be)' '>'
frame "$work/dev.txt" '> treemand version' 'treemand dev (none)' '>'
frame "$work/owner.txt" '> treemand config view' '# Config file: /opt/demo-owner/.config/treemand/config.yaml' 'depth: 3' '>'

expect 0 "a populated first frame with a tagged version passes" "$work/good.tape" "$work/good.txt"
expect 0 "a ~/ path passes" "$work/good.tape" "$work/tilde.txt"
expect 0 "a TUI's own rule wider than the frame separator does not end the frame" "$work/good.tape" "$work/tui.txt"
expect 1 "a bare prompt as the first frame fails" "$work/good.tape" "$work/empty.txt" "first frame is empty"
expect 1 "a command with no output yet fails" "$work/good.tape" "$work/oneline.txt" "first frame is empty"
expect 1 "a runner home path fails" "$work/good.tape" "$work/home.txt" "/home/runner/"
expect 1 "a macOS home path fails" "$work/good.tape" "$work/mac.txt" "local path"
expect 1 "a temporary path fails" "$work/good.tape" "$work/tmp.txt" "local path"
DEMO_CHECK_HOME=/opt/demo-owner expect 1 "the recorder's own home fails" "$work/good.tape" "$work/owner.txt" "local path"
expect 0 "another path passes without DEMO_CHECK_HOME" "$work/good.tape" "$work/owner.txt"
expect 1 "a git describe version fails" "$work/good.tape" "$work/describe.txt" "untagged version"
expect 1 "a dirty version fails" "$work/good.tape" "$work/dirty.txt" "untagged version"
expect 1 "a dev version fails" "$work/good.tape" "$work/dev.txt" "untagged version"
expect 1 "a font too small at the page width fails" "$work/small.tape" "$work/good.txt" "needs 12px"
expect 1 "too few columns fails" "$work/narrow.tape" "$work/good.txt" "needs 80"
expect 1 "a tape without a size fails" "$work/unset.tape" "$work/good.txt" "no FontSize"
expect 2 "a missing frames file is a usage error" "$work/good.tape" "$work/absent.txt"

for tape in demos/home.tape demos/subcmds/cmd_*.tape; do
  expect 0 "$tape is readable at the page width" "$tape" "$work/good.txt"
done
exit "$fail"
