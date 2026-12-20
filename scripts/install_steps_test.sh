#!/bin/sh
# Runs the Installation page's macOS and Linux "Release binary" steps
# (www/treemand/data/install.yaml) exactly as written, in an empty HOME, with a
# stub curl that serves a fixture release. Checks that they need no admin
# rights and leave a working treemand in ~/.local/bin. No network.
set -u
cd "$(dirname "$0")/.." || exit 1
data="${INSTALL_STEPS_DATA:-www/treemand/data/install.yaml}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0
ok() { echo "ok    $*"; }
bad() { echo "FAIL  $*"; fail=1; }

# steps <os-id> <channel title>: that channel's commands, one per line.
steps() {
  python3 -I - "$data" "$1" "$2" <<'EOF'
import re, sys
path, want_os, want_title = sys.argv[1:]
os_id = title = None
in_cmds = False
for line in open(path, encoding="utf-8"):
    m = re.match(r"\s*- id:\s*(\S+)", line)
    if m:
        os_id, title, in_cmds = m.group(1), None, False
        continue
    m = re.match(r"\s*- title:\s*(.+?)\s*$", line)
    if m:
        title, in_cmds = m.group(1), False
        continue
    if re.match(r"\s*commands:\s*$", line):
        in_cmds = True
        continue
    m = re.match(r"\s*- (.+?)\s*$", line)
    if in_cmds and m and (os_id, title) == (want_os, want_title):
        print(m.group(1))
    elif not m:
        in_cmds = False
EOF
}

# A fixture release: one archive per platform and a checksums.txt for them.
rel="$work/release"
mkdir -p "$rel" "$work/bin"
for plat in darwin_arm64 linux_amd64; do
  mkdir -p "$work/pkg"
  printf '#!/bin/sh\necho "treemand fixture %s"\n' "$plat" >"$work/pkg/treemand_$plat"
  : >"$work/pkg/treemand.1"
  tar czf "$rel/treemand_$plat.tar.gz" -C "$work/pkg" "treemand_$plat" treemand.1
  rm -rf "$work/pkg"
done
(cd "$rel" && for f in *.tar.gz; do
  sum="$(python3 -I -c 'import hashlib,sys; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$f")"
  echo "$sum  $f"
done >checksums.txt)

# The stub curl serves a release asset by its file name, like -O would.
cat >"$work/bin/curl" <<EOF
#!/bin/sh
for a; do url="\$a"; done
case "\$url" in
  https://github.com/aallbrig/treemand/releases/latest/download/*) cp "$rel/\${url##*/}" . ;;
  *) echo "stub curl: unexpected URL \$url" >&2; exit 22 ;;
esac
EOF
chmod +x "$work/bin/curl"

for case in "macos darwin_arm64" "linux linux_amd64"; do
  set -- $case
  os="$1" plat="$2"
  cmds="$(steps "$os" "Release binary")"
  if [ -z "$cmds" ]; then bad "$os: no Release binary steps in $data"; continue; fi
  case "$cmds" in
    *sudo*|*/usr/local/bin*) bad "$os: the Release binary steps need admin rights: $cmds" ;;
    *) ok "$os: the Release binary steps need no admin rights" ;;
  esac
  home="$work/home-$os" dl="$work/dl-$os"
  mkdir -p "$home" "$dl"
  out="$(cd "$dl" && printf 'set -e\n%s\n' "$cmds" | HOME="$home" PATH="$work/bin:$PATH" sh 2>&1)" ||
    { bad "$os: the Release binary steps fail as written: $out"; continue; }
  got="$("$home/.local/bin/treemand" 2>&1)"
  if [ "$got" = "treemand fixture $plat" ]; then ok "$os: the steps install a working treemand to ~/.local/bin"
  else bad "$os: ~/.local/bin/treemand after the steps: $got"; fi
done
exit "$fail"
