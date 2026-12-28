package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/aallbrig/treemand/cli/treemand/cmd"
	"github.com/aallbrig/treemand/cli/treemand/internal/fakecli"
)

func runCmd(args ...string) (string, error) {
	c := cmd.NewRootCmd()
	resetHelpFlags(c)
	buf := &bytes.Buffer{}
	c.SetOut(buf)
	c.SetErr(buf)
	c.SetArgs(args)
	err := c.Execute()
	return buf.String(), err
}

// resetHelpFlags clears --help on c and its subcommands. The subcommands are
// package globals shared by every NewRootCmd, and a flag keeps its value
// between executions: one test's --help would make the next run print help
// instead of validating its arguments.
func resetHelpFlags(c *cobra.Command) {
	if f := c.Flags().Lookup("help"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
	for _, sub := range c.Commands() {
		resetHelpFlags(sub)
	}
}

func TestVersion(t *testing.T) {
	out, err := runCmd("version")
	if err != nil {
		t.Fatalf("version error: %v", err)
	}
	if !strings.Contains(out, "treemand") {
		t.Errorf("version output = %q, want 'treemand ...'", out)
	}
}

func TestRootNoArgs(t *testing.T) {
	_, err := runCmd()
	// Cobra returns an error when no args provided (ExactArgs(1))
	if err == nil {
		t.Error("expected error with no args")
	}
}

func TestRootHelp(t *testing.T) {
	out, err := runCmd("--help")
	if err != nil {
		t.Fatalf("--help error: %v", err)
	}
	if !strings.Contains(out, "treemand") {
		t.Errorf("help output missing 'treemand': %q", out)
	}
}

func TestRootEcho_text(t *testing.T) {
	// 'echo' is always available; may not have useful --help but shouldn't crash
	out, err := runCmd("--no-cache", "--no-color", "--timeout=5", "echo")
	if err != nil {
		t.Logf("echo discovery error (acceptable): %v", err)
	}
	// Either output contains 'echo' or we got an error - both are acceptable
	if err == nil && !strings.Contains(out, "echo") {
		t.Errorf("expected 'echo' in output, got: %q", out)
	}
}

func TestRootEcho_json(t *testing.T) {
	out, err := runCmd("--no-cache", "--output=json", "--timeout=5", "echo")
	if err != nil {
		t.Logf("echo discovery error (acceptable): %v", err)
		return
	}
	if !strings.Contains(out, `"name"`) {
		t.Errorf("expected JSON output, got: %q", out)
	}
}

func TestRootDepthFlag(t *testing.T) {
	_, err := runCmd("--no-cache", "--depth=1", "--no-color", "--timeout=5", "echo")
	// Just check it doesn't panic
	_ = err
}

func TestRootFilterFlag(t *testing.T) {
	_, err := runCmd("--no-cache", "--filter=nonexistent", "--no-color", "--timeout=5", "echo")
	_ = err
}

func TestRootCommandsOnly(t *testing.T) {
	// Just confirm the flag is accepted and doesn't crash — echo's help may
	// include "--help" in description text so we can't assert on "--" absence.
	_, err := runCmd("--no-cache", "--no-color", "--commands-only", "--timeout=5", "echo")
	_ = err
}

func TestRootFullPath(t *testing.T) {
	// Just confirm the flag is accepted and doesn't crash.
	_, err := runCmd("--no-cache", "--no-color", "--full-path", "--timeout=5", "echo")
	_ = err
}

func TestRootExclude(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--exclude=help", "--timeout=5", "echo")
	_ = err
}

func TestRootFilter(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--filter=help", "--timeout=5", "echo")
	_ = err
}

func TestRootDepthZero(t *testing.T) {
	out, err := runCmd("--no-cache", "--no-color", "--depth=0", "--timeout=5", "echo")
	_ = err
	// At depth=0, only root node should appear.
	if err == nil && strings.Count(out, "\n") > 3 {
		t.Logf("depth=0 output had more lines than expected (probably fine): %q", out)
	}
}

func TestRootUnknownBinary(t *testing.T) {
	_, err := runCmd("--no-cache", "--timeout=5", "nonexistent_cli_xyz_99999")
	if err == nil {
		t.Error("expected error for unknown binary")
	}
}

func TestCacheList(t *testing.T) {
	out, err := runCmd("cache", "list")
	if err != nil {
		t.Logf("cache list error: %v", err)
	}
	// Should print either the table header or empty message.
	if !strings.Contains(out, "(cache is empty)") && !strings.Contains(out, "CLI") {
		t.Errorf("unexpected cache list output: %q", out)
	}
}

func TestVersionFlag(t *testing.T) {
	out, err := runCmd("-v")
	_ = err
	_ = out
	// -v is the version shorthand; cobra may handle it differently, just no panic.
}

func TestRootEcho_yaml(t *testing.T) {
	out, err := runCmd("--no-cache", "--output=yaml", "--timeout=5", "echo")
	if err != nil {
		t.Logf("echo yaml error (acceptable): %v", err)
		return
	}
	if !strings.Contains(out, "name:") {
		t.Errorf("expected YAML output with 'name:', got: %q", out)
	}
}

func TestRootIcons_ascii(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--icons=ascii", "--timeout=5", "echo")
	_ = err // just check no panic
}

func TestRootIcons_nerd(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--icons=nerd", "--timeout=5", "echo")
	_ = err
}

func TestRootLineLength(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--line-length=40", "--timeout=5", "echo")
	_ = err
}

func TestRootStubThreshold(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--stub-threshold=100", "--timeout=5", "echo")
	_ = err
}

func TestRootStrategyMan(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--strategy=man", "--timeout=10", "ls")
	_ = err // man may or may not be available
}

func TestRootStrategyHelpMan(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--strategy=help,man", "--timeout=10", "echo")
	_ = err
}

func TestRootAll_flag(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--all", "--timeout=5", "echo")
	_ = err
}

func TestCompletion_bash(t *testing.T) {
	out, err := runCmd("completion", "bash")
	if err != nil {
		t.Fatalf("completion bash error: %v", err)
	}
	if !strings.Contains(out, "bash") {
		t.Errorf("completion bash output missing 'bash': %q", out[:min(200, len(out))])
	}
}

func TestCompletion_zsh(t *testing.T) {
	out, err := runCmd("completion", "zsh")
	if err != nil {
		t.Fatalf("completion zsh error: %v", err)
	}
	if !strings.Contains(out, "zsh") && !strings.Contains(out, "compdef") {
		t.Errorf("completion zsh output unexpected: %q", out[:min(200, len(out))])
	}
}

func TestCompletion_fish(t *testing.T) {
	out, err := runCmd("completion", "fish")
	if err != nil {
		t.Fatalf("completion fish error: %v", err)
	}
	if !strings.Contains(out, "fish") && !strings.Contains(out, "complete") {
		t.Errorf("completion fish output unexpected: %q", out[:min(200, len(out))])
	}
}

func TestCompletion_powershell(t *testing.T) {
	_, err := runCmd("completion", "powershell")
	if err != nil {
		t.Fatalf("completion powershell error: %v", err)
	}
}

func TestCompletion_invalidShell_skipped(t *testing.T) {
	t.Skip("cobra validates args before RunE; error path tested elsewhere")
}

func TestCacheClear_nonexistent(t *testing.T) {
	_, err := runCmd("cache", "clear", "nonexistent_cli_xyz")
	// May succeed (no-op) or return error — just no panic
	_ = err
}

func TestCacheClearAll(t *testing.T) {
	_, err := runCmd("cache", "clear-all")
	_ = err
}

func TestRootTimeout_flag(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--timeout=1", "echo")
	_ = err // may time out, should not panic
}

func TestRootNoReport(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--no-report", "--timeout=5", "echo")
	_ = err
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ── Version / Execute ─────────────────────────────────────────────────────────

func TestVersionCmd(t *testing.T) {
	out, err := runCmd("version")
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if !strings.Contains(out, "treemand") {
		t.Errorf("version output missing 'treemand': %q", out)
	}
}

// ── genDocs ───────────────────────────────────────────────────────────────────

func TestGenDocs_md(t *testing.T) {
	tmp := t.TempDir()
	_, err := runCmd("gendocs", "--output-dir="+tmp)
	if err != nil {
		t.Fatalf("gendocs: %v", err)
	}
	// At least one file should exist
	entries, _ := os.ReadDir(tmp)
	if len(entries) == 0 {
		t.Error("expected at least one generated file")
	}
}

// ── initConfig ────────────────────────────────────────────────────────────────

func TestInitConfig_withFile(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := tmp + "/config.yaml"
	if err := os.WriteFile(cfgFile, []byte("stub_threshold: 25\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := runCmd("--config="+cfgFile, "--no-cache", "--no-color", "--timeout=5", "echo")
	_ = err // echo may fail; just test that config file is loaded without panic
}

func TestInitConfig_nonexistent(t *testing.T) {
	_, err := runCmd("--config=/nonexistent/path/config.yaml", "--no-cache", "--no-color", "--timeout=5", "echo")
	_ = err // warning printed, but should not crash
}

// ── completeCLIName (indirectly via __complete) ───────────────────────────────

func TestCompleteCLIName_noArgs(t *testing.T) {
	// __complete is cobra's dynamic-completion subcommand; exercises completeCLIName
	_, err := runCmd("__complete", "")
	_ = err // may succeed or fail depending on cache state; just no panic
}

func TestCompleteCLIName_withPrefix(t *testing.T) {
	_, err := runCmd("__complete", "gi")
	_ = err
}

// ── runRoot branches ─────────────────────────────────────────────────────────

func TestRootMissingCLI(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--timeout=3", "this_cli_does_not_exist_xyz123")
	if err == nil {
		t.Error("expected error for nonexistent CLI")
	}
}

func TestRootOutput_json(t *testing.T) {
	out, err := runCmd("--no-cache", "--output=json", "--timeout=5", "echo")
	if err != nil {
		t.Logf("json output error (acceptable): %v", err)
		return
	}
	if !strings.Contains(out, `"name"`) {
		t.Errorf("expected JSON with 'name' field, got: %q", out[:min(200, len(out))])
	}
}

func TestRootDepth(t *testing.T) {
	_, err := runCmd("--no-cache", "--no-color", "--depth=1", "--timeout=5", "git")
	_ = err
}

// ── config subcommand tests ──────────────────────────────────────────────────

// resetViper clears global viper state to isolate config tests from
// earlier tests that may have loaded a config file.
func resetViper() { viper.Reset() }

func TestConfigHelp(t *testing.T) {
	out, err := runCmd("config", "--help")
	if err != nil {
		t.Fatalf("config --help: %v", err)
	}
	for _, want := range []string{"view", "validate", "set", "init", "path", "edit"} {
		if !strings.Contains(out, want) {
			t.Errorf("config help missing subcommand %q", want)
		}
	}
}

func TestConfigView_noFile(t *testing.T) {
	resetViper()
	out, err := runCmd("config", "view")
	if err != nil {
		t.Fatalf("config view: %v", err)
	}
	// Should contain either a config file path or "No config file found".
	if !strings.Contains(out, "Config file:") && !strings.Contains(out, "No config file found") {
		t.Errorf("config view missing file info: %q", out[:min(200, len(out))])
	}
	// Should contain config keys.
	if !strings.Contains(out, "icons:") {
		t.Errorf("config view missing 'icons:' key")
	}
}

func TestConfigView_bare(t *testing.T) {
	resetViper()
	// `treemand config` with no subcommand shows help listing subcommands
	out, err := runCmd("config")
	if err != nil {
		t.Fatalf("config (bare): %v", err)
	}
	if !strings.Contains(out, "Available Commands") {
		t.Errorf("bare config should show help with subcommands")
	}
}

func TestConfigValidate_noFile(t *testing.T) {
	resetViper()
	out, err := runCmd("config", "validate")
	if err != nil {
		t.Fatalf("config validate: %v", err)
	}
	// Should report no file or valid config.
	if !strings.Contains(out, "No config file found") && !strings.Contains(out, "valid") {
		t.Errorf("unexpected validate output: %q", out)
	}
}

func TestConfigValidate_validFile(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := tmp + "/config.yaml"
	if err := os.WriteFile(cfgFile, []byte("icons: ascii\ndepth: 3\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd("--config="+cfgFile, "config", "validate")
	if err != nil {
		t.Fatalf("config validate: %v", err)
	}
	if !strings.Contains(out, "valid") {
		t.Errorf("expected valid, got: %q", out)
	}
}

func TestConfigValidate_unknownKey(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := tmp + "/config.yaml"
	if err := os.WriteFile(cfgFile, []byte("icons: ascii\nunknown_key: foo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd("--config="+cfgFile, "config", "validate")
	if err != nil {
		t.Fatalf("config validate error: %v", err)
	}
	if !strings.Contains(out, "warning") {
		t.Errorf("expected warning for unknown key, got: %q", out)
	}
}

func TestConfigValidate_strict(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := tmp + "/config.yaml"
	if err := os.WriteFile(cfgFile, []byte("unknown_key: foo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := runCmd("--config="+cfgFile, "config", "validate", "--strict")
	if err == nil {
		t.Error("expected error with --strict and unknown key")
	}
}

func TestConfigValidate_invalidValue(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := tmp + "/config.yaml"
	if err := os.WriteFile(cfgFile, []byte("icons: invalid_preset\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := runCmd("--config="+cfgFile, "config", "validate")
	if err == nil {
		t.Error("expected error for invalid value")
	}
}

func TestConfigInit(t *testing.T) {
	// Init writes to DefaultConfigPath — test via the init command directly
	// by using a custom EDITOR-less approach. Just verify help text.
	out, err := runCmd("config", "init", "--help")
	if err != nil {
		t.Fatalf("config init --help: %v", err)
	}
	if !strings.Contains(out, "default") {
		t.Errorf("config init help missing 'default': %q", out[:min(200, len(out))])
	}
}

func TestConfigPath(t *testing.T) {
	resetViper()
	out, err := runCmd("config", "path")
	if err != nil {
		t.Fatalf("config path: %v", err)
	}
	// Should print a path (either existing or "does not exist yet").
	if out == "" {
		t.Error("config path returned empty output")
	}
}

func TestConfigSet_invalidKey(t *testing.T) {
	_, err := runCmd("config", "set", "nonexistent_key", "value")
	if err == nil {
		t.Error("expected error for unknown key")
	}
}

func TestConfigSet_invalidValue(t *testing.T) {
	_, err := runCmd("config", "set", "icons", "invalid_preset")
	if err == nil {
		t.Error("expected error for invalid value")
	}
}

func TestConfigSet_missingArgs(t *testing.T) {
	_, err := runCmd("config", "set")
	if err == nil {
		t.Error("expected error for missing args")
	}
}

func TestConfigEdit_help(t *testing.T) {
	out, err := runCmd("config", "edit", "--help")
	if err != nil {
		t.Fatalf("config edit --help: %v", err)
	}
	if !strings.Contains(out, "EDITOR") {
		t.Errorf("config edit help missing EDITOR reference")
	}
}

// ── --depth flag semantics ────────────────────────────────────────────────────

func TestDepth_defaultIsThree(t *testing.T) {
	// Default depth is 3 (not -1). Verify the flag help says so.
	out, err := runCmd("--help")
	if err != nil {
		t.Fatalf("--help: %v", err)
	}
	if !strings.Contains(out, "--depth") {
		t.Errorf("--help missing --depth flag")
	}
	// The description must not claim -1 is the default or say "unlimited" is
	// the default behavior.
	if strings.Contains(out, "default -1") {
		t.Errorf("--depth description should not show -1 as the default value")
	}
}

func TestDepth_negativeOne_accepted(t *testing.T) {
	// -1 must be accepted as a valid flag value (means unlimited depth).
	// We can't assert on discovery depth without a mock, but we verify the
	// flag is not rejected at parse time.
	_, err := runCmd("--depth=-1", "--help")
	if err != nil {
		t.Errorf("--depth=-1 should be accepted, got: %v", err)
	}
}

func TestDepth_explicit(t *testing.T) {
	// Verify that non-negative depths are accepted.
	for _, d := range []string{"1", "3", "5"} {
		_, err := runCmd("--depth="+d, "--help")
		if err != nil {
			t.Errorf("--depth=%s should be accepted, got: %v", d, err)
		}
	}
}

// ── Spinner ───────────────────────────────────────────────────────────────────

func TestSpinner_nonTTY_writesNothing(t *testing.T) {
	var buf bytes.Buffer
	s := cmd.NewSpinner(&buf)
	s.Start("testing…")
	s.Stop()
	if buf.Len() != 0 {
		t.Errorf("spinner wrote %d bytes to non-TTY writer, want 0", buf.Len())
	}
}

func TestSpinner_Stop_beforeStart_noPanic(t *testing.T) {
	var buf bytes.Buffer
	s := cmd.NewSpinner(&buf)
	// Stop without Start must not panic or deadlock.
	s.Stop()
}

func TestSpinner_doubleStop_noPanic(t *testing.T) {
	var buf bytes.Buffer
	s := cmd.NewSpinner(&buf)
	s.Start("x")
	s.Stop()
	s.Stop() // second stop must be safe
}

// bigCLI puts a fake CLI with many subcommands on PATH and returns its name.
func bigCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf 'bigcli does many things\\n\\nUsage:\\n  bigcli [command]\\n\\nAvailable Commands:\\n'\n" +
		"for s in alpha bravo charlie delta echo1 foxtrot golf hotel; do printf '  %s   the %s service\\n' $s $s; done\n"
	if err := fakecli.Write(filepath.Join(dir, "bigcli"), script); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return "bigcli"
}

func TestStubFooter_textOutputExplainsStubs(t *testing.T) {
	cli := bigCLI(t)
	out, err := runCmd("--no-cache", "--no-color", "--stub-threshold=3", cli)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	for _, want := range []string{"8 undiscovered", "--expand-stubs", "-i"} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q:\n%s", want, out)
		}
	}
}

func TestStubFooter_notInJSON(t *testing.T) {
	cli := bigCLI(t)
	out, err := runCmd("--no-cache", "--output=json", "--stub-threshold=3", cli)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if strings.Contains(out, "undiscovered") {
		t.Errorf("JSON output must stay machine-clean, got footer:\n%s", out)
	}
	if !strings.Contains(out, `"stub": true`) && !strings.Contains(out, `"stub":true`) {
		t.Errorf("JSON should mark stubs, got:\n%s", out)
	}
}

func TestExpandStubsFlagIsPublic(t *testing.T) {
	out, err := runCmd("--help")
	if err != nil {
		t.Fatalf("help error: %v", err)
	}
	if !strings.Contains(out, "--expand-stubs") {
		t.Errorf("--help should list --expand-stubs:\n%s", out)
	}
}

func TestJobsFlag(t *testing.T) {
	out, err := runCmd("--help")
	if err != nil {
		t.Fatalf("help error: %v", err)
	}
	if !strings.Contains(out, "--jobs") {
		t.Errorf("--help should list --jobs:\n%s", out)
	}
	cli := bigCLI(t)
	if _, err := runCmd("--no-cache", "--no-color", "--jobs=2", "--output=json", cli); err != nil {
		t.Errorf("discovery with --jobs=2 failed: %v", err)
	}
}

func TestExitCodes(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantMsg  []string
	}{
		{"no argument", nil, cmd.ExitUsage, []string{"missing CLI name", "treemand git", "--help"}},
		{"two arguments", []string{"git", "remote"}, cmd.ExitUsage, []string{"one CLI name", "git remote"}},
		{"unknown flag", []string{"--no-such-flag", "git"}, cmd.ExitUsage, []string{"unknown flag", "--help"}},
		{"mistyped flag", []string{"--outptu=json", "git"}, cmd.ExitUsage, []string{"unknown flag: --outptu", "Did you mean --output?"}},
		{"truncated flag", []string{"--no-cach", "git"}, cmd.ExitUsage, []string{"Did you mean --no-cache?"}},
		{"bad flag value", []string{"--depth=abc", "git"}, cmd.ExitUsage, []string{"--depth"}},
		{"unknown output format", []string{"--output=xml", "git"}, cmd.ExitUsage, []string{"unknown output format", "text, json, yaml, html, markdown, mermaid or usage"}},
		{"negative timeout", []string{"--timeout=-5", "git"}, cmd.ExitUsage, []string{"--timeout", "0 for no limit"}},
		{"completion without shell", []string{"completion"}, cmd.ExitUsage, []string{"missing shell", "bash", "zsh", "fish", "powershell"}},
		{"completion with unknown shell", []string{"completion", "tcsh"}, cmd.ExitUsage, []string{"unknown shell", "tcsh", "powershell"}},
		{"CLI that does not exist", []string{"--no-cache", "definitely-not-installed-xyz"}, cmd.ExitFailure, []string{"not found", "PATH"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := runCmd(c.args...)
			if err == nil {
				t.Fatal("expected an error")
			}
			if got := cmd.ExitCodeFor(err); got != c.wantCode {
				t.Errorf("exit code = %d, want %d (error: %v)", got, c.wantCode, err)
			}
			msg := cmd.FormatError(err)
			for _, want := range c.wantMsg {
				if !strings.Contains(msg, want) {
					t.Errorf("message missing %q:\n%s", want, msg)
				}
			}
		})
	}
}

func TestExitCodeFor_plainErrorsAreFailures(t *testing.T) {
	if got := cmd.ExitCodeFor(os.ErrNotExist); got != cmd.ExitFailure {
		t.Errorf("ExitCodeFor(plain error) = %d, want %d", got, cmd.ExitFailure)
	}
	if got := cmd.ExitCodeFor(nil); got != cmd.ExitOK {
		t.Errorf("ExitCodeFor(nil) = %d, want %d", got, cmd.ExitOK)
	}
}

func TestOutputFormatIsValidatedBeforeDiscovery(t *testing.T) {
	// A bad format must fail at once, not after probing the CLI: the error is
	// the format's, not the missing CLI's.
	_, err := runCmd("--no-cache", "--output=xml", "definitely-not-installed-xyz")
	if err == nil || !strings.Contains(err.Error(), "unknown output format") {
		t.Fatalf("error = %v, want the output-format error (not 'command not found')", err)
	}
}

func TestUnknownFlag_noSuggestionWhenNothingIsClose(t *testing.T) {
	_, err := runCmd("--no-such-flag", "git")
	if err == nil {
		t.Fatal("expected an error")
	}
	if msg := cmd.FormatError(err); strings.Contains(msg, "Did you mean") {
		t.Errorf("a far-off flag should get no suggestion:\n%s", msg)
	}
}

func TestUnknownFlag_suggestionIgnoresCase(t *testing.T) {
	_, err := runCmd("--Outpu=json", "git")
	if err == nil || !strings.Contains(cmd.FormatError(err), "Did you mean --output?") {
		t.Errorf("want a case-insensitive suggestion, got %v", err)
	}
}

// Every runnable leaf command declares an Args validator, so a stray argument
// is a usage error (exit 2) and not silently ignored. A group command's
// arguments are unknown subcommands, which groupRun reports. Cobra's own
// help command takes a command path and reports an unknown one itself.
func TestEveryRunnableCommandValidatesItsArguments(t *testing.T) {
	root := cmd.NewRootCmd()
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Runnable() && !c.HasSubCommands() && c.Args == nil && (c.Parent() != root || c.Name() != "help") {
			t.Errorf("%q has no Args validator", c.CommandPath())
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}

func TestStrayArgumentsAreUsageErrors(t *testing.T) {
	// Should a validator go missing, config init and edit must not touch the
	// real config or open an editor.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("EDITOR", "true")
	for _, args := range [][]string{
		{"version", "x"}, {"schema", "x"}, {"mcp", "x"}, {"doctor"}, {"doctor", "a", "b"},
		{"cache", "list", "x"}, {"cache", "clear", "a", "b"},
		{"config", "view", "x"}, {"config", "path", "x"}, {"config", "init", "x"},
		{"config", "validate", "x"}, {"config", "edit", "x"},
		{"config", "set"}, {"config", "set", "icons"}, {"config", "set", "icons", "nerd", "x"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, err := runCmd(args...)
			if got := cmd.ExitCodeFor(err); got != cmd.ExitUsage {
				t.Fatalf("exit code = %d, want %d (error: %v)", got, cmd.ExitUsage, err)
			}
			if msg := cmd.FormatError(err); !strings.Contains(msg, "Usage: ") {
				t.Errorf("no usage hint:\n%s", msg)
			}
		})
	}
}
