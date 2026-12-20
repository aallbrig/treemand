#!/bin/sh
# Lint every --output=usage golden file with the usage CLI, so a spec
# treemand writes is one usage parses and accepts (task usage:check).
#
#   sh scripts/dev/usage_check.sh          every file in render/testdata/usage
#   sh scripts/dev/usage_check.sh FILE...  only these
#
# usage runs at a pinned version: the one on PATH when it matches, otherwise
# the release binary, downloaded once into the user cache and checked
# against its SHA-256. The escaping golden must also read back as the
# literal words it holds.
set -u
USAGE_VERSION=7.6.1

root="$(git rev-parse --show-toplevel)" || exit 1
cd "$root" || exit 1

# asset_for prints the release asset and its SHA-256 for this host.
asset_for() {
  case "$(uname -s)/$(uname -m)" in
    Darwin/*) echo "usage-universal-apple-darwin.tar.gz 40e56f0eaccb34d369d45dd576e0c3eccfd1a1f9aae0272403610c530df879a2" ;;
    Linux/x86_64 | Linux/amd64) echo "usage-x86_64-unknown-linux-musl.tar.gz 815761db2bfb98551f3ab9615d91524efa3f2d7b3404717a1f2d82e5f1c0c8f5" ;;
    Linux/aarch64 | Linux/arm64) echo "usage-aarch64-unknown-linux-musl.tar.gz e55955fb820ea2a0b4b41b0364251b1e61ef1363388da82485e77cede9c8d5b9" ;;
    *) return 1 ;;
  esac
}

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

# find_usage prints the path of a usage binary at the pinned version.
find_usage() {
  if command -v usage >/dev/null 2>&1 && [ "$(usage --version 2>/dev/null)" = "usage $USAGE_VERSION" ]; then
    command -v usage
    return 0
  fi
  dir="${XDG_CACHE_HOME:-$HOME/.cache}/treemand-dev/usage-$USAGE_VERSION"
  if [ -x "$dir/usage" ]; then
    echo "$dir/usage"
    return 0
  fi
  asset="$(asset_for)" || { echo "usage_check: no usage $USAGE_VERSION release for $(uname -s)/$(uname -m)" >&2; return 1; }
  # shellcheck disable=SC2086 # split into the asset name and its SHA-256
  set -- $asset
  mkdir -p "$dir" || return 1
  tarball="$dir/$1"
  if ! curl -sSfL -o "$tarball" "https://github.com/jdx/usage/releases/download/v$USAGE_VERSION/$1"; then
    echo "usage_check: could not download $1" >&2
    return 1
  fi
  if [ "$(sha256 "$tarball")" != "$2" ]; then
    echo "usage_check: $1 does not match its pinned SHA-256" >&2
    rm -f "$tarball"
    return 1
  fi
  tar -xzf "$tarball" -C "$dir" usage && rm -f "$tarball" && echo "$dir/usage"
}

usage_bin="$(find_usage)" || exit 1
if [ "$#" -eq 0 ]; then
  set -- cli/treemand/render/testdata/usage/*.kdl
fi
out="$(mktemp -d)" || exit 1
trap 'rm -rf "$out"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail=0
for f in "$@"; do
  if ! "$usage_bin" lint --quiet "$f" >"$out/lint.log" 2>&1; then
    echo "FAIL $f" >&2
    cat "$out/lint.log" >&2
    fail=1
    continue
  fi
  echo "ok   $f"
  [ "$(basename "$f")" = escaping.kdl ] || continue
  # The escaping golden's text, as usage reads it back.
  if ! "$usage_bin" generate markdown -f "$f" --out-file "$out/escaping.md" >/dev/null 2>&1; then
    echo "FAIL escaping: usage could not generate Markdown from $f" >&2
    fail=1
    continue
  fi
  for want in 'say "hi" \ back slash' '-s --sep <file>' 'a "quoted" {brace} /* not a comment */' 'tool run "it"' '// not a comment' 'tool lifted'; do
    if ! grep -qF -- "$want" "$out/escaping.md"; then
      echo "FAIL escaping: usage did not read back the literal text $want" >&2
      fail=1
    fi
  done
done
exit "$fail"
