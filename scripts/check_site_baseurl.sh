#!/bin/sh
# Build the site under a sub-path and fail on any root-relative link or asset
# that escapes it: every internal URL must go through relURL/absURL.
set -eu
cd "$(dirname "$0")/../www/treemand"
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT
hugo --quiet -b /treemand/ -d "$out"
bad="$(grep -rhoE '(href|src)="/([^/"][^"]*)?"' "$out" --include='*.html' | grep -vE '="/treemand(/|")' | sort -u || true)"
if [ -n "$bad" ]; then
  echo "root-relative URLs outside /treemand/:" >&2
  echo "$bad" >&2
  exit 1
fi
# Keep the Try page free of the tree emoji so its heading stays platform-consistent (issue #570).
if grep -q '🌲' "$out/try/index.html"; then
  echo "Try page must not contain the tree emoji" >&2
  exit 1
fi
# Every local stylesheet and script the HTML loads carries a content hash in
# its file name (Hugo fingerprint), so a deploy never pairs new HTML with a
# cached old asset at the same URL (issue #240). External URLs are versioned.
unhashed="$(grep -rhoE '(href|src)=("[^"]*|[^ >"]*)\.(css|js)("|[ >])' "$out" --include='*.html' |
  sed -E 's/^(href|src)="?//; s/["> ]$//' | grep -vE '^https?://' |
  grep -vE '\.[0-9a-f]{64}\.(css|js)$' | sort -u || true)"
if [ -n "$unhashed" ]; then
  echo "CSS/JS referenced without a content hash (load it with the theme's asset partial):" >&2
  echo "$unhashed" >&2
  exit 1
fi
# The agent files (llms.txt, llms-full.txt) exist, point inside the base URL
# and carry no unrendered shortcodes.
for f in llms.txt llms-full.txt; do
  [ -s "$out/$f" ] || { echo "missing $f" >&2; exit 1; }
  if grep -q '{{<' "$out/$f"; then echo "$f contains an unrendered shortcode" >&2; exit 1; fi
done
# Version examples show the newest release (the newest changelog entry by
# date), rendered at build time, never a hard-coded one (issue #372).
releases="$(grep -l '^date:' content/changelog/v*.md |
  while read -r f; do printf '%s %s\n' "$(sed -n 's/^date: *//p' "$f")" "$(basename "$f" .md)"; done |
  sort | tail -n 2 | cut -d' ' -f2)"
latest="$(echo "$releases" | tail -n 1)"
previous="$(echo "$releases" | head -n 1)"
for p in commands/version/index.html reference/index.html llms-full.txt; do
  grep -q "treemand $latest " "$out/$p" ||
    { echo "$p does not show the latest release $latest in its version example" >&2; exit 1; }
done
grep -q ">$latest</a>" "$out/index.html" ||
  { echo "the footer does not show the latest release $latest" >&2; exit 1; }
stale="$(grep -rhoE '(treemand|current|latest) +v[0-9]+\.[0-9]+\.[0-9]+' "$out/commands" "$out/reference" "$out/llms-full.txt" |
  grep -vxF -e "treemand $latest" -e "latest $latest" -e "latest   $latest" \
    -e "treemand               $latest" -e "current  $previous" | sort -u || true)"
if [ -n "$stale" ]; then
  echo "version examples not rendered from the latest release ($latest):" >&2
  echo "$stale" >&2
  exit 1
fi
grep -q '(/treemand/getting-started/)' "$out/llms.txt" ||
  { echo "llms.txt does not link the docs under the base URL" >&2; exit 1; }
echo "site baseURL check passed"
