#!/usr/bin/env python3
"""release_labels.py: audit release labels against the bump rule (skill: treemand-release-notes).

    release_labels.py [--last N | --all]

Prints one probe result (see scripts/metrics/measure.py) for the last N merged
pull requests (default 100). For each it compares what the code declares before
the merge (the merge commit's first parent) and after it:

- commands: `Use:` of a cobra.Command in cli/treemand/cmd
- flags and their shorthands: the pflag calls in cli/treemand/cmd
- output formats: the list in the help of --output
- MCP tools: the tool names in cli/treemand/mcp

Tests and gendocs.go (a hidden developer command) are left out. Names are
counted, not only listed, so moving code between files changes nothing and a
second command called "list" is still new. A flag counts once per command, so
registering the root command's flags again in a helper adds nothing.

Metrics, each a count of pull requests; `details` names them:
- patch_adds_surface: release:patch, but something above is new.
- patch_removes_surface: release:patch, but something above is gone (breaking).
- unlabelled_adds_surface: no release label, but something above is new.
- unlabelled_removes_surface: no release label, but something above is gone.
- minor_without_surface: release:minor with none of these signals. Often right:
  a new audience surface or a breaking change in behaviour leaves no signal here.

A rollback (scripts/loop/rollback.sh) is release:patch whatever it takes back,
so it always agrees.

Needs `gh` and a clone with full history. RELEASE_LABELS_ROOT points the probe
at another repository (tests).
"""

import argparse
import json
import os
import re
import subprocess
import sys
from collections import Counter
from pathlib import Path
from typing import Any

type Obj = dict[str, Any]

ROOT = Path(os.environ.get("RELEASE_LABELS_ROOT") or Path(__file__).resolve().parents[2])
CMD = "cli/treemand/cmd"
MCP = "cli/treemand/mcp"
WINDOW = 100
EVERY = 100_000

COMMAND = re.compile(r'\bUse:\s*"([\w-]+)')
FLAG = re.compile(
    r"\b(?P<on>\w+)\.(?:Persistent)?Flags\(\)\.(?:Bool|Count|Duration|Float|Int|String|Uint)\w*\("
    r'\s*(?:&[\w.]+,\s*)?"(?P<name>[\w-]+)"(?:,\s*"(?P<short>\w)",)?'
)
# Names the root command goes by; any other receiver is a subcommand's variable.
ROOT_NAMES = {"c", "root", "rootCmd"}
FORMATS = re.compile(r'"Output format: ([\w, ]+)')
TOOL = re.compile(r'"name":\s*"(\w+)"')

# The title scripts/loop/rollback.sh gives its pull request.
ROLLBACK = re.compile(r"^Revert \w+: failed production verification$")

VERDICTS = (
    "patch_adds_surface",
    "patch_removes_surface",
    "unlabelled_adds_surface",
    "unlabelled_removes_surface",
    "minor_without_surface",
)


def git(*args: str) -> str:
    p = subprocess.run(["git", "-C", str(ROOT), *args], check=False, capture_output=True, text=True)
    if p.returncode != 0:
        sys.exit(f"release-labels: git {args[0]} failed (the probe needs full history): {p.stderr.strip()}")
    return p.stdout


def merged_pulls(limit: int) -> list[Obj]:
    """List the last `limit` pull requests merged into main, newest merge first."""
    fields = "number,title,labels,mergedAt,mergeCommit"
    # gh lists by creation, so a long-lived branch needs a wider net than the window.
    args = ["pr", "list", "--state", "merged", "--base", "main", "--limit", str(limit * 2), "--json", fields]
    p = subprocess.run(["gh", *args], check=False, capture_output=True, text=True, cwd=ROOT)
    if p.returncode != 0:
        sys.exit(f"release-labels: gh pr list failed: {p.stderr.strip()}")
    pulls: list[Obj] = json.loads(p.stdout)
    pulls.sort(key=lambda pull: pull["mergedAt"], reverse=True)
    return pulls[:limit]


def sources(commit: str, directory: str) -> str:
    names = git("ls-tree", "--name-only", commit, f"{directory}/").splitlines()
    kept = [n for n in names if n.endswith(".go") and not n.endswith(("_test.go", "/gendocs.go"))]
    return "\n".join(git("show", f"{commit}:{name}") for name in kept)


def surface(commit: str) -> Counter[str]:
    found: Counter[str] = Counter()
    cmd = sources(commit, CMD)
    found.update(f"command {name}" for name in COMMAND.findall(cmd))
    flags: set[tuple[str, str]] = set()
    for flag in FLAG.finditer(cmd):
        on = "root" if flag["on"] in ROOT_NAMES else flag["on"]
        flags.add((on, f"flag --{flag['name']}"))
        if flag["short"]:
            flags.add((on, f"flag -{flag['short']}"))
    found.update(name for _, name in flags)
    for formats in FORMATS.findall(cmd):
        found.update(f"output format {name.strip()}" for name in formats.split(","))
    found.update(f"MCP tool {name}" for name in TOOL.findall(sources(commit, MCP)))
    return found


def verdict(labels: set[str], added: list[str], removed: list[str]) -> str | None:
    # The order plan.sh reads the labels in: minor beats patch.
    if "release:minor" in labels:
        return None if added or removed else "minor_without_surface"
    label = "patch" if "release:patch" in labels else "unlabelled"
    if added:
        return f"{label}_adds_surface"
    return f"{label}_removes_surface" if removed else None


def audit(pull: Obj) -> Obj | None:
    if ROLLBACK.match(pull["title"]):
        return None
    merge = pull["mergeCommit"]["oid"]
    added: list[str] = []
    removed: list[str] = []
    if git("diff", "--name-only", f"{merge}^1", merge, "--", CMD, MCP):
        before, after = surface(f"{merge}^1"), surface(merge)
        added, removed = sorted(after - before), sorted(before - after)
    labels = {label["name"] for label in pull["labels"]}
    kind = verdict(labels, added, removed)
    if kind is None:
        return None
    return {"pr": pull["number"], "title": pull["title"], "verdict": kind, "added": added, "removed": removed}


def main() -> None:
    parser = argparse.ArgumentParser(description="Audit release labels against the bump rule.")
    window = parser.add_mutually_exclusive_group()
    window.add_argument("--last", type=int, default=WINDOW, help="merged pull requests to check (default %(default)s)")
    window.add_argument("--all", action="store_true", help="check every merged pull request")
    args = parser.parse_args()
    pulls = merged_pulls(EVERY if args.all else args.last)
    details = [found for pull in pulls if (found := audit(pull))]
    kinds = Counter(found["verdict"] for found in details)
    metrics = {"pulls_checked": len(pulls)} | {kind: kinds[kind] for kind in VERDICTS}
    print(json.dumps({"probe": "release-labels", "metrics": metrics, "details": details}, indent=2))


if __name__ == "__main__":
    main()
