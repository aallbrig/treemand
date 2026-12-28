---
title: "Output formats: JSON, YAML, HTML, Markdown, Mermaid and usage"
linkTitle: "Output formats"
description: "treemand output formats: text, JSON, YAML, a shareable HTML page, Markdown for READMEs, a Mermaid diagram and a usage spec, with examples for scripts and jq."
weight: 2
---

# Output formats: JSON, YAML, HTML, Markdown, Mermaid and usage

treemand can emit the discovered tree as JSON or YAML for scripting, diffing,
and integration with other tools, as one HTML page to share, as Markdown for a
README or wiki, as a Mermaid diagram of its commands, or as a usage spec
that generates completions, docs and man pages.

{{< demo src="demos/cmd_output.gif" alt="treemand JSON/YAML output demo" width="900" height="510" >}}

## Usage

```bash
# full tree as JSON
treemand --output=json git

# full tree as YAML
treemand --output=yaml git

# default colored text tree
treemand --output=text git

# self-contained HTML page
treemand --output=html git > git.html

# Markdown document
treemand --output=markdown gh > GH.md

# Mermaid diagram
treemand --output=mermaid --depth=1 gh

# usage spec
treemand --output=usage gh > gh.usage.kdl
```

## HTML page

`--output=html` writes one self-contained file you can attach to a pull
request, drop into a wiki or open from disk:

- a collapsible tree (`<details>` lists, so it works with scripts off)
- a search box that narrows the tree to matching commands and descriptions
- each command's positionals and own flags, with value types
- light and dark themes that follow the system setting
- no network: styles and script are inline, and the page's
  Content-Security-Policy blocks every fetch

`--depth`, `--filter`, `--exclude` and `--commands-only` shape the page just as
they shape the text tree:

```bash
treemand --output=html --depth=2 kubectl > kubectl.html
treemand --output=html --commands-only --filter=remote git > git-remote.html
```

## Markdown

`--output=markdown` writes the tree as a Markdown document that renders on
GitHub, GitLab and any CommonMark renderer with tables:

- the CLI as a level-1 heading, with its description, usage and flags
- a **Commands** outline: every command as a nested list item with its
  description; commands treemand did not discover are marked
- a section per command, its heading level following its depth (`##` for a
  top-level subcommand, `###` below it), with its usage and its own flags as
  a `Flag | Value | Description` table

Help text is escaped, so a `|`, `<file>` or `*` in a description stays text
instead of breaking a table or becoming markup. `--depth`, `--filter`,
`--exclude` and `--commands-only` shape it as they shape the text tree;
`--commands-only` keeps only the outline:

```bash
treemand --output=markdown --depth=2 kubectl > docs/kubectl.md

# just the command outline
treemand --output=markdown --commands-only git
```

## Mermaid

`--output=mermaid` writes the command tree as a fenced `mermaid` code block
holding a left-to-right flowchart. Paste it into a GitHub or GitLab issue, pull
request or README and it renders as a diagram:

- every command is a box, linked to its parent; flags stay out of the diagram
- groups that are not commands themselves are rounded
- commands treemand did not discover are dashed, and commands whose discovery
  failed are dotted

Names are written so Mermaid reads them as text: a quote, `#`, `<`, `>`, `&` or
backtick becomes a Mermaid entity such as `#34;`. `--depth`, `--filter` and
`--exclude` shape the diagram as they shape the text tree. Mermaid renderers,
GitHub's included, refuse a diagram over 500 links or 50,000 characters by
default; past that treemand says so on stderr, so trim a large CLI with
`--depth`:

```bash
treemand --output=mermaid --depth=1 kubectl > kubectl.md
treemand --output=mermaid --filter=remote git
```

## usage spec

`--output=usage` writes the tree as a [usage](https://usage.jdx.dev) spec, a
KDL file the `usage` CLI turns into shell completions, Markdown docs and man
pages:

- the CLI's `name`, `bin` and `about`, then its flags, args and commands
- each command as a `cmd` node holding its own flags (`flag "-o --output <file>"`),
  positionals (`arg "<target>"`, `arg "[files]..."`) and subcommands
- a flag every subcommand inherits is written once, as `global=#true`, on the
  command that defines it
- commands treemand did not discover carry a `// not discovered` comment

Every string is KDL-escaped. A flag spelling a usage spec cannot hold, such as
a single-dash long flag like `-help`, is left out and named in a comment, so
the spec always passes `usage lint`. `--depth`, `--filter`, `--exclude` and
`--commands-only` shape it as they shape the text tree:

```bash
treemand --output=usage gh > gh.usage.kdl
usage generate completion zsh gh -f gh.usage.kdl > _gh
usage generate markdown -f gh.usage.kdl --out-file GH.md
```

## Partial trees

When some commands' help could not be read, because it timed out or the CLI
refused, the tree is partial and the output says so:

- JSON and YAML: the root's `discovery` object has a `status` (`complete`,
  `partial` or `failed`) and lists each `unread` command with its reason
- text: the commands are marked `(?)`, and a warning on stderr names the first
  few and why
- Markdown, HTML, Mermaid and the usage spec: a line near the top, and the
  reason for each command

`failed` means the CLI's own help could not be read, so there is no tree. Stubs
and `--depth` do not make a tree partial.

```bash
# which commands could not be read, and why
treemand --output=json git | jq -r '.discovery.unread[]? | "\(.command): \(.reason)"'
```

## JSON schema

The output follows a versioned JSON Schema, published at
[treemand.dev/schema/tree.v1.json](https://treemand.dev/schema/tree.v1.json) and printed by `treemand schema`.
The root carries `"schema_version": 1`; within a version the output only gains
optional properties. See the [reference](../../reference/#json-and-yaml-schema) for an
example and the full compatibility promise.

```bash
treemand schema > tree.schema.json
treemand --output=json git > git.json && check-jsonschema --schemafile tree.schema.json git.json
```

## Scripting with jq

```bash
# List all top-level subcommands
treemand --output=json --depth=1 git | jq '[.children[].name]'

# Find all flags of a specific subcommand
treemand --output=json git | jq '
  .children[] | select(.name == "commit") | .flags[].name'

# Count flags per subcommand
treemand --output=json --depth=1 kubectl | jq '
  [.children[] | {cmd: .name, flags: (.flags | length)}]'

# Extract commands with descriptions
treemand --output=json --depth=1 docker | jq '
  [.children[] | {name, description}]'
```

## Combine with other tools

```bash
# Store a CLI's schema as YAML
treemand --output=yaml kubectl > kubectl-schema.yaml

# Diff two versions of a CLI's command surface
treemand --output=json --depth=3 aws > aws-before.json
# (upgrade aws cli)
treemand --no-cache --output=json --depth=3 aws > aws-after.json
diff aws-before.json aws-after.json
```
