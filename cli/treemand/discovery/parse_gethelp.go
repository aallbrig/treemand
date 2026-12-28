package discovery

import (
	"regexp"
	"strings"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// PowerShell's Get-Help describes a command in flush-left sections: NAME,
// SYNOPSIS (one sentence), SYNTAX (one synopsis per parameter set), and with
// -Full or -Detailed PARAMETERS ("-Id <Int32[]>" over its description).

var (
	getHelpSectionRe = regexp.MustCompile(`^[A-Z][A-Z ]+$`)
	// getHelpParamRe is a parameter in SYNTAX or PARAMETERS: "[-Module]",
	// "[[-Name] <string[]>]", "-Id <System.Int32[]>", "-Name [<String>]",
	// "-Type {Alias | Code}". Only a name in brackets of its own ("[-Name] <")
	// has its value after the bracket; "[-Module] <CommonParameters>" does not.
	getHelpParamRe = regexp.MustCompile(`(?:(\[\[)-|-)([A-Za-z][A-Za-z0-9]*)(\])?(?: \[?(?:<([^>]+)>|\{([^}]+)\}))?`)
	// getHelpEntryRe is a line that opens an entry of PARAMETERS.
	getHelpEntryRe  = regexp.MustCompile(`^\s{1,4}-[A-Za-z]`)
	dotNetNamespace = regexp.MustCompile(`(?:[A-Za-z_][A-Za-z0-9_]*\.)+`)
)

// parseGetHelp parses the output of Get-Help. ok is false for any other help
// text: a man page has NAME too, but calls its synopsis SYNOPSIS.
func parseGetHelp(text string) (r ParsedHelp, ok bool) {
	sections := getHelpSections(text)
	if sections == nil || !strings.Contains(text, "<CommonParameters>") {
		return ParsedHelp{}, false
	}
	r.Description = firstParagraph(sections["SYNOPSIS"])
	r.DocsURL, _, _ = strings.Cut(urlRe.FindString(text), "?")
	seen := map[string]bool{}
	add := func(m []string, desc string) {
		name, value := "-"+m[2], dotNetNamespace.ReplaceAllString(m[4], "")+strings.ReplaceAll(m[5], " ", "")
		if m[3] != "" && m[1] == "" {
			value = "" // what follows a closed "[-Module]" is the next parameter
		}
		if seen[name] {
			return
		}
		seen[name] = true
		f := models.Flag{Name: name, ValueType: value, ValueSeparator: " ", Description: desc}
		if value == "" || value == "SwitchParameter" {
			f.ValueType, f.ValueSeparator = "bool", ""
		}
		r.Flags = append(r.Flags, f)
	}
	params := sections["PARAMETERS"]
	for i, l := range params {
		if m := getHelpParamRe.FindStringSubmatch(l); m != nil && getHelpEntryRe.MatchString(l) {
			add(m, firstParagraph(params[i+1:]))
		}
	}
	// SYNTAX wraps anywhere, so its lines are read as one.
	syntax := strings.Join(strings.Fields(strings.Join(sections["SYNTAX"], " ")), " ")
	for _, loc := range getHelpParamRe.FindAllStringSubmatchIndex(syntax, -1) {
		// "Get-ChildItem" holds a dash too: a parameter follows a space or "[".
		if loc[0] == 0 || !strings.ContainsRune(" [", rune(syntax[loc[0]-1])) {
			continue
		}
		add(getHelpParamRe.FindStringSubmatch(syntax[loc[0]:loc[1]]), "")
	}
	return r, true
}

// getHelpSections splits Get-Help output into its sections' lines, or is nil
// when text is not laid out like it.
func getHelpSections(text string) map[string][]string {
	var sections map[string][]string
	name := ""
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, " \r")
		switch {
		case getHelpSectionRe.MatchString(l):
			name = l
			if sections == nil {
				if name != "NAME" {
					return nil
				}
				sections = map[string][]string{}
			}
			sections[name] = nil
		case name != "":
			sections[name] = append(sections[name], l)
		case l != "":
			return nil
		}
	}
	if _, ok := sections["SYNTAX"]; !ok {
		return nil
	}
	return sections
}

// firstParagraph joins the lines up to the first blank one after any text.
func firstParagraph(lines []string) string {
	var words []string
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "Required?") {
			break // the attribute table: the parameter has no description
		}
		if strings.TrimSpace(l) == "" {
			if len(words) > 0 {
				break
			}
			continue
		}
		words = append(words, strings.Fields(l)...)
	}
	return strings.Join(words, " ")
}
