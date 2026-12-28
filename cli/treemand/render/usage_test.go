package render_test

import (
	"flag"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/render"
)

var updateUsageGolden = flag.Bool("update-usage-golden", false, "rewrite testdata/usage/*.kdl")

func usageCases(t *testing.T) []markdownCase {
	t.Helper()
	cases := []markdownCase{
		{"synthetic", goldenTree(), func(*render.Options) {}},
		{"synthetic-depth-1", goldenTree(), func(o *render.Options) { o.MaxDepth = 1 }},
		{"synthetic-commands-only", goldenTree(), func(o *render.Options) { o.CommandsOnly = true }},
		{"synthetic-filter-image", goldenTree(), func(o *render.Options) { o.Filter = "image" }},
		{"escaping", usageEscapingTree(), func(*render.Options) {}},
	}
	for _, c := range markdownCases(t) {
		if strings.HasPrefix(c.name, "corpus-") {
			cases = append(cases, c)
		}
	}
	return cases
}

// usageEscapingTree carries text that is KDL syntax, flag spellings a usage
// spec cannot hold, and repeats it must write once.
func usageEscapingTree() *models.Node {
	return &models.Node{
		Name:        "tool",
		Description: "say \"hi\" \\ back\nslash\u202e",
		Flags: []models.Flag{
			{Name: "--sep", ShortName: "s", ValueType: "<file>", Description: `a "quoted" {brace} /* not a comment */`},
			{Name: "-help", Description: "Go style"},
			{Name: "--projects", ShortName: "pl", ValueType: "..."},
			{Name: "--sep", Description: "again"},
			{Name: "-v", ShortName: "v"},
		},
		Positionals: []models.Positional{{Name: "files...", Required: true}, {Name: "<odd name>"}, {Name: "[more...]"}},
		Children: []*models.Node{
			{Name: `run "it"`, Description: "// not a comment"},
			{Name: `run "it"`, Description: "a repeat"},
			{Name: "group", Virtual: true, Children: []*models.Node{{Name: "lifted", Stub: true}}},
		},
	}
}

func renderUsage(t *testing.T, c markdownCase) string {
	t.Helper()
	opts := render.DefaultOptions()
	opts.Output = "usage"
	c.edit(&opts)
	out, err := render.ToString(c.root, opts)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRenderUsageGolden(t *testing.T) {
	for _, c := range usageCases(t) {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join("testdata", "usage", c.name+".kdl")
			checkGolden(t, path, renderUsage(t, c), *updateUsageGolden, "-update-usage-golden")
		})
	}
}

// usageLine is every line shape the renderer writes: a comment, a header
// node, a flag, an arg, a cmd that may open a block, or a block's close.
var usageLine = regexp.MustCompile(`^(?:// .*|(?:name|bin|about) ` + kdlStr + `|( *)(?:flag "(?:-[^ "] )?(?:--?[^ "]+)(?: <[\w-]+>)?"(?: help=` + kdlStr + `)?(?: required=#true)?(?: global=#true)?|arg "(?:<[\w-]+>|\[[\w-]+\])(?:\.\.\.)?"(?: help=` + kdlStr + `)?|cmd ` + kdlStr + `(?: help=` + kdlStr + `)?( \{)?(?: // (?:not discovered|discovery failed: .+))?|\}(?: // (?:not discovered|discovery failed: .+))?))$`)

const kdlStr = `"(?:[^"\\\x00-\x1f]|\\["\\]|\\u\{[0-9a-f]+\})*"`

// TestUsageSpecShape checks every line against the shapes above and that
// blocks open and close at matching depth, so the spec parses without the
// usage CLI (task usage:check lints the golden files with it).
func TestUsageSpecShape(t *testing.T) {
	for _, c := range usageCases(t) {
		t.Run(c.name, func(t *testing.T) {
			depth := 0
			for i, line := range strings.Split(strings.TrimSuffix(renderUsage(t, c), "\n"), "\n") {
				m := usageLine.FindStringSubmatch(line)
				if m == nil {
					t.Fatalf("line %d is no usage spec line: %q", i+1, line)
				}
				if strings.HasPrefix(strings.TrimSpace(line), "}") {
					depth--
				}
				if !strings.HasPrefix(line, "//") && len(m[1]) != 4*depth {
					t.Fatalf("line %d is indented %d, want %d: %q", i+1, len(m[1]), 4*depth, line)
				}
				if m[2] != "" {
					depth++
				}
			}
			if depth != 0 {
				t.Fatalf("%d blocks left open", depth)
			}
		})
	}
}

func TestUsageSpecFlags(t *testing.T) {
	out := renderUsage(t, markdownCase{"escaping", usageEscapingTree(), func(*render.Options) {}})
	for _, want := range []string{
		`about "say \"hi\" \\ back slash\u{202e}"`,
		`flag "-s --sep <file>" help="a \"quoted\" {brace} /* not a comment */"`,
		"// left out -help: a usage spec has no flag spelled this way",
		"// left out -pl: a usage spec has no flag spelled this way",
		`flag "--projects <VALUE>"`,
		"// left out --sep: an earlier flag of this command has it",
		`flag "-v"` + "\n",
		`arg "<files>..."`,
		`arg "[oddname]"`,
		`arg "[more]..."`,
		`cmd "run \"it\"" help="// not a comment"` + "\n",
		`cmd "lifted" // not discovered`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("spec lacks %s\n%s", want, out)
		}
	}
	if strings.Count(out, `cmd "run`) != 1 || strings.Contains(out, "group") {
		t.Errorf("a repeated command is written once and a virtual group not at all:\n%s", out)
	}
}

func TestUsageSpecGlobalFlags(t *testing.T) {
	out := renderUsage(t, markdownCase{"synthetic", goldenTree(), func(*render.Options) {}})
	if !strings.Contains(out, `flag "--help" global=#true`) || strings.Count(out, `"--help"`) != 1 {
		t.Errorf("an inherited flag is written once, as global, on the command that defines it:\n%s", out)
	}
}
