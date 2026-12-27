package tui

import (
	"math"
	"slices"
	"strings"

	"github.com/aallbrig/treemand/cli/treemand/fuzzy"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// How well one filter term matches a command; lower is better.
const (
	rankExact = iota
	rankPrefix
	rankContains
	rankFuzzy
	rankDescription
)

// matchRank orders filter matches: the better text match first, then the
// shallower command.
type matchRank struct{ text, depth int }

func (a matchRank) better(b matchRank) bool {
	if a.text != b.text {
		return a.text < b.text
	}
	return a.depth < b.depth
}

// noMatch is worse than every match.
var noMatch = matchRank{text: math.MaxInt}

// filterMatches is the result of running a filter over the whole tree. The
// root is matched, so its row can show, but it is never the best match and is
// not counted: a filter looks for something under it.
type filterMatches struct {
	self    map[*models.Node]bool      // commands that match themselves
	subtree map[*models.Node]matchRank // best rank at or below a command; absent when nothing matches
	best    *models.Node               // nil when no command matches
	rank    matchRank                  // best's rank
	matched int
	total   int
}

// matchTree ranks every command under root against filter.
func matchTree(root *models.Node, filter string) filterMatches {
	m := filterMatches{self: map[*models.Node]bool{}, subtree: map[*models.Node]matchRank{}, rank: noMatch}
	m.visit(root, 0, strings.Fields(strings.ToLower(filter)))
	return m
}

// visit matches n and everything below it, and returns the best rank found.
func (m *filterMatches) visit(n *models.Node, depth int, terms []string) matchRank {
	best := m.match(n, depth, terms)
	for _, c := range n.Children {
		if c.Virtual {
			continue
		}
		if below := m.visit(c, depth+1, terms); below.better(best) {
			best = below
		}
	}
	if best != noMatch {
		m.subtree[n] = best
	}
	return best
}

// match ranks one command and counts it, unless it is the root.
func (m *filterMatches) match(n *models.Node, depth int, terms []string) matchRank {
	isRoot := depth == 0
	if !isRoot {
		m.total++
	}
	text, ok := rankCommand(n, terms)
	if !ok {
		return noMatch
	}
	rank := matchRank{text, depth}
	m.self[n] = true
	if isRoot {
		return rank
	}
	m.matched++
	if rank.better(m.rank) {
		m.best, m.rank = n, rank
	}
	return rank
}

// ranked returns the children with a match at or below them, best first; equal
// matches keep the tree's order.
func (m filterMatches) ranked(children []*models.Node) []*models.Node {
	var out []*models.Node
	for _, c := range children {
		if _, ok := m.subtree[c]; ok {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b *models.Node) int {
		ra, rb := m.subtree[a], m.subtree[b]
		switch {
		case ra.better(rb):
			return -1
		case rb.better(ra):
			return 1
		}
		return 0
	})
	return out
}

// rankCommand reports whether every lower-case term matches n's name (fuzzily)
// or one-line description, and how well: the sum of the terms' ranks.
func rankCommand(n *models.Node, terms []string) (int, bool) {
	name := strings.ToLower(n.Name)
	sum := 0
	for _, term := range terms {
		rank, ok := rankTerm(name, n.Description, term)
		if !ok {
			return 0, false
		}
		sum += rank
	}
	return sum, true
}

func rankTerm(name, description, term string) (int, bool) {
	switch {
	case name == term:
		return rankExact, true
	case strings.HasPrefix(name, term):
		return rankPrefix, true
	case strings.Contains(name, term):
		return rankContains, true
	}
	if _, _, ok := fuzzy.Match(term, name); ok {
		return rankFuzzy, true
	}
	if strings.Contains(strings.ToLower(description), term) {
		return rankDescription, true
	}
	return 0, false
}
