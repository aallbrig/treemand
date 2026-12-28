package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/palette"
)

func newFlagFilter() textinput.Model {
	in := textinput.New()
	in.Prompt = "/ "
	in.Placeholder = "type to filter"
	in.PlaceholderStyle = palette.Faded("")
	in.CharLimit = 128
	in.Focus()
	return in
}

// matches returns the indices in entries of the flags the filter leaves, best
// match first; with no filter, every flag in its own order.
func (fm *flagModal) matches() []int {
	terms := strings.Fields(fm.filter.Value())
	ranks := make(map[int]int, len(fm.entries))
	var out []int
	for i, e := range fm.entries {
		if rank, ok := rankFlag(e.flag, terms); ok {
			ranks[i] = rank
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int { return ranks[a] - ranks[b] })
	return out
}

// rankFlag ranks a flag as the tree's filter ranks a command: every term must
// match its name, typed with or without the dashes, or its description.
func rankFlag(f models.Flag, terms []string) (int, bool) {
	name := strings.ToLower(strings.TrimLeft(f.Name, "-/"))
	sum := 0
	for _, term := range terms {
		term = strings.TrimLeft(term, "-/")
		if term != "" && term == f.ShortName {
			continue // rankExact; case counts, as -v and -V are different flags
		}
		rank, ok := rankTerm(name, f.Description, strings.ToLower(term))
		if term != "" && strings.EqualFold(term, f.ShortName) {
			rank, ok = rankPrefix, true
		}
		if !ok {
			return 0, false
		}
		sum += rank
	}
	return sum, true
}

// current returns the index in entries of the highlighted flag.
func (fm *flagModal) current() (int, bool) {
	shown := fm.matches()
	if fm.cursor >= len(shown) {
		return 0, false
	}
	return shown[fm.cursor], true
}

// typeFilter passes a key to the filter line. A leading / is dropped: it is
// the key that opens the tree's filter, so it gets pressed here too.
func (fm *flagModal) typeFilter(msg tea.KeyMsg) tea.Cmd {
	next, cmd := fm.filter.Update(msg)
	if v := next.Value(); strings.HasPrefix(v, "/") {
		next.SetValue(strings.TrimPrefix(v, "/"))
	}
	fm.setFilter(next)
	return cmd
}

func (fm *flagModal) clearFilter() {
	next := fm.filter
	next.SetValue("")
	fm.setFilter(next)
}

// setFilter replaces the filter line. A new filter highlights the best match;
// an emptied one keeps the highlighted flag.
func (fm *flagModal) setFilter(next textinput.Model) {
	changed := next.Value() != fm.filter.Value()
	selected, ok := fm.current()
	fm.filter = next
	if !changed {
		return
	}
	fm.cursor, fm.offset = 0, 0
	if ok && !fm.filtering() {
		fm.cursor = selected
	}
}

// filtering reports whether a filter narrows the list.
func (fm *flagModal) filtering() bool { return fm.filter.Value() != "" }
