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

// total is the weights of the rows added up.
func (rows WeighedRows) total() float64 {
	total := 0.0
	for i := range rows.N {
		_, w := rows.At(i)
		total += w
	}
	return total
}

// nameListing is what a valueWalk needs beyond ListValues to list the texts of a name. Every other
// walk holds a nil one, which doesn't bound the work and draws over whole tables.
type nameListing struct {
	rows NameRows
	left int // the units of work the listing may still take: see ListNameTexts
}

// joinedPerUnit is the bytes of joined text that count as one unit of a nameListing's work.
const joinedPerUnit = 16

// ListNameTexts lists every text a read of a name prints, each once, with the odds of it. The read
// draws one of leaves by odds, or evenly where odds is nil. It is false where the texts can't be
// listed. The walk is ListValues's, with three differences:
//   - It takes the rows of a table from rows. ListValues refuses a read through a selector, a
//     linked table or "..", and takes the rows of any other from the whole table.
//   - It lists a null as an empty text, and what a cell's template prints where the row prints
//     that cell alone. ListValues refuses both, so a run draws a unique column that holds one
//     rather than deals it.
//   - Its limit bounds the work, not only the texts, since many texts it goes through may be the
//     same. One unit is an item of a choice, a row of a table, a combination of two texts joined, or
//     16 bytes of joined text. Each piece of a row's text counts as one byte more.
//
// work is the units the listing took, also where it failed: limit where it needed more.
func ListNameTexts(leaves []tree.Node, odds []float64, rows NameRows, limit int) (texts []string, textOdds []float64, work int, listed bool) {
	name := &nameListing{rows, limit}
	w := newListing(limit, name)
	if err := w.walkLeaves(leaves, odds, 1, "", ""); err != nil {
		return nil, nil, limit - name.left, false
	}
	texts, textOdds = distinct(w.out)
	return texts, textOdds, limit - name.left, true
}

// walkLeaves lists a draw of one of leaves, by odds, or evenly where odds is nil.
func (w *valueWalk) walkLeaves(leaves []tree.Node, odds []float64, weight float64, pre, suf string) error {
	if len(leaves) == 0 {
		return errors.New("the load resolves the path only in a run")
	}
	if len(leaves) > w.name.left {
		return w.name.spend(len(leaves))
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

// loneCell is the template of row r's cell, where parts, the pieces of the row's text, are that one
// cell and nothing beside it. It is nil where the cell is fixed text, and where l is nil.
func (l *nameListing) loneCell(t *tree.Table, r int, parts []rowPart) *tree.Template {
	if l == nil || len(parts) != 1 || parts[0].column == nil {
		return nil
	}
	return t.CellTemplate(r, parts[0].column.Index())
}

// spend takes units out of the work left. Where there is too little, it takes all of it and fails.
func (l *nameListing) spend(units int) error {
	if l == nil {
		return nil
	}
	if units > l.left {
		l.left = 0
		return errors.New("the name's texts take too much work to list")
	}
	l.left -= units
	return nil
}

// spendJoined spends the work of joining each text of before to each of after.
func (l *nameListing) spendJoined(before, after []weightedText) error {
	joined := bytesOf(before)*len(after) + bytesOf(after)*len(before)
	return l.spend(len(before)*len(after) + joined/joinedPerUnit)
}

func bytesOf(texts []weightedText) int {
	n := 0
	for _, t := range texts {
		n += len(t.text)
	}
	return n
}
