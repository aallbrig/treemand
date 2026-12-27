package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// shownFlags is the names the picker lists, in order.
func shownFlags(m *Model) string {
	var names []string
	for _, i := range m.fm.matches() {
		names = append(names, m.fm.entries[i].flag.Name)
	}
	return strings.Join(names, " ")
}

func TestFlagFilter_narrowsAndRanks(t *testing.T) {
	flags := []models.Flag{
		{Name: "--reallow", Description: "allow again"},
		{Name: "--all", ShortName: "a", Description: "every file"},
		{Name: "--amend", Description: "rewrite the last commit"},
		{Name: "--jobs", ShortName: "j", ValueType: "int", Description: "how many at once"},
		{Name: "-m", Description: "message text"},
	}
	for filter, want := range map[string]string{
		"":        "--reallow --all --amend --jobs -m",
		"all":     "--all --reallow",
		"--al":    "--all --reallow",
		"AMEND":   "--amend",
		"-j":      "--jobs",
		"rewrite": "--amend",
		"--":      "--reallow --all --amend --jobs -m",
		"am last": "--amend",
		"zzz":     "",
	} {
		m, root := newModalModel(t)
		root.Flags = flags
		selectNode(t, m, root)
		press(m, "f")
		m.fm.filter.SetValue(filter)
		if got := shownFlags(m); got != want {
			t.Errorf("filter %q lists %q, want %q", filter, got, want)
		}
	}
}

// -v and -V are different flags: the one typed comes first.
func TestFlagFilter_shortNameCase(t *testing.T) {
	for filter, want := range map[string]string{
		"-V": "--version --verbose",
		"-v": "--verbose --version",
		"-X": "--exec", // the other case still finds a flag
	} {
		m, root := newModalModel(t)
		root.Flags = []models.Flag{
			{Name: "--verbose", ShortName: "v"}, {Name: "--version", ShortName: "V"}, {Name: "--exec", ShortName: "x"},
		}
		selectNode(t, m, root)
		press(m, "f")
		typeText(m, filter)
		if got := shownFlags(m); got != want {
			t.Errorf("filter %q lists %q, want %q", filter, got, want)
		}
	}
}

func TestFlagFilter_enterAddsTheMatch(t *testing.T) {
	m := openCommitFlags(t)
	typeText(m, "pag")
	if got := shownFlags(m); got != "--paginate" {
		t.Fatalf("list = %q, want --paginate only", got)
	}
	press(m, "enter")
	if got := previewText(m); got != "git commit --paginate" {
		t.Errorf("preview = %q", got)
	}
	// A value flag found by filtering gets its value.
	press(m, "esc")
	typeText(m, "mess")
	press(m, "enter")
	typeText(m, "fix")
	press(m, "enter")
	if got := previewText(m); got != "git commit --paginate --message=fix" {
		t.Errorf("preview = %q", got)
	}
}

func TestFlagFilter_keysThatMovedAreText(t *testing.T) {
	m := openCommitFlags(t)
	typeText(m, "jkq")
	if !m.fm.active || m.fm.filter.Value() != "jkq" {
		t.Fatalf("active=%v filter=%q, want the letters typed", m.fm.active, m.fm.filter.Value())
	}
	if v := m.View(); !strings.Contains(v, "no matching flags") {
		t.Errorf("an empty result should say so:\n%s", v)
	}
	press(m, "enter", "down", "up")
	if got := previewText(m); got != "git" {
		t.Errorf("Enter with no match changed the preview to %q", got)
	}
}

func TestFlagFilter_escClearsThenCloses(t *testing.T) {
	m := openCommitFlags(t)
	typeText(m, "/pag") // a leading / is the tree's filter key, not text
	if got := m.fm.filter.Value(); got != "pag" {
		t.Errorf("filter = %q, want pag", got)
	}
	press(m, "esc")
	if !m.fm.active || m.fm.filter.Value() != "" {
		t.Fatalf("first esc: active=%v filter=%q, want open and cleared", m.fm.active, m.fm.filter.Value())
	}
	if got := m.fm.entries[m.fm.cursor].flag.Name; got != "--paginate" {
		t.Errorf("clearing the filter moved the cursor to %s", got)
	}
	press(m, "esc")
	if m.fm.active {
		t.Error("second esc should close the picker")
	}
}

func TestFlagFilter_boxKeepsItsHeight(t *testing.T) {
	m := openCommitFlags(t)
	height := func() int { return strings.Count(m.renderFlagModal(), "│") + lipgloss.Height(m.View()) }
	want := height()
	for _, r := range "pagx" {
		typeText(m, string(r))
		if got := height(); got != want {
			t.Errorf("after %q the box is a different height (%d, want %d)", m.fm.filter.Value(), got, want)
		}
	}
}
