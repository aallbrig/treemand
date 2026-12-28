package discovery

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// EmptyReason says why discovery found nothing under node: no subcommands,
// flags or arguments. It returns "" when node has any of them.
//
// probes are the processes discovery ran for it (a ProbeLog's records; nil
// for a cached tree). The first help form of node's own path that failed
// explains it: "broken --help exited 2: <the first line it printed>". With no
// such probe, a recorded DiscoveryErr does; otherwise the help answered and
// simply lists nothing.
func EmptyReason(node *models.Node, probes []ProbeRecord) string {
	if len(node.Children) > 0 || len(node.Flags) > 0 || len(node.Positionals) > 0 {
		return ""
	}
	var path []string
	if len(node.FullPath) > 1 {
		path = node.FullPath[1:]
	}
	for _, p := range probes {
		if asked, ok := helpPathOf(p.Args); !ok || !slices.Equal(asked, path) {
			continue
		}
		if how := failedHow(p); how != "" {
			cmd := strings.Join(append([]string{filepath.Base(p.Name)}, p.Args...), " ")
			if line := firstLine(node.HelpText); line != "" && p.Outcome == ProbeNonZero {
				return cmd + " " + how + ": " + line
			}
			return cmd + " " + how
		}
	}
	if node.DiscoveryErr != "" {
		return node.DiscoveryErr
	}
	return "its help lists no commands or flags"
}

// helpPathOf is the command path a help probe asked about: its arguments
// without the help form. ok is false when they hold no help form.
func helpPathOf(args []string) (path []string, ok bool) {
	for _, suffix := range [][]string{{"--help", "all"}, {"--help"}, {"-h"}, {slashHelp}, {"help"}} {
		if n := len(args) - len(suffix); n >= 0 && slices.Equal(args[n:], suffix) {
			return args[:n:n], true
		}
	}
	if len(args) > 0 && args[0] == "help" {
		return args[1:], true
	}
	return nil, false
}

// failedHow describes a probe that got no help, or is "" for one that
// answered or was stopped on purpose.
func failedHow(p ProbeRecord) string {
	switch p.Outcome {
	case ProbeNonZero:
		return "exited " + strconv.Itoa(p.ExitCode)
	case ProbeTimeout:
		return "timed out"
	case ProbeFailed:
		return "could not be run"
	}
	return ""
}

// firstLine is the first non-blank line of s, trimmed.
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}
