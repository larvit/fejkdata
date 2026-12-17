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

// HeldColumn names a column of table whose cell every text of n holds, where a run fixes the row
// of table before each draw, and alike is the most rows of table that print one text in it. The
// cell can be read back from the text, as cutOut proves, so two draws print one text only under
// rows alike in the column, and a draw meets at most the values of the other draws made under
// them. Of several such columns it names the one with the fewest rows alike. Where n has none,
// column is empty and alike +Inf: every earlier draw may then have printed what a draw prints.
func HeldColumn(n tree.Node, table *tree.Table) (column string, alike float64) {
	c, most := heldColumn(n, table)
	if c == nil {
		return "", math.Inf(1)
	}
	return c.Name(), float64(most)
}

// fixes reports whether a run that fixes a row of p's fixed table fixes the row p reads of t: the
// run fixes it for a draw over the whole table, and for no row a read pins or draws under another.
func (p poolCount) fixes(t *tree.Table) bool {
	return t == p.fixed && !p.pinned && p.descent == (descent{})
}

// heldColumn is the column of table with the fewest rows alike, and that count, among those whose
// cell can be read back from every text of n: n is a template whose format reads the column as an
// op of its own, with no alternative beside it, at a place cutOut accepts. It is nil where n has
// none.
func heldColumn(n tree.Node, table *tree.Table) (held *tree.TableColumn, alike int) {
	t, isTemplate := n.(*tree.Template)
	if !isTemplate {
		return nil, 0
	}
	ops := t.Compiled().Ops()
	for i, o := range ops {
		c := readAlone(o, table)
		if c == nil || !cellsOf(c).cutOut(ops[:i], ops[i+1:]) {
			continue
		}
		if most := mostAlike(c); held == nil || most < alike {
			held, alike = c, most
		}
	}
	return held, alike
}

// columnCells is what cutOut needs to know of a column's cells.
type columnCells struct {
	// plain: no cell holds a brace, so each prints its own bytes
	plain bool
	// oneLength: every cell has the same number of bytes
	oneLength bool
	// holds marks each byte that some cell holds
	holds [256]bool
}

func cellsOf(c *tree.TableColumn) columnCells {
	cells := columnCells{oneLength: true}
	rows := c.Table().Rows()
	for row := range rows.Len() {
		text := rows.Cell(row, c.Index())
		cells.oneLength = cells.oneLength && len(text) == len(rows.Cell(0, c.Index()))
		for i := range len(text) {
			cells.holds[text[i]] = true
		}
	}
	cells.plain = !cells.holds['{'] && !cells.holds['}']
	return cells
}

// cutOut reports whether two texts of a format that are equal hold equal cells of the column,
// where the format reads the column between the ops before and after. They do where one side of
// the read prints the same text in every draw, since it is literal or empty, and the cell's other
// end is certain. A draw on both sides, or one that may run into the cell, can print one text
// around two cells: "x" before "xx" is "xx" before "x".
func (c columnCells) cutOut(before, after []tree.Op) bool {
	if !c.plain {
		return false
	}
	return literalOnly(before) && c.endsBefore(after) || literalOnly(after) && c.startsAfter(before)
}

// endsBefore reports whether a cell's last byte is certain in a text that prints the ops after
// behind it: nothing follows, every cell has one length, or a literal follows whose first byte no
// cell holds.
func (c columnCells) endsBefore(after []tree.Op) bool {
	if len(after) == 0 || c.oneLength {
		return true
	}
	lit := literal(after[0])
	return lit != "" && !c.holds[lit[0]]
}

// startsAfter is endsBefore for a cell's first byte and the ops before it.
func (c columnCells) startsAfter(before []tree.Op) bool {
	if len(before) == 0 || c.oneLength {
		return true
	}
	lit := literal(before[len(before)-1])
	return lit != "" && !c.holds[lit[len(lit)-1]]
}

func literalOnly(ops []tree.Op) bool {
	for _, o := range ops {
		if o.Token().Kind != grammar.LiteralRun {
			return false
		}
	}
	return true
}

// literal is the text o prints where o is a literal run, and empty for any other op.
func literal(o tree.Op) string {
	if o.Token().Kind != grammar.LiteralRun {
		return ""
	}
	return o.Token().Lit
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
