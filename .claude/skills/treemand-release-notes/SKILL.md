---
name: treemand-release-notes
description: Write the "## Release note" line every treemand pull request carries (one user-facing sentence, or none) and choose its release label (release:patch, release:minor or neither). Use when writing, labelling or reviewing a PR, when the PR Body check fails, or for a release-labels finding.
---

# Writing a PR release note

Every PR body has a `## Release note` section (`.github/pull_request_template.md`).
Auto Release copies it verbatim into the GitHub release notes and the
treemand.dev changelog, with no editing in between, so the line you write is
what users read. `sh scripts/release/check_note.sh < body.md` checks it; the
**PR Body** workflow runs the same check on every PR and re-runs on each edit.

1. **Decide the audience.** Would someone who installs treemand, or reads
   treemand.dev, notice this change: different output, a new flag or key, a
   fixed bug, a faster run, a new install path, a changed page? Done when you
   can name what that person sees differently, or know they see nothing.
2. **Nothing to see: write `none`.** Tests, CI, refactors, measurement probes,
   skills, loop machinery and developer docs are `none`. They still appear in
   the GitHub release under *Under the hood*, from the PR title.
3. **Something to see: write one sentence** about the change, from the user's
   side of the screen:
   - Name the thing they touch: the command, flag, key, output format or page.
   - Say what it does now, in plain present or past tense. "Added", "Fixed",
     "now" are good openers.
   - One sentence ending with a full stop; no PR or issue numbers, handles,
     file paths, function or package names.
   - Professional and specific: the facts, without hype or emojis.
4. **Optionally name the changelog group.** The label decides it by default:
   `release:minor` lands under *Added*, `release:patch` under *Fixed*. Start the
   note with `Added:`, `Changed:` or `Fixed:` when the default is wrong, such as a
   patch that changes a default (`Changed:`). The prefix is dropped from the text.

5. **Choose the release label** by the bump rule below.

Done when the section holds exactly one sentence that passes step 3, or `none`,
`check_note.sh` exits 0 on the body, and the PR carries the label the rule gives.

## The bump rule: patch or minor

The label decides the version Auto Release tags. Take the first row that fits
(a rollback is always the last one):

| Label | When the PR |
| --- | --- |
| neither | changes nothing in what users install or run: tests, CI, tooling, skills, docs. |
| `release:minor` | adds a **command**, **flag** (a shorthand such as `-o` counts), **output format** or **audience surface** (a new way in for a group of users, such as `treemand mcp` for agents or an installer for another platform). |
| `release:minor` | breaks something: a command, flag or format is removed or renamed, or a script that worked stops working. |
| `release:patch` | fixes or improves what exists, however large the change; or is a rollback (`scripts/loop/rollback.sh`), whatever it takes back. |

`1.0.0` and every later major version are the maintainer's decision alone;
`scripts/release/plan.sh` refuses to reach them.

Judge what users can now ask for, not the effort or the size of the diff. A new
TUI key, a better parser or a faster run improves something that exists.

| Change | Label | Why |
| --- | --- | --- |
| Add `treemand mcp` | `release:minor` | a new command, and a new audience: agents |
| Add `--output=mermaid` | `release:minor` | a new output format |
| Add `-o` for `--output` | `release:minor` | a new flag spelling that scripts can depend on |
| Rename `--depth` | `release:minor` | breaking: existing scripts fail |
| Parse a help layout that gave an empty tree | `release:patch` | discovery already existed; it now reads more |
| Filter the flag picker as you type | `release:patch` | improves an existing dialog |
| Change the default of `--depth` | `release:patch`, note prefixed `Changed:` | the flag exists; scripts that pass it are unaffected |
| Rewrite a module, same behaviour | neither | users see no change |

## Auditing past labels

`task release:labels -- --findings` compares the commands, flags, output formats
and MCP tools before and after each of the last 100 merged PRs, and lists those
whose label disagrees with the rule. For the whole history run
`python3 -I scripts/metrics/release_labels.py --all`.

- `patch_adds_surface`, `patch_removes_surface`, `unlabelled_adds_surface`,
  `unlabelled_removes_surface`: the label was wrong. A published version is never retagged: tell the maintainer in
  the next PR that touches the area, and label by the rule from here on.
- `minor_without_surface`: read the PR. It is right for an audience surface or a
  breaking change in behaviour, which leave no signal in the code; otherwise it
  was a patch.

## Examples

| Change | Good | Bad, and why |
| --- | --- | --- |
| New TUI key | `Press y in the TUI to copy the built command to the clipboard.` | `Add yank keybinding to TreeModel.Update` (code names, not what a user does) |
| Parser fix | `Fixed missing subcommands for CLIs whose help lists them under "Available Commands:".` | `Fix #212` (says nothing without clicking through) |
| Behaviour change | `Changed: --depth now defaults to 3 so huge CLIs print quickly.` | `Changed depth default` (no value, no reason) |
| Site page | `The installation page shows the steps for your operating system first.` | `Improved the website!!! 🚀` (vague, hype) |
| Speed-up | `treemand starts about twice as fast on CLIs with hundreds of subcommands.` | `Perf work in discovery cache` (an internal area, not an effect) |
| Refactor | `none` | `Split TreeModel.Left into helpers` (users see no change) |
| CI or tests | `none` | `Made CI greener` |
