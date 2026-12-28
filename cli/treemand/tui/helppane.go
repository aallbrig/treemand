package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/palette"
)

type helpMode int

const (
	helpModeNode helpMode = iota
	helpModeFlag
	helpModePositional
)

// HelpPaneModel shows structured --help content for the selected node.
// The content is scrollable when the pane has focus.
type HelpPaneModel struct {
	node          *models.Node
	cfg           *config.Config
	width         int
	height        int
	scrollOffset  int
	focused       bool
	lines         []string // pre-rendered content lines
	mode          helpMode
	selFlag       *models.Flag
	selPositional *models.Positional
	selOwner      *models.Node
	// notice explains noticeNode's help, shown above it: discovery found
	// nothing there, so its text is the CLI's output, not documentation.
	notice     string
	noticeNode *models.Node
	raw        rawChoice
	rawLine    int // index in lines of the raw help's heading
}

// rawChoice is whether the user asked for the raw help or against it.
type rawChoice int

const (
	rawAuto rawChoice = iota // shown where it fits
	rawShown
	rawHidden
)

// rawHelpWidth is the narrowest text width where raw help shows unasked: CLIs
// lay their help out for 80 columns.
const rawHelpWidth = 80

func NewHelpPaneModel(cfg *config.Config) *HelpPaneModel {
	return &HelpPaneModel{cfg: cfg}
}

// SetNode clears flag/positional context and sets node context.
func (h *HelpPaneModel) SetNode(node *models.Node) {
	if h.mode == helpModeNode && h.node == node {
		return
	}
	h.mode = helpModeNode
	h.selFlag = nil
	h.selPositional = nil
	h.selOwner = nil
	h.node = node
	h.scrollOffset = 0
	h.rebuildLines()
}

// NodeChanged redraws the pane if it shows node, whose help discovery has
// just filled in or refreshed.
func (h *HelpPaneModel) NodeChanged(node *models.Node) {
	if h.mode == helpModeNode && h.node == node {
		h.rebuildLines()
	}
}

// SetNotice shows notice above node's help, which it says is the CLI's
// output rather than documentation. A nil node clears it.
func (h *HelpPaneModel) SetNotice(node *models.Node, notice string) {
	h.noticeNode, h.notice = node, notice
	if h.mode == helpModeNode {
		h.rebuildLines()
	}
}

// SetFlagContext sets content to the given flag's info.
func (h *HelpPaneModel) SetFlagContext(f *models.Flag, owner *models.Node) {
	h.mode = helpModeFlag
	h.selFlag = f
	h.selOwner = owner
	h.scrollOffset = 0
	h.rebuildLines()
}

// SetPositionalContext sets content to the given positional's info.
func (h *HelpPaneModel) SetPositionalContext(p *models.Positional, owner *models.Node) {
	h.mode = helpModePositional
	h.selPositional = p
	h.selOwner = owner
	h.scrollOffset = 0
	h.rebuildLines()
}

// SetSize sets the pane's size. The width decides whether raw help fits, so
// a change can redraw the content.
func (h *HelpPaneModel) SetSize(w, hi int) {
	showed := h.showsRaw()
	h.width = w
	h.height = hi
	if h.showsRaw() != showed {
		h.rebuildLines()
	}
}

// foldable reports whether the node view has raw help and parsed sections to
// show in its place.
func (h *HelpPaneModel) foldable() bool {
	n := h.node
	return h.mode == helpModeNode && n != nil && n.HelpText != "" && n != h.noticeNode &&
		len(n.Flags)+len(n.Positionals)+len(n.Children) > 0
}

// showsRaw reports whether a foldable node's raw help is unfolded.
func (h *HelpPaneModel) showsRaw() bool {
	if h.raw == rawAuto {
		return h.width-4 >= rawHelpWidth
	}
	return h.raw == rawShown
}

// ToggleRaw shows the raw help, scrolled to its start, or hides it, for every
// command from now on. It reports false, and does nothing, when the pane has
// no raw help to fold.
func (h *HelpPaneModel) ToggleRaw() bool {
	if !h.foldable() {
		return false
	}
	h.scrollOffset = 0
	if h.showsRaw() {
		h.raw = rawHidden
		h.rebuildLines()
		return true
	}
	h.raw = rawShown
	h.rebuildLines()
	h.ScrollDown(h.wrappedLen(h.lines[:h.rawLine]))
	return true
}

func (h *HelpPaneModel) SetFocused(f bool) { h.focused = f }

func (h *HelpPaneModel) ScrollUp(n int) {
	h.scrollOffset -= n
	if h.scrollOffset < 0 {
		h.scrollOffset = 0
	}
}

func (h *HelpPaneModel) ScrollDown(n int) {
	// Use a generous upper bound; View() clamps to the actual wrapped line count.
	h.scrollOffset += n
	maxOff := h.wrappedLineCount() - h.viewportLines()
	if maxOff < 0 {
		maxOff = 0
	}
	if h.scrollOffset > maxOff {
		h.scrollOffset = maxOff
	}
}

func (h *HelpPaneModel) PageUp()   { h.ScrollUp(h.viewportLines()) }
func (h *HelpPaneModel) PageDown() { h.ScrollDown(h.viewportLines()) }
func (h *HelpPaneModel) Top()      { h.scrollOffset = 0 }
func (h *HelpPaneModel) Bottom() {
	maxOff := h.wrappedLineCount() - h.viewportLines()
	if maxOff < 0 {
		maxOff = 0
	}
	h.scrollOffset = maxOff
}

// wrappedLineCount returns the number of display lines after word-wrapping
// at the current pane width. Used for scroll boundary calculations.
func (h *HelpPaneModel) wrappedLineCount() int { return h.wrappedLen(h.lines) }

// wrappedLen is how many display lines lines take at the pane's width.
func (h *HelpPaneModel) wrappedLen(lines []string) int {
	innerW := h.width - 4
	if innerW < 1 {
		return len(lines)
	}
	count := 0
	for _, line := range lines {
		count += len(wordWrap(line, innerW))
	}
	return count
}

func (h *HelpPaneModel) viewportLines() int {
	v := h.height - 3
	if v < 1 {
		return 1
	}
	return v
}

func (h *HelpPaneModel) View(w, hi int) string {
	h.SetSize(w, hi)
	if len(h.lines) == 0 {
		h.rebuildLines()
	}

	innerW := w - 4
	if innerW < 1 {
		innerW = 1
	}

	// Word-wrap source lines to fit the pane width, producing the actual
	// display lines used for scrolling and rendering.
	var wrapped []string
	for _, line := range h.lines {
		wrapped = append(wrapped, wordWrap(line, innerW)...)
	}

	vp := h.viewportLines()

	// Clamp scroll offset to wrapped line count.
	maxOff := len(wrapped) - vp
	if maxOff < 0 {
		maxOff = 0
	}
	if h.scrollOffset > maxOff {
		h.scrollOffset = maxOff
	}

	end := h.scrollOffset + vp
	if end > len(wrapped) {
		end = len(wrapped)
	}
	slice := wrapped[h.scrollOffset:end]

	padded := make([]string, vp)
	copy(padded, slice)
	for i := len(slice); i < vp; i++ {
		padded[i] = ""
	}

	position := ""
	if len(wrapped) > vp {
		position = fmt.Sprintf(" · lines %d-%d/%d", h.scrollOffset+1, end, len(wrapped))
	}

	title := "Help"
	switch h.mode {
	case helpModeFlag:
		if h.selFlag != nil {
			title += ": " + h.selFlag.Name
		}
	case helpModePositional:
		if h.selPositional != nil {
			title += ": <" + h.selPositional.Name + ">"
		}
	default:
		if h.node != nil {
			title += ": " + h.node.Name
		}
	}
	// A long name gives way to the position: a wrapped title would push the
	// pane past its height.
	title = ansi.Truncate(title, max(innerW-lipgloss.Width(position), 0), "…") + position
	title = ansi.Truncate(title, innerW, "")

	borderColor := palette.Color(palette.Border)
	if h.focused {
		borderColor = palette.Color("#5EA4F5")
	}

	titleStyle := lipgloss.NewStyle().Bold(true)
	if h.focused {
		titleStyle = titleStyle.Foreground(palette.Color("#5EA4F5"))
	}

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(w - 2).
		Height(hi - 2)

	content := titleStyle.Render(title) + "\n" + strings.Join(padded, "\n")
	return boxStyle.Render(content)
}

// wordWrap breaks a string into lines that fit within maxW columns,
// splitting at word boundaries when possible. Returns at least one line.
func wordWrap(s string, maxW int) []string {
	if maxW <= 0 {
		return []string{s}
	}
	if len(s) <= maxW {
		return []string{s}
	}

	var lines []string
	for len(s) > maxW {
		// Find the last space within the allowed width.
		cut := strings.LastIndex(s[:maxW], " ")
		if cut <= 0 {
			// No space found — hard break at maxW.
			cut = maxW
			lines = append(lines, s[:cut])
			s = s[cut:]
		} else {
			lines = append(lines, s[:cut])
			s = s[cut+1:] // skip the space
		}
	}
	lines = append(lines, s)
	return lines
}

func (h *HelpPaneModel) rebuildLines() {
	switch h.mode {
	case helpModeFlag:
		h.rebuildFlagLines()
	case helpModePositional:
		h.rebuildPositionalLines()
	default:
		h.rebuildNodeLines()
	}
}

func (h *HelpPaneModel) rebuildFlagLines() {
	if h.selFlag == nil {
		h.lines = nil
		return
	}
	f := h.selFlag
	var sb strings.Builder
	name := f.Name
	if f.ShortName != "" {
		name += " [-" + f.ShortName + "]"
	}
	sb.WriteString("Name: " + name + "\n")
	vt := f.ValueType
	if vt == "" {
		vt = "bool"
	}
	sb.WriteString("Type: " + vt + "\n")
	if f.Description != "" {
		sb.WriteString("Description: " + f.Description + "\n")
	}
	if h.selOwner != nil {
		sb.WriteString("\nCommand: " + h.selOwner.FullCommand() + "\n")
	}
	raw := sb.String()
	h.lines = strings.Split(strings.TrimRight(raw, "\n"), "\n")
}

func (h *HelpPaneModel) rebuildPositionalLines() {
	if h.selPositional == nil {
		h.lines = nil
		return
	}
	p := h.selPositional
	var sb strings.Builder
	sb.WriteString("Argument: <" + p.Name + ">\n")
	req := "no"
	if p.Required {
		req = "yes"
	}
	sb.WriteString("Required: " + req + "\n")
	if p.Description != "" {
		sb.WriteString("Description: " + p.Description + "\n")
	}
	if h.selOwner != nil {
		sb.WriteString("\nCommand: " + h.selOwner.FullCommand() + "\n")
	}
	raw := sb.String()
	h.lines = strings.Split(strings.TrimRight(raw, "\n"), "\n")
}

func (h *HelpPaneModel) rebuildNodeLines() {
	if h.node == nil {
		h.lines = nil
		return
	}
	var sb strings.Builder
	if h.notice != "" && h.noticeNode == h.node {
		// The CLI's text is what it printed instead of help: say so, and
		// do not dress it up as a description.
		sb.WriteString(h.notice + "\n\n")
		if h.node.HelpText != "" {
			sb.WriteString("Output:\n" + h.node.HelpText)
		}
		h.lines = strings.Split(strings.TrimRight(sb.String(), "\n"), "\n")
		return
	}
	if h.node.Description != "" {
		sb.WriteString(h.node.Description + "\n\n")
	}
	if why := h.node.DiscoveryErr; why != "" {
		sb.WriteString("⚠ Its help could not be read: " + strings.TrimPrefix(why, models.UnreadPrefix) + "\nPress R to try again.\n\n")
	}
	writeHelpFlags(&sb, h.node.Flags)
	writeHelpPositionals(&sb, h.node.Positionals)
	writeHelpSubcommands(&sb, h.node.Children)
	h.rawLine = strings.Count(sb.String(), "\n")
	switch {
	case h.node.HelpText == "":
	case !h.foldable():
		sb.WriteString("Raw help:\n" + stripManChrome(h.node.HelpText))
	case h.showsRaw():
		sb.WriteString("Raw help (m hides it):\n" + stripManChrome(h.node.HelpText))
	default:
		sb.WriteString("Raw help hidden (m shows it)")
	}
	h.lines = strings.Split(strings.TrimRight(sb.String(), "\n"), "\n")
}

// writeHelpFlags writes the node view's Flags section, one label per flag
// with its description indented on the next line.
func writeHelpFlags(sb *strings.Builder, flags []models.Flag) {
	if len(flags) == 0 {
		return
	}
	sb.WriteString("Flags:\n")
	for _, f := range flags {
		sb.WriteString("  " + helpFlagLabel(f) + "\n")
		if f.Description != "" {
			sb.WriteString("      " + f.Description + "\n")
		}
	}
	sb.WriteString("\n")
}

// helpFlagLabel is a flag's name, its short name (dashed if it is not
// already) and, for a non-bool value, its type in angle brackets.
func helpFlagLabel(f models.Flag) string {
	name := f.Name
	switch {
	case f.ShortName == "":
	case strings.HasPrefix(f.ShortName, "-"):
		name += ", " + f.ShortName
	default:
		name += ", -" + f.ShortName
	}
	if f.ValueType != "" && f.ValueType != "bool" {
		name += " <" + f.ValueType + ">"
	}
	return name
}

// writeHelpPositionals writes the Positionals section: <name> when
// required, [name] when optional.
func writeHelpPositionals(sb *strings.Builder, positionals []models.Positional) {
	if len(positionals) == 0 {
		return
	}
	sb.WriteString("Positionals:\n")
	for _, p := range positionals {
		if p.Required {
			sb.WriteString("  <" + p.Name + ">\n")
		} else {
			sb.WriteString("  [" + p.Name + "]\n")
		}
	}
	sb.WriteString("\n")
}

// writeHelpSubcommands writes the Subcommands section, one child per line
// with its description after two spaces.
func writeHelpSubcommands(sb *strings.Builder, children []*models.Node) {
	if len(children) == 0 {
		return
	}
	sb.WriteString("Subcommands:\n")
	for _, child := range children {
		line := "  " + child.Name
		if child.Description != "" {
			line += "  " + child.Description
		}
		sb.WriteString(line + "\n")
	}
	sb.WriteString("\n")
}
