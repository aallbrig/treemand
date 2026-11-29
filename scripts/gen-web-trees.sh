#!/bin/sh
# Generate the CLI snapshots used by the in-browser "Try it" page.
# Usage: scripts/gen-web-trees.sh [cli...]   (default: all that are installed)
set -eu

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/www/treemand/static/try/trees"
TM="${TREEMAND:-treemand}"
mkdir -p "$OUT"

# One spec per line, name:depth:extra-args. They are read on file descriptor 3,
# so a CLI that discovery runs cannot swallow the rest of the list from stdin.
SPECS='treemand:3:
git:3:
docker:3:
kubectl:3:
gh:3:
stripe:1:--expand-stubs 1
aws:1:--expand-stubs 1'

while IFS=: read -r name depth extra <&3; do
  if [ $# -gt 0 ]; then
    case " $* " in
    *" $name "*) ;;
    *) continue ;;
    esac
  fi
  if ! command -v "$name" >/dev/null 2>&1 && [ "$name" != treemand ]; then
    echo "skip $name (not installed)"; continue
  fi
  echo "snapshot $name (depth $depth)…"
  # shellcheck disable=SC2086
  "$TM" "$name" --no-cache --depth "$depth" --timeout 900 $extra --output json >"$OUT/$name.json" 3<&-
  # Precompute for the browser: minify and cap help text (the finder only
  # reads the first 2000 chars; the help pane shows the first screenful).
  python3 -I "$ROOT/scripts/trim_web_tree.py" "$OUT/$name.json" 3<&-
  # du on its own, so a failure fails the script (set -e) rather than awk.
  size="$(du -h "$OUT/$name.json")"
  printf '%s\n' "$size" | awk '{print "  " $1}'
done 3<<EOF
$SPECS
EOF
