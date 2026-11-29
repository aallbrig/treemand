#!/bin/sh
# Probe: TUI responsiveness on an aws-sized tree (cli/treemand/tui/bench_test.go).
#   metrics: frame_ms.<case> (best of 5 runs: the least load-affected) and
#            allocs.<case> per key press. One frame at 60 Hz is 16.7 ms.
set -eu
cd "$(dirname "$0")/../../../cli/treemand"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
# sh has no pipefail: the bench output goes to a file first, so a failed
# go test fails the probe instead of reporting no frames.
go test -run '^$' -bench . -benchmem -benchtime 100x -count 5 ./tui/ 2>/dev/null >"$work/bench"
python3 -I ../../scripts/metrics/tui_report.py <"$work/bench"
