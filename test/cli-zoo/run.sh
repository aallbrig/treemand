#!/bin/sh
# zoo smoke   : full discovery of every zoo CLI (no cache); prints a TSV report
#               and fails if any run errors, crashes or yields an empty tree.
# zoo sweep   : treemand on every executable on PATH (see below); TSV report.
# zoo capture : write each CLI's root help to /out/corpus/<cli>.txt (mount the
#               repo's corpus directory there), sanitized like capture_corpus.sh.
#               Run it as root with OUT_OWNER=uid:gid: it captures as the
#               image's ubuntu user and gives the files to OUT_OWNER.
set -eu

# Space-separated CLI names, split on purpose by `for cli in $ZOO`.
ZOO="terraform promtool rg fd bat mvn black flask poetry http eslint jest heroku thor"
mode="${1:-smoke}"

# Discovery runs the CLIs with arguments: keep whatever they write in a
# throwaway directory.
work="$(mktemp -d)"
cd "$work"

case "$mode" in
capture)
  out=/out/corpus
  [ -d "$out" ] || { echo "mount the corpus directory at $out" >&2; exit 2; }
  if [ "$(id -u)" = 0 ]; then
    # Started as root (task zoo:capture): capture as the image's own user, so
    # every host captures with a real passwd entry (heroku's help fails
    # without one), then hand the files to OUT_OWNER (the host's uid:gid).
    staged="$(mktemp -d)"
    chown ubuntu:ubuntu "$staged"
    setpriv --reuid=ubuntu --regid=ubuntu --init-groups \
      env HOME=/tmp ZOO_OUT="$staged" "$0" capture
    for f in "$staged"/*.txt; do
      [ -e "$f" ] || continue
      owner="${OUT_OWNER:-0:0}"
      install -m 0644 -o "${owner%%:*}" -g "${owner##*:}" "$f" "$out/"
    done
    exit 0
  fi
  out="${ZOO_OUT:-$out}"
  for cli in $ZOO; do
    # Discovery on its own first: a failed run fails the capture (set -e)
    # instead of feeding jq nothing.
    json="$(treemand --no-cache --output=json --depth=0 --timeout=60 "$cli" 2>/dev/null)"
    text="$(printf '%s\n' "$json" | jq -r '.help_text // empty')"
    if [ -z "$text" ]; then echo "skip $cli (no help text)"; continue; fi
    # Host-specific tokens: the home directory, the host name, and the
    # architecture in a node-style platform tag (heroku/11.12.1 linux-arm64),
    # which reads as linux-x64 so an arm64 capture matches the amd64 one.
    printf '%s\n' "$text" | sed -E -e "s#${HOME}#~#g" -e "s#$(hostname)#host#g" \
      -e 's#\blinux-arm64\b#linux-x64#g' >"$out/$cli.txt"
    echo "captured $cli ($(wc -l <"$out/$cli.txt") lines)"
  done
  ;;
smoke)
  fail=0
  printf 'cli\trc\tseconds\tnodes\tflags\n'
  for cli in $ZOO; do
    start=$(date +%s%N)
    set +e
    treemand --no-cache --output=json --timeout=120 "$cli" >out.json 2>err.txt
    rc=$?
    set -e
    tenths=$(( ($(date +%s%N) - start) / 100000000 ))
    secs="$((tenths / 10)).$((tenths % 10))"
    nodes=$(jq '[.. | objects | select(has("full_path"))] | length' out.json 2>/dev/null || echo 0)
    flags=$(jq '[.. | objects | select(has("full_path")) | (.flags // [])[]] | length' out.json 2>/dev/null || echo 0)
    printf '%s\t%s\t%s\t%s\t%s\n' "$cli" "$rc" "$secs" "$nodes" "$flags"
    if [ "$rc" != 0 ] || [ "$nodes" = 0 ] || grep -q "panic:" err.txt; then
      echo "FAIL $cli: rc=$rc nodes=$nodes $(head -c 300 err.txt)" >&2
      fail=1
    fi
  done
  exit "$fail"
  ;;
sweep)
  # treemand against every executable on PATH (one level deep), 8 at a time.
  # This container is disposable, so whatever a program does stays here.
  # Prints one TSV row per program: name, exit code, nodes, panicked (0/1).
  # The program list goes through files, not a pipeline: a failed find still
  # sweeps what it listed, then fails the run with find's exit code.
  find_rc=0
  find /usr/local/bin /usr/bin /bin -maxdepth 1 -type f -perm -u+x -printf '%f\n' >"$work/programs" 2>/dev/null || find_rc=$?
  sort -u "$work/programs" >"$work/programs.sorted"
  xargs -P 8 -I{} sh -c '
      out=$(timeout 30 treemand --no-cache --output=json --depth=1 --timeout=15 "{}" 2>/tmp/err.{}); rc=$?
      nodes=$(printf "%s" "$out" | jq "[.. | objects | select(has(\"full_path\"))] | length" 2>/dev/null || echo 0)
      panic=0; grep -q "panic:" /tmp/err.{} 2>/dev/null && panic=1
      printf "%s\t%s\t%s\t%s\n" "{}" "$rc" "${nodes:-0}" "$panic"' <"$work/programs.sorted"
  exit "$find_rc"
  ;;
*) echo "usage: zoo smoke|capture|sweep" >&2; exit 2 ;;
esac
