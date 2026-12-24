package pool

import "github.com/larvit/fejkdata/internal/engine/tree"

// descent is how a read picks the row its leaf prints from, down a line of tables, each linked to
// the one above it: up is the generations from the row's table to the line's first table, 0 where
// the read draws no row under a parent row, and first is how the read picks the line's first row.
// The zero descent draws its row over the whole of its table.
type descent struct {
	up    int
	first firstRow
}

// firstRow is how a read picks the first row of a line of tables.
type firstRow struct {
	how  rowPick
	row  int        // selected: the row
	from *tree.Rows // steppedUp: the table of the row the read steps up from first
	ups  int        // steppedUp: the generations the read steps up from that row
}

type rowPick uint8

const (
	drawnWhole rowPick = iota // drawn over the whole of its table, by the rows' weights
	selected                  // the row a selector names, or the parent row of that row
	steppedUp                 // the parent row of a row drawn over the whole of its table
	unweighed                 // any other row, such as the parent row of a row drawn under a parent row
	givenRow                  // the row a given holds, or the parent row of that row: weighed as selected
)

// descentOf is how picks pick the row of their leaf: each draw under a parent row adds the
// generations of its step down to the first row that no step down leads to.
func descentOf(picks []tree.RowPick) descent {
	var d descent
	for i, p := range picks {
		switch p.Move {
		case tree.SelectsRow:
			d = descent{first: firstRow{how: selected, row: p.Row}}
		case tree.DrawsRow:
			d = descent{}
		case tree.DrawsRowUnder:
			if i == 0 {
				d.first.how = unweighed
			}
			d.up += p.Down
		case tree.StepsUp:
			d = descent{first: steppedFrom(d, p.Table)}
		}
	}
	return d
}

// steppedFrom is the parent row of the row d picks in from.
func steppedFrom(d descent, from *tree.Rows) firstRow {
	switch {
	case d.up > 0:
		return firstRow{how: unweighed}
	case d.first.how == drawnWhole:
		return firstRow{how: steppedUp, from: from, ups: 1}
	case d.first.how == steppedUp:
		return firstRow{how: steppedUp, from: d.first.from, ups: d.first.ups + 1}
	case d.first.how == selected:
		return firstRow{how: selected, row: from.ParentRow(d.first.row)}
	}
	return firstRow{how: unweighed}
}
