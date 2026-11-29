// Package palette turns the colours treemand draws with into terminal colours
// that stay readable on both dark and light terminals.
//
// The default colour scheme (config.DefaultColors) and the TUI's own accents
// were chosen for a dark background. On a light terminal most of them nearly
// vanish (white text, pale yellow and green), so each one has a same-hue
// variant, darkened until it reaches WCAG 4.5:1 on white. lipgloss picks the
// variant from the terminal's reported background when it draws. A colour the
// user configured passes through unchanged.
package palette

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Colours the TUI draws with that are not part of the configurable scheme.
const (
	Accent      = "#5EA4F5" // titles, focused borders, the selection marker
	Border      = "#555555" // unfocused pane borders
	ModalSelect = "#264F78" // the selected row of a picker
	Separator   = "#888888" // rules between flag groups
)

// lightVariants maps a dark-terminal colour to the one drawn on a light terminal.
var lightVariants = map[string]string{
	"#FFFFFF":   "#1E1E1E", // base command
	Accent:      "#4477B2",
	"#50FA7B":   "#2A8441", // bool flags, search hits
	"#8BE9FD":   "#497B86", // string flags
	"#FFB86C":   "#966C3F", // int flags, active flags, prompts
	"#BD93F9":   "#8466AE", // other typed flags
	"#F1FA8C":   "#737743", // positionals
	"#FF79C6":   "#B2548A", // values
	"#FF5555":   "#CE4444", // errors
	"#00BFFF":   "#CCE8FF", // selected row background
	ModalSelect: "#CCE0F5",
	Separator:   "#747474",
}

// lightDim is de-emphasised text on a light terminal, where faint (SGR 2)
// would halve even black text to below 4:1.
const lightDim = "#6E6E6E"

// Detect asks the terminal for its background and caches the answer. Call it
// before a program takes over the terminal's input, or the first adaptive
// colour asks mid-frame and its reply is read as keystrokes.
func Detect() { lipgloss.HasDarkBackground() }

// Color returns hex as a terminal colour, adapting it to a light terminal
// when it is one of treemand's own colours.
func Color(hex string) lipgloss.TerminalColor {
	if light, ok := lightVariants[strings.ToUpper(hex)]; ok {
		return lipgloss.AdaptiveColor{Light: light, Dark: hex}
	}
	return lipgloss.Color(hex)
}

// Faded is a style for de-emphasised text in hex, or in the terminal's own
// colour when hex is "". A dark terminal draws it faint; a light one draws it
// at full intensity in the light variant (or a mid grey), because faint text
// on white falls below 4.5:1 whatever its colour.
func Faded(hex string) lipgloss.Style {
	s := lipgloss.NewStyle()
	if lipgloss.HasDarkBackground() {
		if hex != "" {
			s = s.Foreground(lipgloss.Color(hex))
		}
		return s.Faint(true)
	}
	if hex == "" {
		return s.Foreground(lipgloss.Color(lightDim))
	}
	return s.Foreground(lightOf(hex))
}

func lightOf(hex string) lipgloss.Color {
	if light, ok := lightVariants[strings.ToUpper(hex)]; ok {
		return lipgloss.Color(light)
	}
	return lipgloss.Color(hex)
}
