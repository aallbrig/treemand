package e2e

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRootHelp_flagDefaultsStatedOnce checks each flag's default appears
// once in `treemand --help`, printed by cobra from the flag's real value, and
// never repeated in the description (#391).
func TestRootHelp_flagDefaultsStatedOnce(t *testing.T) {
	help := treemandHelp(t)
	for _, want := range []string{
		"Max tree depth (-1 = unlimited) (default 3)",
		"Max description chars before truncation (default 80)",
		"Max eager children before creating stubs (default 50)",
		`Icon preset: unicode, ascii, nerd (default "unicode")`,
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help lacks %q:\n%s", want, help)
		}
	}
	for _, line := range strings.Split(help, "\n") {
		flagLine := strings.HasPrefix(strings.TrimSpace(line), "-")
		if flagLine && (strings.Count(line, "(default") > 1 || strings.Contains(line, "default)") || strings.Contains(line, "default:")) {
			t.Errorf("flag line states its default more than once: %q", line)
		}
	}
}

// TestFlagDefaults_configFileStillApplies checks a flag left at its default
// does not override the config file, and a flag that is set does.
func TestFlagDefaults_configFileStillApplies(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	writeFile(t, cfg, "desc_line_length: 12\n")
	helpText := "Usage: foo [command]\n\nCommands:\n  bar    A rather long description of the bar subcommand\n"

	res := runIn(t, 10*time.Second, nil, helpText, "--stdin", "--no-color", "--config", cfg, "foo")
	if res.exit != 0 || !strings.Contains(res.stdout, "A rather lon…") {
		t.Errorf("config desc_line_length 12 not applied (exit %d):\n%s%s", res.exit, res.stdout, res.stderr)
	}
	res = runIn(t, 10*time.Second, nil, helpText, "--stdin", "--no-color", "--config", cfg, "--line-length", "20", "foo")
	if res.exit != 0 || !strings.Contains(res.stdout, "A rather long descri…") {
		t.Errorf("--line-length 20 did not override the config file (exit %d):\n%s%s", res.exit, res.stdout, res.stderr)
	}
}
