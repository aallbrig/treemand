"""Print one install channel's commands from the site's install.yaml.

Usage: python3 -I scripts/install_steps.py <install.yaml> <os-id> <channel title>

Prints the commands one per line, as the Installation page shows them. The
file's layout is regular (os list, channels, commands), so this reads it
line by line rather than needing a YAML library.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

OS_ID = re.compile(r"\s*- id:\s*(\S+)")
TITLE = re.compile(r"\s*- title:\s*(.+?)\s*$")
COMMANDS = re.compile(r"\s*commands:\s*$")
ITEM = re.compile(r"\s*- (.+?)\s*$")
USAGE = "usage: install_steps.py <install.yaml> <os-id> <channel title>"


def steps(lines: list[str], want_os: str, want_title: str) -> list[str]:
    os_id: str | None = None
    title: str | None = None
    in_cmds = False
    out: list[str] = []
    for line in lines:
        if m := OS_ID.match(line):
            os_id, title, in_cmds = m.group(1), None, False
        elif m := TITLE.match(line):
            title, in_cmds = m.group(1), False
        elif COMMANDS.match(line):
            in_cmds = True
        elif (m := ITEM.match(line)) and in_cmds:
            if (os_id, title) == (want_os, want_title):
                out.append(m.group(1))
        else:
            in_cmds = False
    return out


def main(argv: list[str]) -> int:
    try:
        path, os_id, title = argv[1:]
    except ValueError:
        print(USAGE, file=sys.stderr)
        return 2
    lines = Path(path).read_text(encoding="utf-8").splitlines()
    for cmd in steps(lines, os_id, title):
        print(cmd)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
