#!/bin/sh
# Probe: help-parser quality on the corpus (no real CLIs run).
#   metrics: corpus_clis, truth_pass_pct (CLIs meeting expect.json ground
#            truth), clis_with_gaps (known, issue-tracked), unexpected_misses
#            (failures with no gap marker: a regression), subcommands_total,
#            flags_total, described_pct.
#   details: every CLI that misses its ground truth, with what it misses.
set -eu
cd "$(dirname "$0")/../../../cli/treemand"
corpus=discovery/testdata/corpus
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
# sh has no pipefail: the dump goes to a file first, so a failed go run fails
# the probe instead of reporting an empty corpus.
go run ./tools/corpusdump "$corpus" >"$work/dump"
python3 -I ../../scripts/metrics/parser_report.py "$corpus" <"$work/dump"
