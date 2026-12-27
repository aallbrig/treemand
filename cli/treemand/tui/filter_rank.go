package tui

import (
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

// filterMatches is the result of running a filter over the whole tree. The
// root is matched, so its row can show, but it is never the best match and is
// not counted: a filter looks for something under it.
type filterMatches struct {
	self    map[*models.Node]bool      // commands that match themselves
	subtree map[*models.Node]matchRank // best rank at or below a command; absent when nothing matches
	best    *models.Node               // nil when no command matches
	matched int
	total   int
}

// matchTree ranks every command under root against filter.
func matchTree(root *models.Node, filter string) filterMatches {
	m := filterMatches{self: map[*models.Node]bool{}, subtree: map[*models.Node]matchRank{}}
	terms := strings.Fields(strings.ToLower(filter))
	var bestRank matchRank
	var walk func(n *models.Node, depth int)
	walk = func(n *models.Node, depth int) {
		if depth > 0 {
			m.total++
		}
		if text, ok := rankCommand(n, terms); ok {
			rank := matchRank{text, depth}
			m.self[n] = true
			m.subtree[n] = rank
			if depth > 0 {
				m.matched++
				if m.best == nil || rank.better(bestRank) {
					m.best, bestRank = n, rank
				}
			}
		}
		for _, c := range n.Children {
			if c.Virtual {
				continue
			}
			walk(c, depth+1)
			below, ok := m.subtree[c]
			if !ok {
				continue
			}
			if cur, seen := m.subtree[n]; !seen || below.better(cur) {
				m.subtree[n] = below
			}
		}
	}
	walk(root, 0)
	return m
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
