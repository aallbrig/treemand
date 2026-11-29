package tui

import (
	"regexp"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/aallbrig/treemand/cli/treemand/config"
)

var colourSGR = regexp.MustCompile(`\x1b\[[0-9;]*(?:38|48);[0-9;]*m`)

// TestNoColorConfig_drawsNoColour covers --no-color and no_color: true on a
// truecolour terminal, where lipgloss would otherwise draw colour.
func TestNoColorConfig_drawsNoColour(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)

	root, _ := dialogTree()
	cfg := config.DefaultConfig()
	cfg.NoColor = true
	m := NewModel(root, cfg)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	frame := m.View()
	if colourSGR.MatchString(frame) {
		t.Errorf("frame with NoColor has colour escapes: %q", colourSGR.FindString(frame))
	}
	// Without colour the selected row is marked in reverse video.
	if !regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?7(?:;[0-9;]*)?m[^\x1b]*aws`).MatchString(frame) {
		t.Errorf("selected row is not drawn in reverse video: %q", frame)
	}
}

func TestColorConfig_drawsColour(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)

	root, _ := dialogTree()
	cfg := config.DefaultConfig()
	cfg.NoColor = false
	m := NewModel(root, cfg)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if frame := m.View(); !colourSGR.MatchString(frame) {
		t.Error("frame without NoColor on a truecolour terminal draws no colour")
	}
}
