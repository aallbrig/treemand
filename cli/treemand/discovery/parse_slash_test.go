package discovery_test

import (
	"slices"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

func TestParse_slashRows(t *testing.T) {
	help := `TOOL source [/A] [/quiet]

  source       Specifies the file.
  /A           Copies only archived files,
               even if /B is given.
  /D:m-d-y     Copies files changed since.
  /MT[:n]      Uses n threads.
  /S  system   Connects to system.
  /LIST, /L    Lists them.
  /Get-Info    - Shows information.
  /EXCLUDE:file1[+file2]
               Leaves files out.
  /[-]SPARSE   Keeps the sparse state.
  /?           Help.
`
	got := discovery.ParseHelpOutputFor(help, "tool")
	want := []models.Flag{
		{Name: "/A", ValueType: "bool", Description: "Copies only archived files,"},
		{Name: "/D", ValueType: "m-d-y", ValueSeparator: ":", Description: "Copies files changed since."},
		{Name: "/MT", ValueType: "n", ValueSeparator: ":", Description: "Uses n threads."},
		{Name: "/S", ValueType: "system", ValueSeparator: " ", Description: "Connects to system."},
		{Name: "/LIST", ValueType: "bool", Description: "Lists them."},
		{Name: "/Get-Info", ValueType: "bool", Description: "Shows information."},
		{Name: "/EXCLUDE", ValueType: "file1[+file2]", ValueSeparator: ":", Description: "Leaves files out."},
		{Name: "/SPARSE", ValueType: "bool", Description: "Keeps the sparse state."},
		{Name: "/?", ValueType: "bool", Description: "Help."},
	}
	if !slices.Equal(got.Flags, want) {
		t.Errorf("flags =\n%+v\nwant\n%+v", got.Flags, want)
	}
	if len(got.Subcommands) > 0 {
		t.Errorf("operands read as subcommands: %q", got.Subcommands)
	}
}

func TestParse_unixPathsAreNotSlashOptions(t *testing.T) {
	help := `Usage: tool [OPTIONS]

Options:
  -v, --verbose  say more

Files:
  /tmp           temporary files
  /etc/tool.conf the configuration
  /var           state
  /run           sockets
`
	for _, f := range discovery.ParseHelpOutputFor(help, "tool").Flags {
		if f.Name != "--verbose" {
			t.Errorf("a path was read as the flag %q", f.Name)
		}
	}
}

func TestParse_getHelpParameters(t *testing.T) {
	help := `NAME
    Get-Thing

SYNOPSIS
    Gets a thing
    from somewhere.

SYNTAX
    Get-Thing [[-Name] <System.String[]>] -Id <int> [-Kind {Alias | Code}] [-Force]
    [<CommonParameters>]

    Get-Thing [-Quiet] [<CommonParameters>]

PARAMETERS
    -Id <int>
        The thing's number.
        More of it.

        Required?                    true

    -Force [<System.Management.Automation.SwitchParameter>]
        Skips the -Name check.

    -Bare <int>

        Required?                    false
`
	got := discovery.ParseHelpOutputFor(help, "Get-Thing")
	want := []models.Flag{
		{Name: "-Id", ValueType: "int", ValueSeparator: " ", Description: "The thing's number. More of it."},
		{Name: "-Force", ValueType: "bool", Description: "Skips the -Name check."},
		{Name: "-Bare", ValueType: "int", ValueSeparator: " "},
		{Name: "-Name", ValueType: "String[]", ValueSeparator: " "},
		{Name: "-Kind", ValueType: "Alias|Code", ValueSeparator: " "},
		{Name: "-Quiet", ValueType: "bool"},
	}
	if !slices.Equal(got.Flags, want) {
		t.Errorf("flags =\n%+v\nwant\n%+v", got.Flags, want)
	}
	if got.Description != "Gets a thing from somewhere." {
		t.Errorf("description = %q", got.Description)
	}
}

func TestParse_aManPageIsNotGetHelp(t *testing.T) {
	help := "NAME\n    tool - does things\n\nSYNOPSIS\n    tool [-v]\n\nOPTIONS\n    -v    say more\n"
	if got := discovery.ParseHelpOutputFor(help, "tool").Description; got != "does things" {
		t.Errorf("description = %q", got)
	}
}

// Without Update-Help, Get-Help knows only the syntax.
func TestParse_partialGetHelp(t *testing.T) {
	help := `NAME
    Get-Process
    
SYNTAX
    Get-Process [[-Name] <string[]>] [-Module] [-FileVersionInfo] [<CommonParameters>]
    
    Get-Process [[-Name] <string[]>] -IncludeUserName [<CommonParameters>]
    
    Get-Process -Id <int[]> [-Module] [-FileVersionInfo] [<CommonParameters>]
    
    Get-Process -Id <int[]> -IncludeUserName [<CommonParameters>]
    
    Get-Process -InputObject <Process[]> [-Module] [-FileVersionInfo] [<CommonParameters>]
    
    Get-Process -InputObject <Process[]> -IncludeUserName [<CommonParameters>]
    

ALIASES
    gps
    ps

REMARKS
    Get-Help cannot find the Help files for this cmdlet on this computer.
`
	got := discovery.ParseHelpOutputFor(help, "Get-Process")
	var names []string
	for _, f := range got.Flags {
		names = append(names, f.Name)
	}
	want := []string{"-Name", "-Module", "-FileVersionInfo", "-IncludeUserName", "-Id", "-InputObject"}
	if !slices.Equal(names, want) || got.Description != "" || len(got.Subcommands) > 0 {
		t.Errorf("flags %q, description %q, subcommands %q; want flags %q only", names, got.Description, got.Subcommands, want)
	}
}
