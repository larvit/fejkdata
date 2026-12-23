package load

import (
	"errors"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// NameRows tells ListNameTexts which rows a read of a name reaches, and how often. A selector, a
// "..", a parent row and a row given of the name each narrow them, and a run may fix one.
type NameRows interface {
	// Under is the NameRows of a, a read the listing goes through.
	Under(a tree.Read) NameRows
	// RowsOf is the rows of t a draw can reach, with their weights. It is not known where the load
	// can only bound the weights, or doesn't know the row a run fixes.
	RowsOf(t *tree.Table) (rows WeighedRows, known bool)
}

// WeighedRows is N rows of a table: At gives each with its weight, and a draw reaches none of weight 0.
type WeighedRows struct {
	N  int
	At func(i int) (row int, weight float64)
}

// drawn is how many of the rows a draw reaches, and their weights added up.
func (rows WeighedRows) drawn() (n int, total float64) {
	for i := range rows.N {
		if _, w := rows.At(i); w != 0 {
			n, total = n+1, total+w
		}
	}
	return n, total
}

// nameListing is what a valueWalk needs beyond ListValues to list the texts of a name. Every other
// walk holds a nil one, which bounds nothing and draws over whole tables.
type nameListing struct {
	rows NameRows
	left int // the units of work the listing may still take: see ListNameTexts
}

// joinedPerUnit is the bytes of joined text that count as one unit of a nameListing's work.
const joinedPerUnit = 64

// ListNameTexts lists every text a read of a name prints, each once, with the odds of it. The read
// draws one of leaves by odds, or evenly where odds is nil. It is false where the texts can't be
// listed. The walk is ListValues's, with three differences:
//   - It takes the rows of a table from rows. ListValues refuses a read through a selector or
//     "..", and takes the rows of any other from the whole table.
//   - It lists a null as an empty text, and what a cell's template prints. ListValues refuses both,
//     so a run draws a unique column that holds one rather than deals it.
//   - Its limit bounds the work, not only the texts, since a load may list a name again for each
//     pick of another. Each node, each row and each 64 bytes of joined text is one unit.
func ListNameTexts(leaves []tree.Node, odds []float64, rows NameRows, limit int) (texts []string, textOdds []float64, listed bool) {
	w := newListing(limit, &nameListing{rows, limit})
	if err := w.walkLeaves(leaves, odds, 1, "", ""); err != nil {
		return nil, nil, false
	}
	texts, textOdds = distinct(w.out)
	return texts, textOdds, true
}

// walkLeaves lists a draw of one of leaves, by odds, or evenly where odds is nil.
func (w *valueWalk) walkLeaves(leaves []tree.Node, odds []float64, weight float64, pre, suf string) error {
	if len(leaves) == 0 {
		return errors.New("the load resolves the path only in a run")
	}
	var cum []float64
	total := 0.0
	for _, o := range odds {
		total += o
		cum = append(cum, total)
	}
	return w.walkOneOf(leaves, cum, nil, weight, pre, suf)
}

// walkNameRead lists what a, a read t makes, prints. In a table's format, a read of the table's own
// column prints from the row the listing is in, so it starts no read of its own.
func (w *valueWalk) walkNameRead(t *tree.Template, a tree.Read, weight float64, pre, suf string) error {
	if c, isColumn := t.Fields()[a.Head()].(*tree.TableColumn); isColumn && c.Table().FormatTemplate() == t {
		return w.walk(c, nil, weight, pre, suf)
	}
	outer := w.name.rows
	defer func() { w.name.rows = outer }()
	w.name.rows = outer.Under(a)
	return w.walkLeaves(a.Leaves(), a.LeafOdds(), weight, pre, suf)
}

// rowsOf is the rows of t a draw can reach, with their weights: the whole table's, where l is nil.
func (l *nameListing) rowsOf(t *tree.Table) (rows WeighedRows, known bool) {
	if l != nil {
		return l.rows.RowsOf(t)
	}
	return WeighedRows{t.Rows().Len(), func(r int) (int, float64) { return r, t.Rows().Weight(r) }}, true
}

// loneCell is the template of the cell that parts, a row's whole text, prints, or nil where parts
// hold more than one cell, the cell is fixed text, or l is nil.
func (l *nameListing) loneCell(t *tree.Table, r int, parts []rowPart) *tree.Template {
	if l == nil || len(parts) != 1 || parts[0].column == nil {
		return nil
	}
	return t.CellTemplate(r, parts[0].column.Index())
}

// spend takes units out of the work left, and fails where there is too little.
func (l *nameListing) spend(units int) error {
	if l == nil {
		return nil
	}
	if l.left -= units; l.left < 0 {
		return errors.New("the name's texts take too much work to list")
	}
	return nil
}

// spendJoined spends the work of joining each text of before to each of after.
func (l *nameListing) spendJoined(before, after []weightedText) error {
	return l.spend((bytesOf(before)*len(after) + bytesOf(after)*len(before)) / joinedPerUnit)
}

func bytesOf(texts []weightedText) int {
	n := 0
	for _, t := range texts {
		n += len(t.text)
	}
	return n
}
