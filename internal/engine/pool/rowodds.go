package pool

import (
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// rowOdds weighs the rows of t for countRows: by their weights where p draws over the whole table,
// and by lineWeights where p picks the row any other way. Where the load doesn't weigh the line's
// first row, a row's weight bounds its odds whichever row that is, so bounds is set: the weights
// add up to the count of the line's first table's rows, not to 1.
func (p poolCount) rowOdds(t *tree.Table) (weight func(row int) float64, bounds bool) {
	if p.descent == (descent{}) {
		return t.Rows().Weight, false
	}
	weights, bounds := lineWeights(t.Rows(), p.descent)
	return func(row int) float64 { return weights[row] }, bounds
}

// lineWeights weighs each row of rows picked down d: by its share of the rows under its parent row,
// times what its parent row weighs, and so on up to the line's first row, which firstWeights
// weighs. The share is taken first, since two weights multiplied may pass the largest number or
// fall to 0. d.first is a row of the table d.up generations above rows, and of rows itself where
// d.up is 0. What that row weighs, by d.first.how:
//
//	drawnWhole  its own weight in its table
//	selected    1 for the selector's row, 0 for every other
//	givenRow    as selected: 1 for the given row, 0 for every other
//	steppedUp   the weights of the rows under it in d.first.from, the table first stepped up from
//	unweighed   1 for every row, a bound, so bounds is set
func lineWeights(rows *tree.Rows, d descent) (weights []float64, bounds bool) {
	if d.up == 0 {
		return firstWeights(rows, d.first)
	}
	parent, bounds := lineWeights(rows.Parent(), descent{up: d.up - 1, first: d.first})
	under := make([]float64, len(parent))
	for row := range rows.Len() {
		under[rows.ParentRow(row)] += rows.Weight(row)
	}
	weights = make([]float64, rows.Len())
	for row := range weights {
		if w := rows.Weight(row); w > 0 {
			weights[row] = parent[rows.ParentRow(row)] * (w / under[rows.ParentRow(row)])
		}
	}
	return weights, bounds
}

// firstWeights weighs each row of rows as the first row of a line: 1 for the row a selector picks or a given holds,
// the weights of the rows under it for a row stepped up to, and its own weight for a row drawn over
// the table. Any other row weighs 1, a bound.
func firstWeights(rows *tree.Rows, first firstRow) (weights []float64, bounds bool) {
	weights = make([]float64, rows.Len())
	switch first.how {
	case selected, givenRow:
		weights[first.row] = 1
	case steppedUp:
		for row := range first.from.Len() {
			weights[first.from.AncestorRow(row, first.ups)] += first.from.Weight(row)
		}
	case drawnWhole:
		return rowWeights(rows.Len(), rows.Weight), false
	default:
		return rowWeights(rows.Len(), func(int) float64 { return 1 }), true
	}
	return weights, false
}

func rowWeights(rows int, weight func(row int) float64) []float64 {
	weights := make([]float64, rows)
	for row := range weights {
		weights[row] = weight(row)
	}
	return weights
}

// rowsUnder is the rows of rows that d picks from its first row, a given row, each with its share of
// the draws: lineWeights for those rows alone.
func (w *weighing) rowsUnder(rows *tree.Rows, d descent) (at []int, weights []float64) {
	if d.up == 0 {
		return []int{d.first.row}, []float64{1}
	}
	parents, shares := w.rowsUnder(rows.Parent(), descent{up: d.up - 1, first: d.first})
	children := w.childRows(rows)
	for i, parent := range parents {
		total := 0.0
		for _, row := range children[parent] {
			total += rows.Weight(row)
		}
		for _, row := range children[parent] {
			if weight := rows.Weight(row); weight > 0 {
				at, weights = append(at, row), append(weights, shares[i]*(weight/total))
			}
		}
	}
	return at, weights
}

// childRows is the rows of rows under each row of its parent table, listed once for the weighing.
func (w *weighing) childRows(rows *tree.Rows) [][]int {
	if children, listed := w.children[rows]; listed {
		return children
	}
	children := make([][]int, rows.Parent().Len())
	for row := range rows.Len() {
		children[rows.ParentRow(row)] = append(children[rows.ParentRow(row)], row)
	}
	if w.children == nil {
		w.children = map[*tree.Rows][][]int{}
	}
	w.children[rows] = children
	return children
}
