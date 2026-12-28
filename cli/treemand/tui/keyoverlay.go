package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/aallbrig/treemand/cli/treemand/palette"
)

const (
	// overlayTwoColumns is the narrowest terminal whose ? overlay has two
	// columns.
	overlayTwoColumns = 80
	// overlayKeyWidth is the widest a key label gets before it wraps.
	overlayKeyWidth = 13
	// overlayGap is the space between the overlay's two columns.
	overlayGap = 2
)

// overlayRows is the key map's rows in a section of the ? overlay.
func overlayRows(section string) []Binding {
	var rows []Binding
	for _, b := range keymap {
		if b.Section == section {
			rows = append(rows, b)
		}
	}
	return rows
}

// KeyOverlay returns the ? overlay's text without its layout: one section per
// heading, each row a key column and what it does.
func KeyOverlay() string {
	var sb strings.Builder
	for i, section := range overlaySections {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(section)
		for _, b := range overlayRows(section) {
			fmt.Fprintf(&sb, "\n  %s   %s", b.Label, b.Help)
		}
	}
	return sb.String()
}

// overlayLines lays the ? overlay's sections out in one or two columns, in
// width screen columns.
func overlayLines(width, columns int) []string {
	colW := (width - overlayGap*(columns-1)) / columns
	var sections [][]string
	for _, s := range overlaySections {
		sections = append(sections, sectionLines(s, colW))
	}
	left := stackSections(sections)
	if columns == 1 {
		return left
	}
	var right []string
	for i := 1; i < len(sections); i++ { // the split with the shorter result
		l, r := stackSections(sections[:i]), stackSections(sections[i:])
		if max(len(l), len(r)) < max(len(left), len(right)) {
			left, right = l, r
		}
	}
	out := make([]string, max(len(left), len(right)))
	for i := range out {
		if i < len(left) {
			out[i] = left[i]
		}
		if i < len(right) {
			out[i] = padRight(out[i], colW+overlayGap) + right[i]
		}
	}
	return out
}

// stackSections puts sections under each other, a blank line between them.
func stackSections(sections [][]string) []string {
	var out []string
	for i, s := range sections {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, s...)
	}
	return out
}

// sectionLines is a section's heading and rows in width columns. Keys and
// descriptions wrap in their own columns.
func sectionLines(section string, width int) []string {
	const indent, gap = " ", "  "
	rows := overlayRows(section)
	keys := make([][]string, len(rows))
	keyW := 0
	for i, b := range rows {
		label := strings.NewReplacer("  or  ", ", ", " / ", "/").Replace(b.Label)
		keys[i] = strings.Split(ansi.Wordwrap(label, overlayKeyWidth, "/"), "\n")
		for _, k := range keys[i] {
			keyW = max(keyW, lipgloss.Width(k))
		}
	}
	out := []string{section}
	for i, b := range rows {
		help := strings.Split(ansi.Wordwrap(b.Help, width-len(indent)-keyW-len(gap), ""), "\n")
		for j := range max(len(keys[i]), len(help)) {
			var k, h string
			if j < len(keys[i]) {
				k = keys[i][j]
			}
			if j < len(help) {
				h = help[j]
			}
			out = append(out, strings.TrimRight(indent+padRight(k, keyW)+gap+h, " "))
		}
	}
	return out
}

// padRight pads s with spaces to width screen columns.
func padRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

func (m *Model) renderKeybindModal() string {
	const frame = 4 // the border and one column of padding on each side
	boxW, columns := max(40, min(m.width-6, 76)), 1
	if m.width >= overlayTwoColumns {
		boxW, columns = min(m.width-2, 104), 2
	}
	lines := overlayLines(boxW-frame, columns)

	visible := max(5, m.height-4) // less the border, the title and a blank line
	m.kb.offset = max(0, min(m.kb.offset, len(lines)-visible))
	title := "Key Bindings"
	if len(lines) > visible {
		title += fmt.Sprintf(" [%d/%d]", m.kb.offset+1, len(lines))
		lines = lines[m.kb.offset : m.kb.offset+visible]
	}

	hint := "↑↓/jk scroll · Esc close"
	if lipgloss.Width(title+"  "+hint) > boxW-frame {
		hint = "Esc close" // a second title row would push the frame off screen
	}

	blue := palette.Color("#5EA4F5")
	content := lipgloss.NewStyle().Bold(true).Foreground(blue).Render(title) + "  " +
		palette.Faded("").Render(hint) + "\n\n" +
		strings.Join(lines, "\n")
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(blue).
		Padding(0, 1).
		Width(boxW - 2).
		Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
