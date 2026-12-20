---
title: "Output Formats: JSON, YAML, HTML and Markdown"
description: "treemand output formats: text, JSON, YAML, a shareable HTML page and Markdown for READMEs, with examples for scripts and jq."
weight: 2
---

# Output Formats: JSON, YAML, HTML and Markdown

treemand can emit the discovered tree as JSON or YAML for scripting, diffing,
and integration with other tools, as one HTML page to share, or as Markdown for a
README or wiki.

{{< demo src="demos/cmd_output.gif" alt="treemand JSON/YAML output demo" width="900" height="420" >}}

## Usage

```bash
treemand --output=json git          # full tree as JSON
treemand --output=yaml git          # full tree as YAML
treemand --output=text git          # default colored text tree
treemand --output=html git > git.html  # self-contained HTML page
treemand --output=markdown gh > GH.md  # Markdown document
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
treemand --output=markdown --commands-only git   # just the command outline
```

## JSON schema

The output follows a versioned JSON Schema, published at
[treemand.dev/schema/tree.v1.json](https://treemand.dev/schema/tree.v1.json) and printed by `treemand schema`.
The root carries `"schema_version": 1`; within a version the output only gains
optional properties. See the [reference](../../reference/#json--yaml-schema) for an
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
