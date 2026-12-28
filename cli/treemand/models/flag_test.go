package models_test

import (
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

func TestFlagSpelling(t *testing.T) {
	for want, f := range map[string]models.Flag{
		"--all": {Name: "all"}, "--force": {Name: "--force"}, "-chdir": {Name: "-chdir"},
		"/MIR": {Name: "/MIR"}, "-v": {ShortName: "v"},
	} {
		if got := f.Spelling(); got != want {
			t.Errorf("%+v is spelled %q, want %q", f, got, want)
		}
	}
}

func TestFlagIs(t *testing.T) {
	slash, dash := models.Flag{Name: "/LEV"}, models.Flag{Name: "--Verbose", ShortName: "-v"}
	for name, want := range map[string]bool{"/lev": true, "LEV": true, "/L": false} {
		if slash.Is(name) != want {
			t.Errorf("/LEV.Is(%q) = %v", name, !want)
		}
	}
	for name, want := range map[string]bool{"Verbose": true, "-v": true, "--verbose": false, "-V": false} {
		if dash.Is(name) != want {
			t.Errorf("--Verbose.Is(%q) = %v", name, !want)
		}
	}
}

func TestFlagWithValue(t *testing.T) {
	for want, sep := range map[string]string{"/LEV=5": "", "/LEV:5": ":", "/LEV 5": " "} {
		if got := (models.Flag{Name: "/LEV", ValueSeparator: sep}).WithValue("5"); got != want {
			t.Errorf("separator %q: %q, want %q", sep, got, want)
		}
	}
}
