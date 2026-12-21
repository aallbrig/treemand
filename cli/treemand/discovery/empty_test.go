package discovery_test

import (
	"testing"
	"time"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

func TestEmptyReason(t *testing.T) {
	broken := &models.Node{Name: "broken", FullPath: []string{"broken"},
		HelpText: "\nbroken: cannot load plugin registry\nsecond line\n"}
	cases := []struct {
		name   string
		node   *models.Node
		probes []discovery.ProbeRecord
		want   string
	}{
		{
			name: "a node with commands is not empty",
			node: &models.Node{Name: "git", Children: []*models.Node{{Name: "commit"}}},
			want: "",
		},
		{
			name: "a node with flags is not empty",
			node: &models.Node{Name: "ls", Flags: []models.Flag{{Name: "--all"}}},
			want: "",
		},
		{
			name: "help exited non-zero: the exit code and the first line it printed",
			node: broken,
			probes: []discovery.ProbeRecord{
				{Name: "/usr/bin/broken", Args: []string{"--help"}, Outcome: discovery.ProbeNonZero, ExitCode: 2, Duration: time.Millisecond},
			},
			want: "broken --help exited 2: broken: cannot load plugin registry",
		},
		{
			name: "a probe of another command does not explain this one",
			node: &models.Node{Name: "sub", FullPath: []string{"cli", "sub"}},
			probes: []discovery.ProbeRecord{
				{Name: "cli", Args: []string{"other", "--help"}, Outcome: discovery.ProbeNonZero, ExitCode: 1},
				{Name: "cli", Args: []string{"sub", "--help"}, Outcome: discovery.ProbeOK},
			},
			want: "its help lists no commands or flags",
		},
		{
			name: "a probe that asked for no help does not explain the root",
			node: &models.Node{Name: "v", FullPath: []string{"v"}, HelpText: "v does one thing"},
			probes: []discovery.ProbeRecord{
				{Name: "v", Args: []string{"--version"}, Outcome: discovery.ProbeNonZero, ExitCode: 1},
			},
			want: "its help lists no commands or flags",
		},
		{
			name: "help timed out",
			node: &models.Node{Name: "slow", FullPath: []string{"slow"}},
			probes: []discovery.ProbeRecord{
				{Name: "slow", Args: []string{"--help"}, Outcome: discovery.ProbeTimeout},
			},
			want: "slow --help timed out",
		},
		{
			name: "the CLI could not be started",
			node: &models.Node{Name: "gone", FullPath: []string{"gone"}},
			probes: []discovery.ProbeRecord{
				{Name: "gone", Args: []string{"--help"}, Outcome: discovery.ProbeFailed},
			},
			want: "gone --help could not be run",
		},
		{
			name: "a recorded discovery error, with no probes (a cached tree)",
			node: &models.Node{Name: "x", FullPath: []string{"x"}, DiscoveryErr: "could not get help: timed out"},
			want: "could not get help: timed out",
		},
		{
			name: "help answered and listed nothing",
			node: &models.Node{Name: "tiny", FullPath: []string{"tiny"}, HelpText: "tiny does one thing"},
			want: "its help lists no commands or flags",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := discovery.EmptyReason(c.node, c.probes); got != c.want {
				t.Errorf("EmptyReason = %q, want %q", got, c.want)
			}
		})
	}
}
