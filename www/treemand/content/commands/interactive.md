---
title: "Interactive TUI"
description: "The interactive treemand TUI: navigate a command tree, filter and search, pick flags and values, and copy or run the command you build."
weight: 3
---

# Interactive TUI

The interactive mode (`-i`) launches a full-screen terminal explorer with three panes:
a live **preview bar**, a navigable **tree pane**, and a **help pane** that shows
`--help` output for the currently selected node.

{{< demo src="demos/cmd_interactive.gif" alt="treemand TUI demo" width="900" height="510" >}}

## Launch

```bash
treemand -i git
treemand -i kubectl
treemand -i docker
```

The TUI opens at once, even when the CLI is slow to answer, and the tree grows as discovery reads each command; you can browse, filter and search what is already there. It starts with the first level of commands listed and the first one selected; `gg` goes to the CLI itself, for its own help and flags. The rest is discovered in the background: the status bar shows `discovering… 37/233`, and commands fill in without moving your selection. A command whose help could not be read is marked `⚠`, the help pane says why, and the status bar keeps a `partial tree ⚠1` label with the number of them; press `R` on one to try it again. Everything discovered is cached, so the next run opens complete. If you quit early, the next run picks up where this one stopped.

## Workflow

1. **Navigate** — `↓`/`↑` (or `j`/`k`) to browse; cursor never auto-expands
2. **Expand** — `→` opens a node, press again to enter its children
3. **Pick a command** — `Enter` sets it in the preview bar
4. **Add flags** — `f` to open the flag picker; `Enter` on a flag row adds it directly
5. **Fill positionals** — `Enter` on a positional row opens an input prompt
6. **Copy or run** — `Ctrl+E` opens the Execute modal: `c` copies to the clipboard; `r` or `Enter` asks `Run <command>?`, and only `y` runs it

## Key bindings

### Navigation

| Keys (arrows) | Keys (vim) | Keys (WASD) | Action |
|---------------|------------|-------------|--------|
| `↑` / `↓` | `k` / `j` | `w` / `s` | Move up / down |
| `→` | `l` | `d` | Expand node; enter children on 2nd press |
| `←` | `h` | `a` | Collapse node; go to parent on 2nd press |
| `Shift+→` | `Shift+→` | `Shift+→` | Expand entire subtree |
| `Shift+←` | `Shift+←` | `Shift+←` | Collapse entire subtree |
| `gg` | | | Jump to top |
| `G` | | | Jump to bottom |

Toggle navigation scheme with **Ctrl+S** (arrows → vim → WASD).

### Tree

| Key | Action |
|-----|--------|
| `/` | Fuzzy filter tree nodes, best match first, with a count of matches (`Esc` clears, `Enter` keeps the filter and goes to the best match) |
| `Ctrl+F` | Global fuzzy finder over commands, flags, args and help text; `Tab` indexes undiscovered nodes |
| `n` / `N` | Next / previous search match |
| `e` / `E` | Expand all / collapse all |
| `R` | Re-discover / refresh children of selected node |
| `S` | Toggle section headers |
| `T` | Cycle display style |

### Building commands

| Key | Action |
|-----|--------|
| `Enter` | Set command / add flag / fill positional |
| `f` | Open flag picker (type to filter) |
| `Backspace` | Remove last token from preview |
| `Ctrl+K` | Clear the entire preview bar; press again to restore it |
| `Ctrl+E` | Copy the assembled command, or run it after asking |
| `Ctrl+R` | Recent commands; `Enter` loads one into the preview |
| `Ctrl+O` | Saved presets: `Enter` loads one, `a` saves the assembled command under a name, `x` deletes one |

### View

| Key | Action |
|-----|--------|
| `H` / `Ctrl+P` | Toggle help pane |
| `m` | Show / hide the command's raw help in the help pane (hidden by default when the pane is narrow) |
| `Tab` / `Shift+Tab` | Cycle pane focus |
| `,` | Settings: every `treemand config` key with its value and source; `Enter` edits one and writes it to the config file |
| `d` / `D` | Open docs URL in browser |
| `?` | Show all key bindings (scrollable overlay) |
| `q` / `Esc` | Quit |

## Mouse support

Click any node to select it, click `▶`/`▼` to expand/collapse, and scroll to
navigate. Click the preview bar to focus it for direct text editing.

## Navigation schemes

treemand supports three keyboard navigation schemes. Press **Ctrl+S** to cycle:

| Scheme | Move | Expand | Collapse |
|--------|------|--------|----------|
| Arrows (default) | `↑`/`↓` | `→` | `←` |
| Vim | `j`/`k` | `l` | `h` |
| WASD | `w`/`s` | `d` | `a` |
