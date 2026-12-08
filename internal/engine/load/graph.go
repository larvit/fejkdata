package load

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
)

// EachNode visits n and every node inside it once, and passes fn each node with the label an
// error uses for it: the dot path reaching it, then ", line N" for a table cell. It never
// crosses a reference edge — a {/path} reference is skipped — so a single inline node is
// walked on its own.
func EachNode(n tree.Node, label string, fn func(label string, n tree.Node) error) error {
	seen := map[tree.Node]bool{}
	var visit func(string, tree.Node) error
	visit = func(label string, m tree.Node) error {
		if m == nil || seen[m] {
			return nil
		}
		seen[m] = true
		if err := fn(label, m); err != nil {
			return err
		}
		for _, c := range Contained(m) {
			if err := visit(c.labelIn(label), c.Node); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(label, n)
}

// ContainedNode is a child Contained lists, and the segment reaching it; a choice's items carry
// no segment, matching how a dot path steps over a choice.
type ContainedNode struct {
	name string
	Node tree.Node
	line int // a table cell's line in its rows file, else 0
}

func (c ContainedNode) labelIn(label string) string {
	if c.line > 0 {
		return fmt.Sprintf("%s, line %d", label, c.line)
	}
	return join(label, c.name)
}

// Contained lists the nodes n holds, each with the segment reaching it.
func Contained(n tree.Node) []ContainedNode {
	switch n := n.(type) {
	case *tree.Folder:
		return containedByName(n.Children())
	case *tree.Choice:
		return containedItems(n)
	case *tree.Template:
		return containedByName(n.Fields())
	case *tree.Table:
		return append([]ContainedNode{{Node: n.FormatTemplate()}}, containedByName(n.FormatTemplate().Fields())...)
	case *tree.TableColumn:
		return containedCells(n)
	case *tree.NullItem, *tree.TableRow:
		return nil
	default:
		panic(invariant.Broken("Contained has no case for node %T", n))
	}
}

func containedItems(c *tree.Choice) []ContainedNode {
	out := make([]ContainedNode, len(c.Items()))
	for i, it := range c.Items() {
		out[i] = ContainedNode{Node: it}
	}
	return out
}

// containedCells is each cell of the column c that carries a token, with its line in the TSV.
func containedCells(c *tree.TableColumn) []ContainedNode {
	if len(c.Table().CellTemplates()) == 0 {
		return nil
	}
	var out []ContainedNode
	for r := 0; r < c.Table().Rows().Len(); r++ {
		if cell := c.Table().CellTemplate(r, c.Index()); cell != nil {
			out = append(out, ContainedNode{Node: cell, line: c.Table().Rows().Line(r)})
		}
	}
	return out
}

func containedByName(m map[string]tree.Node) []ContainedNode {
	out := make([]ContainedNode, 0, len(m))
	for _, name := range tree.SortedNames(m) {
		out = append(out, ContainedNode{name: name, Node: m[name]})
	}
	return out
}

// MaxRepeat caps a repeat, and the renders nested repeats multiply to along any one path. It
// doesn't cap the rows of the template a run writes, which SplitRun takes off its top.
const MaxRepeat = 1 << 20
