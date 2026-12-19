package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"

	"github.com/aallbrig/treemand/cli/treemand/config"
)

// loadFile applies a config file with the given YAML body on top of the
// defaults, the way the CLI does at start-up.
func loadFile(t *testing.T, yaml string) *config.Config {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	file := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(file, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.InitViper(file); err != nil {
		t.Fatalf("InitViper: %v", err)
	}
	cfg := config.DefaultConfig()
	config.ApplyViper(cfg)
	return cfg
}

func colorKeys() map[string]func(config.ColorScheme) string {
	return map[string]func(config.ColorScheme) string{
		"base":          func(c config.ColorScheme) string { return c.Base },
		"subcmd":        func(c config.ColorScheme) string { return c.Subcmd },
		"flag":          func(c config.ColorScheme) string { return c.Flag },
		"flag_bool":     func(c config.ColorScheme) string { return c.FlagBool },
		"flag_string":   func(c config.ColorScheme) string { return c.FlagString },
		"flag_int":      func(c config.ColorScheme) string { return c.FlagInt },
		"flag_other":    func(c config.ColorScheme) string { return c.FlagOther },
		"pos":           func(c config.ColorScheme) string { return c.Pos },
		"value":         func(c config.ColorScheme) string { return c.Value },
		"invalid":       func(c config.ColorScheme) string { return c.Invalid },
		"selected":      func(c config.ColorScheme) string { return c.Selected },
		"selected_text": func(c config.ColorScheme) string { return c.SelectedText },
	}
}

func TestApplyViper_everyColorKeyOverridesItsDefault(t *testing.T) {
	keys := colorKeys()
	want := map[string]string{}
	var yaml strings.Builder
	yaml.WriteString("colors:\n")
	i := 0
	for key := range keys {
		i++
		want[key] = fmt.Sprintf("#0000%02X", i)
		fmt.Fprintf(&yaml, "  %s: %q\n", key, want[key])
	}
	cfg := loadFile(t, yaml.String())
	for key, get := range keys {
		if got := get(cfg.Colors); got != want[key] {
			t.Errorf("colors.%s = %q, want %q", key, got, want[key])
		}
	}
}

func TestApplyViper_unsetColorKeysKeepTheDefaults(t *testing.T) {
	cfg := loadFile(t, "depth: 2\n")
	defaults := config.DefaultColors()
	for key, get := range colorKeys() {
		if got, want := get(cfg.Colors), get(defaults); got != want {
			t.Errorf("colors.%s = %q with no override, want default %q", key, got, want)
		}
	}
}

func TestApplyViper_stubThresholdZeroKeepsTheDefault(t *testing.T) {
	if got := loadFile(t, "stub_threshold: 0\n").StubThreshold; got != 50 {
		t.Errorf("stub_threshold: 0 gave %d, want the default 50", got)
	}
	if got := loadFile(t, "stub_threshold: 7\n").StubThreshold; got != 7 {
		t.Errorf("stub_threshold: 7 gave %d, want 7", got)
	}
}

func TestDefaultConfig_noColorFromEitherEnvironmentVariable(t *testing.T) {
	cases := []struct {
		noColor, treemandNoColor string
		want                     bool
	}{
		{"", "", false},
		{"1", "", true},
		{"", "1", true},
	}
	for _, c := range cases {
		t.Setenv("NO_COLOR", c.noColor)
		t.Setenv("TREEMAND_NO_COLOR", c.treemandNoColor)
		if got := config.DefaultConfig().NoColor; got != c.want {
			t.Errorf("NO_COLOR=%q TREEMAND_NO_COLOR=%q: NoColor = %v, want %v",
				c.noColor, c.treemandNoColor, got, c.want)
		}
	}
}

func TestDefaultConfig_statusMessagesShowForThreeSeconds(t *testing.T) {
	if got := config.DefaultConfig().StatusMsgTimeout; got != 3*time.Second {
		t.Errorf("StatusMsgTimeout = %v, want 3s", got)
	}
}

func TestToYAML_writesCacheTTLInHours(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.CacheTTL = 48 * time.Hour
	out, err := config.ToYAML(cfg)
	if err != nil {
		t.Fatalf("ToYAML: %v", err)
	}
	if !strings.Contains(out, "cache_ttl_hours: 48\n") {
		t.Errorf("ToYAML missing cache_ttl_hours: 48:\n%s", out)
	}
}
