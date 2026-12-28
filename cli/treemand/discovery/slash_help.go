package discovery

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
)

// slashHelp is the help argument of native Windows CLIs.
const slashHelp = "/?"

// systemDirs are the directories under the Windows directory that hold its
// own command-line tools. OpenSSH's is left out: its tools take "/?" for a
// host name.
var systemDirs = []string{"", `system32`, `syswow64`, `system32\wbem`, `system32\windowspowershell\v1.0`}

// isWindowsSystemTool reports whether bin is one of Windows' own tools, which
// live directly in the Windows directory's tool directories.
func isWindowsSystemTool(bin, windowsDir string) bool {
	if windowsDir == "" {
		return false
	}
	norm := func(p string) string {
		return strings.TrimRight(strings.ToLower(strings.ReplaceAll(p, "/", `\`)), `\`)
	}
	b, root := norm(bin), norm(windowsDir)
	i := strings.LastIndex(b, `\`)
	if i < 0 {
		return false
	}
	return slices.ContainsFunc(systemDirs, func(d string) bool { return b[:i] == norm(root+`\`+d) })
}

// onWindows reports whether the target CLI runs on Windows.
func (h *HelpDiscoverer) onWindows() bool {
	if h.goos != "" {
		return h.goos == "windows"
	}
	return runtime.GOOS == "windows"
}

// windowsRoot is the Windows directory ("C:\Windows").
func (h *HelpDiscoverer) windowsRoot() string {
	if h.windowsDir != "" {
		return h.windowsDir
	}
	return os.Getenv("SystemRoot")
}

// asksSlashFirst reports whether t's help is "/?" before any flag: it
// answered that already, or it is one of Windows' own tools. Those act on
// flags they do not know: "attrib -h" unhides the files of the current
// directory, "label --help" would name the volume.
func (h *HelpDiscoverer) asksSlashFirst(t target) bool {
	return h.learnedForm() == formSlash || (h.onWindows() && isWindowsSystemTool(t.bin, h.windowsRoot()))
}

// slashStep is the "/?" step of the help chain: its answer, or the error that
// ends the chain, or neither when the flags and words may be asked. A CLI
// that answered "/?" before is asked nothing else, since it could act on it
// ("net stop help"). The step comes before the flags for some CLIs and after
// them for others; now is false at the place that is not this CLI's.
func (h *HelpDiscoverer) slashStep(ctx context.Context, t target, args []string, now bool, at *formAttempts) (string, error) {
	if !now {
		return "", nil
	}
	if s := h.askSlash(ctx, t, args, at); s != "" {
		return s, nil
	}
	if err := at.stopped(ctx); err != nil {
		return "", err
	}
	if h.learnedForm() == formSlash {
		return "", fmt.Errorf("no help output from %s", t.cli)
	}
	return "", nil
}

// askSlash asks "/?", learning the form when it is answered. Off Windows it
// is a path, so it asks nothing.
func (h *HelpDiscoverer) askSlash(ctx context.Context, t target, args []string, at *formAttempts) string {
	if !h.onWindows() {
		return ""
	}
	s := h.runOne(ctx, t, Probe{Path: args, Args: append(slices.Clone(args), slashHelp), Basis: SlashHelp}, &at.timedOut)
	if s == "" || refusesSlash(s, t, isWindowsSystemTool(t.bin, h.windowsRoot())) {
		return ""
	}
	h.form.CompareAndSwap(int32(formUnknown), int32(formSlash))
	return s
}

// refusesSlash reports whether s, printed for "/?", is not help. A tool that
// names --help has its help there (tar, curl). Windows' own tools are taken
// at their word unless they print an error; any other must list something,
// since "/?" is only a guess for it.
func refusesSlash(s string, t target, system bool) bool {
	if strings.Contains(s, "--help") {
		return true
	}
	p := ParseHelpOutputFor(s, t.cli)
	if len(p.Flags)+len(p.Subcommands)+len(p.Positionals) > 0 {
		return false
	}
	return !system || isErrorOutput(s) || strings.HasPrefix(strings.ToLower(s), strings.ToLower(programName(t.cli))+": ")
}
