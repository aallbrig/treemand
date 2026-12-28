# <img src="www/treemand/static/icon.svg" alt="" width="28" height="28"> treemand — explore CLIs as trees, build commands interactively

[![Latest release](https://img.shields.io/github/v/release/aallbrig/treemand?sort=semver)](https://github.com/aallbrig/treemand/releases/latest)
[![Go version](https://img.shields.io/badge/go-1.25%2B-blue)](https://go.dev/dl/)
[![CI](https://img.shields.io/github/actions/workflow/status/aallbrig/treemand/ci.yml?branch=main)](https://github.com/aallbrig/treemand/actions)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

🌐 **Website & docs:** https://treemand.dev

treemand introspects any CLI tool's `--help` output and maps its entire
command hierarchy into a navigable tree. Two modes:

- **Static** — print a colored ASCII tree to your terminal (or pipe JSON/YAML for scripting)
- **Interactive** (`-i`) — keyboard-driven TUI to explore commands, pick flags, and assemble + copy/run a full CLI invocation

![treemand demo](https://treemand.dev/demo.gif)

## Install

```bash
# One line (Linux, macOS): checksum-verified, installs to ~/.local/bin, no sudo.
# Read it first: https://treemand.dev/install.sh  (options: --help)
# Verifies the release signature when cosign is installed.
curl -fsSL https://treemand.dev/install.sh | sh
# Later: treemand update  (same checks; --check only reports)

# Windows (PowerShell): the same checks, installs for your user, no administrator rights.
irm https://treemand.dev/install.ps1 | iex

# Homebrew (macOS / Linux) — tap: https://github.com/aallbrig/homebrew-tap
brew tap aallbrig/tap && brew install treemand


# Pre-built binaries: https://treemand.dev/installation/  (mirrored at https://github.com/aallbrig/treemand/releases)
# Step-by-step for your OS, with copy buttons: https://treemand.dev/installation/

# From source
git clone https://github.com/aallbrig/treemand.git && cd treemand && task install
```

## Quick Start

```bash
treemand git                       # colored ASCII tree
treemand -i kubectl                # interactive TUI
treemand --output=json docker      # machine-readable JSON
treemand --output=yaml gh          # YAML (same structure as JSON)
treemand --tree-style=graph git    # classic ├──/└── connectors
```

## Output Formats

treemand supports seven output formats: a human-readable tree, JSON and YAML
for scripting and tooling integration, a self-contained HTML page to share,
Markdown for a README or wiki, a Mermaid diagram of the commands, and a
[usage](https://usage.jdx.dev) spec for completions, docs and man pages:

```bash
treemand git                       # default colored tree
treemand --output=json git         # JSON — pipe to jq, store, diff
treemand --output=yaml git         # YAML — same structure, friendlier to read
treemand --output=html git > git.html  # one page: collapsible tree, search, no network
treemand --output=markdown gh > GH.md  # Markdown: command outline and flag tables
treemand --output=mermaid --depth=1 kubectl  # Mermaid flowchart; renders on GitHub
treemand --output=usage gh > gh.usage.kdl    # usage spec (KDL) for the usage CLI
```

JSON/YAML output includes the full tree: subcommand names, descriptions, flags
(with types), positional arguments, and children — everything treemand discovers.

## Tree Display Styles

Cycle through styles interactively with **T** inside the TUI, or set one from
the command line:

```bash
treemand --tree-style=default git     # icons, description and flag count (baseline)
treemand --tree-style=columns git     # name · description — table-like alignment
treemand --tree-style=compact git     # no icons, no flags — maximum density
treemand --tree-style=graph git       # ├──/└── connectors like the `tree` command
```

## Interactive TUI (`-i`)

```bash
treemand -i git
```

The TUI lets you **browse a CLI's command tree and assemble a specific command**
step by step. Here's the workflow:

1. **Navigate** — use `↓`/`↑` (or `j`/`k` in vim mode) to browse subcommands
2. **Expand / Collapse** — `→` expands a node; press again to enter its children. `←` collapses.
3. **Pick a command** — press `Enter` on any subcommand to set it in the preview bar
4. **Add flags** — press `f` to open the flag picker, or navigate to a flag row and press `Enter`
5. **Add positionals** — press `Enter` on a positional argument row to fill in a value
6. **Execute or copy** — press `Ctrl+E` to copy the assembled command or run it directly

The preview bar at the top updates live as you build the command.

### Key Bindings

| Key | Action |
|-----|--------|
| `↓`/`↑` or `j`/`k` | Navigate (never auto-expands — you control what opens) |
| `→` or `l` | Expand node (first press); enter first child (second press) |
| `←` or `h` | Collapse node (first press); go to parent (second press) |
| `Shift+→`/`Shift+←` | Expand / collapse entire subtree |
| `PgUp`/`PgDn` or `Ctrl+U`/`Ctrl+D` | Move up / down a screenful (handy on 400-command CLIs like `aws`) |
| `gg` / `G` | Jump to top / bottom of tree |
| `Space` | Toggle expand / collapse |
| `Enter` | Set command in preview / add flag / fill positional |
| `f` / `F` | Open flag picker (type to filter) |
| `e` / `E` | Expand all / collapse all |
| `S` | Toggle section headers (Sub commands, Flags, etc.) |
| `t` / `T` | Cycle display style (default → columns → compact → graph) |
| `H` / `Ctrl+P` | Toggle help pane (uppercase `H` only; lowercase `h` is Left in vim mode) |
| `m` | Show / hide the command's raw help in the help pane (hidden by default when the pane is narrow) |
| `Tab` / `Shift+Tab` | Cycle pane focus |
| `/` | Fuzzy filter |
| `n` / `N` | Next / previous search match |
| `d` / `D` | Open docs URL in browser |
| `Ctrl+K` | Clear the preview bar; press again to restore it |
| `Ctrl+E` | Copy or execute the assembled command |
| `Ctrl+S` | Cycle navigation scheme (arrows → vim → WASD) |
| `r` / `R` | Re-discover / refresh children of selected node |
| `?` | Show all key bindings (also named in the footer: `?:keys`) |
| `q` / `Esc` | Quit |

### Mouse Support

Click a node to select it, click `▶`/`▼` to toggle, scroll to navigate.

## Useful Flags

```bash
treemand --depth=2 kubectl         # limit recursion depth
treemand --filter=remote git       # only nodes matching pattern
treemand --exclude=help git        # exclude nodes matching pattern
treemand --commands-only kubectl   # hide flags and positionals
treemand --icons=ascii git         # ASCII-safe icons (▼ → v, • → -)
treemand --icons=nerd git          # Nerd Font glyphs (requires patched font)
treemand --no-color git            # disable color output
treemand --no-cache git            # bypass the discovery cache
treemand --refresh git             # re-crawl git and update its cache entry
```

## Scripting

treemand is safe to use in pipelines.

```bash
treemand --output=json git | jq '.children[].name'   # machine-readable tree (json or yaml)
treemand git | less -R                               # plain text when piped
docker --help | treemand --stdin docker              # parse a help text, run nothing
```

- **Help text from stdin.** `--stdin` parses the help text piped in as the root of the tree and
  runs nothing, so it maps a CLI that is not installed here, one on another machine or in a
  container, or a saved help text (handy for bug reports). The subcommands it lists stay stubs
  (`discovered: false`), since their own help is never read. It works with every `--output`
  format, skips the cache, and cannot be combined with `-i` or `--expand-stubs`, which run the CLI.

- **Output goes to stdout, messages to stderr.** Errors never write to stdout, so a pipe only ever
  sees a complete result. The progress spinner and the "undiscovered subcommands" note use stderr.
- **Color is on only when stdout is a terminal.** Piped output has no escape codes. Set
  [`NO_COLOR`](https://no-color.org) (to any value) or pass `--no-color` to turn color off on a
  terminal too.
- **Bounded runs.** `--timeout=SECONDS` limits discovery of a CLI that hangs, and a CLI that prints
  a flood of help text is read only up to 1MB. `--timeout=0` removes the overall limit, but each
  help command keeps its own; a negative value is a usage error.

### Exit codes

| Code | Meaning | Examples |
|------|---------|----------|
| `0` | Success | the tree was printed; also when `--filter` matches no command, which prints nothing on stdout and says so on stderr |
| `1` | Runtime failure | the CLI is not on `PATH` or is on the never-run list; discovery could not run; the CLI's own help timed out, even after one retry |
| `2` | Usage error | no CLI name, more than one, an unknown flag, a bad flag value, an unknown `--output` format or shell, `-i` without a terminal |

A usage error prints what was wrong plus a hint, for example `treemand` alone prints
`Error: missing CLI name` and shows `treemand git` as an example.

## Shell completion

One step per shell (open a new shell afterwards):

```bash
# bash
mkdir -p ~/.local/share/bash-completion/completions
treemand completion bash > ~/.local/share/bash-completion/completions/treemand
# zsh: add this line to ~/.zshrc (after compinit)
source <(treemand completion zsh)
# fish
treemand completion fish > ~/.config/fish/completions/treemand.fish
# PowerShell
treemand completion powershell | Out-String | Invoke-Expression
```

`treemand completion <shell> --help` shows the same steps, and `treemand completion` with no shell
lists the supported ones. Completion also suggests CLI names from your `PATH`.

## Man page

Release archives and the Homebrew formula install `treemand.1` (`man treemand`). From a source
checkout, generate it with `treemand gendocs --output-dir ./docs` and read it with `man ./docs/man/treemand.1`.

## Tested CLIs

Parser quality is guarded by a corpus of sanitized root `--help` captures of real CLIs in
`cli/treemand/discovery/testdata/corpus/`, chosen to cover every common way CLIs print help
(see `docs/research/20261115_194227_UTC_cli_cross_section.md`). `task ci` checks each capture two ways:

- **regression baseline**: a change must not lose subcommands, flags or a description;
- **ground truth** (`expect.json`): the commands and flags each CLI really has. Known parser gaps are
  listed there with their issue, so the corpus shows what treemand gets wrong as well as what it gets right.

Covered, by help-text family:

- **Go / cobra**: `kubectl`, `gh`, `docker`, `helm`, `hugo`, `k9s`, `golangci-lint`
- **Go / stdlib flag and hand-written**: `go`, `gofmt`, `task`
- **Go / mitchellh/cli and kingpin**: `terraform`, `promtool`
- **Rust / clap**: `uv`, `ruff`, `pnpm`, `rg`, `fd`, `bat`
- **Python / argparse and custom**: `pip`, `pipx`, `ansible`, `pre-commit`, `aws`, `http`
- **Python / click and cleo**: `black`, `flask`, `poetry`
- **Node**: `npm`, `node`, `yarn`, `eslint`, `jest` (yargs), `heroku` (oclif)
- **Ruby**: `gem`, `ruby`, `bundle`, `thor`
- **Java / .NET**: `java`, `keytool`, `mvn`, `dotnet`
- **GNU getopt**: `tar`, `grep`, `sed`, `ls`, `find`, `rsync`, `wget`, `curl`
- **Hand-written C and odd shapes**: `git`, `openssl`, `ffmpeg`, `ip`, `tmux`, `systemctl`,
  `journalctl`, `ssh`, `jq`, `make`, `cmake`, `apt`
- **Multi-call binaries**: `busybox`
- **macOS**: `brew`, `xcrun`, `networksetup`, and the BSD tools `tar@bsd`, `ls@bsd`, `sed@bsd`,
  `find@bsd` (a name after `@` is a variant: the same tool's other help text)
- **Windows**: `robocopy`, `xcopy`, `tasklist`, `ipconfig`, `netsh`, `powercfg`,
  `schtasks`, `findstr`, `winget`, and PowerShell's `Get-Help -Full` output for `Get-ChildItem`

CLIs this machine may not have (terraform, promtool, the clap, click, cleo, yargs, oclif and thor
tools, Maven) come from the `cli-zoo` container (`test/cli-zoo/`): `task zoo:smoke` runs full discovery
of each one, isolated from your machine, and `task zoo:capture` refreshes their fixtures.

## How treemand compares

Other tools turn `--help` into a tree: [helptree](https://pkg.go.dev/github.com/kwrkb/helptree) (Go),
[cli-tree](https://www.pkgstats.com/pkg:@crafter/cli-tree) (JS), [mandible](https://docs.rs/crate/mandible/0.2.0)
and [te-cli](https://docs.rs/te-cli/0.1.0) (Rust). A fair summary, from their published documentation
(we have not run them side by side yet, so these are their claims):

- **Where treemand is ahead:** it both browses the tree *and* assembles and runs the command, works
  in a browser (the Try page), caches results so repeat runs are instant, prints JSON and YAML, runs on
  Windows, and publishes its quality evidence (the [tested CLIs](#tested-clis) corpus, fuzzing and
  end-to-end tests).
- **Where peers are ahead:** mandible reads more sources (completion scripts, native protocols, user
  overrides), has a `--doctor` report and never probes destructive tools; helptree and mandible open
  instantly and fill the tree in (treemand waits for discovery); cli-tree reads help text from stdin and
  can write HTML; te-cli keeps command history and presets; mandible ships `.deb` and `.rpm` packages.

Each of those gaps is a tracked issue. The full comparison with sources is in
[docs/research](docs/research/20261110_002254_UTC_landscape.md).

## What treemand runs

Discovery starts the target CLI only to read its help: `--help`, `-h`, `help <command>`, `--version`,
a cobra CLI's `__complete`, and `list-commands` only for a CLI whose help documents it. It never runs
a discovered command unless you assemble one in the TUI and confirm it (`Ctrl+E`).

- **A throwaway home for every probe.** Each run of the CLI gets a fresh directory for `HOME`, the
  XDG config, cache, data and state directories and `TMPDIR` (`USERPROFILE`, `APPDATA` and
  `LOCALAPPDATA` on Windows), removed when it exits, so a tool that writes config or caches on start
  leaves nothing in yours. Stdin is closed. Version-manager roots that already exist under your home
  (pyenv, rbenv, nvm, asdf, mise, rustup and cargo, `GOPATH` and similar) stay pointed at it so shims
  still resolve. Commands a tool reads from your home, such as git aliases or gh extensions, do not
  appear in the tree.
- **Tools it never runs.** `kill`, `pkill`, `killall`, `killall5`, `skill`, `xkill`, `reboot`,
  `shutdown`, `halt`, `poweroff`, `init`, `telinit`, `taskkill`, `tskill` and `logoff` are refused
  with exit code 1, by name or through a link to one, since some versions act on arguments they do
  not understand. To browse one, pipe its help in instead: `man kill | treemand --stdin kill`.

## Cache

Discovered trees are cached in SQLite (`~/.treemand/cache.db`). A cache hit is near-instant (about
30ms for `aws`, 422 services) because it never starts the CLI: entries are keyed on the executable on
disk (its path, size and modification time), so upgrading a tool, by replacing the file or repointing a
symlink, refreshes its entry on the next run. Commands you expand in the TUI (`-i`) are saved back to
the entry, so the next run starts with them. Entries are trusted for 30 days (`cache_ttl_hours`, `0`
= until the CLI changes); `--refresh` re-crawls a CLI now.

```bash
treemand cache list                # show cached CLIs
treemand cache clear git           # clear one entry
treemand cache clear               # clear all entries
```

## Doctor

When a tree looks wrong or a run is slow, `treemand doctor <cli>` discovers the CLI afresh and reports
how it went: strategy and help form, node count, commands without a description or flags, undiscovered
stubs, commands whose help failed, and the slowest help probes. Paste the text into a bug report, or
use `--output=json` in scripts.

```bash
treemand doctor git
treemand doctor --output=json kubectl | jq .slowest_probes
```

## Configuration

treemand uses an optional YAML config file. Settings cascade:
**CLI flags > environment variables (`TREEMAND_*`) > config file > defaults**.

```bash
treemand config                    # show current config with file location
treemand config view               # same as above
treemand config validate           # check for errors/warnings
treemand config validate --strict  # treat warnings as errors
treemand config get icons          # print a value
treemand config set icons nerd     # set a value (keeps the file's comments)
treemand config set depth 5        # set tree depth
treemand config init               # create default config with comments
treemand config path               # print config file path
treemand config edit               # open in $EDITOR
```

Config file locations (searched in order):
1. `$XDG_CONFIG_HOME/treemand/config.yaml` (typically `~/.config/treemand/`)
2. `$HOME/.treemand/config.yaml`

If no config file exists, built-in defaults are used. Run `treemand config init`
to create a commented default config.

See [`docs/features/config.md`](docs/features/config.md) for full documentation.

## Development

```bash
task dev          # run tests + install binary (recommended dev loop)
task test         # run all tests
task lint         # run golangci-lint
task precommit    # pre-commit gate: gitleaks, lint scoped to staged files
task fix          # auto-fix formatting and lint issues
task build        # compile local binary
```

Make targets mirror the Taskfile and remain available:
`make dev`, `make test`, `make lint`, `make build`.

### Dev host setup and git hooks

```bash
sh scripts/dev/setup.sh            # report missing tools and hook state (changes nothing)
sh scripts/dev/setup.sh --install  # install them (brew, apt or dnf) and the git hooks
```

The pre-commit hook checks what is staged (gitleaks, and lint scoped to the
staged files) in seconds; the commit-msg hook checks the subject and trailers;
the pre-push hook runs the ratchets, coverage floors and race tests on every
branch, skipping what `task ci` already proved for the same tree. See [CONTRIBUTING.md](CONTRIBUTING.md#dev-host-setup-macos-or-linux).

## License

[MIT](LICENSE) © aallbrig
