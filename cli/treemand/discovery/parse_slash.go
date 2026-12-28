package discovery

import (
	"regexp"
	"strings"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// Native Windows CLIs document their options as rows that start with a slash:
//
//	/A           Copies only files with …      (xcopy)
//	/S     system           Specifies …        (tasklist: a value column)
//	/LEV:n :: only copy the top n LEVels …      (robocopy)
//	/Capture-Ffu            - Captures …       (dism)
//
// On other systems such a row is a path ("/tmp   temporary files"), so they
// are read only in a help text that is slash style as a whole.

var (
	// slashHelpRe finds the "/?" switch, which no Unix help text has.
	slashHelpRe = regexp.MustCompile(`(?m)(?:^|[\s|\[(])/\?`)
	// slashSpecRe is an option as a row names it: "/LEV:n", "/MT[:n]",
	// "/A+:[RASHCNET]", "/[-]SPARSE", "/XF file [file]...".
	slashSpecRe = regexp.MustCompile(`^/(?:\[-\])?([A-Za-z0-9?-][A-Za-z0-9_+-]*)(\[:[^\]]+\]|:\S+| .+)?$`)
	// slashAliasRe is the short alias after a name: "/LIST, /L".
	slashAliasRe = regexp.MustCompile(`, /[A-Za-z0-9?]+$`)
	// slashGapRe separates an option from its description.
	slashGapRe = regexp.MustCompile(`\s*::(?:\s+|$)|\s{2,}|\t+`)
	// slashValueRe is a value column before the description.
	slashValueRe = regexp.MustCompile(`^(\S+)\s{2,}(\S.*)$`)
	// slashUsageRe is an option alone in a synopsis bracket: "[/all]".
	slashUsageRe = regexp.MustCompile(`\[(/[A-Za-z][A-Za-z0-9_-]*)\]`)
	// slashTitleRe is a title line: "ROBOCOPY  ::  Robust File Copy".
	slashTitleRe = regexp.MustCompile(`^\S+\s+::\s+(\S.*)$`)
)

// isSlashStyle reports whether a help text documents slash options: it names
// "/?" and has such a row, or has several whose names are in capitals.
func isSlashStyle(text string, lines []string) bool {
	rows, capitals := 0, 0
	for i := range lines {
		if f, ok := slashFlag(lines, i); ok {
			rows++
			if f.Name == strings.ToUpper(f.Name) {
				capitals++
			}
		}
	}
	return capitals >= 3 || (rows > 0 && slashHelpRe.MatchString(text))
}

// slashFlag reads line i as a slash option row. A row without a description
// takes the deeper-indented line below it, and is no row without one.
func slashFlag(lines []string, i int) (models.Flag, bool) {
	raw := lines[i]
	t := strings.TrimSpace(raw)
	if !strings.HasPrefix(t, "/") || leadingWidth(raw) == 0 {
		return models.Flag{}, false
	}
	spec, desc, titled := t, "", false
	if loc := slashGapRe.FindStringIndex(t); loc != nil {
		spec, desc = t[:loc[0]], t[loc[1]:]
		titled = strings.Contains(t[loc[0]:loc[1]], "::")
	}
	f, ok := slashSpec(spec, titled)
	if !ok {
		return models.Flag{}, false
	}
	if v := slashValueRe.FindStringSubmatch(desc); v != nil && v[1] != "-" && !titled && f.ValueType == "bool" {
		f.ValueType, f.ValueSeparator, desc = unwrapOptional(v[1], "["), " ", v[2]
	}
	if desc == "" {
		if i+1 >= len(lines) || leadingWidth(lines[i+1]) <= leadingWidth(raw) {
			return models.Flag{}, false
		}
		desc = strings.TrimSpace(lines[i+1])
		if desc == "" {
			return models.Flag{}, false
		}
	}
	f.Description = strings.TrimSpace(strings.TrimPrefix(desc, "- "))
	return f, true
}

// slashSpec reads an option as its row names it. Words after the name are a
// value only when "::" ends them (titled): otherwise the line is prose that
// wrapped before an option.
func slashSpec(spec string, titled bool) (models.Flag, bool) {
	m := slashSpecRe.FindStringSubmatch(slashAliasRe.ReplaceAllString(spec, ""))
	if m == nil {
		return models.Flag{}, false
	}
	f := models.Flag{Name: "/" + m[1], ValueType: "bool"}
	switch value := m[2]; {
	case value == "":
	case strings.HasPrefix(value, " "):
		f.ValueType, f.ValueSeparator = strings.TrimSpace(value), " "
		return f, titled
	default:
		f.ValueType, f.ValueSeparator = strings.TrimPrefix(unwrapOptional(value, "[:"), ":"), ":"
	}
	return f, true
}

// unwrapOptional drops the brackets of a wholly optional value: "[module]"
// is "module", but "[domain\]user" stays as it is.
func unwrapOptional(s, open string) string {
	inner, ok := strings.CutPrefix(s, open)
	if !ok || !strings.HasSuffix(inner, "]") || strings.ContainsAny(inner[:len(inner)-1], "[]") {
		return s
	}
	return inner[:len(inner)-1]
}

// slashRow adds the option of a slash row.
func (p *helpParser) slashRow(l helpLine) bool {
	if !p.slashStyle {
		return false
	}
	f, ok := slashFlag(p.lines, l.i)
	if ok {
		p.addFlag(f)
	}
	return ok
}

// slashSynopsisFlags adds the options only the synopsis names.
func (p *helpParser) slashSynopsisFlags() {
	if !p.slashStyle {
		return
	}
	for _, l := range p.usageLines {
		for _, m := range slashUsageRe.FindAllStringSubmatch(l, -1) {
			p.addFlag(models.Flag{Name: m[1], ValueType: "bool"})
		}
	}
}
