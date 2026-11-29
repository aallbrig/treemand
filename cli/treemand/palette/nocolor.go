package palette

import (
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// NO_COLOR, --no-color and no_color: true turn off colour, not emphasis
// (https://no-color.org/): bold, faint and reverse still mark the selection
// and de-emphasised text. lipgloss has no profile for that, since its Ascii
// profile drops every attribute, so the TUI draws as usual and StripColour
// removes the colour from each frame.

var sgr = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// StripColour removes the colour parameters from every SGR sequence in s and
// keeps the rest (reset, bold, faint, italic, underline, reverse). A sequence
// that set only colours is removed.
func StripColour(s string) string {
	if !strings.Contains(s, "\x1b[") {
		return s
	}
	return sgr.ReplaceAllStringFunc(s, func(seq string) string {
		params := seq[2 : len(seq)-1]
		if params == "" {
			return seq
		}
		kept := keptParams(strings.Split(params, ";"))
		if len(kept) == 0 {
			return ""
		}
		return "\x1b[" + strings.Join(kept, ";") + "m"
	})
}

// keptParams drops colour parameters: 30-37, 39, 40-47, 49, 90-97, 100-107,
// and the extended 38/48/58 forms with their arguments (5;n or 2;r;g;b, or
// one colon-joined parameter).
func keptParams(ps []string) []string {
	var kept []string
	for i := 0; i < len(ps); i++ {
		head, _, colon := strings.Cut(ps[i], ":")
		n, err := strconv.Atoi(head)
		switch {
		case err != nil:
			kept = append(kept, ps[i])
		case n == 38 || n == 48 || n == 58:
			if !colon {
				i += extendedArgs(ps[i+1:])
			}
		case n >= 30 && n <= 49, n >= 90 && n <= 97, n >= 100 && n <= 107:
		default:
			kept = append(kept, ps[i])
		}
	}
	return kept
}

// extendedArgs is how many parameters follow 38, 48 or 58: 2 for 5;n, 4 for 2;r;g;b.
func extendedArgs(rest []string) int {
	if len(rest) == 0 {
		return 0
	}
	switch rest[0] {
	case "5":
		return min(2, len(rest))
	case "2":
		return min(4, len(rest))
	}
	return 0
}

// KeepAttributes undoes lipgloss's NO_COLOR handling: NO_COLOR makes it pick
// the Ascii profile, which drops bold and reverse too, so the selected row
// would vanish. The terminal's own profile draws them; StripColour removes
// the colour. A terminal that is not a TTY, or TERM=dumb, stays Ascii.
func KeepAttributes() {
	if lipgloss.ColorProfile() == termenv.Ascii {
		lipgloss.SetColorProfile(termenv.NewOutput(os.Stdout).ColorProfile())
	}
}
