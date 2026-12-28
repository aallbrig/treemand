package cmd

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/treeload"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor <cli>",
	Short: "Show how a CLI was parsed and how complete the result is",
	Long: `Discover a CLI afresh (the cache is neither read nor written) and report how
it went: the strategy and help form used, how many commands were found, which
lack a description or flags, which were left undiscovered, which failed, and the
slowest help probes.

The text report is meant to be pasted into a bug report. Your home directory is
shown as ~. --output=json (or yaml) prints the same report for scripts.
Exits 0 whenever a report is printed, even when some commands could not be read.`,
	Example: `  treemand doctor git
  treemand doctor --output=json kubectl | jq .slowest_probes`,
	Args:              oneCLIArg,
	ValidArgsFunction: completeCLIName,
	RunE:              runDoctor,
}

// slowestProbeCount is how many of the slowest probes a report lists.
const slowestProbeCount = 5

// doctorReport is what treemand doctor prints.
type doctorReport struct {
	CLI             string          `json:"cli" yaml:"cli"`
	TreemandVersion string          `json:"treemand_version" yaml:"treemand_version"`
	Platform        string          `json:"platform" yaml:"platform"`
	Binary          string          `json:"binary" yaml:"binary"`
	Strategies      []string        `json:"strategies" yaml:"strategies"`
	HelpForm        string          `json:"help_form,omitempty" yaml:"help_form,omitempty"`
	Preset          string          `json:"preset,omitempty" yaml:"preset,omitempty"`
	Override        string          `json:"override,omitempty" yaml:"override,omitempty"`
	OverrideChanges int             `json:"override_changes,omitempty" yaml:"override_changes,omitempty"`
	Depth           int             `json:"depth" yaml:"depth"`
	ElapsedMS       int64           `json:"elapsed_ms" yaml:"elapsed_ms"`
	Error           string          `json:"error,omitempty" yaml:"error,omitempty"`
	Nodes           int             `json:"nodes" yaml:"nodes"`
	NoDescription   []string        `json:"no_description" yaml:"no_description"`
	NoFlags         []string        `json:"no_flags" yaml:"no_flags"`
	Stubs           []string        `json:"stubs" yaml:"stubs"`
	DiscoveryErrors []doctorNodeErr `json:"discovery_errors" yaml:"discovery_errors"`
	Discovery       string          `json:"discovery" yaml:"discovery"` // complete, partial or failed
	HelpAttempts    attemptCounts   `json:"help_attempts" yaml:"help_attempts"`
	Probes          probeCounts     `json:"probes" yaml:"probes"`
	SlowestProbes   []doctorProbe   `json:"slowest_probes" yaml:"slowest_probes"`
}

type doctorNodeErr struct {
	Command string `json:"command" yaml:"command"`
	Error   string `json:"error" yaml:"error"`
}

// attemptCounts is how the help attempts ended. A form that lost a race is a
// cancelled probe but not an attempt.
type attemptCounts struct {
	Read     int `json:"read" yaml:"read"`
	Rejected int `json:"rejected" yaml:"rejected"`
	TimedOut int `json:"timed_out" yaml:"timed_out"`
	Failed   int `json:"failed" yaml:"failed"`
}

type probeCounts struct {
	Run         int `json:"run" yaml:"run"`
	OK          int `json:"ok" yaml:"ok"`
	NonZeroExit int `json:"non_zero_exit" yaml:"non_zero_exit"`
	TimedOut    int `json:"timed_out" yaml:"timed_out"`
	Cancelled   int `json:"cancelled" yaml:"cancelled"`
	Failed      int `json:"failed" yaml:"failed"`
	Truncated   int `json:"truncated" yaml:"truncated"`
}

type doctorProbe struct {
	Command    string `json:"command" yaml:"command"`
	DurationMS int64  `json:"duration_ms" yaml:"duration_ms"`
	Outcome    string `json:"outcome" yaml:"outcome"`
}

func runDoctor(cmd *cobra.Command, args []string) error {
	setupLogging()
	cliName := args[0]
	if err := checkReportFormat("doctor", cfgOutput); err != nil {
		return err
	}
	if err := checkTimeout(cfgTimeout); err != nil {
		return err
	}
	configureDiscovery()
	if err := checkAvailable(cliName); err != nil {
		return err
	}
	cfg := configFromFlags()
	req, err := loadRequest(cmd, cliName, cfg)
	if err != nil {
		return err
	}
	// A doctor run diagnoses discovery itself: the cache is neither read
	// nor written, and the tree is discovered up front.
	req.Cache, req.Crawl, req.ExpandStubs = treeload.Bypass, false, 0
	rep := diagnose(req)
	return writeDoctorReport(cmd.OutOrStdout(), rep, cfgOutput)
}

// diagnose loads req's tree with every probe recorded and builds the report.
func diagnose(req treeload.Request) doctorReport {
	ctx, cancel := discoveryContext(cfgTimeout)
	defer cancel()
	var probes discovery.ProbeLog
	ctx = discovery.WithProbeLog(ctx, &probes)
	var status string
	var tally discovery.Tally
	ctx = discovery.WithListener(withDebugEvents(ctx), func(e discovery.Event) {
		tally.Note(e)
		if done, ok := e.(discovery.Finished); ok {
			status = done.Outcome.Status
		}
	})

	start := time.Now()
	req.Progress = func(_ string, step func()) { withSpinner("diagnosing "+req.CLI+"…", step) }
	res, err := treeload.Load(ctx, req)

	rep := doctorReport{
		Discovery:       status,
		CLI:             req.CLI,
		TreemandVersion: Version,
		Platform:        runtime.GOOS + "/" + runtime.GOARCH,
		Binary:          homeRelative(discovery.ResolveBinary(req.CLI)),
		Strategies:      req.Strategies,
		HelpForm:        helpFormOf(res.Discoverers),
		Depth:           req.Depth,
		ElapsedMS:       time.Since(start).Milliseconds(),
		HelpAttempts: attemptCounts{
			Read:     tally.Attempts(discovery.AttemptRead),
			Rejected: tally.Attempts(discovery.AttemptRejected),
			TimedOut: tally.Attempts(discovery.AttemptTimedOut),
			Failed:   tally.Attempts(discovery.AttemptFailed),
		},
	}
	if req.Preset != nil {
		rep.Preset = req.Preset.Name
	}
	if req.Override != nil {
		rep.Override = homeRelative(req.Override.Path)
		rep.OverrideChanges = res.OverrideChanges
	}
	if err != nil {
		rep.Error = err.Error()
	}
	rep.addTree(res.Tree)
	rep.addProbes(probes.Records())
	return rep
}

// helpFormOf is the help form the help strategy learned, or "".
func helpFormOf(discoverers []discovery.Discoverer) string {
	for _, d := range discoverers {
		if h, ok := d.(*discovery.HelpDiscoverer); ok {
			return h.HelpForm()
		}
	}
	return ""
}

// addTree counts the tree's nodes and lists the ones that are incomplete.
// Virtual group nodes are display-only and not counted.
func (r *doctorReport) addTree(root *models.Node) {
	r.NoDescription, r.NoFlags, r.Stubs = []string{}, []string{}, []string{}
	r.DiscoveryErrors = []doctorNodeErr{}
	if root == nil {
		return
	}
	root.Walk(func(n *models.Node) {
		if n.Virtual {
			return
		}
		r.Nodes++
		path := n.FullCommand()
		if n.Stub {
			r.Stubs = append(r.Stubs, path)
			return // never asked: missing details are expected
		}
		if n.DiscoveryErr != "" {
			r.DiscoveryErrors = append(r.DiscoveryErrors, doctorNodeErr{Command: path, Error: n.DiscoveryErr})
		}
		if n.Description == "" {
			r.NoDescription = append(r.NoDescription, path)
		}
		if len(n.Flags) == 0 {
			r.NoFlags = append(r.NoFlags, path)
		}
	})
}

// addProbes counts the probes by outcome and keeps the slowest.
func (r *doctorReport) addProbes(records []discovery.ProbeRecord) {
	r.Probes.Run = len(records)
	for _, p := range records {
		r.Probes.count(p)
	}
	slices.SortStableFunc(records, func(a, b discovery.ProbeRecord) int { return cmp.Compare(b.Duration, a.Duration) })
	r.SlowestProbes = []doctorProbe{}
	for _, p := range records[:min(len(records), slowestProbeCount)] {
		r.SlowestProbes = append(r.SlowestProbes, doctorProbe{
			Command:    probeCommand(p),
			DurationMS: p.Duration.Milliseconds(),
			Outcome:    probeOutcomeLabel(p),
		})
	}
}

func (c *probeCounts) count(p discovery.ProbeRecord) {
	if p.Truncated {
		c.Truncated++
	}
	switch p.Outcome {
	case discovery.ProbeOK:
		c.OK++
	case discovery.ProbeNonZero:
		c.NonZeroExit++
	case discovery.ProbeTimeout:
		c.TimedOut++
	case discovery.ProbeCancelled:
		c.Cancelled++
	default:
		c.Failed++
	}
}

// probeCommand is the probe as a command line, with the executable's base
// name so no directory of the user's machine is shown.
func probeCommand(p discovery.ProbeRecord) string {
	name := p.Name
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSuffix(name, ".exe")
	return strings.Join(append([]string{name}, p.Args...), " ")
}

func probeOutcomeLabel(p discovery.ProbeRecord) string {
	if p.Outcome == discovery.ProbeNonZero {
		return fmt.Sprintf("exit %d", p.ExitCode)
	}
	return p.Outcome
}

// homeRelative shows a path under the user's home directory as ~/..., so a
// pasted report does not carry the user's name.
func homeRelative(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home || strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

func writeDoctorReport(w io.Writer, rep doctorReport, format string) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	case "yaml":
		return yaml.NewEncoder(w).Encode(rep)
	}
	_, err := io.WriteString(w, rep.text())
	return err
}

// doctorListLimit is how many commands the text report lists per problem.
const doctorListLimit = 10

// text renders the report as plain text, ready to paste into an issue.
func (r doctorReport) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "treemand doctor: %s\n\n", r.CLI)
	row := func(k, v string) { fmt.Fprintf(&b, "  %-22s %s\n", k, v) }
	row("treemand", r.TreemandVersion+" ("+r.Platform+")")
	row("binary", r.Binary)
	row("strategy", strings.Join(r.Strategies, ","))
	row("help form", cmp.Or(r.HelpForm, "none answered"))
	if r.Preset != "" {
		row("preset", r.Preset)
	}
	if r.Override != "" {
		row("override", fmt.Sprintf("%s (%d changes)", r.Override, r.OverrideChanges))
	}
	row("depth", fmt.Sprint(r.Depth))
	row("elapsed", (time.Duration(r.ElapsedMS) * time.Millisecond).String())
	if r.Error != "" {
		row("error", r.Error)
	}

	b.WriteString("\nTree\n")
	row("discovery", r.Discovery)
	row("nodes", fmt.Sprint(r.Nodes))
	r.list(&b, "without description", r.NoDescription)
	r.list(&b, "without flags", r.NoFlags)
	r.list(&b, "undiscovered stubs", r.Stubs)
	errs := make([]string, len(r.DiscoveryErrors))
	for i, e := range r.DiscoveryErrors {
		errs[i] = e.Command + ": " + e.Error
	}
	r.list(&b, "discovery errors", errs)

	p := r.Probes
	b.WriteString("\nProbes\n")
	a := r.HelpAttempts
	row("help attempts", fmt.Sprintf("read %d, rejected %d, timed out %d, failed %d", a.Read, a.Rejected, a.TimedOut, a.Failed))
	row("run", fmt.Sprintf("%d (ok %d, non-zero exit %d, timed out %d, cancelled %d, failed %d, truncated %d)",
		p.Run, p.OK, p.NonZeroExit, p.TimedOut, p.Cancelled, p.Failed, p.Truncated))
	b.WriteString("  slowest probes\n")
	for _, s := range r.SlowestProbes {
		fmt.Fprintf(&b, "    %8s  %-10s %s\n", (time.Duration(s.DurationMS) * time.Millisecond).String(), s.Outcome, s.Command)
	}
	return b.String()
}

// list writes a count and up to doctorListLimit items under it.
func (r doctorReport) list(b *strings.Builder, label string, items []string) {
	fmt.Fprintf(b, "  %-22s %d\n", label, len(items))
	for _, it := range items[:min(len(items), doctorListLimit)] {
		fmt.Fprintf(b, "    %s\n", it)
	}
	if extra := len(items) - doctorListLimit; extra > 0 {
		fmt.Fprintf(b, "    ... and %d more (--output=json lists all)\n", extra)
	}
}
