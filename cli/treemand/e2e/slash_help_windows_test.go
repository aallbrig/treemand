package e2e

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// systemPath puts Windows' own tools on PATH.
func systemPath() string {
	return "PATH=" + filepath.Join(os.Getenv("SystemRoot"), "System32") + string(os.PathListSeparator) + os.Getenv("PATH")
}

// These run the real Windows tools, which are only ever sent "/?".

func TestWindowsTools_slashHelpIsRead(t *testing.T) {
	for cli, flags := range map[string][]string{
		"robocopy": {"/MIR", "/LEV", "/XF"},
		"xcopy":    {"/D", "/-Y"},
		"tasklist": {"/SVC", "/FO"},
		"ipconfig": {"/all", "/flushdns"},
	} {
		r := run(t, limit, []string{systemPath()}, "--no-cache", "--output=json", "--depth=1", cli)
		if r.exit != 0 {
			t.Errorf("%s: exit %d, stderr: %s", cli, r.exit, r.stderr)
			continue
		}
		root := parseJSON(t, r.stdout)
		for _, f := range flags {
			if !root.hasFlag(f) {
				t.Errorf("%s: flag %s missing from %+v", cli, f, root.Flags)
			}
		}
		if len(root.Children) > 0 {
			t.Errorf("%s has no subcommands, got %+v", cli, root.Children)
		}
	}
}

func TestWindowsTools_attribLeavesTheDirectoryAlone(t *testing.T) {
	dir := t.TempDir()
	hidden := filepath.Join(dir, "hidden.txt")
	if err := os.WriteFile(hidden, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(hidden)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.SetFileAttributes(name, syscall.FILE_ATTRIBUTE_HIDDEN); err != nil {
		t.Fatal(err)
	}
	// "attrib -h", as discovery would ask any other CLI, unhides it.
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, binPath, "--no-cache", "--output=json", "attrib")
	cmd.Dir, cmd.Env = dir, env(t, systemPath())
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("treemand attrib: %v\n%s", err, out)
	}
	if !parseJSON(t, string(out)).hasFlag("/S") {
		t.Errorf("attrib's help was not read: %s", out)
	}
	attrs, err := syscall.GetFileAttributes(name)
	if err != nil {
		t.Fatal(err)
	}
	if attrs&syscall.FILE_ATTRIBUTE_HIDDEN == 0 {
		t.Error("discovery removed the hidden attribute of a file in the current directory")
	}
}

func TestWindowsTools_netshSubcommandsAreRead(t *testing.T) {
	r := run(t, limit, []string{systemPath()}, "--no-cache", "--output=json", "--depth=1", "netsh")
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	root := parseJSON(t, r.stdout)
	for _, name := range []string{"interface", "advfirewall"} {
		if _, ok := root.child(name); !ok {
			t.Errorf("child %s missing: %+v", name, root.Children)
		}
	}
}
