#!/bin/sh
# Render every --output=mermaid golden file with the Mermaid CLI, so a
# diagram treemand writes is one Mermaid parses and draws (task mermaid:check).
#
#   sh scripts/dev/mermaid_check.sh          every file in render/testdata/mermaid
#   sh scripts/dev/mermaid_check.sh FILE...  only these
#
# The Mermaid CLI runs through npx at a pinned version and drives a headless
# Chrome it downloads on first use; the only prerequisite is Node. The
# escaping golden must also show its names as the literal words they are.
# Chrome runs without its sandbox (mermaid_puppeteer.json): CI's Linux runners
# have no usable one, and the input is the repo's own golden files.
set -u
MERMAID_CLI_VERSION=12.2.0

root="$(git rev-parse --show-toplevel)" || exit 1
cd "$root" || exit 1
if ! command -v npx >/dev/null 2>&1; then
  echo "mermaid_check: npx not found: install Node (sh scripts/dev/setup.sh --install)" >&2
  exit 1
fi
if [ "$#" -eq 0 ]; then
  set -- cli/treemand/render/testdata/mermaid/*.md
fi
out="$(mktemp -d)" || exit 1
trap 'rm -rf "$out"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail=0
checked_escaping=0
for f in "$@"; do
  name="$(basename "$f" .md)"
  if ! npx --yes "@mermaid-js/mermaid-cli@$MERMAID_CLI_VERSION" --quiet \
    -p scripts/dev/mermaid_puppeteer.json -i "$f" -o "$out/$name.md" >"$out/$name.log" 2>&1; then
    echo "FAIL $f" >&2
    cat "$out/$name.log" >&2
    fail=1
    continue
  fi
  echo "ok   $f"
  [ "$name" = escaping ] && checked_escaping=1
done

# The escaping golden's names, as the drawn diagram must spell them.
esc="$out/escaping-1.svg"
if [ "$checked_escaping" = 1 ] && [ ! -f "$esc" ]; then
  echo "FAIL escaping: the Mermaid CLI wrote no $esc to check" >&2
  fail=1
elif [ -f "$esc" ]; then
  # shellcheck disable=SC2016 # the backticks are a literal label
  for want in 'say"hi"' '&lt;script&gt;&amp;amp;' '#35;hash' '`tick`' 'a--&gt;b' 'x[y]{z}(w)|v;'; do
    if ! grep -qF -- "$want" "$esc"; then
      echo "FAIL escaping: the diagram lacks the literal label $want" >&2
      fail=1
    fi
  done
fi
exit "$fail"
