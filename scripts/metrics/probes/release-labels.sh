#!/bin/sh
# Probe (gh, about 10 seconds): merged pull requests whose release label
# disagrees with the bump rule in treemand-release-notes: a command, flag,
# output format or MCP tool that is new or gone under release:patch, or new
# with no release label. Needs a clone with full history.
set -eu
cd "$(dirname "$0")/../../.."
exec python3 -I scripts/metrics/release_labels.py "$@"
