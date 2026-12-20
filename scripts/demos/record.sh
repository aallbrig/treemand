#!/bin/sh
# Record every demo the site shows, check each one, then publish them.
#
# Usage: sh scripts/demos/record.sh [<name>...]     (task demos [-- <name>...])
#   <name> is a tape's base name (home, cmd_tree, ...); no name records all.
#
# treemand is built from this checkout with the newest release tag as its
# version, and runs with an empty HOME, config and cache under a temporary
# directory, so a recording shows what a new user sees. The terminal size and
# theme come from the tapes' Set lines (demos/subcmds/_settings.tape). Each
# recording is checked by scripts/demos/check.sh; when any fails, nothing is
# copied into www/treemand/static/ and the exit status is 1.
#
# Prerequisites: go, git, vhs (which brings its own terminal; older releases
# also need ttyd).
set -eu

repo=$(cd "$(dirname "$0")/../.." && pwd)
cd "$repo"

for tool in go git vhs; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "demos: $tool is not installed or not on PATH" >&2
    exit 1
  fi
done

# dest <name>: where the site serves a demo.
dest() {
  case $1 in
    home) echo www/treemand/static/demo.gif ;;
    *) echo "www/treemand/static/demos/$1.gif" ;;
  esac
}

# tape <name>: the tape that records a demo.
tape() {
  case $1 in
    home) echo demos/home.tape ;;
    *) echo "demos/subcmds/$1.tape" ;;
  esac
}

if [ "$#" -eq 0 ]; then
  set -- home
  for t in demos/subcmds/cmd_*.tape; do
    set -- "$@" "$(basename "$t" .tape)"
  done
fi
for name in "$@"; do
  if [ ! -f "$(tape "$name")" ]; then
    echo "demos: no tape for \"$name\" ($(tape "$name"))" >&2
    exit 2
  fi
done

version=$(git describe --tags --abbrev=0 --match 'cli/treemand/v*' 2>/dev/null | sed 's#^cli/treemand/##' || true)
if [ -z "$version" ]; then
  echo "demos: no cli/treemand/v* tag in this checkout (git fetch --tags)" >&2
  exit 1
fi
commit=$(git rev-parse --short HEAD)
built=$(git log -1 --format=%cs)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT INT TERM
out="$repo/dist/demos"
rm -rf "$out"
mkdir -p "$work/bin" "$work/home" "$out"

module=github.com/aallbrig/treemand/cli/treemand/cmd
echo "==> Building treemand $version ($commit)"
go build -C cli/treemand -ldflags "-X '$module.Version=$version' -X '$module.Commit=$commit' -X '$module.BuildDate=$built'" \
  -o "$work/bin/treemand" .

# What the recorder's own environment says is not what a new user has.
for var in $(env | sed -n 's/^\(TREEMAND_[A-Za-z0-9_]*\)=.*/\1/p'); do
  unset "$var"
done
check_home=$HOME
export HOME="$work/home"
export XDG_CONFIG_HOME="$HOME/.config" XDG_CACHE_HOME="$HOME/.cache"
export PATH="$work/bin:$PATH"
unset NO_COLOR || true

failed=0
for name in "$@"; do
  echo "==> Recording $name"
  rm -rf "$HOME" && mkdir -p "$HOME"
  # The tape names no Output: this script decides where recordings go.
  { printf 'Output "%s"\nOutput "%s"\n' "$out/$name.gif" "$out/$name.txt"
    grep -v '^Output ' "$(tape "$name")"; } >"$work/$name.tape"
  vhs -q "$work/$name.tape"
  if ! DEMO_CHECK_HOME=$check_home sh scripts/demos/check.sh "$(tape "$name")" "$out/$name.txt"; then
    failed=1
  fi
done

if [ "$failed" -ne 0 ]; then
  echo "demos: a check failed; nothing was published (the frames are in dist/demos/<name>.txt)" >&2
  exit 1
fi
for name in "$@"; do
  cp "$out/$name.gif" "$(dest "$name")"
  echo "    $(dest "$name")"
done
echo "==> Done: $# demo(s) recorded and checked"
