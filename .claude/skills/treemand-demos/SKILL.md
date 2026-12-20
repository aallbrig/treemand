---
name: treemand-demos
description: Re-record and review treemand.dev's demo GIFs (the home page's TUI demo and the per-command demos) with task demos, which builds a tagged treemand, records with an empty HOME and checks every recording. Use when a demo looks wrong or stale, a change alters what a demo shows (output, TUI, flags, config, completion), a tape is added or edited, or the Demos workflow fails.
---

# Demos

The site shows VHS recordings of real treemand sessions: `www/treemand/static/demo.gif` (home page, from `demos/home.tape`) and `www/treemand/static/demos/cmd_*.gif` (command pages, from `demos/subcmds/cmd_*.tape`). One program records all of them: `scripts/demos/record.sh`, run as `task demos`.

## When to re-record

- A change alters what a demo shows: tree output, the TUI's layout or keys, `--output` formats, `config`, `cache`, `completion` or `version` text.
- A tape is added or edited, or a page's caption no longer matches its demo.
- You never need to for a version bump: the **Demos** workflow (`.github/workflows/demo.yml`) runs the same program on every push to `main` that touches `cli/`, `demos/` or `scripts/demos/`, and commits the GIFs.

## Record

- `task demos` records every demo; `task demos -- home cmd_tree` records just those (a name is a tape's base name).
- It needs `go`, `git` (with tags: `git fetch --tags`) and VHS v2 (`go install charm.land/vhs/v2@latest`, or `brew install vhs`). The completion demo also needs `zsh`.
- What it does, so you need not reproduce it by hand: it builds treemand with the newest `cli/treemand/v*` tag as its version, puts it first on `PATH`, points `HOME`, `XDG_CONFIG_HOME` and `XDG_CACHE_HOME` at an empty temporary directory (reset before each tape), unsets `TREEMAND_*` and `NO_COLOR`, and writes each GIF and its text frames to `dist/demos/`.
- Only when every recording passes its checks does it copy the GIFs into `www/treemand/static/`. A failure prints `demo-check: <name>: <reason>` and publishes nothing.

## The checks

`scripts/demos/check.sh <tape> <frames.txt>` (tested by `task demos:test`, part of `task ci`) fails a recording when:

| check | why | fix in the tape |
|---|---|---|
| first frame empty (fewer than 2 lines besides a bare prompt) | a GIF that has not looped yet shows its first frame: an empty box reads as broken | type the first command and wait for its output between `Hide` and `Show` |
| a local path (`/Users/`, `/home/`, `/tmp/`, `/var/folders/`, the recorder's `$HOME` ...) | leaks who recorded it and looks unpolished | avoid commands that print absolute paths (`config path`); treemand shows home paths as `~/...` |
| an untagged version (`-g<hash>`, `-dirty`, `dev`) | the page promises released behaviour | record through `task demos`, never with a dev build on `PATH` |
| text too small or too narrow (under 12px in the column the page shows it in: 796px home, 662px command page; or under 80 columns) | unreadable on the page; output wraps mid-word | keep `FontSize`/`Width` in `demos/subcmds/_settings.tape` (17/900, for the 662px docs column) or `home.tape` (16/1000); the page `height` attributes match the tape |

## Review the frames

The checks are a floor, not a review. Before committing re-recorded GIFs:

- Read `dist/demos/<name>.txt`: the screen after each command, frames separated by a line of exactly 80 `─`. Confirm each command's output is what the page says it is.
- Look at the GIF itself, at least its first and last frames: `ffmpeg -loglevel error -i dist/demos/<name>.gif -vf "fps=1,scale=450:-1,tile=3x4" -frames:v 1 <scratch>/sheet.png` makes a contact sheet to read.
- Check the page caption and `alt` text still describe it (`www/treemand/layouts/index.html` for home, `www/treemand/content/commands/<cmd>.md`), and that the `width`/`height` attributes match the tape's `Width`/`Height`.
- Score user-visible changes against the newest `docs/design/*_design_rubric.md` (`task visual:check`).

## Writing a tape

- No `Output` line: the program decides where recordings go. `Require treemand` (and any other tool the tape runs) so a missing tool fails early.
- `Source demos/subcmds/_settings.tape` for command demos. Commands run in `bash`; the completion demo uses `zsh` with `compinit`, because bash completion needs the bash-completion package.
- Run discovery once while hidden (`treemand git > /dev/null`) before a TUI demo, so the first frame shows a finished tree rather than a cold-cache spinner.
- Demo against CLIs every runner has (`git`, `go`); the Demos workflow runs on `ubuntu-latest`.
- A new tape is picked up by name: `demos/subcmds/cmd_<name>.tape` is published as `www/treemand/static/demos/cmd_<name>.gif`.
