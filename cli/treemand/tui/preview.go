package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/palette"
)

// PreviewModel shows the currently-built command at the top of the screen.
// When focused the user can edit the command text directly; the tree will
// highlight nodes that match the typed tokens.
type PreviewModel struct {
	node    *models.Node
	cfg     *config.Config
	focused bool
	ti      textinput.Model
	cleared string // the command ClearAll removed, for Restore
}

func NewPreviewModel(cfg *config.Config) *PreviewModel {
	ti := textinput.New()
	ti.Placeholder = "type a command…"
	ti.CharLimit = 256
	return &PreviewModel{cfg: cfg, ti: ti}
}

// SetNode updates the preview to reflect the given node. If the pane is not
// currently focused the textinput value is replaced with the node's full path.
func (p *PreviewModel) SetNode(node *models.Node) {
	p.node = node
	if !p.focused && node != nil {
		p.ti.SetValue(strings.Join(node.FullPath, " "))
	}
}

func (p *PreviewModel) SetFocused(focused bool) {
	p.focused = focused
	if focused {
		p.ti.Focus()
		p.ti.CursorEnd()
	} else {
		p.ti.Blur()
	}
}

// Tokens returns whitespace-split tokens of the current textinput value.
func (p *PreviewModel) Tokens() []string {
	v := strings.TrimSpace(p.ti.Value())
	if v == "" {
		return nil
	}
	return strings.Fields(v)
}

// SetCommand replaces the preview with an explicit command string.
func (p *PreviewModel) SetCommand(cmd string) {
	p.ti.SetValue(cmd)
}

// AppendToken appends a single space-separated token to the preview.
func (p *PreviewModel) AppendToken(s string) {
	cur := strings.TrimSpace(p.ti.Value())
	if cur == "" {
		p.ti.SetValue(s)
	} else {
		p.ti.SetValue(cur + " " + s)
	}
	p.ti.CursorEnd()
}

// ClearAll empties the entire preview bar and keeps its command for Restore.
// It reports whether there was one.
func (p *PreviewModel) ClearAll() bool {
	cur := strings.TrimSpace(p.ti.Value())
	if cur == "" {
		return false
	}
	p.cleared = cur
	p.ti.SetValue("")
	return true
}

// CanRestore reports whether the bar is empty and ClearAll emptied one.
func (p *PreviewModel) CanRestore() bool {
	return p.cleared != "" && len(p.Tokens()) == 0
}

// Restore brings back the command ClearAll removed, unless another has been
// built since. It reports whether it did.
func (p *PreviewModel) Restore() bool {
	if !p.CanRestore() {
		return false
	}
	p.ti.SetValue(p.cleared)
	p.ti.CursorEnd()
	p.cleared = ""
	return true
}

// RemoveLastToken removes the last whitespace-delimited token from the
// preview and returns it, "" when there is none.
func (p *PreviewModel) RemoveLastToken() string {
	tokens := p.Tokens()
	if len(tokens) == 0 {
		return ""
	}
	last := tokens[len(tokens)-1]
	p.ti.SetValue(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(p.ti.Value()), last)))
	p.ti.CursorEnd()
	return last
}

// Update forwards tea messages to the textinput when focused.
func (p *PreviewModel) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.ti, cmd = p.ti.Update(msg)
	return cmd
}

// View renders the preview bar.
func (p *PreviewModel) View(width int) string {
	borderColor := palette.Color(palette.Border)
	if p.focused {
		borderColor = palette.Color("#5EA4F5")
	}
	style := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(borderColor).
		Width(width-2).
		Padding(0, 1)

	labelStyle := lipgloss.NewStyle().
		Foreground(palette.Color("#5EA4F5")).
		Bold(true)
	label := labelStyle.Render("► ")

	var content string
	if p.focused {
		p.ti.Width = width - 8 // label(2) + padding(2) + border(2) + slack(2)
		content = label + p.ti.View()
	} else {
		preview := p.buildColoredPreview()
		if preview == "" {
			preview = palette.Faded("").Render("(no command — navigate tree and press Enter)")
		}
		content = label + preview
		room := width - 4 - lipgloss.Width(content) // border slack(2) + padding(2)
		if hints := p.hints(); hints != "" && lipgloss.Width(hints)+2 <= room {
			content += strings.Repeat(" ", room-lipgloss.Width(hints)) + palette.Faded("").Render(hints)
		}
	}
	return style.Render(content)
}

// hints names the tree pane's keys that take the built command apart, or the
// one that brings a cleared command back.
func (p *PreviewModel) hints() string {
	switch {
	case p.CanRestore():
		return restoreHint
	case len(p.Tokens()) > 1:
		return hintFor([]string{ModeTree}, actRemoveToken) + "  " + hintFor([]string{ModeTree}, actClear)
	default:
		return ""
	}
}

// buildColoredPreview renders the current textinput value with color-coded tokens.
func (p *PreviewModel) buildColoredPreview() string {
	tokens := p.Tokens()
	if len(tokens) == 0 {
		if p.node != nil {
			return buildColoredFromTokens(p.node.FullPath, p.cfg)
		}
		return ""
	}
	return buildColoredFromTokens(tokens, p.cfg)
}

// buildColoredFromTokens renders a manually-typed command with color coding
// by classifying each token (base CLI, subcommands, flags, values).
func buildColoredFromTokens(tokens []string, cfg *config.Config) string {
	if len(tokens) == 0 {
		return ""
	}
	baseStyle := lipgloss.NewStyle().Bold(true).Foreground(palette.Color(cfg.Colors.Base))
	subcmdStyle := lipgloss.NewStyle().Foreground(palette.Color(cfg.Colors.Subcmd))
	flagStyle := lipgloss.NewStyle().Foreground(palette.Color(cfg.Colors.Flag))
	valueStyle := lipgloss.NewStyle().Foreground(palette.Color(cfg.Colors.Value))

	var parts []string
	flagNext := false
	for i, tok := range tokens {
		switch {
		case i == 0:
			parts = append(parts, baseStyle.Render(tok))
		case flagNext:
			parts = append(parts, valueStyle.Render(tok))
			flagNext = false
		case strings.HasPrefix(tok, "--") || (strings.HasPrefix(tok, "-") && len(tok) == 2):
			parts = append(parts, flagStyle.Render(tok))
			if strings.Contains(tok, "=") {
				flagNext = false
			} else {
				flagNext = true // next token may be the value
			}
		default:
			parts = append(parts, subcmdStyle.Render(tok))
			flagNext = false
		}
	}
	return strings.Join(parts, " ")
}
