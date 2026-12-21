package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// pressKeys sends each rune as a key press, and "esc"/"enter" as those keys.
func pressKeys(m *Model, keys ...string) {
	for _, k := range keys {
		switch k {
		case "esc":
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		case "enter":
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		default:
			for _, r := range k {
				m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
			}
		}
	}
}

// assertHelpDescribesSelection fails unless the help pane shows the row under
// the cursor (the status bar's breadcrumb is drawn from that same row).
func assertHelpDescribesSelection(t *testing.T, m *Model, step string) {
	t.Helper()
	sel := m.tree.SelectedItem()
	if sel == nil {
		t.Fatalf("%s: no selection", step)
	}
	h := m.helpPane
	switch sel.Kind {
	case SelCommand:
		if h.mode != helpModeNode || h.node != sel.Node {
			t.Fatalf("%s: cursor on command %q but help pane shows mode %d node %v flag %v",
				step, sel.Node.Name, h.mode, nodeName(h.node), h.selFlag)
		}
	case SelFlag:
		if h.mode != helpModeFlag || h.selFlag != sel.Flag || h.selOwner != sel.Owner {
			t.Fatalf("%s: cursor on flag %q of %q but help pane shows mode %d node %v",
				step, sel.Flag.Name, sel.Owner.Name, h.mode, nodeName(h.node))
		}
	case SelPositional:
		if h.mode != helpModePositional || h.selPositional != sel.Positional {
			t.Fatalf("%s: cursor on positional %q but help pane shows mode %d", step, sel.Positional.Name, h.mode)
		}
	}
}

func nodeName(n *models.Node) string {
	if n == nil {
		return "<nil>"
	}
	return n.Name
}

func childNamed(n *models.Node, name string) *models.Node {
	for _, c := range n.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// revealAndSync puts the cursor on node's command row, as navigation would.
func revealAndSync(t *testing.T, m *Model, n *models.Node, flag string) {
	t.Helper()
	if !m.tree.Reveal(n, flag, "") {
		t.Fatalf("could not reveal %q %s", n.Name, flag)
	}
	m.syncSelected()
}

// Expand all keeps the cursor on the row the user was on, and the help pane
// describes it (#398).
func TestExpandAllKeepsSelectionAndHelp(t *testing.T) {
	root := flattenFixture()
	m := NewModel(root, config.DefaultConfig())
	c2 := childNamed(root, "c2")
	revealAndSync(t, m, c2, "")

	pressKeys(m, "e")

	if got := m.tree.SelectedItem(); got == nil || got.Node != c2 {
		t.Fatalf("after expand all the cursor left c2: %+v", got)
	}
	assertHelpDescribesSelection(t, m, "expand all")
}

// Collapse all keeps the selection on the command the user was on (a flag's
// owner when on a flag), and the help pane describes it (#398).
func TestCollapseAllKeepsSelectionAndHelp(t *testing.T) {
	root := flattenFixture()
	m := NewModel(root, config.DefaultConfig())
	sub := childNamed(root, "sub")
	deep := childNamed(sub, "deep")

	revealAndSync(t, m, deep, "")
	pressKeys(m, "E")
	if got := m.tree.SelectedItem(); got == nil || got.Node != deep {
		t.Fatalf("after collapse all the cursor left deep: %+v", got)
	}
	assertHelpDescribesSelection(t, m, "collapse all on a command")
	for _, r := range m.tree.rows {
		if r.kind == rowKindCommand && r.node.Name == "c0" {
			break
		}
		if r.owner == deep {
			t.Fatalf("collapse all left deep expanded; rows:\n%s", rowDump(m.tree.rows))
		}
	}

	revealAndSync(t, m, sub, "--force")
	pressKeys(m, "E")
	if got := m.tree.SelectedItem(); got == nil || got.Kind != SelCommand || got.Node != sub {
		t.Fatalf("after collapse all on sub's flag the cursor is not on sub: %+v", got)
	}
	assertHelpDescribesSelection(t, m, "collapse all on a flag")
}

// Typing a filter and clearing it keep the help pane on the selected row (#398).
func TestFilterKeepsHelpOnSelection(t *testing.T) {
	root := flattenFixture()
	m := NewModel(root, config.DefaultConfig())
	revealAndSync(t, m, childNamed(root, "c4"), "")

	pressKeys(m, "/", "c3")
	assertHelpDescribesSelection(t, m, "typing a filter")

	pressKeys(m, "enter")
	assertHelpDescribesSelection(t, m, "keeping the filter")

	c3 := childNamed(root, "c3")
	revealAndSync(t, m, c3, "")
	m.tree.SetFilter("c3") // the reveal cleared it; filter again with c3 selected
	m.tree.selectRow(treeRow{kind: rowKindCommand, node: c3})
	m.syncSelected()

	pressKeys(m, "/", "esc")
	if got := m.tree.SelectedItem(); got == nil || got.Node != c3 {
		t.Fatalf("clearing the filter moved the cursor off c3: %+v", got)
	}
	assertHelpDescribesSelection(t, m, "clearing the filter")
}
