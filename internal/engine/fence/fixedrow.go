package fence

import (
	"math"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// ReadsFixedRow reports whether n prints from a row drawn over the whole of table. A run that
// fixes that row before each draw, as an entry with a "per" fixes its parent's, can't deal such a
// node's values: the row decides what the node prints.
func ReadsFixedRow(n tree.Node, table *tree.Table) bool {
	p := newPoolCount(false)
	p.fixed = table
	p.count(n)
	return p.readFixed
}

// WeighUnderRow weighs n as WeighPool does, for a run that fixes the row of table before each
// draw. The fixed row's cells are certain, so the pool holds what n prints beside them.
func WeighUnderRow(n tree.Node, table *tree.Table) Pool {
	p := newPoolCount(true)
	p.fixed = table
	return p.count(n)
}

// HeldColumn names a column of table that every text of n holds, where a run fixes the row of
// table before each draw, and alike is the most rows of table that print one text in it. Two
// draws print one text only where their rows are among such rows, so a draw meets at most the
// values of the other draws made under them. Where n holds no such column on every path, column is
// empty and alike +Inf: every earlier draw may then have printed what a draw prints.
func HeldColumn(n tree.Node, table *tree.Table) (column string, alike float64) {
	c := heldColumn(n, table)
	if c == nil {
		return "", math.Inf(1)
	}
	return c.Name(), float64(mostAlike(c))
}

// fixes reports whether a run that fixes a row of p's fixed table fixes the row p reads of t: the
// run fixes it for a draw over the whole table, and for no row a read pins or draws under another.
func (p poolCount) fixes(t *tree.Table) bool {
	return t == p.fixed && !p.pinned && p.descent == (descent{})
}

// heldColumn is a column of table that every text of n holds, drawn over the whole table: n is a
// template whose format reads the column as an op of its own, with no alternative beside it. It is
// nil where n has none.
func heldColumn(n tree.Node, table *tree.Table) *tree.TableColumn {
	t, isTemplate := n.(*tree.Template)
	if !isTemplate {
		return nil
	}
	for _, o := range t.Compiled().Ops() {
		if c := readAlone(o, table); c != nil {
			return c
		}
	}
	return nil
}

// readAlone is the column of table that o prints whatever it draws, or nil.
func readAlone(o tree.Op, table *tree.Table) *tree.TableColumn {
	if o.Token().Kind != grammar.PathRead || o.Draw() != nil || joinsMembers(o) || len(o.Alternatives()) != 1 {
		return nil
	}
	a := o.Alternatives()[0]
	if a.Kind() == tree.NamedRead || len(a.Leaves()) != 1 {
		return nil
	}
	return fixedColumn(a, table)
}

// fixedColumn is the column of table that a's one leaf prints, where a run that fixes the row of
// table fixes the row a reads, or nil.
func fixedColumn(a tree.Read, table *tree.Table) *tree.TableColumn {
	p := newPoolCount(false).of(a)
	p.fixed = table
	c := printedColumn(a.Leaves()[0])
	if c == nil || !p.fixes(c.Table()) {
		return nil
	}
	return c
}

// printedColumn is the one column that n prints where n reads a row of a table a run wrote: n
// itself, or the table's first column, which is such a table's format. It is nil where n is no
// table's node.
func printedColumn(n tree.Node) *tree.TableColumn {
	switch n := n.(type) {
	case *tree.TableColumn:
		return n
	case *tree.Table:
		return tree.NewTableColumn(n, 0)
	case *tree.TableRow:
		return tree.NewTableColumn(n.Table(), 0)
	}
	return nil
}

// mostAlike is the most rows of c's table that hold one text in c.
func mostAlike(c *tree.TableColumn) int {
	rows, most := c.Table().Rows(), 0
	count := map[string]int{}
	for row := range rows.Len() {
		text := rows.Cell(row, c.Index())
		count[text]++
		most = max(most, count[text])
	}
	return most
}
