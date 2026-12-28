---
title: "Getting started"
description: "Run treemand on git, kubectl or any CLI: print a command tree, explore it interactively, pipe JSON, and build a command."
---

# Getting started

**Install first:** follow [Installation](../installation/) for your system, then
check it works with `treemand version`.

## Explore any CLI

Point treemand at a CLI tool and it maps out the full command hierarchy. Try
it on treemand itself, one level deep:

{{< example "tree" >}}

Each row is a subcommand (`•`, or `▼` when it has children shown), its
positional arguments in `<angle brackets>`, its flags in `[brackets]` (a count
when there are many), and the first line of its description. The same works
for any CLI on your `PATH`:

```bash
# explore git
treemand git

# explore kubectl
treemand kubectl

# explore the AWS CLI
treemand aws

# introspect treemand itself
treemand treemand
```

## Output formats

treemand produces three output formats — a human-readable tree for your
terminal, plus JSON and YAML for piping into scripts and tools:

```bash
# colored ASCII tree (default)
treemand git

# JSON — full tree with flags, descriptions
treemand --output=json git

# YAML — same structure, easier to scan
treemand --output=yaml git
```

JSON/YAML include the complete tree: subcommand names, descriptions, flags
with types, and positional arguments.

{{< demo src="demos/cmd_output.gif" alt="treemand printing git's tree as JSON, piping it to jq, then printing YAML" width="900" height="510" >}}

Pipe JSON to `jq`:

```bash
# list all subcommands
treemand --output=json git | jq '.children[].name'
```

## Tree display styles

The interactive TUI (below) draws its tree in four styles. Pick one with
`--tree-style` when you launch it, or press **T** inside to cycle through
them. Printed output (without `-i`) always uses the tree shown above.

```bash
# ▼/▶ icons, name · description [n flags]
treemand -i --tree-style=default git

# name · description — table alignment
treemand -i --tree-style=columns git

# no icons, no flags — maximum density
treemand -i --tree-style=compact git

# ├──/└── connectors like `tree`
treemand -i --tree-style=graph git
```

## Useful flags

```bash
# limit tree depth (default: 3; -1 = unlimited)
treemand --depth=2 kubectl

# only show matching nodes
treemand --filter=remote git

# exclude nodes by name
treemand --exclude=help git

# subcommands only, no flags
treemand --commands-only kubectl

# disable color
treemand --no-color git

# ASCII-safe icons (no Unicode)
treemand --icons=ascii git

# Nerd Font icons (requires patched font)
treemand --icons=nerd git

# read a help text instead of running the CLI (in PowerShell, Get-Help works too:
# Get-Help Get-ChildItem | treemand --stdin Get-ChildItem)
docker --help | treemand --stdin docker

# bypass the discovery cache
treemand --no-cache git
```

## Stub nodes

Large CLIs (aws: 400+ services, gcloud: 300+ groups) would take minutes to
fully explore. treemand creates **stub nodes** `(…)` for commands with many
children, then discovers them lazily when you expand them in the TUI.

```bash
# discover stubs one level deep before printing (slow on huge CLIs)
treemand --expand-stubs=1 aws

# force full eager discovery (slow)
treemand --stub-threshold=500 aws
```

## Interactive TUI (`-i`)

```bash
treemand -i git
```

{{< demo src="demos/cmd_interactive.gif" alt="treemand's interactive TUI on git: moving through the tree, picking a command, adding a flag, cycling tree styles and opening the key help" width="900" height="510" >}}

The TUI gives you a live explorer with three panes:

- **Preview bar** (top) — shows the command you're building, updated live
- **Tree pane** (left) — the command hierarchy you navigate
- **Help pane** (right, toggle with `H`) — shows `--help` output for the
  selected node

### Tutorial: build `git commit --message="fix bug" --all`

Here's a step-by-step walkthrough of assembling a command interactively:

**1. Launch the TUI:**

```bash
treemand -i git
```

You see the git command tree. The root `git` node is selected.

**2. Navigate to `commit`:**

Press `↓` (or `j`) to move down to the `commit` subcommand.

**3. Pick the command:**

Press `Enter` on `commit`. The preview bar at the top now reads:
`► git commit`

**4. Add the `--message` flag:**

Press `f` to open the **flag picker**. You see all flags for `git commit`.
Type `mess` to filter, then press `Enter` on `--message`. Since `--message`
takes a string value, an **input prompt** appears. Type `fix bug` and
press `Enter`.

Preview bar now reads: `► git commit --message=fix bug`

**5. Add the `--all` flag:**

Press `f` again, find `--all` (a boolean flag), and press `Enter`. It gets
added directly — no input prompt needed for boolean flags.

Preview bar: `► git commit --message=fix bug --all`

**6. Copy or run:**

Press `Ctrl+E`. The Execute modal appears:

- **Copy** — copies the command to your clipboard
- **Run** — executes the command in your shell, after you confirm it

Press `c` to copy. Press `r` or `Enter` to run: treemand asks
`Run git commit --message=fix bug --all?` and runs it only when you press `y`.
`n` or `Enter` goes back to the modal, and `Esc` cancels.

### Keyboard reference

| Key | Action |
|-----|--------|
| `↓`/`↑` or `j`/`k` | Navigate tree (cursor only — never auto-expands) |
| `→` or `l` | Expand a node and stay on it; press again to enter children |
| `←` or `h` | Collapse a node and stay on it; press again to go to parent |
| `Shift+→` / `Shift+←` | Expand / collapse entire subtree |
| `Enter` | Pick a command / add a flag / fill a positional |
| `f` | Open flag picker (type to filter) |
| `S` | Toggle section headers (Sub commands, Flags, Inherited flags) |
| `T` | Cycle display style (default → columns → compact → graph) |
| `H` | Toggle help pane |
| `/` | Fuzzy filter |
| `Backspace` | Remove last token from preview |
| `Ctrl+K` | Clear the entire preview bar; press again to restore it |
| `Ctrl+E` | Copy the assembled command, or run it after asking |
| `Ctrl+R` | Recent commands; `Enter` loads one into the preview |
| `Ctrl+O` | Saved presets: `Enter` loads one, `a` saves the assembled command under a name, `x` deletes one |
| `,` | Settings: every `treemand config` key with its value and source; `Enter` edits one and writes it to the config file |
| `Ctrl+S` | Cycle navigation scheme (arrows → vim → WASD) |
| `R` | Re-discover / refresh children of selected node |
| `?` | Show all key bindings in a scrollable overlay |
| `q` / `Esc` | Quit |

> **Tip:** Press `?` inside the TUI to see the full key binding reference
> at any time.

## Configuration

treemand reads `~/.config/treemand/config.yaml` (XDG standard) or
`~/.treemand/config.yaml` as a fallback.

```yaml
# ~/.config/treemand/config.yaml
# unicode (default) | ascii | nerd
icons: ascii

# max chars before description is truncated
desc_line_length: 80

# subcommand count before switching to stub nodes
stub_threshold: 150

colors:
  subcmd: "#5EA4F5"
  flag: "#50FA7B"
```

Precedence: **CLI flags > environment variables > config file > defaults**

## Caching

Results are cached in `~/.treemand/cache.db`, so a CLI is crawled once: the entry is reused until the CLI's executable changes (or 30 days pass), and commands you expand in the TUI are saved with it.

```bash
# bypass cache
treemand --no-cache git

# re-crawl now and update the cache
treemand --refresh git

# custom cache dir
TREEMAND_CACHE_DIR=/tmp/treemand treemand git

# show cached CLIs
treemand cache list

# clear one entry
treemand cache clear git
```

## Discovery strategies

```bash
# default: --help recursion
treemand -s help git

# man page parser (richer descriptions)
treemand -s man git

# combine strategies, merge results
treemand -s help,man git

# fill gaps from the installed completion script
treemand -s help,scripts ruff
```
