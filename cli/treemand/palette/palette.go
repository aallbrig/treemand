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
	Border      = "#707070" // unfocused pane borders: 3:1 on a dark terminal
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

// darkDim is de-emphasised text on a dark terminal. Faint halves the
// terminal's own grey to below 4.5:1 there too, so it is an explicit grey.
const darkDim = "#888888"

// dimVariants maps a dark-terminal colour to its de-emphasised form on a dark
// terminal: the same hue mixed toward the background as far as it can go
// while it still reads at 4.5:1 on #1E1E1E.
var dimVariants = map[string]string{
	"#FFFFFF": darkDim,
	Accent:    "#528BCC",
	"#50FA7B": "#3A9952",
	"#8BE9FD": "#5B909B",
	"#FFB86C": "#AC7F4F",
	"#BD93F9": "#9878C7",
	"#F1FA8C": "#888C55",
	"#FF79C6": "#CB649F",
	"#FF5555": "#EB5050",
	Separator: darkDim,
}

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
// colour when hex is "". It is drawn in an explicit dimmer colour rather than
// faint (SGR 2), which falls below 4.5:1 on either background: a mid grey for
// "", or the colour's dim (dark terminal) or light (light terminal) variant.
// A colour the user configured is drawn faint on a dark terminal, as before.
func Faded(hex string) lipgloss.Style {
	s := lipgloss.NewStyle()
	if lipgloss.HasDarkBackground() {
		if hex == "" {
			return s.Foreground(lipgloss.Color(darkDim))
		}
		if dim, ok := dimVariants[strings.ToUpper(hex)]; ok {
			return s.Foreground(lipgloss.Color(dim))
		}
		return s.Foreground(lipgloss.Color(hex)).Faint(true)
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
