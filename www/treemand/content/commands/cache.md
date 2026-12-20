---
title: "cache"
description: "treemand cache: list, clear and understand the discovery cache that makes repeat runs instant."
weight: 4
---

# `treemand cache`

treemand caches discovered CLI trees in an SQLite database so repeat lookups are
instant. The `cache` subcommand lets you inspect and manage those entries.

{{< demo src="demos/cmd_cache.gif" alt="treemand cache demo" width="900" height="510" >}}

## Commands

```bash
# list all cached CLIs with age and size
treemand cache list

# clear the cached entry for git
treemand cache clear git

# clear all cached entries
treemand cache clear
```

## Cache details

| Property | Value |
|----------|-------|
| Location | `~/.treemand/cache.db` |
| Format | SQLite |
| Invalidation | the CLI's executable changes (path, size or modification time) |
| TTL | 30 days (`cache_ttl_hours` in the config; `0` = until the CLI changes) |
| TUI expansions | commands discovered in `-i` are saved back to the entry on exit |
| Cache key | CLI binary fingerprint + discovery strategies + depth/stub settings |

## Bypassing the cache

```bash
# skip cache for this run
treemand --no-cache docker

# re-crawl now and update the entry
treemand --refresh docker

# use a custom cache directory
TREEMAND_CACHE_DIR=/tmp treemand git
```

The cache key includes the CLI's version string (from `<cli> --version`), so
updating a CLI automatically invalidates its cached tree on the next run.
