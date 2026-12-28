#!/bin/sh
# Behaviour tests for the release-labels probe (scripts/metrics/
# release_labels.py) against a fixture repository with one merge per case and a
# fake `gh` first on PATH that lists those merges as pull requests.
here="$(cd "$(dirname "$0")" && pwd)"
probe="$here/release_labels.py"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM
fail=0
export RELEASE_LABELS_ROOT="$tmp/repo" GH_PULLS="$tmp/pulls.jsonl"

check() { # check <what> <python expression over m (metrics) and d (details by PR number)>
  if python3 -I -c 'import json,sys; r=json.load(open(sys.argv[1])); m=r["metrics"]; d={p["pr"]: p for p in r["details"]}; sys.exit(0 if eval(sys.argv[2]) else 1)' "$tmp/out.json" "$2"; then
    echo "ok    $1"
  else
    echo "FAIL  $1"
    fail=1
  fi
}

mkdir -p "$tmp/bin" "$tmp/repo/cli/treemand/cmd" "$tmp/repo/cli/treemand/mcp"
cat >"$tmp/bin/gh" <<'SH'
#!/bin/sh
# Fake gh: `gh pr list ...` prints the fixture's pull requests.
[ "$1 $2" = "pr list" ] || { echo "fake gh: unexpected: $*" >&2; exit 1; }
printf '['
paste -s -d , "$GH_PULLS"
printf ']\n'
SH
chmod +x "$tmp/bin/gh"
PATH="$tmp/bin:$PATH"

cd "$tmp/repo" || exit 1
git init -q -b main .
git config user.name test
git config user.email test@example.invalid
git config commit.gpgsign false
cmd=cli/treemand/cmd

n=0
merge() { # merge <label or ""> <title>: merges the work tree's changes as the next PR
  n=$((n + 1))
  git checkout -q -b "pr$n"
  git add -A
  git commit -q --allow-empty -m "$2"
  git checkout -q main
  git merge -q --no-ff -m "Merge pull request #$n" "pr$n"
  labels=""
  [ -z "$1" ] || labels="{\"name\":\"$1\"}"
  printf '{"number":%d,"title":"%s","mergedAt":"2026-12-01T00:%02d:00Z","labels":[%s],"mergeCommit":{"oid":"%s"}}\n' \
    "$n" "$2" "$n" "$labels" "$(git rev-parse HEAD)" >>"$GH_PULLS"
}

cat >"$cmd/root.go" <<'GO'
var rootCmd = &cobra.Command{
	Use:   "treemand <cli>",
}
	c.PersistentFlags().StringVar(&cfgOutput, "output", "text", "Output format: text, json")
	c.PersistentFlags().BoolVar(&cfgOld, "old", false, "Old")
GO
cat >"$cmd/cache.go" <<'GO'
	Use:     "list",
GO
cat >cli/treemand/mcp/tools.go <<'GO'
		"name": "discover",
GO
git add -A
git commit -q -m base

echo '	c.Flags().BoolVar(&cfgStdin, "stdin", false, "Read stdin")' >>"$cmd/root.go"
merge release:patch "flag under patch" #1
printf '	Use:   "list <cli>",\n' >"$cmd/presets.go"
merge release:minor "second command named list under minor" #2
sed 's/"output", "text"/"output", "o", "text"/; s/StringVar(/StringVarP(/' "$cmd/root.go" >"$tmp/x" && mv "$tmp/x" "$cmd/root.go"
merge release:patch "shorthand under patch" #3
sed 's/text, json/text, json, yaml/' "$cmd/root.go" >"$tmp/x" && mv "$tmp/x" "$cmd/root.go"
merge release:patch "output format under patch" #4
echo '		"name": "search",' >>cli/treemand/mcp/tools.go
merge "" "MCP tool without a label" #5
git mv "$cmd/cache.go" "$cmd/store.go"
echo '	c.Flags().Bool("fixture", false, "x")' >"$cmd/root_test.go"
echo '	c.Flags().Bool("output-dir", false, "x")' >"$cmd/gendocs.go"
sed 's/Read stdin/Read the help from stdin/' "$cmd/root.go" >"$tmp/x" && mv "$tmp/x" "$cmd/root.go"
echo '	rootCmd.PersistentFlags().StringVarP(&cfgOutput, "output", "o", "text", "Output format")' >"$cmd/helper.go"
merge release:patch "move, reword, tests and gendocs" #6
grep -v '"old"' "$cmd/root.go" >"$tmp/x" && mv "$tmp/x" "$cmd/root.go"
merge release:patch "flag removed under patch" #7
echo readme >README.md
merge release:minor "minor without new surface" #8
echo more >>README.md
merge "" "docs without a label" #9
grep -v '"stdin"' "$cmd/root.go" >"$tmp/x" && mv "$tmp/x" "$cmd/root.go"
merge "" "flag removed without a label" #10
rm "$cmd/presets.go"
merge release:patch "Revert abc1234: failed production verification" #11

run() { python3 -I "$probe" "$@" >"$tmp/out.json" 2>"$tmp/err"; }
run || { echo "FAIL  probe exited non-zero"; cat "$tmp/err"; exit 1; }
check "a flag under release:patch disagrees" 'd[1]["added"] == ["flag --stdin"] and d[1]["verdict"] == "patch_adds_surface"'
check "a second command of the same name under release:minor agrees" '2 not in d'
check "a new shorthand counts as a flag" 'd[3]["added"] == ["flag -o"]'
check "a new output format counts" 'd[4]["added"] == ["output format yaml"]'
check "an MCP tool without a release label is reported" 'd[5]["added"] == ["MCP tool search"] and d[5]["verdict"] == "unlabelled_adds_surface"'
check "moved code, help wording, a flag registered twice, tests and gendocs add nothing" '6 not in d'
check "a removed flag under release:patch is a breaking change" 'd[7]["removed"] == ["flag --old"] and d[7]["verdict"] == "patch_removes_surface"'
check "release:minor without new surface is listed for a reader" 'd[8]["verdict"] == "minor_without_surface"'
check "an unlabelled change without new surface agrees" '9 not in d'
check "a removed flag without a release label is reported" 'd[10]["removed"] == ["flag --stdin"] and d[10]["verdict"] == "unlabelled_removes_surface"'
check "a rollback is release:patch whatever it takes back" '11 not in d'
check "the metrics count each kind" 'm == {"pulls_checked": 11, "patch_adds_surface": 3, "patch_removes_surface": 1, "unlabelled_adds_surface": 1, "unlabelled_removes_surface": 1, "minor_without_surface": 1}'

run --last 4
check "--last keeps the most recently merged pull requests" 'm["pulls_checked"] == 4 and list(d) == [10, 8]'

git clone -q --depth 1 "file://$tmp/repo" "$tmp/shallow"
if RELEASE_LABELS_ROOT="$tmp/shallow" run; then
  echo "FAIL  a shallow clone must fail"
  fail=1
elif grep -q "full history" "$tmp/err"; then
  echo "ok    a shallow clone fails and says why"
else
  echo "FAIL  a shallow clone fails without saying why"
  cat "$tmp/err"
  fail=1
fi
exit "$fail"
