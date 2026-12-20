#!/bin/sh
# Check one recorded demo before it is published.
#
# Usage: sh scripts/demos/check.sh <tape> <frames.txt>
#
# <frames.txt> is the VHS text output of <tape>: the screen after each
# command, frames separated by a line of exactly 80 ─ (a TUI's own rules
# span the terminal, which is wider). Run from the repository root,
# where the tape's Source paths resolve. The demo fails when:
#   - its first frame is empty (no command and output: fewer than 2 lines
#     besides a bare prompt);
#   - a frame shows a home, runner or temporary path, or $DEMO_CHECK_HOME;
#   - a frame shows an untagged version (git describe suffix, dirty, dev);
#   - its text is too small or too narrow: the font must render at 12px or
#     more in the column the page shows it in (796px on the home page, 662px
#     on a command page, under demos/subcmds/), with 80 columns or more.
# Exit 0 when the demo passes, 1 when it fails (each reason on stderr),
# 2 on a usage error.
set -eu

if [ "$#" -ne 2 ] || [ ! -f "$1" ] || [ ! -f "$2" ]; then
  echo "usage: sh scripts/demos/check.sh <tape> <frames.txt>" >&2
  exit 2
fi
tape=$1
frames=$2
name=$(basename "$tape" .tape)
failed=0

fail() {
  echo "demo-check: $name: $1" >&2
  failed=1
}

# ── first frame ─────────────────────────────────────────────────────────────
lines=$(LC_ALL=C awk 'BEGIN { for (i = 0; i < 80; i++) sep = sep "─" } $0 == sep { exit } NF && !/^>[[:space:]]*$/ { n++ } END { print n + 0 }' "$frames")
if [ "$lines" -lt 2 ]; then
  fail "first frame is empty ($lines line(s) of output): run the first command before Show"
fi

# ── leaked paths ────────────────────────────────────────────────────────────
leak_re='/Users/|/home/|/root/|/var/folders/|/private/|/tmp/|/runner/|[A-Z]:\\Users\\'
leaks=$(grep -E "$leak_re" "$frames" | sort -u | head -3 || true)
if [ -n "${DEMO_CHECK_HOME:-}" ] && [ "$DEMO_CHECK_HOME" != "/" ]; then
  leaks="$leaks$(grep -F "$DEMO_CHECK_HOME" "$frames" | sort -u | head -3 || true)"
fi
if [ -n "$leaks" ]; then
  fail "a frame shows a local path: $(printf '%s' "$leaks" | head -1)"
fi

# ── untagged version ────────────────────────────────────────────────────────
untagged=$(grep -E -- '-g[0-9a-f]{7,}|-dirty|\(devel\)|treemand dev( |$)' "$frames" | head -1 || true)
if [ -n "$untagged" ]; then
  fail "a frame shows an untagged version: $untagged"
fi

# ── readable size ───────────────────────────────────────────────────────────
# Settings come from the tape and the files it Sources; the last Set wins.
settings() {
  for f in "$tape" $(awk '$1 == "Source" { print $2 }' "$tape"); do
    [ -f "$f" ] && cat "$f"
  done | awk '$1 == "Set" && ($2 == "FontSize" || $2 == "Width" || $2 == "Padding") { v[$2] = $3 }
    END { print v["FontSize"] + 0, v["Width"] + 0, v["Padding"] + 0 }'
}
# shellcheck disable=SC2046 # three numbers, split on purpose
set -- $(settings)
# The width the page draws the GIF at on a 1280px desktop: main's 796px
# column, or a command page's docs column between its sidebar and outline.
# The site audit's demo-text-size rule measures the real pages.
case $tape in
  */subcmds/*) column=662 ;;
  *) column=796 ;;
esac
size=$(awk -v f="$1" -v w="$2" -v p="$3" -v c="$column" 'BEGIN {
  if (f <= 0 || w <= 0) { print "unset"; exit }
  shown = f * (w > c ? c / w : 1)
  cols = int((w - 2 * p) / (f * 0.6))
  if (shown < 12) printf "font renders at %.1fpx in the %dpx column (FontSize %d, Width %d); needs 12px\n", shown, c, f, w
  else if (cols < 80) printf "%d columns (FontSize %d, Width %d); needs 80\n", cols, f, w
}')
case $size in
  "") ;;
  unset) fail "the tape sets no FontSize or Width" ;;
  *) fail "$size" ;;
esac

exit "$failed"
