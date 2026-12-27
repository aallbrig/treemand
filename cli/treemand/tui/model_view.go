package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/aallbrig/treemand/cli/treemand/palette"
)

const previewBarHeight = 2

func (m *Model) applyLayout() {
	if m.width == 0 || m.height == 0 {
		return
	}
	cH := m.contentHeight()
	m.tree.SetSize(m.treeWidth(), cH)
	m.helpPane.SetSize(m.helpWidth(), cH)
}

func (m *Model) contentHeight() int {
	h := m.height - previewBarHeight - 1
	if h < 1 {
		return 1
	}
	return h
}

func (m *Model) treeWidth() int {
	if m.showHelpPane && m.width >= 80 {
		tw := m.width * 55 / 100
		if tw < 30 {
			tw = 30
		}
		return tw
	}
	return m.width
}

func (m *Model) helpWidth() int {
	return m.width - m.treeWidth()
}

func (m *Model) View() string {
	frame := m.view()
	if m.cfg.NoColor {
		return palette.StripColour(frame)
	}
	return frame
}

func (m *Model) view() string {
	// Bubble Tea draws once before it reports the terminal's size; a layout
	// for no size would scroll the tree to fit one line.
	if m.quitting || !m.sized {
		return ""
	}

	if m.sm.active {
		return m.renderSearchModal()
	}
	if m.kb.active {
		return m.renderKeybindModal()
	}
	if m.rm.active {
		return m.renderRecentsModal()
	}
	if m.pm.active {
		return m.renderPresetsModal()
	}
	if m.st.active {
		return m.renderSettingsModal()
	}
	if m.modal.active {
		return m.renderModal()
	}
	if m.fm.active {
		return m.renderFlagModal()
	}
	if m.vm.active {
		return m.renderValueInputModal()
	}

	previewBar := m.preview.View(m.width)
	statusBar := m.renderStatusBar()

	cH := m.contentHeight()
	treeView := m.tree.ViewSized(m.treeWidth(), cH)

	var body string
	if m.showHelpPane && m.helpWidth() > 20 {
		helpView := m.helpPane.View(m.helpWidth(), cH)
		body = lipgloss.JoinHorizontal(lipgloss.Top, treeView, helpView)
	} else {
		body = treeView
	}

	return lipgloss.JoinVertical(lipgloss.Left, previewBar, body, statusBar)
}

func (m *Model) renderStatusBar() string {
	// Left side: what is currently selected / focused item context.
	selected := ""
	if sel := m.tree.SelectedItem(); sel != nil {
		switch sel.Kind {
		case SelFlag:
			selected = sel.Flag.Name
			if sel.Flag.ValueType != "" && sel.Flag.ValueType != "bool" {
				selected += " <" + sel.Flag.ValueType + ">"
			}
			if sel.Owner != nil {
				selected = sel.Owner.Name + " " + selected
			}
		case SelPositional:
			selected = "<" + sel.Positional.Name + ">"
			if sel.Owner != nil {
				selected = sel.Owner.Name + " " + selected
			}
		default:
			if sel.Node != nil {
				selected = sel.Node.FullCommand()
			}
		}
	}
	leftStyle := lipgloss.NewStyle().Bold(true)
	if m.statusMsg != "" && !m.filtering {
		leftStyle = leftStyle.Foreground(palette.Color("#FFB86C"))
	}
	left := leftStyle.Render(selected)

	// Right side: context-sensitive key hints.
	// Priority: the open filter line, which is where the typing goes (a one-shot
	// message waits until it closes) > one-shot statusMsg > timed message (e.g. style name) > contextual hints.
	var hint string
	var hintStyle lipgloss.Style
	progress := ""
	if p := m.crawlProgress(); p != "" {
		// Background discovery stays visible however the hints change.
		progress = lipgloss.NewStyle().Foreground(palette.Color("#8BE9FD")).Render(p) + "  "
	}
	schemeIndicator := "[" + schemeName(m.scheme) + "] "
	switch {
	case m.filtering:
		hint = m.filterPrompt(m.width - lipgloss.Width(left+progress) - 3)
		hintStyle = palette.Faded("")
	case m.statusMsg != "":
		hint = m.statusMsg
		m.statusMsg = ""
		hintStyle = lipgloss.NewStyle().Foreground(palette.Color("#FFB86C"))
	case m.timedMsg != "":
		hint = m.timedMsg
		hintStyle = lipgloss.NewStyle().Foreground(palette.Color("#BD93F9"))
	case m.focusedPane == panePreview:
		hint = Footer(ModePreview)
		hintStyle = palette.Faded("")
	case m.focusedPane == paneHelp:
		hint = Footer(ModeHelpPane)
		hintStyle = palette.Faded("")
	default:
		lead := strings.TrimLeft(m.tree.MatchCount()+"  "+schemeIndicator, " ")
		hint = lead + fitHints(Footer(schemeMode(m.scheme)), m.width-lipgloss.Width(left)-3-len(lead))
		hintStyle = palette.Faded("")
	}
	right := progress + hintStyle.Render(hint)

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

// filterPrompt is the open filter line: what is typed, how many commands it
// matches, and its keys when they fit in avail columns.
func (m *Model) filterPrompt(avail int) string {
	prompt := strings.TrimRight(m.filter.View()+"  "+m.tree.MatchCount(), " ")
	if full := prompt + "  " + Footer(ModeFilter); lipgloss.Width(full) <= avail {
		return full
	}
	return prompt
}

// fitHints removes whole hint tokens (double-space separated) until the text
// fits in avail columns, so the footer never truncates mid-token.
func fitHints(hints string, avail int) string {
	tokens := strings.Split(hints, "  ")
	dropped := map[int]bool{}
	join := func() string {
		var kept []string
		for i, t := range tokens {
			if !dropped[i] {
				kept = append(kept, t)
			}
		}
		return strings.Join(kept, "  ")
	}
	out := join()
	for _, idx := range hintDropPositions() {
		if lipgloss.Width(out) <= avail || idx >= len(tokens) {
			break
		}
		dropped[idx] = true
		out = join()
	}
	return out
}

func schemeName(s NavScheme) string {
	switch s {
	case SchemeVim:
		return "vim"
	case SchemeWASD:
		return "wasd"
	default:
		return "arrows"
	}
}

func paneName(p pane) string {
	switch p {
	case panePreview:
		return "preview"
	case paneHelp:
		return "help"
	default:
		return "tree"
	}
}
