package render_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/render"
)

func sampleTree() *models.Node {
	return &models.Node{
		Name:        "git",
		FullPath:    []string{"git"},
		Description: "the version control system",
		Flags: []models.Flag{
			{Name: "--version", ValueType: "bool"},
			{Name: "--verbose", ShortName: "v", ValueType: "bool"},
		},
		Children: []*models.Node{
			{
				Name:        "commit",
				FullPath:    []string{"git", "commit"},
				Description: "record changes to the repository",
				Flags:       []models.Flag{{Name: "--message", ShortName: "m", ValueType: "string"}},
				Positionals: []models.Positional{{Name: "file", Required: false, Variadic: true}},
			},
			{
				Name:     "remote",
				FullPath: []string{"git", "remote"},
				Children: []*models.Node{
					{Name: "add", FullPath: []string{"git", "remote", "add"},
						Positionals: []models.Positional{{Name: "name", Required: true}, {Name: "url", Required: true}}},
					{Name: "remove", FullPath: []string{"git", "remote", "remove"}},
				},
			},
		},
	}
}

func TestRenderToString_text(t *testing.T) {
	opts := render.DefaultOptions()
	opts.NoColor = true
	got, err := render.ToString(sampleTree(), opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	if !strings.Contains(got, "git") {
		t.Error("expected 'git' in output")
	}
	if !strings.Contains(got, "commit") {
		t.Error("expected 'commit' in output")
	}
	if !strings.Contains(got, "remote") {
		t.Error("expected 'remote' in output")
	}
	if !strings.Contains(got, "add") {
		t.Error("expected 'add' in output")
	}
}

func TestRenderToString_json(t *testing.T) {
	opts := render.DefaultOptions()
	opts.Output = "json"
	got, err := render.ToString(sampleTree(), opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	if !strings.Contains(got, `"name"`) {
		t.Error("expected JSON output with name field")
	}
	if !strings.Contains(got, `"git"`) {
		t.Error("expected 'git' in JSON output")
	}
}

// renderedNames renders sampleTree as plain text with opts adjusted by set and
// returns the node name on each line, in order.
func renderedNames(t *testing.T, set func(*render.Options)) []string {
	t.Helper()
	opts := render.DefaultOptions()
	opts.NoColor = true
	set(&opts)
	got, err := render.ToString(sampleTree(), opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	icons := map[string]bool{}
	for _, icon := range []string{opts.Icons.Branch, opts.Icons.Leaf, opts.Icons.Virtual} {
		icons[strings.TrimSpace(icon)] = true
	}
	var names []string
	for _, line := range strings.Split(strings.TrimRight(got, "\n"), "\n") {
		fields := strings.Fields(line)
		for i, f := range fields {
			if icons[f] && i+1 < len(fields) {
				names = append(names, fields[i+1])
				break
			}
		}
	}
	return names
}

func TestRenderToString_maxDepthKeepsExactlyTheShallowNodes(t *testing.T) {
	all := []string{"git", "commit", "remote", "add", "remove"}
	for _, tc := range []struct {
		depth int
		want  []string
	}{
		{-1, all},
		{0, []string{"git"}},
		{1, []string{"git", "commit", "remote"}},
		{2, all},
	} {
		got := renderedNames(t, func(o *render.Options) { o.MaxDepth = tc.depth })
		if strings.Join(got, " ") != strings.Join(tc.want, " ") {
			t.Errorf("MaxDepth=%d rendered %v, want %v", tc.depth, got, tc.want)
		}
	}
}

func TestRenderToString_filterKeepsMatchesAndTheirAncestors(t *testing.T) {
	for _, tc := range []struct {
		filter string
		want   []string
	}{
		{"", []string{"git", "commit", "remote", "add", "remove"}},
		{"add", []string{"git", "remote", "add"}},
		{"remote", []string{"git", "remote"}},
	} {
		got := renderedNames(t, func(o *render.Options) { o.Filter = tc.filter })
		if strings.Join(got, " ") != strings.Join(tc.want, " ") {
			t.Errorf("Filter=%q rendered %v, want %v", tc.filter, got, tc.want)
		}
	}
}

func TestRenderToString_unknownFormat(t *testing.T) {
	opts := render.DefaultOptions()
	opts.Output = "toml"
	_, err := render.ToString(sampleTree(), opts)
	if err == nil {
		t.Error("expected error for unknown output format")
	}
}

func TestRenderToString_yaml(t *testing.T) {
	opts := render.DefaultOptions()
	opts.Output = "yaml"
	out, err := render.ToString(sampleTree(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "name:") {
		t.Errorf("expected YAML output to contain 'name:', got: %s", out)
	}
}

func TestCollect(t *testing.T) {
	// git, commit, remote, remote add and remote remove; git's two flags plus
	// commit's one; remote add and remote remove sit two levels below git.
	want := render.Stats{Commands: 5, Flags: 3, MaxDepth: 2}
	if got := render.Collect(sampleTree()); got != want {
		t.Errorf("Collect = %+v, want %+v", got, want)
	}
}

func TestRenderToString_icons(t *testing.T) {
	opts := render.DefaultOptions()
	opts.NoColor = true
	got, err := render.ToString(sampleTree(), opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	if !strings.Contains(got, "▼") {
		t.Error("expected branch icon ▼ in output")
	}
	if !strings.Contains(got, "•") {
		t.Error("expected leaf icon • in output")
	}
}

func TestRenderNode_flagStyles(t *testing.T) {
	// Exercise flagStyle branches: bool, string, int, other.
	root := &models.Node{
		Name:     "tool",
		FullPath: []string{"tool"},
		Flags: []models.Flag{
			{Name: "--flag-bool", ValueType: "bool"},
			{Name: "--flag-str", ValueType: "string"},
			{Name: "--flag-int", ValueType: "int"},
			{Name: "--flag-other", ValueType: "duration"},
			{Name: "--flag-empty", ValueType: ""},
		},
	}
	opts := render.DefaultOptions()
	opts.NoColor = true
	got, err := render.ToString(root, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	for _, name := range []string{"--flag-bool", "--flag-str", "--flag-int", "--flag-other"} {
		if !strings.Contains(got, name) {
			t.Errorf("expected flag %q in output", name)
		}
	}
}

func TestRenderNode_discoveryErr(t *testing.T) {
	root := &models.Node{
		Name:     "aws",
		FullPath: []string{"aws"},
		Children: []*models.Node{
			{
				Name:         "s3",
				FullPath:     []string{"aws", "s3"},
				DiscoveryErr: "could not get help: timeout",
			},
		},
	}
	opts := render.DefaultOptions()
	opts.NoColor = true
	got, err := render.ToString(root, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	// A stub the time limit cut off was asked for: it is unread, not lazy.
	root.Children[0].Stub = true
	if cut, err := render.ToString(root, opts); err != nil || cut != got {
		t.Errorf("an unread stub renders %q (err %v), want %q", cut, err, got)
	}
	// Should show subtle (?) indicator, NOT the full error text.
	if strings.Contains(got, "could not get help") {
		t.Error("full error text should not appear in rendered output")
	}
	if !strings.Contains(got, "(?)") {
		t.Error("expected (?) indicator for discovery error node")
	}
}

func TestRenderNode_stub(t *testing.T) {
	root := &models.Node{
		Name:     "aws",
		FullPath: []string{"aws"},
		Children: []*models.Node{
			{Name: "s3", FullPath: []string{"aws", "s3"}, Stub: true},
		},
	}
	opts := render.DefaultOptions()
	opts.NoColor = true
	got, err := render.ToString(root, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	if !strings.Contains(got, "(…)") {
		t.Error("expected (…) indicator for stub node")
	}
}

func TestRenderNode_commandsOnly_noPositionals(t *testing.T) {
	root := &models.Node{
		Name:     "tool",
		FullPath: []string{"tool"},
		Children: []*models.Node{
			{
				Name:        "run",
				FullPath:    []string{"tool", "run"},
				Flags:       []models.Flag{{Name: "--verbose", ValueType: "bool"}},
				Positionals: []models.Positional{{Name: "file", Required: true}},
			},
		},
	}
	opts := render.DefaultOptions()
	opts.NoColor = true
	opts.CommandsOnly = true
	got, err := render.ToString(root, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	// Positionals and flags should be absent.
	if strings.Contains(got, "<file>") || strings.Contains(got, "--verbose") {
		t.Error("commands-only mode should not show flags or positionals")
	}
}

func TestRenderNode_hasPositionals(t *testing.T) {
	n := &models.Node{
		Name:        "cmd",
		FullPath:    []string{"cmd"},
		Positionals: []models.Positional{{Name: "arg", Required: true}},
	}
	if !n.HasPositionals() {
		t.Error("HasPositionals() should return true")
	}
	n2 := &models.Node{Name: "cmd2", FullPath: []string{"cmd2"}}
	if n2.HasPositionals() {
		t.Error("HasPositionals() should return false when empty")
	}
}

func TestRenderNode_asciiIconSet(t *testing.T) {
	root := &models.Node{
		Name:     "git",
		FullPath: []string{"git"},
		Children: []*models.Node{
			{Name: "commit", FullPath: []string{"git", "commit"}},
		},
	}
	opts := render.DefaultOptions()
	opts.NoColor = true
	opts.Icons = config.IconSetForPreset(config.IconPresetASCII)
	got, err := render.ToString(root, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	if !strings.Contains(got, "v ") {
		t.Errorf("ascii branch icon 'v ' not found in output:\n%s", got)
	}
	// Should NOT contain unicode icons.
	if strings.Contains(got, "▼") || strings.Contains(got, "•") {
		t.Errorf("unicode icons should not appear with ascii preset:\n%s", got)
	}
}

func TestRenderNode_descLineLength(t *testing.T) {
	longDesc := strings.Repeat("x", 100)
	root := &models.Node{
		Name:        "cmd",
		FullPath:    []string{"cmd"},
		Description: longDesc,
	}
	opts := render.DefaultOptions()
	opts.NoColor = true
	opts.DescLineLength = 20
	got, err := render.ToString(root, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	// Description should be truncated at 20 chars + ellipsis.
	if strings.Contains(got, strings.Repeat("x", 21)) {
		t.Errorf("description was not truncated at 20 chars:\n%s", got)
	}
	if !strings.Contains(got, "…") {
		t.Errorf("truncation ellipsis not found:\n%s", got)
	}
}

// renderLine renders a single childless node with NoColor and the given
// description limit, returning its one output line.
func renderLine(t *testing.T, node *models.Node, descLineLength int) string {
	t.Helper()
	node.FullPath = []string{node.Name}
	opts := render.DefaultOptions()
	opts.NoColor = true
	opts.DescLineLength = descLineLength
	got, err := render.ToString(node, opts)
	if err != nil {
		t.Fatalf("ToString error: %v", err)
	}
	return strings.TrimSuffix(got, "\n")
}

func boolFlags(n int) []models.Flag {
	flags := make([]models.Flag, n)
	for i := range flags {
		flags[i] = models.Flag{Name: "--f" + strconv.Itoa(i+1), ValueType: "bool"}
	}
	return flags
}

func TestRenderToString_inlineFlagCountBoundary(t *testing.T) {
	cases := []struct {
		name  string
		flags []models.Flag
		want  string
	}{
		{"no own flags shows no brackets", nil, "• tool"},
		{"only inherited flags shows no brackets",
			[]models.Flag{{Name: "--help", Inherited: true}}, "• tool"},
		{"five own flags are listed inline", boolFlags(5),
			"• tool [--f1,--f2,--f3,--f4,--f5]"},
		{"six own flags become a count", boolFlags(6), "• tool [6 flags]"},
		{"inherited flags are not counted",
			append(boolFlags(5), models.Flag{Name: "--help", Inherited: true}),
			"• tool [--f1,--f2,--f3,--f4,--f5]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderLine(t, &models.Node{Name: "tool", Flags: tc.flags}, 0)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRenderToString_inlineFlagValueType(t *testing.T) {
	node := &models.Node{Name: "tool", Flags: []models.Flag{
		{Name: "--message", ValueType: "string"},
		{Name: "--verbose", ValueType: "bool"},
		{Name: "--plain"},
	}}
	want := "• tool [--message=<string>,--verbose,--plain]"
	if got := renderLine(t, node, 0); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderToString_descriptionTruncationBoundary(t *testing.T) {
	cases := []struct {
		name  string
		limit int
		desc  string
		want  string
	}{
		{"exactly the limit is printed whole", 10,
			"abcdefghij", "• tool  abcdefghij"},
		{"one rune over the limit is cut", 10,
			"abcdefghijk", "• tool  abcdefghij…"},
		{"limit counts runes, not bytes", 3,
			"ééé", "• tool  ééé"},
		{"zero limit defaults to 80, 80 runes kept", 0,
			strings.Repeat("x", 80), "• tool  " + strings.Repeat("x", 80)},
		{"zero limit defaults to 80, 81 runes cut", 0,
			strings.Repeat("x", 81), "• tool  " + strings.Repeat("x", 80) + "…"},
		{"negative limit defaults to 80", -1,
			strings.Repeat("x", 81), "• tool  " + strings.Repeat("x", 80) + "…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderLine(t, &models.Node{Name: "tool", Description: tc.desc}, tc.limit)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
