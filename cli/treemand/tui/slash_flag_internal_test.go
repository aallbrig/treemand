package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

func TestFlagPicker_joinsASlashOptionTheWayItsCLIDoes(t *testing.T) {
	for sep, want := range map[string]string{":": "robocopy /LEV:5", " ": "robocopy /LEV 5", "": "robocopy /LEV=5"} {
		flag := models.Flag{Name: "/LEV", ValueType: "n", ValueSeparator: sep}
		root := &models.Node{Name: "robocopy", FullPath: []string{"robocopy"}, Discovered: true, Flags: []models.Flag{flag}}
		m := NewModel(root, config.DefaultConfig())
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		m.openFlagModal()
		m.pickFlag()
		m.fm.valueInput.SetValue("5")
		m.updateFlagValue(tea.KeyMsg{Type: tea.KeyEnter})
		if got := m.preview.ti.Value(); got != want {
			t.Errorf("separator %q: command = %q, want %q", sep, got, want)
		}
		if sep != "" && !isFlagActive(flag, m.preview.Tokens()) {
			t.Errorf("separator %q: /LEV is not shown as in use", sep)
		}
	}
}

func TestIsFlagActive_slashOptionsIgnoreCase(t *testing.T) {
	f := models.Flag{Name: "/MIR"}
	if !isFlagActive(f, []string{"robocopy", "/mir"}) {
		t.Error("/mir is /MIR on Windows")
	}
	if isFlagActive(f, []string{"robocopy", "/M"}) {
		t.Error("/M is another option")
	}
}
