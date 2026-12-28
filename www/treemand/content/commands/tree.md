---
title: "Tree output"
description: "treemand tree output: how a CLI's subcommands and flags are printed as a command tree, with depth, filter and display options."
weight: 1
---

# Tree output

`treemand <cli>` discovers any CLI's full command hierarchy and renders it as a
color-coded tree. Point it at anything: `git`, `kubectl`, `docker`, `aws`, your
own tools.

{{< demo src="demos/cmd_tree.gif" alt="treemand tree demo" width="900" height="510" >}}

## Basic usage

```bash
# full tree at default depth (3)
treemand git

# limit recursion depth
treemand --depth=2 kubectl

# only show nodes matching pattern
treemand --filter=remote git

# hide nodes matching pattern
treemand --exclude=help git

# subcommands only — no flags or positionals
treemand --commands-only kubectl
```

## Display styles

Four styles, switchable with `--tree-style` or **T** inside the TUI:

```bash
# ▼/▶ icons, name · description [n flags]
treemand --tree-style=default git

# name · description alignment
treemand --tree-style=columns git

# maximum density — names only
treemand --tree-style=compact git

# ├──/└── connectors like the `tree` command
treemand --tree-style=graph git
```

## Icon presets

```bash
# default (▼ ▶ •)
treemand --icons=unicode git

# safe for all terminals (v > -)
treemand --icons=ascii git

# Nerd Font glyphs (requires patched font)
treemand --icons=nerd git
```

## Useful flags

| Flag | Description |
|------|-------------|
| `--depth=N` | Limit recursion depth (default 3; -1 = unlimited) |
| `--filter=<pattern>` | Show only nodes whose name matches |
| `--exclude=<pattern>` | Hide nodes whose name matches |
| `--commands-only` | Hide flags and positional arguments |
| `--full-path` | Show full command paths instead of just names |
| `--no-color` | Disable colored output |
| `--no-cache` | Skip the discovery cache for this run |
| `--timeout=N` | Discovery timeout in seconds (default 30; 0 = no limit) |
| `--strategy=<list>` | Discovery strategies: `help` (default), `man`, `completions` |
